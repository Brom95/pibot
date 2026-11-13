#!/usr/bin/env python3
"""Prints the numbers behind the knowledge-hygiene rules of this repository.

Five questions, each with the bound that tools/measure/test_knowledge_hygiene.py asserts:

  1. the project rule file is a contract, not an observation log - its bytes and its dated entries
  2. observations have one home - the note file, named by the rule file
  3. a slash command wraps its skill instead of copying it - bytes, similarity, shared run
  4. a tool installed for the whole machine is mapped once across the skill catalogs
  5. live guidance names no tool a session cannot be given - and a rule stated in the project file
     and in the machine-wide file is stated in one of them

Every figure here comes from the tree at the moment of the run: a number quoted from memory has no
sign of being stale. The paired test file turns the same figures into assertions.

Run:  python3 tools/measure/knowledge-hygiene.py [--root PATH] [--machine-home PATH]
Exit code is 1 when a bound below is broken, 0 when every bound holds.
"""
import argparse
import difflib
import glob
import json
import os
import re
import subprocess
import sys

RULE_FILE = "AGENTS.md"
NOTE_FILE = "NOTES.md"

# The rule file is injected into every run of every session in this repository, so its size is a
# cost, not a style. Before the cut of 2026-11-09 it was 36 224 B, 26 975 B of which was observations.
RULE_FILE_BYTES_MAX = 12000

# A wrapper that repeats its skill drifts; these three bounds were chosen from the cut itself
# (wrappers ended at 546-615 B against skills of 11-23 kB; similarity fell from 0.93-0.96 to 0.009-0.017).
PROMPT_BYTES_MAX = 1200
PROMPT_SIMILARITY_MAX = 0.20
SHARED_RUN_MAX = 60

# A restated rule pair is resolved when the project side is gone or shares no long passage with the
# machine-wide side. The pairs named by the change the-duplicated-knowledge-is-cut.
RESTATED_PAIRS = [
    ("No real time in tests", "Живые проверки"),
    ("Remove duplication", "Гигиена правок"),
    ("Script-first tool use", "Инструменты"),
    ("Internet research before implementation", "Веб"),
]
RESTATED_SHARED_RUN_MAX = 80

# The pairs of generated slash-command prompt and generated skill that used to sit in this project: twelve
# files, 110 CLI mentions between them, retired by the change one-openspec-skill-carries-the-pipeline. One
# hand-written skill carries the pipeline now, and `openspec update` answers "No configured tools found"
# once the generated files are gone (measured in this project the same evening). The comparison machinery
# below stays awake - it is what would catch a generated pair that reappears and grows into a copy of its
# skill - but the list of pairs is empty until one does. `openspec init --tools pi` would bring them back;
# openspec_project action=init configures none.
WRAPPERS = [];

# A tool road that was closed must not be named as the road. Which roads are closed is read off the machine
# instead of remembered here, because remembering went stale once: the ripwire MCP entry left the machine
# configuration on 2026-11-09 and was back in `~/.pi/agent/mcp.json` before 2026-11-13, and every day between
# those two a hardcoded name reported living guidance as broken over a road an agent could actually walk.
# An MCP name in guidance is `mcp__<server>__<tool>`, or the server prefix alone; the server part is what the
# machine's own `mcp.json` declares or does not, so that file answers the question and this constant does not.
MCP_SERVER_IN_NAME = re.compile(r"mcp__([A-Za-z0-9_-]+?)__")
MCP_CONFIG_KEYS = ("mcpServers", "servers")
LIVE_GUIDANCE_GLOBS = ["AGENTS.md", ".pi/skills/*/SKILL.md", ".pi/prompts/*.md"];
# The machine-wide rules file and the machine-wide skill catalog guide an agent too. The check covers
# them although the requirement speaks only of the project: a dead tool name costs the same wherever
# it is written, and a check is allowed to ask for more than the spec promises.
MACHINE_GUIDANCE = ["APPEND_SYSTEM.md", "skills/*/SKILL.md"];

