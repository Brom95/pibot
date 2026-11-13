#!/usr/bin/env python3
"""Holds the five knowledge-hygiene bounds of tools/measure/knowledge-hygiene.py apart.

The change the-duplicated-knowledge-is-cut moved observations out of the file every session pays for,
turned six slash-command prompts into wrappers, merged two verb maps of one machine-wide tool, cut four
restatements to one home each, and stopped the project rules naming a tool road that closed. This test is
what closes those rows: it reads the tree and refuses a regression, so a later run that pastes a skill
back into a prompt, or grows the rule file back into an observation log, fails here instead of silently
costing every future run its prompt budget.

It reads files and nothing else: no clock, no model, no network.

Run:  python3 tools/measure/test_knowledge_hygiene.py
      python3 -m unittest discover -s tools/measure -p "test_*.py"
"""
import importlib.util
import json
import os
import sys
import tempfile
import unittest

SCRIPT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "knowledge-hygiene.py")
ROOT = os.path.abspath(os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", ".."))
MACHINE_HOME = os.path.expanduser("~/.pi/agent")


def load_script():
    """Import tools/measure/knowledge-hygiene.py despite the dash in its file name.

    Byte-code caching is off: this is a tools directory, and a __pycache__ left beside the scripts
    would show up in git status as somebody's work.
    """
    sys.dont_write_bytecode = True
    spec = importlib.util.spec_from_file_location("knowledge_hygiene", SCRIPT)
    if spec is None or spec.loader is None:
        raise RuntimeError(f"cannot import {SCRIPT}")
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


class RuleFileIsAContract(unittest.TestCase):
    def setUp(self):
        self.hygiene = load_script()

    def test_the_report_of_this_checkout_names_no_broken_bound(self):
        rows = self.hygiene.rule_file_report(ROOT, MACHINE_HOME)
        broken = [(name, value, bound) for name, value, bound, holds in rows if not holds]
        self.assertEqual([], broken, f"the report of this tree names a broken bound: {broken}")

    def test_an_absent_rule_file_is_a_state_and_not_a_traceback(self):
        # 2eb272f (2026-11-10) took AGENTS.md and NOTES.md out of the repository by the reader's word.
        # A tree with no project rule file is the reader's choice, so the report says `absent`, names
        # where the shared rules live instead, and asks nothing to be restored.
        with tempfile.TemporaryDirectory() as tmp:
            rows = {name: (value, holds) for name, value, _bound, holds in self.hygiene.rule_file_report(tmp, MACHINE_HOME)}
            self.assertIn("rule file present", rows)
            self.assertTrue(str(rows["rule file present"][0]).startswith("absent"), rows["rule file present"][0])
            self.assertTrue(rows["rule file present"][1], "an absent rule file must not count as broken")
            self.assertIn("where the shared rules live", rows)
            self.assertTrue(rows["where the shared rules live"][1], "the report must name the file the shared rules live in")
            self.assertNotIn("rule file bytes", rows, "a file that is not there has no byte bound to break")

    def test_the_size_bound_is_a_real_one_and_not_a_tautology(self):
        # A bound that no file could ever break is not a rule. 36 224 B is what the rule file weighed when
        # 26 975 B of it was observations; the bound sits far below that. It is proven breakable here, on
        # a file this test writes, because this checkout carries no rule file to measure (2eb272f).
        with tempfile.TemporaryDirectory() as tmp:
            fat = "## Contract\n\n" + ("- a contract line about this repository\n" * (self.hygiene.RULE_FILE_BYTES_MAX // 40 + 10))
            with open(os.path.join(tmp, self.hygiene.RULE_FILE), "w", encoding="utf-8") as handle:
                handle.write(fat)
            rows = {name: (value, holds) for name, value, _bound, holds in self.hygiene.rule_file_report(tmp, MACHINE_HOME)}
            self.assertGreater(rows["rule file bytes"][0], self.hygiene.RULE_FILE_BYTES_MAX)
            self.assertFalse(rows["rule file bytes"][1], "a rule file grown past the bound must break it")
            self.assertGreater(self.hygiene.RULE_FILE_BYTES_MAX, 4096)


class SlashCommandsWrapTheirSkills(unittest.TestCase):
    def setUp(self):
        self.hygiene = load_script()

    def test_no_wrapper_repeats_its_skill(self):
        # The generated pairs are retired (the change one-openspec-skill-carries-the-pipeline): the surface is
        # one hand-written skill plus the tools, so there is no wrapper here to compare. The bound itself is
        # kept honest by the test below, which feeds the comparison a synthetic pair.
        rows = self.hygiene.wrapper_report(ROOT)
        self.assertEqual([], rows, "no generated opsx-* prompt / openspec-* skill pair is configured on this surface")
        broken = [(name, bound) for name, bad, bound in rows if bad]
        self.assertEqual([], broken, "a wrapper grew past its bytes, similarity or shared-run bound")

    def test_a_wrapper_that_grew_into_a_copy_would_be_caught(self):
        # The bound is proven to bite: paste the skill into the wrapper and the comparison reports it.
        # No pair on disk any more, so the bound is proven on synthetic text: a wrapper pasted out of its own
        # skill is reported, which is what would catch a generated pair that came back (openspec init --tools
        # pi) and grew into a copy.
        body = "# A generated recipe\n\n" + "Run the CLI with these arguments and read the keys it answers.\n" * 12
        ratio, run = self.hygiene.compare(body + " x", body)
        self.assertGreater(ratio, self.hygiene.PROMPT_SIMILARITY_MAX)
        self.assertGreaterEqual(run, self.hygiene.SHARED_RUN_MAX)


class TheOpenSpecSurfaceIsOneOwnedSkill(unittest.TestCase):
    """One hand-written skill carries the pipeline; the generated six skills and six prompts are retired.

    The measured reason (change one-openspec-skill-carries-the-pipeline): 110 CLI mentions in 1 357 lines of
    generated skills, 84 of them questions the tools answer; and "openspec update" writes nothing once the
    generated files are gone, so the retirement is durable. The tools' own guidelines now carry the order, the
    boundary and the store rule, so the deletion costs nothing but the pull towards a shell.
    """

    def setUp(self):
        self.hygiene = load_script()

    def test_the_surface_is_one_skill_and_no_generated_prompt(self):
        skills, prompts = self.hygiene.openspec_surface(ROOT)
        self.assertEqual(["openspec-pipeline"], skills,
                         "the project keeps exactly one openspec-* skill, the generated six are retired")
        self.assertEqual([], prompts, "no generated opsx-*.md prompt stays on this surface")


class OneMapPerMachineWideTool(unittest.TestCase):
    def setUp(self):
        self.hygiene = load_script()

    def test_no_two_files_of_this_machine_carry_one_verb_map(self):
        # The map itself is ripwire's own installer's file (design decision 7 of
        # the-tool-surface-pays-for-itself): this repository neither writes it nor counts on it being
        # there. What stays under guard is the thing this repository can break - two files carrying one
        # map - so the assertion is about duplication, and the absence is a fact about another
        # installer's catalog, reported and named rather than repaired here.
        with tempfile.TemporaryDirectory() as home:
            for name in ("ripwire-router", "ripwire-navigate"):
                os.makedirs(os.path.join(home, "skills", name))
                with open(os.path.join(home, "skills", name, "SKILL.md"), "w", encoding="utf-8") as handle:
                    handle.write(f"---\nname: {name}\ndescription: test fixture.\n---\n\nThe verb map of ripwire: --find-symbol, --grep.\n")
            found = self.hygiene.verb_map_report(os.path.join(home, "empty-project"), home)
            self.assertEqual(2, len(found), f"two catalogs carrying one map is the duplication this bound exists for: {found}")

        maps = self.hygiene.verb_map_report(ROOT, MACHINE_HOME)
        self.assertLessEqual(len(maps), 1, f"this machine carries the verb map twice over: {maps}")
        if not maps:
            # Nothing to repair: the file is ripwire's. The number is stated so a later run reads the
            # machine and not this comment.
            print("\n  verb map of ripwire: none on this machine - the catalog is ripwire's own installer's, and no row of this repository writes it")


class GuidanceNamesReachableTools(unittest.TestCase):
    def setUp(self):
        self.hygiene = load_script()

    def test_live_guidance_names_no_road_the_machine_does_not_declare(self):
        hygiene = self.hygiene
        declared = hygiene.reachable_servers(os.path.join(MACHINE_HOME, "mcp.json"))
        self.assertIsNotNone(declared, "this machine declares mcp.json, so the reach question has an answer here")
        roads = hygiene.closed_road_report(ROOT, MACHINE_HOME)
        self.assertIsNotNone(roads, "the same machine, the same question: the report answers it here")
        self.assertEqual([], roads, f"living guidance names MCP servers this machine does not declare: {roads}")
        print(f"\n  MCP servers the machine declares: {sorted(declared)} - named dead by living guidance: {len(roads)}")

    def test_the_guard_bites_on_a_dead_road_and_lets_the_open_one_pass(self):
        # The bite is proven on a fixture rather than on the live tree. With no dead road on the machine, the
        # live run above would stay green even if the rule matched nothing at all, and a bound that nothing
        # can break is a limerick counter, not a check.
        hygiene = self.hygiene
        with tempfile.TemporaryDirectory() as home:
            project = os.path.join(home, "project")
            machine = os.path.join(home, "machine")
            os.makedirs(project)
            os.makedirs(machine)
            mcp_json = os.path.join(machine, "mcp.json")
            with open(mcp_json, "w", encoding="utf-8") as handle:
                json.dump({"mcpServers": {"ripwire": {"command": "ripgwire"}}}, handle)
            agents = os.path.join(project, "AGENTS.md")
            with open(agents, "w", encoding="utf-8") as handle:
                handle.write("Answer with `mcp__ripwire__explore`, not `mcp__gone__search`; `mcp__ripwire__` is the same road.\n")
            found = hygiene.closed_road_report(project, machine)
            self.assertEqual(1, len(found), f"one file names one undeclared server: {found}")
            self.assertEqual(["gone"], found[0][1], "the dead server is named and the open one is not counted against it")
            with open(agents, "w", encoding="utf-8") as handle:
                handle.write("Answer with `mcp__ripwire__explore`.\n")
            self.assertEqual([], hygiene.closed_road_report(project, machine), "a road the machine declares is not a violation")
            os.remove(mcp_json)
            self.assertIsNone(hygiene.closed_road_report(project, machine), "a machine that declares no mcp.json is a state, not a clean run")


class ARuleIsStatedOnce(unittest.TestCase):
    def setUp(self):
        self.hygiene = load_script()

    def test_the_declared_pairs_are_four_and_the_guard_still_bites(self):
        # The pairs the change the-duplicated-knowledge-is-cut resolved are a table the check carries. The
        # project side of that table went with AGENTS.md (2eb272f, 2026-11-10), so on this checkout the
        # question is not asked of a file that is not there - and the machinery is proven awake below, on
        # a restatement this test writes, so the bound is not a bound that nothing can break.
        self.assertEqual(4, len(self.hygiene.RESTATED_PAIRS), "the change names four restated pairs")
        self.assertEqual([], self.hygiene.restated_report(ROOT, MACHINE_HOME), "this checkout carries no project rule file to compare")
        with tempfile.TemporaryDirectory() as home:
            passage = " ".join(f"a rule stated at length so the shared run is long enough to measure {i}" for i in range(40))
            project = os.path.join(home, "project")
            machine = os.path.join(home, "machine")
            os.makedirs(project)
            os.makedirs(machine)
            with open(os.path.join(project, self.hygiene.RULE_FILE), "w", encoding="utf-8") as handle:
                handle.write(f"## No real time in tests\n\n{passage}\n")
            with open(os.path.join(machine, "APPEND_SYSTEM.md"), "w", encoding="utf-8") as handle:
                handle.write(f"## Живые проверки\n\n{passage}\n")
            rows = self.hygiene.restated_report(project, machine)
            self.assertEqual(4, len(rows), f"every declared pair is reported, the restated one and the gone ones alike: {rows}")
            over = [(heading, run) for heading, _note, run in rows if run >= self.hygiene.RESTATED_SHARED_RUN_MAX]
            self.assertEqual(1, len(over), f"one restatement was written in both files, which is what breaks: {rows}")
            self.assertEqual("No real time in tests", over[0][0], f"and it is the pair the scratch fixture restated: {rows}")


if __name__ == "__main__":
    unittest.main(verbosity=2)
