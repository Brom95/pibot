// Rows 5.3 and 5.4 of enforced-drafts-and-mechanical-tool-choice. The reader's words of 2026-11-19: «let us write in the
// global AGENTS.md that I write to you in Russian and you always answer me in English», then «we can remove from the
// extension the rule that the answer must be in the reader's native language», then «then draft work is not needed
// either, remove that». One line in the user-level context file of this machine states the language rule; the standing
// rules the extension injects state nothing about it, and nothing about carrying a text through drafts.
import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { standingMachineRules } from "./workbench.ts";

test("the standing rules say nothing about the language of an answer or about draft work", () => {
	const standing = standingMachineRules();
	const at = standing.indexOf("Documentation and code");
	const opens = () => standing.slice(at, at + 300);
	const languageOfAnAnswer = /(?:answer|reply)[^.]{0,200}\b(?:English|reader's language|his own language|his language)\b/i;
	assert(
		!languageOfAnAnswer.test(standing),
		"the standing text states the language of an answer, which one line in the user-level file already states. Read back: " + (standing.match(languageOfAnAnswer)?.[0] ?? "(nothing read back)"),
	);
	assert(/Documentation and code are written in English/.test(standing), "the standing text lost the rule about the language of documentation and code, which is about artefacts, not about his messages. Rule 2 opens: " + opens());
	for (const draft of [/\bdraft/i, /scratch file/i, /first pass/i, /prose-shape/]) {
		assert(!draft.test(standing), "the standing text still speaks of draft work (" + draft + "): " + (standing.match(/.{0,90}(?:draft|scratch file|first pass|prose-shape).{0,90}/i)?.[0] ?? "(nothing read back)"));
	}
	// Row 5.5 of this change (the reader's word of 2026-11-19, later the same day) took the proofread tells and the
	// shape of a question out of the standing text too, so the list of what row 5.4 left in place is no longer kept here.
	// What this test still holds: no language rule for an answer, the artefact rule intact, no draft wording.
	const source = readFileSync(new URL("./workbench.ts", import.meta.url), "utf8");
	const lines = source.split("\n").map((line, i) => [i + 1, line]).filter(([, line]) => line.includes("in the reader's language")).map(([n]) => "line " + n);
	assert(lines.length === 0, "a reply is still asked to be written in the reader's language in tools/agent-extensions/workbench.ts at " + lines.join(", "));
});
