#!/usr/bin/env python3
"""What the agent's fixed prompt costs, and what the ripwire part of it costs.

Reads the newest pibot pi session file (pi stores the system prompt there, section by
section, together with the tool declarations it registered) and prints two numbers a reader
will otherwise confuse, each labelled with the rule that produced it:

  * rule "on the wire" - what the model of this session is actually sent: the <mcp_servers>
    block and, inside it, the lines naming ripwire. This is the figure an entry in
    ~/.pi/agent/mcp.json costs every prompt.
  * rule "full declaration" - the JSON record pi stored per tool in the session file. pi keeps
    these to replay a session; they are not sent as such, so removing a server does NOT save
    this many bytes from a prompt.

The same tool name shows up under both rules at a different size, because the rules count
different things. Both are printed, and neither is subtracted out of the other.

Also prints the prompt size section by section, and the prose contract
(~/.pi/agent/APPEND_SYSTEM.md) with its tooling section and bullets.

The two rules are held by tools/measure/agent-prompt-cost_test.py:
python3 tools/measure/agent-prompt-cost_test.py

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

# The wire rule and the name it splits on, kept in one place on purpose: the test asserts
# against these same constants, so a rename cannot leave the test holding an older rule.
WIRE_MARK = "ripwire"
WIRE_TAG_OPEN = "<mcp_servers>"
WIRE_TAG_CLOSE = "</mcp_servers>"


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


def wire_cost(msg, mark=WIRE_MARK):
    """Rule "on the wire": the <mcp_servers> block as this session was sent it.

    pi puts the rendered prompt into "content" and its pieces into "sections". The entries
    this bridge writes store content as an empty string and keep only the sections, so the
    block is looked for in content first and in the mcp_servers section next - and which one
    answered is part of the measurement, because a session storing neither cannot be measured.

    Returns {"source", "bytes", "matched_bytes", "matched_lines"}, or None when no block is
    stored. "matched_bytes" counts the lines naming the mark and excludes their newline: the
    newline belongs to the block's total, not to the line a reader would delete.
    """
    sections = msg.get("sections")
    candidates = (
        ("content", msg.get("content")),
        ("sections.mcp_servers", sections.get("mcp_servers") if isinstance(sections, dict) else None),
    )
    for source, body in candidates:
        if not isinstance(body, str) or WIRE_TAG_OPEN not in body:
            continue
        start = body.index(WIRE_TAG_OPEN)
        end = body.find(WIRE_TAG_CLOSE, start)
        if end == -1:
            continue
        block = body[start:end + len(WIRE_TAG_CLOSE)]
        hits = [ln for ln in block.splitlines() if mark in ln]
        return {
            "source": source,
            "bytes": byte_len(block),
            "matched_bytes": sum(byte_len(ln) for ln in hits),
            "matched_lines": len(hits),
        }
    return None


def tools_of(msg):
    """{tool_name: bytes} for the tool declarations pi recorded with the prompt.

    Rule "full declaration": the whole record as pi serialized it - what a session replays
    with, not what a model reads.
    """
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


def declaration_cost(per_tool, mark=WIRE_MARK):
    """Split those records into all of them and the ones naming the mark."""
    matched = {n: b for n, b in per_tool.items() if mark in n}
    return {
        "tools": len(per_tool),
        "bytes": sum(per_tool.values()),
        "matched": len(matched),
        "matched_bytes": sum(matched.values()),
        "per_matched": matched,
    }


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
    secs = sections_of(msg)
    if content:
        print(f"rendered system prompt: {byte_len(content)} bytes, stored whole in content")
    elif secs:
        print(f"rendered system prompt: not stored whole in this entry; the recorded sections sum to {sum(secs.values())} bytes")
    else:
        print("rendered system prompt: neither content nor sections are stored in this entry")
    if secs:
        print("\nprompt sections, bytes (largest first):")
        for name, size in sorted(secs.items(), key=lambda kv: -kv[1]):
            print(f"  {size:>7}  {name}")
        print(f"  {sum(secs.values()):>7}  sum of sections")

    wire = wire_cost(msg)
    print(f'\nrule "on the wire" - what this session\'s model is sent about MCP servers:')
    if wire:
        print(f"  {wire['bytes']:>7}  {WIRE_TAG_OPEN}...{WIRE_TAG_CLOSE} block, whole   (read from: {wire['source']})")
        print(f"  {wire['matched_bytes']:>7}  its {wire['matched_lines']} line(s) naming \"{WIRE_MARK}\", newlines excluded")
    else:
        print(f"  {WIRE_TAG_OPEN} is not stored in this entry; the figure cannot be taken here")

    per_tool = tools_of(msg)
    decl = declaration_cost(per_tool)
    print(f'\nrule "full declaration" - the JSON record pi stored per tool (kept for replay, not sent as such):')
    if per_tool:
        print(f"  {decl['bytes']:>7}  {decl['tools']} tool declarations, all")
        print(f"  {decl['matched_bytes']:>7}  {decl['matched']} declaration(s) naming \"{WIRE_MARK}\"")
        for name, size in sorted(decl["per_matched"].items(), key=lambda kv: -kv[1]):
            print(f"    {size:>7}  {name}")
    else:
        print("  this session entry carries no tool declarations; cannot split per-tool cost")

    if wire and per_tool:
        print("  two rules, two numbers, not one figure: the wire figure is what an entry in")
        print("  ~/.pi/agent/mcp.json costs each prompt; the declaration figure is what pi keeps.")

    print("\nprose contract:")
    for name, size in prose_sizes().items():
        print(f"  {size:>7}  {name}")
    return 0


if __name__ == "__main__":
    sys.exit(main())