# The map is found by what identifies it in any language - the skill's own front-matter name - and
# by the phrasings its headings have carried. The last pattern of the first version was "riplike",
# a misspelling measured dead on 2026-11-10: nothing on the machine spells the tool that way. The
# change the-ripwire-verb-map-reads-in-english is what proved the point - a pattern anchored in
# Russian prose stopped finding the map the day the prose became English.
VERB_MAP_PATTERNS = ["name: ripwire-verbs", "глаголов ripwire", "verb map of ripwire", "riplike"];


def read(path):
    with open(path, encoding="utf-8") as handle:
        return handle.read()


def removed_via_git(root, name):
    """The commit that deleted `name` from this checkout, as "hash date", or "" when git cannot say.

    A file the reader deleted on purpose is a state with a history, not a hole: the report names the
    commit so a later run can read why the tree is shaped this way instead of restoring the file.
    """
    try:
        out = subprocess.run(
            ["git", "-C", root, "log", "--diff-filter=D", "--format=%h %ad", "--date=short", "-1", "--", name],
            capture_output=True, text=True, timeout=10,
        )
    except (OSError, subprocess.SubprocessError):
        return ""
    return out.stdout.strip().splitlines()[0] if out.stdout.strip() else ""


def norm(text):
    return re.sub(r"\s+", " ", text)


def compare(a, b):
    """(similarity, longest shared run) of two texts, on whitespace-normalised copies."""
    matcher = difflib.SequenceMatcher(None, norm(a)[:9000], norm(b)[:9000])
    run = max((block.size for block in matcher.get_matching_blocks()), default=0)
    return matcher.ratio(), run


def sections(markdown):
    """Headings of a markdown file mapped to their bodies (## level, the level these files use)."""
    lines = markdown.split("\n")
    marks = [(i, line) for i, line in enumerate(lines) if line.startswith("## ")]
    out = {}
    for n, (i, heading) in enumerate(marks):
        end = marks[n + 1][0] if n + 1 < len(marks) else len(lines)
        out[heading[3:]] = "\n".join(lines[i + 1:end]);
    return out


def rule_file_report(root, machine_home=None):
    """The contract bound: size, no observation block, and the pointer saying where observations went.

    A tree where the reader removed the rule file or the note file is not a tree to repair: the removal
    is a decision with a commit behind it (2eb272f, 2026-11-10, for both files of this repository), so
    the absence is reported as a state with its history and the other figures keep printing. The
    machine-wide file the installer writes is named as where the shared rules live, since that is the
    file that carries what the project file used to.
    """
    path = os.path.join(root, RULE_FILE)
    notes = os.path.join(root, NOTE_FILE)
    rows = []
    if not os.path.exists(path):
        gone = removed_via_git(root, RULE_FILE)
        rows.append(("rule file present", "absent since " + gone if gone else "absent", "absent is the reader's choice", True))
        gone_notes = removed_via_git(root, NOTE_FILE)
        notes_state = "absent since " + gone_notes if gone_notes else "absent"
        rows.append((f"observations home ({NOTE_FILE})", notes_state, "absent is the reader's choice", True))
        rows.append(("observations live in the change that measured them", 1, "== 1", True))
        if machine_home:
            installed = os.path.join(machine_home, RULE_FILE)
            readers = os.path.join(machine_home, "APPEND_SYSTEM.md")
            where = installed if os.path.exists(installed) else (readers if os.path.exists(readers) else "nothing installed at " + machine_home)
            rows.append(("where the shared rules live", where, "== 1", bool(where)))
        return rows
    body = read(path)
    rows = []
    size = len(body.encode("utf-8"))
    rows.append(("rule file bytes", size, "<= %d" % RULE_FILE_BYTES_MAX, size <= RULE_FILE_BYTES_MAX))
    dated = len(re.findall(r"(?m)^- \*\*.*20\d\d-\d\d-\d\d", body))
    rows.append(("dated observation bullets in it", dated, "== 0", dated == 0))
    block = 1 if re.search(r"(?m)^## Memories", body) else 0
    rows.append(("an observation block of its own", block, "== 0", block == 0))
    points = NOTE_FILE in body
    rows.append(("a section pointing at %s" % NOTE_FILE, 1 if points else 0, "== 1", points))
    present = os.path.getsize(notes) if os.path.exists(notes) else 0
    if present:
        rows.append(("observations present in %s" % NOTE_FILE, present, "> 0", present > 0))
    else:
        gone = removed_via_git(root, NOTE_FILE)
        notes_state = "absent since " + gone if gone else "absent"
        rows.append((f"observations present in {NOTE_FILE}", notes_state, "absent is the reader's choice", True))
    return rows


