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
        rows = self.hygiene.wrapper_report(ROOT)
        self.assertEqual(6, len(rows), "the six slash commands the bridge advertises are the six wrappers")
        broken = [(name, bound) for name, bad, bound in rows if bad]
        self.assertEqual([], broken, "a wrapper grew past its bytes, similarity or shared-run bound")

    def test_a_wrapper_that_grew_into_a_copy_would_be_caught(self):
        # The bound is proven to bite: paste the skill into the wrapper and the comparison reports it.
        prompt, skill = self.hygiene.WRAPPERS[0]
        prompt_path = os.path.join(ROOT, ".pi/prompts", prompt + ".md")
        skill_path = os.path.join(ROOT, ".pi/skills", skill, "SKILL.md")
        if not (os.path.exists(prompt_path) and os.path.exists(skill_path)):
            self.skipTest("this checkout carries neither file")
        ratio, run = self.hygiene.compare(self.hygiene.read(skill_path), self.hygiene.read(skill_path) + " x")
        self.assertGreater(ratio, self.hygiene.PROMPT_SIMILARITY_MAX)
        self.assertGreaterEqual(run, self.hygiene.SHARED_RUN_MAX)


class OneMapPerMachineWideTool(unittest.TestCase):
    def setUp(self):
        self.hygiene = load_script()

    def test_riplike_is_mapped_once_across_the_catalogs(self):
        if not os.path.isdir(os.path.join(MACHINE_HOME, "skills")) and not os.path.isdir(os.path.join(ROOT, ".pi/skills")):
            self.skipTest("no skill catalog on this machine")
        maps = self.hygiene.verb_map_report(ROOT, MACHINE_HOME)
        self.assertEqual(1, len(maps), "more than one verb map of the same tool means two skills to choose between: %s" % maps)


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
