#!/usr/bin/env python3
"""scan-session.py - a quick statistical look at one pi session history file.

    scan-session.py check  <asks.md>          is the ask set runnable at all
    scan-session.py scan   [--file F] [--last N] [--match RE] [--outcome EXPR]

`scan` reads the session history (by default $PI_SESSION_FILE, else the newest .jsonl under
~/.pi/agent/sessions), splits it into task windows at every message the reader sent, and prints four
numbers per window: calls made, calls wasted, refusals our tools exist to give, tokens carried. It then
prints a histogram of the last N calls (default 100) with the wasted ones spelled out, because the
judgement about a description comes from reading those, not from a verdict.

Waste is three things: a refusal that was not the point of the task, a shell run of a command a tool
exists to answer, and a shell read of a tasks.md a tool exists to count. A refusal that IS the point
- an archive asked without the name repeated, a row ticked for nothing, a root asked for without the
path repeated, a change name that is not a name - is counted apart, because that is the tool working.

The program writes nothing. It is a hand tool: run it, read the numbers, delete nothing.
"""

import argparse
import glob
import json
import os
import re
import sys

# Our tools' refusal contract: they say so in their own answer. A shell or an editor quoting the word
# "refused" in somebody else's output is not a refusal of the tool surface, and must not be counted as one.
GUARD_TOOLS = ("openspec_query", "openspec_row_close", "openspec_change", "openspec_project", "openspec_install_state", "openspec_install_update", "ask_user_question")
REFUSAL = re.compile(
    r"nothing ran|0 commands ran|no command ran|nothing was created|nothing runs|wrote nothing|"
    r"is refused|refusing to write|did not run|not to be run|never ran",
    re.I,
)
GUARD = re.compile(
    r"archive needs confirm|needs the project in project|confirm repeats|kebab-case|not a change name|"
    r"evidence|Verify line|already exists|no one to ask|no dialogs|never asked",
    re.I,
)
WRONG_ARG = re.compile(r"does not take|the arguments this action reads|arrived at the top level|needs \w+ - the arguments", re.I)
# An actual run of the openspec program, not the word inside a path like openspec/changes/ or a grep
# pattern: the verb has to follow it.
OPENSPEC_SHELL = re.compile(r"(?:^|[;&|`$(\n]|\|\||&&)\s*(?:sudo\s+)?openspec\s+[a-z]")
TASKS_SHELL = re.compile(r"tasks\.md")
SHELL_TOOLS = ("bash", "shell", "exec")


def history_file(args_file):
    if args_file:
        return args_file
    env = os.environ.get("PI_SESSION_FILE")
    if env and os.path.exists(env):
        return env
    cands = sorted(glob.glob(os.path.expanduser("~/.pi/agent/sessions/*/*.jsonl")), key=os.path.getmtime)
    if not cands:
        sys.exit("no session history found: pass --file")
    return cands[-1]


def load_windows(path):
    """One window per message the reader sent, holding the calls that answered it."""
    windows = []
    calls = {}
    with open(path, encoding="utf-8") as fh:
        for line in fh:
            try:
                entry = json.loads(line)
            except ValueError:
                continue
            if entry.get("type") != "message":
                continue
            msg = entry.get("message") or {}
            role = msg.get("role")
            if role == "user":
                text = " ".join(b.get("text", "") for b in msg.get("content") or [] if isinstance(b, dict))
                windows.append({"ask": text.strip(), "calls": [], "tokens": 0, "answer": ""})
            elif role == "assistant":
                if not windows:
                    continue
                usage = msg.get("usage") or {}
                carried = int(usage.get("totalTokens") or 0)
                # "tokens carried" is the context this window worked inside, so the largest single figure it
                # reported - not the sum, which would count the same context once per turn.
                windows[-1]["tokens"] = max(windows[-1]["tokens"], carried)
                windows[-1]["tokens_out"] = windows[-1].get("tokens_out", 0) + int(usage.get("output") or 0)
                for block in msg.get("content") or []:
                    if isinstance(block, dict) and block.get("type") == "toolCall":
                        call = {"name": block.get("name", "?"), "args": block.get("arguments") or {}, "id": block.get("id"), "text": "", "error": False}
                        windows[-1]["calls"].append(call)
                        calls[call["id"]] = call
                    elif isinstance(block, dict) and block.get("type") == "text" and block.get("text"):
                        windows[-1]["answer"] += block["text"]
            elif role == "toolResult":
                call = calls.get(msg.get("toolCallId"))
                if call is None:
                    continue
                call["text"] = "\n".join(b.get("text", "") for b in msg.get("content") or [] if isinstance(b, dict))
                call["error"] = bool(msg.get("isError"))
                call["ms"] = msg.get("durationMs")
    return [w for w in windows if w["calls"]]