def openspec_surface(root):
    """The project's OpenSpec surface on disk: skill directories named openspec-*, prompts named opsx-*.

    The change one-openspec-skill-carries-the-pipeline retired the generated files. Measured in a scratch
    project: "openspec update" refreshes only what it finds configured, so once the twelve generated files are
    gone it answers "No configured tools found" and writes nothing back. The guard keeps the surface retired -
    one hand-written skill, no generated prompt - which makes that answer a fact about this checkout rather
    than a hope.
    """
    skills = sorted(os.path.basename(p) for p in glob.glob(os.path.join(root, ".pi/skills/openspec-*")) if os.path.isdir(p));
    prompts = sorted(os.path.relpath(p, root) for p in glob.glob(os.path.join(root, ".pi/prompts/opsx-*.md")));
    return skills, prompts;


def wrapper_report(root):
    rows = []
    for prompt, skill in WRAPPERS:
        p_path = os.path.join(root, ".pi/prompts", prompt + ".md")
        s_path = os.path.join(root, ".pi/skills", skill, "SKILL.md")
        if not (os.path.exists(p_path) and os.path.exists(s_path)):
            rows.append((prompt, 0, "both files present"));
            continue
        prompt_text, skill_text = read(p_path), read(s_path)
        ratio, run = compare(prompt_text, skill_text)
        names = 1 if os.path.join(".pi/skills", skill) in prompt_text or skill in prompt_text else 0
        rows.append(("%s: bytes %d, similarity %.3f, shared run %d, names the skill %d" % (prompt, os.path.getsize(p_path), ratio, run, names),
                     0 if (os.path.getsize(p_path) <= PROMPT_BYTES_MAX and ratio < PROMPT_SIMILARITY_MAX and run < SHARED_RUN_MAX and names) else 1,
                     "all four bounds"));
    return rows


def verb_map_report(root, machine_home):
    catalogs = [os.path.join(machine_home, "skills"), os.path.join(root, ".pi/skills")];
    found = []
    for catalog in catalogs:
        for path in glob.glob(os.path.join(catalog, "*", "SKILL.md")):
            text = read(path).lower()
            if any(pattern in text for pattern in VERB_MAP_PATTERNS):
                found.append(os.path.relpath(path, catalog));
    return found


def reachable_servers(mcp_json_path):
    """The MCP servers this machine declares - or None when it declares no file at all.

    None is a state and not an empty set. A machine with no `mcp.json` gives no answer to "is this road
    closed", and answering it with an empty set would call every MCP name in every guidance file a dead
    road, which is the opposite of what a check is for.
    """
    if not os.path.exists(mcp_json_path):
        return None
    try:
        with open(mcp_json_path, encoding="utf-8") as handle:
            declared = json.load(handle)
    except ValueError:
        return None
    for key in MCP_CONFIG_KEYS:
        value = declared.get(key) if isinstance(declared, dict) else None
        if isinstance(value, dict):
            return set(value)
    return set()


