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
import os
import unittest

SCRIPT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "knowledge-hygiene.py")
ROOT = os.path.abspath(os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", ".."))
MACHINE_HOME = os.path.expanduser("~/.pi/agent")


def load_script():
    """Import tools/measure/knowledge-hygiene.py despite the dash in its file name.

    Byte-code caching is off: this is a tools directory, and a __pycache__ left beside the scripts
    would show up in git status as somebody's work.
    """
    import sys

    sys.dont_write_bytecode = True
    spec = importlib.util.spec_from_file_location("knowledge_hygiene", SCRIPT)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


class RuleFileIsAContract(unittest.TestCase):
    def setUp(self):
        self.hygiene = load_script()

    def test_every_bound_of_the_rule_file_holds(self):
        rows = self.hygiene.rule_file_report(ROOT)
        broken = [(name, value, bound) for name, value, bound, holds in rows if not holds]
        self.assertEqual([], broken, "the project rule file outgrew its contract bounds")

    def test_the_size_bound_is_a_real_one_and_not_a_tautology(self):
        # A bound that no file could ever break is not a rule. 36 224 B is what this file weighed when
        # 26 975 B of it was observations; the bound sits well above today's 8 216 B and far below that.
        rows = dict((name, value) for name, value, _bound, _holds in self.hygiene.rule_file_report(ROOT))
        self.assertLess(rows["rule file bytes"], self.hygiene.RULE_FILE_BYTES_MAX)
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

    def test_the_ripwire_verb_map_lives_in_one_catalog(self):
        if not os.path.isdir(os.path.join(MACHINE_HOME, "skills")) and not os.path.isdir(os.path.join(ROOT, ".pi/skills")):
            self.skipTest("no skill catalog on this machine")
        maps = self.hygiene.verb_map_report(ROOT, MACHINE_HOME)
        self.assertEqual(1, len(maps), "one verb map per machine-wide tool, wherever it lives: %s" % maps)
        self.assertIn("ripwire-verbs", maps[0], "and the one map is the ripwire verb map: %s" % maps)


class GuidanceNamesReachableTools(unittest.TestCase):
    def setUp(self):
        self.hygiene = load_script()

    def test_live_guidance_names_no_closed_road(self):
        hits = self.hygiene.closed_road_report(ROOT, MACHINE_HOME)
        self.assertEqual([], hits, "%s is named as a road by %s" % (self.hygiene.CLOSED_ROAD, hits))


class ARuleIsStatedOnce(unittest.TestCase):
    def setUp(self):
        self.hygiene = load_script()

    def test_the_declared_pairs_live_in_one_file(self):
        rows = self.hygiene.restated_report(ROOT, MACHINE_HOME)
        if not rows and not os.path.exists(os.path.join(MACHINE_HOME, "APPEND_SYSTEM.md")):
            self.skipTest("the machine-wide rules file is not on this machine")
        self.assertEqual(4, len(rows), "the change names four restated pairs, the check counts %d" % len(rows))
        over = [(heading, note) for heading, note, run in rows if run >= self.hygiene.RESTATED_SHARED_RUN_MAX]
        self.assertEqual([], over, "a rule is written in the project file and in the machine-wide file")


if __name__ == "__main__":
    unittest.main(verbosity=2)
