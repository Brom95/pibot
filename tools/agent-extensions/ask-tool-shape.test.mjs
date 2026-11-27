// Rows 1.2-1.3 of a-question-names-the-shape-of-its-options: the shape of an option has to be written where a run
// reads before it asks, because the refusals a wrong shape produces belong to pi's own schema validator over the
// declared parameters, and this repository does not compose them.
//
// The cost being paid, quoted from the change's proposal (measured 2026-11-26, the session that archived
// an-extension-writes-its-own-openspec-change): options: ["Archive it", "Leave it open"] refused with
// questions.0.options.0: expected object, got string; then { text: ..., description: ... } refused with
// questions.0.options.0.label: missing; the third call reached the reader, tapped after 1008 seconds.
//
//   node --test tools/agent-extensions/ask-tool-shape.test.mjs

import test from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { join, dirname } from "node:path";
import { fileURLToPath } from "node:url";

const HERE = dirname(fileURLToPath(import.meta.url));
const SKILL = join(HERE, "skills", "ask-the-master", "SKILL.md");
const TOOL = join(HERE, "pibot-integration.ts");

const QUOTE = String.fromCharCode(34);
// The tool's text lives inside a quoted TypeScript string, so its quotes arrive escaped. The shape is the same
// shape; only the source's own escaping differs.
function normalise(text) {
	return text.split("\\" + QUOTE).join(QUOTE);
}

// The shape as it is typed. One literal, checked in both places a run reads.
const SHAPE = /options: \[\{ label: "Archive it", description: "the change is filed and stops being worked" \}\]/;

test("the asking skill states the shape of an option, not only its label cap (1.2, 1.3)", () => {
	const text = normalise(readFileSync(SKILL, "utf8"));
	assert.match(text, SHAPE, "the skill that carries the asking rules never shows an option as it is typed: " + text.slice(text.indexOf("Keep labels short"), text.indexOf("Keep labels short") + 420));
	assert.match(text, /never a\s+bare string/, "and does not name the shape a run paid two refusals for: " + text.slice(0, 200));
});

test("the tool states the same shape in the description the model reads (1.2, 1.3)", () => {
	const text = normalise(readFileSync(TOOL, "utf8"));
	assert.match(text, SHAPE, "the question tool names the fields but never shows the shape: " + (text.match(/Every question needs 2-4 options[^"]{0,240}/) || ["no such sentence"])[0]);
});
