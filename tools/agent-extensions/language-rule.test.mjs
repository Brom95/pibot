// Row 2.2 of enforced-drafts-and-mechanical-tool-choice. The reader's word of 2026-11-19: he writes in Russian and
// the answer he gets is always English, recorded as the one line of the user-level context file
// ~/.pi/agent/AGENTS.md. The draft gate this replaces was enforced at pi's turn boundary and could not take back text
// that had already streamed into the chat; a language rule is checkable from the message alone, which is what the
// session scanner's non-Latin share already measures.
import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { standingMachineRules } from "./workbench.ts";

test("the answer to the reader is in English whatever language he writes in", () => {
	const standing = standingMachineRules();
	const chooses = /answers to the reader are in the reader's language|That language is whatever he writes in/i;
	assert(
		!chooses.test(standing),
		"the standing rules still let the reader's language choose the language of the answer. Read back: " +
			(standing.match(/.{0,90}(?:reader's language|whatever he writes in).{0,90}/i)?.[0] ?? "(nothing read back)"),
	);
	const at = standing.indexOf("Documentation and code");
	assert(
		/the answer[^.]{0,160}\bEnglish\b/i.test(standing),
		"the standing rules never say the answer goes to the reader in English. Rule 2 opens: " + standing.slice(at, at + 300),
	);
	assert(
		/his own language/i.test(standing),
		"the standing rules do not say he writes in his own language, so the English rule reads as the model's preference rather than his instruction. Rule 2 opens: " + standing.slice(at, at + 200),
	);
	// The phrase must not survive anywhere in the extension: each place it stood asked for a reply written in his
	// language, the notice sent when the process running the session ends included.
	const source = readFileSync(new URL("./workbench.ts", import.meta.url), "utf8");
	const lines = source
		.split("\n")
		.map((line, i) => [i + 1, line])
		.filter(([, line]) => line.includes("in the reader's language"))
		.map(([n]) => "line " + n);
	assert(
		lines.length === 0,
		"the phrase 'in the reader\u2019s language' still stands in tools/agent-extensions/workbench.ts at " +
			lines.join(", ") +
			", where it asks that a reply be written in his language.",
	);
});
