#!/usr/bin/env python3
"""What the generated openspec-* skills ask the agent to run, and whether a tool answers it.

    python3 tools/measure/openspec_skill_mentions.py [glob ...]

Default glob: .pi/skills/openspec-*/SKILL.md of the current directory. Prints one line per skill
(mentions, the questions the openspec tools answer, the setup and maintenance verbs the tools do not
own, and the verbs that are not CLI commands at all) and the totals.

Measured 2026-11-09 against openspec 1.16.1: 110 mentions - 84 answered by a tool action, 21 setup or
maintenance (init x13, store x6, update x2), 5 naming verbs the CLI does not have as commands
(propose, apply, sync, explore, implement). All six skills carry generatedBy "1.15.0" and are rewritten
by "openspec update", which is why a change answers them with a pointer instead of an edit.
"""
import collections, glob, os, re, sys

ANSWERED = {"status","list","show","spec","context","instructions","schemas","doctor","validate","new","archive","change"}
SETUP = {"init","store","update","install","config","completion","feedback","workset","templates","view"}
NOT_A_COMMAND = {"propose","apply","sync","explore","implement"}
RX = re.compile(r"\bopenspec[ \t]+([a-z][a-z-]*)")


def main():
    pats = sys.argv[1:] or [".pi/skills/openspec-*/SKILL.md"]
    files = sorted(f for p in pats for f in glob.glob(p))
    if not files:
        print("no skill files matched:", pats, file=sys.stderr)
        return 1
    tot = collections.Counter()
    for f in files:
        counts = collections.Counter(m.group(1) for m in RX.finditer(open(f, encoding="utf-8").read()))
        ans = sum(v for k, v in counts.items() if k in ANSWERED)
        setup = sum(v for k, v in counts.items() if k in SETUP)
        prose = sum(v for k, v in counts.items() if k in NOT_A_COMMAND)
        other = sum(counts.values()) - ans - setup - prose
        name = os.path.basename(os.path.dirname(f))
        print("%-24s mentions=%3d answered_by_a_tool=%3d setup_or_maintenance=%2d not_a_cli_command=%d other=%d" % (name, sum(counts.values()), ans, setup, prose, other))
        if other:
            print("    verbs in neither set:", {k: v for k, v in counts.items() if k not in (ANSWERED | SETUP | NOT_A_COMMAND)})
        tot["ans"] += ans; tot["setup"] += setup; tot["prose"] += prose; tot["other"] += other; tot["all"] += sum(counts.values())
    print("TOTAL", dict(tot))
    return 0


if __name__ == "__main__":
    sys.exit(main())
