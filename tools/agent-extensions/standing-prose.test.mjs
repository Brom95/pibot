// Row 1.3 of the-machine-rules-come-from-the-extension: the standing machine rules are prose, and the instrument
// this repository already owns reads them. tools/measure/prose-shape.mjs is a hand tool for reports; the same
// measurement over the standing text is what keeps a text meant for every request of every project from growing
// back into the long-clause shape its own second rule refuses. The file it replaces, tools/agent-rules/AGENTS.md,
// is measured here as a baseline while it still exists, and its recorded figures are printed after it is withdrawn
// so this test keeps its comparison.
//
// Two baselines, both measured rather than remembered. The instrument reading of that file, taken 2026-11-18 with
// this same shapeOf call: 83 sentences, 45 over 25 words (54 percent), longest 71 words. The hand count recorded
// when the change opened (a plain split on terminator-space, without the instrument's proseOf): 76 sentences,
// 46 over 25 words (61 percent), longest 71 words. The bound below is set against the instrument's counting.

import test from "node:test";
import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";
import { shapeOf, TELL_LIST_DATE } from "../measure/prose-shape.mjs";
import { standingMachineRules } from "./workbench.ts";

const SHARE_BOUND = 40;
const LONGEST_BOUND = 45;
const RECORDED_BASELINE = { instrument: { sentences: 83, over25: 45, share: 54, longest: 71 }, hand: { sentences: 76, over25: 46, share: 61, longest: 71 }, characters: 13742 };

async function exists(path) {
	try { await readFile(path, "utf8"); return true; } catch { return false; }
}

test("the standing text is read by the prose instrument, and its sentence shape is bounded", async () => {
	const standing = standingMachineRules();
	const shape = shapeOf(standing, "en");
	const share = Math.round((100 * shape.sentences.over25Words) / shape.sentences.count);
	const families = Object.entries(shape.tells).map(([k, v]) => k + " " + v).join(", ");
	console.log("STANDING TEXT as prose-shape reads it: " + shape.sentences.count + " sentences, " + shape.sentences.over25Words + " over 25 words (" + share + " percent against the bound of " + SHARE_BOUND + "), longest " + shape.sentences.longestWords + " words (bound " + LONGEST_BOUND + "); " + shape.chars + " characters; tells (list of " + TELL_LIST_DATE + "): " + families + ".");
	const rulesFile = new URL("../../tools/agent-rules/AGENTS.md", import.meta.url);
	if (await exists(rulesFile)) {
		const file = shapeOf(await readFile(rulesFile, "utf8"), "en");
		const fileShare = Math.round((100 * file.sentences.over25Words) / file.sentences.count);
		console.log("THE FILE IT REPLACES, read by the same instrument: " + file.sentences.count + " sentences, " + file.sentences.over25Words + " over 25 words (" + fileShare + " percent), longest " + file.sentences.longestWords + " words, " + file.chars + " characters.");
	} else {
		console.log("THE FILE IT REPLACES, recorded figures (measured 2026-11-18, file since withdrawn): instrument " + RECORDED_BASELINE.instrument.sentences + " sentences, " + RECORDED_BASELINE.instrument.over25 + " over 25 words (" + RECORDED_BASELINE.instrument.share + " percent), longest " + RECORDED_BASELINE.instrument.longest + " words; hand count " + RECORDED_BASELINE.hand.sentences + ", " + RECORDED_BASELINE.hand.over25 + " (" + RECORDED_BASELINE.hand.share + " percent), longest " + RECORDED_BASELINE.hand.longest + "; " + RECORDED_BASELINE.characters + " characters.");
	}
	assert(share <= SHARE_BOUND, "the standing text the extension composes sends " + share + " percent of its sentences over 25 words (" + shape.sentences.over25Words + " of " + shape.sentences.count + "), over the bound of " + SHARE_BOUND + ". This text goes into every request of every project this extension is loaded in, and its own second rule says one thought per sentence: a long clause is a fact the reader has to hold in the air. Split at the seam - a semicolon, a colon, a comma before and - and keep every measured figure where it stands.");
	assert(shape.sentences.longestWords <= LONGEST_BOUND, "the longest sentence of the standing text runs " + shape.sentences.longestWords + " words, over the bound of " + LONGEST_BOUND + "; the file it replaces ran 71.");
});

