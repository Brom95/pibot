#!/usr/bin/env python3
"""How much OpenSpec work went to the shell while the openspec_* tools were answering the same questions.

    python3 tools/measure/openspec_shell_leakage.py [--since 2026-11-09T05:39:00] [session-dir ...]

With no argument it measures this repository's own session directory, in the window that change's
evidence quotes (2026-11-09 08:39 -> 20:10 MSK, given to --since in UTC). It prints, and nothing else:

  * every call to the five openspec_* tools made inside a codemode script, by tool and by action;
  * the distinct changes those calls were asked about;
  * every shell run of the openspec CLI sitting at a command position, verb by verb.

Why the command position matters - three things in a shell line look like a run and are not one, each of
them met during the measurement this came from:
  * a quoted pattern quoting the CLI (a grep over the skills text split into 9 fake runs), solved by
    segmenting only on operators that sit outside quotes;
  * a here-document body, whose every line starting with the CLI looks like a run (that is how appending a
    test file counted as a run), solved by cutting here-document bodies out first;
  * the CLI's own help run, which is somebody reading the manual, not asking a question.
A segment counts as a run only when its first token (after cd, an env assignment or a wrapper such as
sudo, npx, env, time) is "openspec". The rules mirror shellLeak in tools/agent-extensions/openspec-core.js,
whose own tests hold the JavaScript side.

pi records a tool call once, as the outer call: a call to openspec_query made inside a codemode script
is not its own record, so the tool side is read out of the script text. Nothing here runs a process.
"""
import argparse, ast, collections, glob, json, os, re, sys

UTC_DEFAULT = "2026-11-09T05:39:00"
PROJ_DIR = os.path.expanduser("~/.pi/agent/sessions/--media-brom-storage-Projects-personal-pibot--")
TOOLCALL = re.compile(r"tools\.openspec_(query|row_close|change|tool_state|tool_update)\(")
ACTION = re.compile(r"action:\s*[\"']([a-z_]+)[\"']")
CHANGE = re.compile(r"change:\s*[\"']([a-z0-9][a-z0-9-]*)[\"']")
CMDSTR = re.compile(r"command:[ \t]*(?P<q>[\"'])(?P<body>(?:(?!(?P=q))[^\\]|\\.)*(?P=q))")


def js_string_value(body):
    """The value of a JavaScript string literal, well enough to read a shell line out of it."""
    SENT = "\x00"
    out = body.replace("\\\\", SENT).replace("\\n", chr(10)).replace("\\t", chr(9))
    out = out.replace('\\"', '"').replace("\\x27", "'").replace("\\'", "'")
    return out.replace(SENT, "\\")
SUBS = ("status","list","new","instructions","archive","show","schemas","validate","context","store","init","doctor","install","update")
HEREDOC = re.compile(r"<<-?[ \t]*['\"]?([A-Za-z_][A-Za-z0-9_]*)['\"]?[ \t]*")
OPERATORS = ("&&", "||")


def cut_heredocs(command):
    """Every here-document body is data the agent wrote, not a command it ran: remove it."""
    out = []; i = 0
    while True:
        m = HEREDOC.search(command, i)
        if not m:
            out.append(command[i:]); break
        out.append(command[i:m.start()])
        delim = m.group(1)
        end = command.find("\n" + delim, m.end())
        i = command.find("\n", m.end()) + 1 if end < 0 else end + len(delim) + 1
    return "".join(out)


def split_segments(command):
    """Split on operators that sit outside quotes, so a quoted pattern never becomes a segment."""
    segments = []; cur = []; quote = None; i = 0
    while i < len(command):
        ch = command[i]
        if quote:
            cur.append(ch)
            if ch == quote:
                quote = None
            i += 1
            continue
        if ch in "\"'":
            quote = ch; cur.append(ch); i += 1; continue
        hit = next((op for op in OPERATORS if command.startswith(op, i)), None)
        if hit:
            segments.append("".join(cur)); cur = []; i += len(hit); continue
        if ch in ";|\n(" or command.startswith("$(", i):
            segments.append("".join(cur)); cur = []; i += 1; continue
        cur.append(ch); i += 1
    segments.append("".join(cur))
    return segments


