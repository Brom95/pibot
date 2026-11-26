// Row 5.5 of enforced-drafts-and-mechanical-tool-choice. The reader's word of 2026-11-19: «any mention in the
// extension of how to talk with the user can be removed». Rows 5.3 and 5.4 removed the language rule and the draft
// workflow; this test holds what is left of that: the extension composes no guidance about writing to the reader. It
// says nothing about the quality of prose - the absence is what it checks, so each phrase is named in the message.
import { test } from "node:test";
import assert from "node:assert/strict";
import { standingMachineRules } from "./workbench.ts";

const SPEECH_GUIDANCE = [
	/\bpasse?s\b/i,
	/proofread/i,
	/Spelling:/i,
	/\bRegister:/,
	/A question to the reader/i,
	/term of art/i,
	/translated English/i,
	/\bdraft/i,
	/stumbles the ear/i,
	/character count as context/i,
];

test("the standing rules say nothing about how to write to the reader", () => {
	const standing = standingMachineRules();
	// Rule 2 is the block that spoke about speech at all. The phrases that name a reader's prose are checked over
	// every block, since a second block could pick the guidance up again.
	const rule2 = standing.split("\n\n").find((block) => block.startsWith("2. **")) ?? "";
	assert(rule2.length > 0, "no block of the standing text opens with 2. ** any more, so this test has nothing to read: " + standing.slice(0, 200));
	const found = SPEECH_GUIDANCE.filter((p) => p.test(rule2)).map((p) => String(p));
	const elsewhere = [/question to the reader/i, /term of art/i, /stumbles the ear/i, /proofread/i].filter((p) => standing.split("\n\n").filter((b) => b !== rule2).some((b) => p.test(b)));
	if (elsewhere.length) found.push("outside rule 2: " + elsewhere.map(String).join(", "));
	assert(found.length === 0, "the standing text still carries guidance about writing to the reader: " + found.join(", ") + ". Read back: " + (standing.match(/.{0,120}(?:proofread|Spelling:|Register:|question to the reader|term of art|stumbles the ear).{0,120}/i)?.[0] ?? "(nothing read back)"));
	assert(/Documentation and code are written in English/.test(standing), "the rule about documentation and code went too, and that one is about artefacts, not speech.");
	const at = standing.indexOf("Documentation and code");
	assert(/\n3\. \*\*/.test(standing.slice(at)), "rule 2 no longer ends where a rule about artefacts would end; the text after it is: " + standing.slice(at, at + 240));
});
// Row 2.2 of the-backlog-travels-into-openspec-changes (the reader's word of 2026-11-26): the standing text is also
// where a run is told what it may write knowledge into, where a test belongs, and that a queued item of work is a
// change rather than a line in a file. The case below is red until the composition carries all three.

test("the standing rules name where knowledge lives, where a test belongs, and what a queued item is", () => {
	const standing = standingMachineRules();
	const NAMED = [
		[/knowledge about the project[^.]*openspec/i, "the home of project knowledge"],
		[/AGENTS\.md[^.]*workbench|workbench[^.]*AGENTS\.md/i, "the two homes of agent behaviour"],
		[/(test|test file)[^.]*code it guards/i, "where a test belongs"],
		[/merge[^.]*test|test[^.]*merge/i, "mergeable tests are merged"],
		[/queued[^.]*change|backlog[^.]*change/i, "a queued item is an active change"],
	];
	const missing = NAMED.filter(([p]) => !p.test(standing)).map(([, what]) => what);
	assert(missing.length === 0, "the standing text names none of: " + missing.join(", ") + ". Read back: " + standing.slice(0, 300));
});