// How many sentences of a text rest on a measurement: the word "measured" beside a date, or beside the day a row
// closed. The floor is that number read from the file the standing text replaces, not a figure written down once
// and trusted. The exception is stated where it exists: measurements about this machine's own tool surface left the
// standing text in row 1.2, and the test that measures that surface prints their figures instead.
function measurementSentences(text) {
	return text.split(/(?<=[.!?…])\s+/).filter((s) => /[Mm]easured\s+(20\d\d-\d\d-\d\d|that day)/.test(s));
}
// The shape of the movable ones, read from the file on 2026-11-18: sentences about the deferral, the declared set,
// the characters of tool text and the pi-side finding call. Their figures - 37432 characters of deferred door text,
// 30593 characters paid against the 34000 bound - are printed by tool-surface-budget.test.mjs.
const SURFACE_PROSE = /deferred|declared|characters of tool text|finding call|hidden/i;
// Recorded 2026-11-18 with these same functions, for the run after row 2.3 withdraws the file: the file carried 10
// measurement sentences of which 2 were surface prose; the standing text carried 8.
const RECORDED = { fileMeasurements: 10, fileSurfaceMeasurements: 2, standingMeasurements: 8 };

test("every measurement a rule rests on is either in the standing text or printed by a test", async () => {
	const standing = standingMachineRules();
	const kept = measurementSentences(standing);
	const rulesFile = new URL("../../tools/agent-rules/AGENTS.md", import.meta.url);
	let fileCount = RECORDED.fileMeasurements;
	let surfaceCount = RECORDED.fileSurfaceMeasurements;
	let live = false;
	try {
		const fileText = await readFile(rulesFile, "utf8");
		const fm = measurementSentences(fileText);
		fileCount = fm.length;
		surfaceCount = fm.filter((s) => SURFACE_PROSE.test(s)).length;
		live = true;
	} catch { /* the recorded figures stand once row 2.3 withdraws the file */ }
	const floor = fileCount - surfaceCount;
	console.log("MEASUREMENTS: the standing text carries " + kept.length + " sentences resting on a date; the file it replaces carries " + fileCount + (live ? " (read live)" : " (recorded 2026-11-18, since withdrawn)") + ", of which " + surfaceCount + " are surface prose that row 1.2 removed - the floor is " + floor + ".");
	assert(kept.length >= floor, "the standing text carries " + kept.length + " sentences that rest on a measurement, under the floor of " + floor + " (the file carried " + fileCount + ", of which " + surfaceCount + " measured the tool surface and moved out with it). Each of those sentences is the reason a rule reads as it does: a refusal, an example, a figure. Cutting one turns a rule the machine learned into a preference nobody can check, and moving one means naming where its figure is printed now.");
	const surface = await readFile(new URL("./tool-surface-budget.test.mjs", import.meta.url), "utf8");
	// The budget line this file prints is a template literal in the source; the needle is built, not written, so this
	// test cannot be the one thing that stops the printed line from being found.
	const DOLLAR = String.fromCharCode(36);
	const printedLine = "deferred " + DOLLAR + "{deferred.length} door(s) carry " + DOLLAR + "{total(deferred)} characters more";
	const moved = ["37432", "TOTAL_BOUND = 34000", printedLine, "30 593"];
	const absent = moved.filter((needle) => !surface.includes(needle));
	assert(!absent.length, "the surface prose left the standing text in row 1.2, and the surface test does not print the figures that took their place: missing " + absent.join(" | ") + ". A figure that lives in neither the standing text nor a test that prints it is a figure nobody can re-measure.");
});