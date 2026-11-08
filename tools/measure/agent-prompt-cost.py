#!/usr/bin/env python3
"""What the agent's fixed prompt costs, and what the ripwire part of it costs.

Reads the newest pibot pi session file (pi stores the system prompt there, section by
section) and prints:

  * the total size of the rendered system prompt, in bytes, per section;
  * the size of the tool declarations, all tools and the ripwire ones in particular;
  * the size of the prose contract (~/.pi/agent/APPEND_SYSTEM.md) and of its ripwire bullet.

Nothing is written. Re-run any time:  python3 tools/measure/agent-prompt-cost.py
A different session:                  python3 tools/measure/agent-prompt-cost.py <session.jsonl>
"""
import glob
import json
import os
import re
import sys

SESSIONS = os.path.expanduser("~/.pi/agent/sessions/--media-brom-storage-Projects-personal-pibot--/*.jsonl")
APPEND_SYSTEM = os.path.expanduser("~/.pi/agent/APPEND_SYSTEM.md")


def newest_session():
    files = sorted(glob.glob(SESSIONS), key=os.path.getmtime)
    return files[-1] if files else None


def system_entry(path):
    with open(path, encoding="utf-8", errors="replace") as fh:
        for line in fh:
            try:
                rec = json.loads(line)
            except ValueError:
                continue
            msg = rec.get("message") or {}
            if rec.get("type") == "message" and msg.get("role") == "system":
                return msg
    return None


def byte_len(text):
    return len(text.encode("utf-8"))


def sections_of(msg):
    """{name: bytes} for the structured prompt sections pi recorded."""
    out = {}
    secs = msg.get("sections") or {}
    if isinstance(secs, dict):
        for name, body in secs.items():
            text = body if isinstance(body, str) else json.dumps(body, ensure_ascii=False)
            out[name] = byte_len(text)
    return out


def tools_of(msg):
    """{tool_name: bytes} for the tool declarations pi recorded with the prompt."""
    out = {}
    tools = msg.get("toolsAdded") or msg.get("tools") or []
    if isinstance(tools, dict):
        tools = [dict(name=n, **v) if isinstance(v, dict) else {"name": n, "value": v} for n, v in tools.items()]
    for t in tools:
        if not isinstance(t, dict):
            continue
        name = t.get("name") or t.get("id") or "?"
        out[name] = byte_len(json.dumps(t, ensure_ascii=False, sort_keys=True))
    return out


def prose_sizes():
    """Total bytes of the prose contract, its tooling section, and the ripwire bullet."""
    if not os.path.exists(APPEND_SYSTEM):
        return {}
    raw = open(APPEND_SYSTEM, encoding="utf-8").read()
    out = {"APPEND_SYSTEM.md total": byte_len(raw)}

    def fenced(text, marker, stop):
        try:
            start = text.index(marker)
        except ValueError:
            return None
        rest = text[start + len(marker):]
        end = len(rest)
        for s in stop:
            pos = rest.find(s)
            if pos != -1:
                end = min(end, pos)
        return marker + rest[:end]

    tooling = fenced(raw, "## Инструменты", ["\n## "])
    if tooling:
        out["  section «Инструменты»"] = byte_len(tooling)
        bullet = fenced(tooling, "- **ripwire**", ["\n- **", "\n## "])
        if bullet:
            out["    bullet ripwire"] = byte_len(bullet)
        codemode = fenced(tooling, "- **codemode**", ["\n- **", "\n## "])
        if codemode:
            out["    bullet codemode"] = byte_len(codemode)
    speech = fenced(raw, "# Речь: русский технический текст", [])
    if speech:
        out["  block «Речь» (nine rules + glossary + self-check)"] = byte_len(speech)
    return out


def main():
    path = sys.argv[1] if len(sys.argv) > 1 else newest_session()
    if not path or not os.path.exists(path):
        print("no pibot session file found; pass one as an argument", file=sys.stderr)
        return 1
    msg = system_entry(path)
    if not msg:
        print(f"no system message entry in {path}", file=sys.stderr)
        return 1

    print(f"session: {os.path.basename(path)}  ({msg.get('timestamp')})")
    content = msg.get("content") or ""
    print(f"rendered system prompt: {byte_len(content)} bytes")

    secs = sections_of(msg)
    if secs:
        print("\nprompt sections, bytes (largest first):")
        for name, size in sorted(secs.items(), key=lambda kv: -kv[1]):
            print(f"  {size:>7}  {name}")
        print(f"  {sum(secs.values()):>7}  sum of sections")

    tools = tools_of(msg)
    if tools:
        rw = {n: s for n, s in tools.items() if "ripwire" in n}
        print(f"\ntool declarations: {len(tools)} tools, {sum(tools.values())} bytes")
        if rw:
            print(f"  ripwire ones: {len(rw)} tools, {sum(rw.values())} bytes")
            for name, size in sorted(rw.items(), key=lambda kv: -kv[1]):
                print(f"    {size:>7}  {name}")
        else:
            print("  no ripwire tool declarations recorded in this session entry")
    else:
        print("\nthis session entry carries no tool declarations; cannot split per-tool cost")

    print("\nprose contract:")
    for name, size in prose_sizes().items():
        print(f"  {size:>7}  {name}")
    return 0


if __name__ == "__main__":
    sys.exit(main())