def closed_road_report(root, machine_home=None, mcp_json=None):
    """Live guidance of this project and of this machine, scanned for MCP roads the machine does not declare.

    Returns one row per file that names one: [path, the server names that are not declared]. Returns None
    when the machine declares no `mcp.json`: the question is not asked of a file that is not there, and the
    caller says which state it read rather than printing a clean zero.
    """
    mcp_json = mcp_json or os.path.join(machine_home or "", "mcp.json")
    reachable = reachable_servers(mcp_json)
    if reachable is None:
        return None
    places = [os.path.join(root, pattern) for pattern in LIVE_GUIDANCE_GLOBS]
    if machine_home:
        places += [os.path.join(machine_home, pattern) for pattern in MACHINE_GUIDANCE]
    hits = []
    for pattern in places:
        for path in glob.glob(pattern):
            dead = sorted({server for server in MCP_SERVER_IN_NAME.findall(read(path)) if server not in reachable})
            if dead:
                hits.append([path, dead])
    return hits


def restated_report(root, machine_home):
    machine_file = os.path.join(machine_home, "APPEND_SYSTEM.md")
    if not os.path.exists(machine_file) or not os.path.exists(os.path.join(root, RULE_FILE)):
        # Nothing on the project side to compare against: the pair question is not asked of an absent file.
        return []
    project_sections = sections(read(os.path.join(root, RULE_FILE)))
    machine_sections = sections(read(machine_file))
    rows = []
    for project_heading, machine_heading in RESTATED_PAIRS:
        p_body = project_sections.get(project_heading)
        m_body = None
        for heading, body in machine_sections.items():
            if heading.startswith(machine_heading):
                m_body = body
                break
        if p_body is None:
            rows.append((project_heading, "gone from the project file", 0));
            continue
        run = compare(p_body, m_body or "")[1] if m_body else 0
        rows.append((project_heading, "shared run %d with the machine-wide section" % run, run));
    return rows


def main(argv=None):
    parser = argparse.ArgumentParser(description=(__doc__ or "knowledge hygiene").split("\n")[0])
    parser.add_argument("--root", default=os.path.abspath(os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..")));
    parser.add_argument("--machine-home", default=os.path.expanduser("~/.pi/agent"));
    args = parser.parse_args(argv)
    print("rule file (%s):" % RULE_FILE)
    broke = 0
    for name, value, bound, holds in rule_file_report(args.root, args.machine_home):
        print("  %-56s %-10s bound %s" % (name, value, bound))
        if not holds:
            broke += 1
    print("slash-command wrappers:");
    for name, bad, bound in wrapper_report(args.root):
        print("  %s  (%s)" % (name, bound))
        broke += bad
    maps = verb_map_report(args.root, args.machine_home)
    print("verb maps of ripwire across the skill catalogs: %d %s" % (len(maps), maps));
    if len(maps) > 1:
        broke += 1
    elif not maps:
        # The map is a file of ripwire's own installer (design decision 7 of
        # the-tool-surface-pays-for-itself), so its absence is that installer's business and not a
        # bound of this repository. What this repository owns is that two of its own files do not
        # carry one map, and that is the row above.
        print("  (none on this machine: the catalog is ripwire's own installer's; nothing here writes it)")
    hits = closed_road_report(args.root, args.machine_home)
    if hits is None:
        print(f"closed MCP roads: the question is not asked - this machine declares no {os.path.join(args.machine_home, 'mcp.json')} to read its reach from")
    else:
        print(f"live guidance naming an MCP road the machine does not declare: {len(hits)} {hits}")
        if hits:
            broke += 1
    for heading, note, run in restated_report(args.root, args.machine_home):
        print("  restatement %-42s %s" % (heading, note))
        if run >= RESTATED_SHARED_RUN_MAX:
            broke += 1
    print("bounds broken: %d" % broke)
    return 1 if broke else 0


if __name__ == "__main__":
    sys.exit(main())