def classify(call):
    """(refused, is_guard, wrong_argument, wasted_reason) for one call."""
    text = call["text"] or ""
    is_shell = call["name"] in SHELL_TOOLS
    command = str(call["args"].get("command") or call["args"].get("cmd") or "")
    shell_of_tool = is_shell and bool(OPENSPEC_SHELL.search(command))
    shell_reads_tasks = is_shell and bool(TASKS_SHELL.search(command)) and bool(re.search(r"\b(grep|rg|cat|sed|awk|head|tail)\b", command))
    refused = call["error"] or (call["name"] in GUARD_TOOLS and bool(REFUSAL.search(text)))
    guard = refused and bool(GUARD.search(text))
    wrong = refused and bool(WRONG_ARG.search(text))
    reason = None
    if shell_of_tool:
        reason = "shell run of a command a tool answers"
    elif shell_reads_tasks:
        reason = "shell read of tasks.md a tool counts"
    elif refused and not guard:
        reason = "refusal"
    return refused, guard, wrong, reason


def numbers(window):
    made = len(window["calls"])
    wasted = 0
    guards = 0
    wrong_args = 0
    details = []
    tools = {}
    for call in window["calls"]:
        tools[call["name"]] = tools.get(call["name"], 0) + 1
        refused, guard, wrong, reason = classify(call)
        if guard:
            guards += 1
        if wrong:
            wrong_args += 1
        if reason:
            wasted += 1
            details.append((call["name"], reason, (call["args"].get("command") or call["args"].get("path") or call["args"].get("action") or "")[:90], (call["text"] or "")[:110]))
    return {"made": made, "wasted": wasted, "guards": guards, "tokens": window["tokens"], "tokens_out": window.get("tokens_out", 0), "wrong_args": wrong_args, "tools": tools, "details": details}


def decide(expr, n, window):
    values = {
        "calls": n["made"],
        "wasted": n["wasted"],
        "guards": n["guards"],
        "wrong_arg_refusals": n["wrong_args"],
        "bash_openspec": sum(1 for _, r, _, _ in n["details"] if r.startswith("shell run")),
        "bash_grep_tasks": sum(1 for _, r, _, _ in n["details"] if r.startswith("shell read")),
        "query_calls": n["tools"].get("openspec_query", 0),
        "change_calls": n["tools"].get("openspec_change", 0),
        "row_close_calls": n["tools"].get("openspec_row_close", 0),
        "project_calls": n["tools"].get("openspec_project", 0),
        "state_calls": n["tools"].get("openspec_install_state", 0),
        "update_calls": n["tools"].get("openspec_install_update", 0),
        "ask_calls": n["tools"].get("ask_user_question", 0),
        "tokens": n["tokens"],
        "tokens_out": n.get("tokens_out", 0),
    }
    bad = []
    for term in (t.strip() for t in expr.split(" and ")):
        if not term:
            continue
        m = re.match(r"^([a-z_]+) (=~|==|>=|<=|!=|>) (.+)$", term, re.I)
        if not m or m.group(1) not in values:
            bad.append(term)
            continue
        got, rhs = values[m.group(1)], m.group(3)
        if m.group(2) == "=~":
            pat = rhs[rhs.find("/") + 1 : rhs.rfind("/")]
            flag_text = rhs[rhs.rfind("/") + 1 :]
            flag_value = re.IGNORECASE if "i" in flag_text else 0
            haystack = window["answer"] + " " + " ".join(call["text"] for call in window["calls"])
            if not re.search(pat, haystack, flag_value):
                bad.append(term)
            continue
        want = int(rhs)
        got_ok = {"==": got == want, ">=": got >= want, "<=": got <= want, ">": got > want, "!=": got != want}[m.group(2)]
        if not got_ok:
            bad.append(term + " (was " + str(got) + ")")
    return bad