NOT_A_QUESTION = ("--version", "-V", "version", "--help", "-h", "help")
NOT_THE_TOOLS = ("init", "store", "update", "install", "view", "config", "workset", "templates", "completion", "feedback")


def runs_in_segments(segments):
    """Every CLI run sitting at a command position: cd, an env assignment and a wrapper are skipped."""
    found = []
    for seg in segments:
        tokens = seg.split()
        while tokens:
            head = tokens[0].strip("\"'()")
            if re.match(r"^[A-Za-z_][A-Za-z0-9_]*=", head) or head in ("cd", "sudo", "command", "env", "time", "npx", "bunx", "pnpx"):
                tokens = tokens[1:]
                if head == "cd" and tokens:
                    tokens = tokens[1:]
                if head == "cd" and tokens and tokens[0] == "&&":
                    tokens = tokens[1:]
                continue
            break
        if tokens and tokens[0].strip("\"'()") == "openspec":
            rest = [t.strip("\"'()") for t in tokens[1:]]
            if "--help" in rest or "-h" in rest:
                continue
            found.append(rest[0] if rest else "(bare openspec)")
    return found


def args_of(part):
    a = part.get("arguments")
    if isinstance(a, dict):
        return a
    if isinstance(a, str):
        for fn in (json.loads, ast.literal_eval):
            try:
                return fn(a)
            except Exception:
                pass
    return {}


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--since", default=UTC_DEFAULT, help="first entry timestamp (UTC) counted into the window")
    ap.add_argument("--until", default="9999", help="last entry timestamp (UTC) counted into the window")
    ap.add_argument("dirs", nargs="*", help="session directories to read (default: this project's own)")
    a = ap.parse_args()
    dirs = a.dirs or [PROJ_DIR]
    files = sorted(f for d in dirs for f in glob.glob(os.path.join(d, "*.jsonl")))
    tools = collections.Counter(); actions = collections.Counter(); changes = collections.Counter()
    shell = []; scripts = 0; sessions = set()
    for f in files:
        for line in open(f, encoding="utf-8"):
            line = line.strip()
            if not line:
                continue
            try:
                o = json.loads(line)
            except Exception:
                continue
            if o.get("type") != "message":
                continue
            m = o.get("message") or {}
            if m.get("role") != "assistant":
                continue
            ts = (o.get("timestamp") or "")[:19]
            if ts and (ts < a.since or ts > a.until):
                continue
            for p in m.get("content") or []:
                if not isinstance(p, dict) or p.get("type") != "toolCall" or p.get("name") != "codemode":
                    continue
                scripts += 1
                sessions.add(os.path.basename(f))
                code = str(args_of(p).get("code", ""))
                for mo in TOOLCALL.finditer(code):
                    name = "openspec_" + mo.group(1)
                    tools[name] += 1
                    tail = code[mo.end():mo.end() + 220]
                    if name == "openspec_query":
                        am = ACTION.search(tail)
                        if am:
                            actions[am.group(1)] += 1
                    cm = CHANGE.search(tail)
                    if cm:
                        changes[cm.group(1)] += 1
                for mo in CMDSTR.finditer(code):
                    for verb in runs_in_segments(split_segments(cut_heredocs(js_string_value(mo.group("body"))))):
                        shell.append((ts, verb))
    print("window (UTC):", a.since, "->", a.until)
    print("session files:", len(sessions), " codemode scripts read:", scripts)
    print("tool calls:", sum(tools.values()), dict(tools))
    print("openspec_query by action:", dict(actions))
    print("changes addressed:", len(changes), dict(changes))
    print("shell runs at a command position:", len(shell), dict(collections.Counter(v for _, v in shell)))
    for ts, verb in shell:
        print("   ", ts, "|", verb)
    answerable = sum(1 for _, v in shell if v not in NOT_A_QUESTION and v not in NOT_THE_TOOLS)
    print("of those, questions a tool answers:", answerable, "of", len(shell))


if __name__ == "__main__":
    main()
