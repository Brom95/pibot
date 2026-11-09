#!/usr/bin/env python3
"""Holds the two rules of tools/measure/agent-prompt-cost.py apart.

The measurement exists because the same tool name has two sizes, and a reader who is shown
only one of them will subtract the wrong thing. This test does not re-measure a real session:
pi rewrites its prompt as the session grows, and pinning a live figure would go stale for
reasons that are not bugs. It fixes what each rule is allowed to count, on a fixture written
here.

Run:  python3 tools/measure/test_agent_prompt_cost.py
      python3 -m unittest discover -s tools/measure -p "test_*.py"
"""
import importlib.util
import os
import sys
import unittest

SCRIPT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "agent-prompt-cost.py")


def load_script():
    """Import tools/measure/agent-prompt-cost.py despite the dash in its file name.

    Byte-code caching is turned off first: this directory is a tools directory, and a
    __pycache__ left beside the scripts would be picked up by git status as somebody's work.
    """
    sys.dont_write_bytecode = True
    spec = importlib.util.spec_from_file_location("agent_prompt_cost", SCRIPT)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


mod = load_script()

# A block of the shape pi renders, written out here so the byte counts a reader expects are
# counts a reader can check by hand.
INTRO = "MCP servers whose tools are not declared to you."
RIPLINE = "- mcp__ripwire (tool_search): Codebase index over the working repo."
SECOND = "- ripwire_state: what the index thinks of this checkout."
OUTSIDE = "text the prompt carries before the block and after it"


def block(*lines):
    return mod.WIRE_TAG_OPEN + "\n" + "\n".join(lines) + "\n" + mod.WIRE_TAG_CLOSE


class WireRule(unittest.TestCase):
    def test_counts_the_block_and_names_where_it_read_it(self):
        body = OUTSIDE + " " + block(INTRO, RIPLINE) + " " + OUTSIDE
        got = mod.wire_cost({"content": body})
        self.assertEqual(got["source"], "content")
        self.assertEqual(got["bytes"], len(block(INTRO, RIPLINE).encode("utf-8")))
        self.assertNotEqual(got["bytes"], len(body.encode("utf-8")), "the rule must not count the prompt around the block")

    def test_falls_back_to_the_section_and_says_so(self):
        # The bridge writes entries whose content is an empty string, so a section is often the
        # only carrier. A figure read from a section is not the same claim as one read from a
        # rendered prompt, and "source" is how the script says which one it printed.
        got = mod.wire_cost({"content": "", "sections": {"mcp_servers": block(INTRO, RIPLINE)}})
        self.assertEqual(got["source"], "sections.mcp_servers")
        self.assertEqual(got["bytes"], len(block(INTRO, RIPLINE).encode("utf-8")))

    def test_names_every_line_naming_the_mark_and_excludes_their_newlines(self):
        got = mod.wire_cost({"content": block(INTRO, RIPLINE, SECOND)})
        self.assertEqual(got["matched_lines"], 2)
        self.assertEqual(got["matched_bytes"], len(RIPLINE.encode("utf-8")) + len(SECOND.encode("utf-8")))
        self.assertLess(got["matched_bytes"], got["bytes"], "the block is more than its ripwire line")

    def test_an_unclosed_block_yields_no_number_at_all(self):
        torn = mod.WIRE_TAG_OPEN + "\n" + RIPLINE
        self.assertIsNone(mod.wire_cost({"content": torn}), "a half block must not print a byte count nobody asked for")
        self.assertIsNone(mod.wire_cost({"content": "", "sections": {}}))
        self.assertIsNone(mod.wire_cost({}))


class DeclarationRule(unittest.TestCase):
    RECORDS = [
        {"name": "mcp__ripwire__grep", "description": "search", "parameters": {"a": 1}},
        {"name": "ripwire_state", "description": "state", "parameters": {}},
        {"name": "read", "description": "the word ripwire appears here, in the body, not in the name"},
    ]

    def test_counts_each_record_once_and_splits_on_the_name_only(self):
        per_tool = mod.tools_of({"toolsAdded": self.RECORDS})
        self.assertEqual(sorted(per_tool), ["mcp__ripwire__grep", "read", "ripwire_state"])
        decl = mod.declaration_cost(per_tool)
        self.assertEqual(decl["tools"], 3)
        self.assertEqual(decl["bytes"], sum(per_tool.values()))
        self.assertEqual(decl["matched"], 2, "the split is by tool name, not by the word anywhere in the record")
        self.assertEqual(decl["matched_bytes"], per_tool["mcp__ripwire__grep"] + per_tool["ripwire_state"])

    def test_a_record_grows_when_its_body_grows(self):
        # This rule counts the whole stored record, so a longer description has to move the
        # figure. A rule that looked only at names would pass nothing else here.
        small = mod.tools_of({"toolsAdded": [{"name": "mcp__ripwire__x", "description": "a"}]})
        big = mod.tools_of({"toolsAdded": [{"name": "mcp__ripwire__x", "description": "a" * 200}]})
        self.assertGreater(big["mcp__ripwire__x"], small["mcp__ripwire__x"] + 190)

    def test_a_dict_shaped_tools_field_is_not_counted_twice(self):
        as_list = [{"name": "ripwire_state", "description": "s"}]
        as_dict = {"ripwire_state": {"description": "s"}}
        self.assertEqual(list(mod.tools_of({"toolsAdded": as_dict})), ["ripwire_state"])
        self.assertEqual(
            mod.declaration_cost(mod.tools_of({"toolsAdded": as_dict}))["matched_bytes"],
            mod.declaration_cost(mod.tools_of({"toolsAdded": as_list}))["matched_bytes"],
        )


class TheTwoRulesStayTwoNumbers(unittest.TestCase):
    def test_the_same_tool_set_answers_twice_with_different_figures(self):
        fixture = {
            "content": block(INTRO, RIPLINE),
            "toolsAdded": [{"name": "mcp__ripwire__grep", "description": "search", "parameters": {"a": 1}}],
        }
        wire = mod.wire_cost(fixture)
        decl = mod.declaration_cost(mod.tools_of(fixture))
        self.assertGreater(wire["bytes"], 0)
        self.assertGreater(decl["matched_bytes"], 0)
        self.assertNotEqual(wire["bytes"], decl["matched_bytes"], "one number would be a subtraction waiting to happen")

    def test_both_rules_split_on_one_shared_mark(self):
        # Two separate marks would print two different meanings under one word. Script and test
        # read the same constant for that reason, and the mark stays an argument so a reader can
        # ask about a single server.
        self.assertEqual(mod.WIRE_MARK, "ripwire")
        fixture = {"content": block(INTRO, RIPLINE, SECOND)}
        self.assertEqual(mod.wire_cost(fixture)["matched_lines"], 2)
        self.assertEqual(mod.wire_cost(fixture, mark="mcp__ripwire")["matched_lines"], 1)


if __name__ == "__main__":
    unittest.main(verbosity=2)