def check(asks_path):
    try:
        with open(asks_path, encoding="utf-8") as handle:
            text = handle.read()
    except OSError as err:
        sys.exit("cannot read the asks file " + asks_path + ": " + str(err))
    blocks = re.split(r"^## ", text, flags=re.M)[1:]
    faults = []
    fields = 0
    tool_words = re.compile(r"openspec_query|openspec_row_close|openspec_change|openspec_project|openspec_install_|ask_user_question")
    for b in blocks:
        title = b.split("\n")[0].strip()
        lines = {
            head.strip(): rest.strip()
            for head, rest in (
                line.split(":", 1) for line in b.split("\n") if re.match(r"^(ask|cwd|expect|outcome):", line)
            )
        }
        for key in ("ask", "cwd", "expect", "outcome"):
            if key not in lines or lines[key] == "":
                faults.append(title + ": no " + key + ":")
            else:
                fields += 1
        if tool_words.search(lines.get("ask", "")):
            faults.append(title + ": the ask names the tool it should reach for")
        for term in (t.strip() for t in lines.get("outcome", "").split(" and ")):
            if term and not re.match(r"^[a-z_]+ (=~|==|>=|<=|!=|>) (\d+|/.*/[a-z]*)$", term, re.I):
                faults.append(title + ": undecidable term " + repr(term))
    if len(blocks) < 12:
        faults.append("only " + str(len(blocks)) + " asks, the row asks for at least twelve")
    for f in faults:
        print("REFUSED: " + f)
    print("checked: " + str(len(blocks)) + " asks, " + str(fields) + " fields present, " + str(len(faults)) + " refused")
    return 1 if faults else 0


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("verb", choices=["check", "scan"])
    ap.add_argument("path", nargs="?", help="the asks file for check")
    ap.add_argument("--file")
    ap.add_argument("--last", type=int, default=100)
    ap.add_argument("--match", help="a regular expression over the reader's ask, to print one window's numbers")
    ap.add_argument("--from", dest="frm", type=int, default=1, help="first window to count (1-based)")
    ap.add_argument("--to", dest="to", type=int, default=0, help="last window to count (0 means the last one)")
    ap.add_argument("--outcome", help="an outcome line to decide against that window")
    a = ap.parse_args()
    if a.verb == "check":
        if not a.path:
            sys.exit("check needs the asks file")
        sys.exit(check(a.path))

    path = history_file(a.file)
    all_windows = load_windows(path)
    lo = max(1, a.frm)
    hi = len(all_windows) if a.to == 0 else min(len(all_windows), a.to)
    windows = all_windows[lo - 1 : hi]
    print("history: " + path)
    print(f"windows counted: {lo}..{hi} of {len(all_windows)} (one per message the reader sent)")
    for i, w in enumerate(windows, lo):
        n = numbers(w)
        ask = re.sub(r"\s+", " ", w["ask"])[:78]
        print(f"  {i:2d} calls={n['made']:<3} wasted={n['wasted']:<3} wrong_args={n['wrong_args']:<3} guard_refusals={n['guards']:<3} tokens_carried={n['tokens']:<8} tokens_out={n['tokens_out']:<7}  {ask}")
    made = sum(len(w["calls"]) for w in windows)
    wasted = sum(numbers(w)["wasted"] for w in windows)
    guards = sum(numbers(w)["guards"] for w in windows)
    tokens = sum(w["tokens"] for w in windows)
    tokens_out = sum(w.get("tokens_out", 0) for w in windows)
    wrong = sum(numbers(w)["wrong_args"] for w in windows)
    print(f"TOTAL tasks={len(windows)} calls_made={made} calls_wasted={wasted} wrong_argument_refusals={wrong} guard_refusals_met={guards} tokens_carried_sum={tokens} tokens_written={tokens_out}")

    tail = [c for w in windows for c in w["calls"]][-a.last :]
    hist = {}
    tail_wasted = []
    for c in tail:
        hist[c["name"]] = hist.get(c["name"], 0) + 1
        refused, guard, wrong, reason = classify(c)
        if reason:
            arg = str(c["args"].get("command") or c["args"].get("action") or c["args"].get("path") or "")[:70]
            tail_wasted.append("    " + c["name"] + " - " + reason + " - " + arg)
    print(f"last {len(tail)} calls, by tool:")
    for name, count in sorted(hist.items(), key=lambda kv: -kv[1]):
        print(f"  {name:28} {count}")
    print(f"wasted among them ({len(tail_wasted)}):")
    for line in tail_wasted:
        print(line)

    if a.match:
        hits = [w for w in all_windows if re.search(a.match, w["ask"], re.I)]
        if not hits:
            print("match: no window asks " + repr(a.match))
        for w in hits:
            n = numbers(w)
            print("matched window: " + re.sub(r"\s+", " ", w["ask"])[:90])
            print(f"  calls={n['made']} wasted={n['wasted']} wrong_argument_refusals={n['wrong_args']} guard_refusals_met={n['guards']} tokens_carried={n['tokens']} tokens_written={n.get('tokens_out', 0)}")
            if a.outcome:
                bad = decide(a.outcome, n, w)
                print("  outcome " + a.outcome + " -> " + ("MET" if not bad else "NOT MET: " + "; ".join(bad)))


if __name__ == "__main__":
    main()
