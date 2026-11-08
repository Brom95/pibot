#!/usr/bin/env python3
"""What the agent actually asked ripwire for, read off the session files.

Answers two questions with counts instead of opinions:

  * which verbs and MCP tool names were called, and how often - the surface that
    nobody uses is a candidate for folding;
  * whether calls come in sequences that only make sense together (a verb whose
    calls are almost always preceded by one other verb is not a separate tool, it
    is the second half of one).

Sessions of every project on this machine are read, because the surface question is
about the tool, not about this repository. Nothing is written; nothing is called.

  python3 tools/measure/agent-tool-usage.py            # all session files
  python3 tools/measure/agent-tool-usage.py 2026-11    # only files whose name matches
"""
import collections
import glob
import json
import os
import sys

SESSIONS = os.path.expanduser("~/.pi/agent/sessions/*/*.jsonl")
PREFIXES = ("mcp__ripwire__",)


def call_records(path):
    """(tool_name, args) in the order the agent asked them, one session at a time."""
    out = []
    with open(path, encoding="utf-8", errors="replace") as fh:
        for line in fh:
            if '"toolCall"' not in line and "tool_use" not in line and '"name"' not in line:
                continue
            try:
                rec = json.loads(line)
            except ValueError:
                continue
            msg = rec.get("message") or {}
            content = msg.get("content")
            if not isinstance(content, list):
                continue
            for part in content:
                if not isinstance(part, dict):
                    continue
                if part.get("type") not in ("toolCall", "tool_use", "toolUse"):
                    continue
                name = part.get("name") or part.get("toolName") or ""
                args = part.get("arguments") or part.get("input") or part.get("args") or {}
                if isinstance(args, str):
                    try:
                        args = json.loads(args)
                    except ValueError:
                        args = {}
                out.append((name, args if isinstance(args, dict) else {}))
    return out


def name_of(name, args):
    """The verb a call asked for, in one spelling for both routes."""
    for p in PREFIXES:
        if name.startswith(p):
            return "mcp:" + name[len(p):]
    if name in ("repo_read", "repo_edit"):
        verb = args.get("verb") or ("calls" if isinstance(args.get("calls"), list) else "?")
        return f"{name}:{verb}"
    return None


def main():
    files = sorted(glob.glob(SESSIONS))
    if len(sys.argv) > 1:
        files = [f for f in files if sys.argv[1] in os.path.basename(f)]
    calls = collections.Counter()
    paths = collections.Counter()
    shape_used = collections.Counter()
    after = collections.Counter()   # (previous ripwire call, this ripwire call)
    prev = None
    sessions_with = 0
    for f in files:
        hit = False
        for name, args in call_records(f):
            key = name_of(name, args)
            if key is None:
                prev = None if name not in ("repo_read", "repo_edit") and not name.startswith(PREFIXES) else prev
                continue
            hit = True
            calls[key] += 1
            if "path" in args:
                paths[str(args.get("path"))] += 1
            else:
                paths["<absent>"] += 1
            if isinstance(args.get("shape"), dict):
                for k in args["shape"]:
                    shape_used[k] += 1
            if prev:
                after[(prev, key)] += 1
            prev = key
        if hit:
            sessions_with += 1

    print(f"session files read: {len(files)}, of which asked ripwire: {sessions_with}")
    print(f"\ncalls by tool and verb ({len(calls)} distinct):")
    for key, n in calls.most_common():
        print(f"  {n:5d}  {key}")
    print("\nwhat the calls carried as `path`:")
    for p, n in paths.most_common(6):
        print(f"  {n:5d}  {p}")
    if shape_used:
        print("\nshape knobs used:")
        for k, n in shape_used.most_common():
            print(f"  {n:5d}  {k}")
    print("\nthe ten pairs that follow each other most often (is it one tool or two?):")
    for (a, b), n in after.most_common(10):
        print(f"  {n:5d}  {a}  ->  {b}")


if __name__ == "__main__":
    main()
