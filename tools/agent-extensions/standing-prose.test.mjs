// Row 1.3 of the-machine-rules-come-from-the-extension: the standing machine rules are prose, and the instrument
// this repository already owns reads them. tools/agent-measure/prose-shape.mjs is a hand tool for reports; the same
// measurement over the standing text is what keeps a text meant for every request of every project from growing
// back into the long-clause shape its own second rule refuses. The file it replaced - the copy this repository
// used to install at the agent directory, withdrawn in row 2.3 of the-machine-rules-come-from-the-extension - is
// kept here as recorded figures, measured on 2026-11-18 with the same call, so the comparison outlives the file.
//
// Two baselines, both measured rather than remembered. The instrument reading of that file, taken 2026-11-18 with
// this same shapeOf call: 83 sentences, 45 over 25 words (54 percent), longest 71 words. The hand count recorded
// when the change opened (a plain split on terminator-space, without the instrument's proseOf): 76 sentences,
// 46 over 25 words (61 percent), longest 71 words. The bound below is set against the instrument's counting.

import test from "node:test";
import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";
import { shapeOf, TELL_LIST_DATE } from "../agent-measure/prose-shape.mjs";
import { standingMachineRules } from "./workbench.ts";

const SHARE_BOUND = 40;
const LONGEST_BOUND = 45;
const RECORDED_BASELINE = { instrument: { sentences: 83, over25: 45, share: 54, longest: 71 }, hand: { sentences: 76, over25: 46, share: 61, longest: 71 }, characters: 13742 };

test("the standing text is read by the prose instrument, and its sentence shape is bounded", async () => {
	const standing = standingMachineRules();
	const shape = shapeOf(standing, "en");
	const share = Math.round((100 * shape.sentences.over25Words) / shape.sentences.count);
	const families = Object.entries(shape.tells).map(([k, v]) => k + " " + v).join(", ");
	console.log("STANDING TEXT as prose-shape reads it: " + shape.sentences.count + " sentences, " + shape.sentences.over25Words + " over 25 words (" + share + " percent against the bound of " + SHARE_BOUND + "), longest " + shape.sentences.longestWords + " words (bound " + LONGEST_BOUND + "); " + shape.chars + " characters; tells (list of " + TELL_LIST_DATE + "): " + families + ".");
	const base = RECORDED_BASELINE;
	console.log("THE FILE THIS REPLACED, recorded figures (measured 2026-11-18 with the same call, before row 2.3 withdrew it): instrument " + base.instrument.sentences + " sentences, " + base.instrument.over25 + " over 25 words (" + base.instrument.share + " percent), longest " + base.instrument.longest + " words; hand count " + base.hand.sentences + ", " + base.hand.over25 + " (" + base.hand.share + " percent), longest " + base.hand.longest + "; " + base.characters + " characters.");
	assert(share <= SHARE_BOUND, "the standing text the extension composes sends " + share + " percent of its sentences over 25 words (" + shape.sentences.over25Words + " of " + shape.sentences.count + "), over the bound of " + SHARE_BOUND + ". This text goes into every request of every project this extension is loaded in, and its own second rule says one thought per sentence: a long clause is a fact the reader has to hold in the air. Split at the seam - a semicolon, a colon, a comma before and - and keep every measured figure where it stands.");
	assert(shape.sentences.longestWords <= LONGEST_BOUND, "the longest sentence of the standing text runs " + shape.sentences.longestWords + " words, over the bound of " + LONGEST_BOUND + "; the file it replaces ran 71.");
});

// How many sentences of a text rest on a measurement: the word "measured" beside a date, or beside the day a row
// closed. The floor is that number as it was read from the file the standing text replaced, not a figure written
// down from memory. The exception is stated where it exists: measurements about this machine's own tool surface left
// the standing text in row 1.2, and the test that measures that surface prints their figures instead.
function measurementSentences(text) {
	return text.split(/(?<=[.!?…])\s+/).filter((s) => /[Mm]easured\s+(20\d\d-\d\d-\d\d|that day)/.test(s));
}
// Recorded 2026-11-18 with these same functions, before row 2.3 withdrew the file: it carried 10 measurement
// sentences, 2 of them surface prose - sentences about the deferral, the declared set, the characters of tool text
// and the pi-side finding call, whose figures (37432 characters of deferred door text, 30 593 characters paid
// against the 34000 bound) are printed by tool-surface-budget.test.mjs - and the standing text carried 8.
const RECORDED = { fileMeasurements: 10, fileSurfaceMeasurements: 2, standingMeasurements: 8 };

test("every measurement a rule rests on is either in the standing text or printed by a test", async () => {
	const standing = standingMachineRules();
	const kept = measurementSentences(standing);
	const fileCount = RECORDED.fileMeasurements;
	const surfaceCount = RECORDED.fileSurfaceMeasurements;
	const floor = fileCount - surfaceCount;
	console.log("MEASUREMENTS: the standing text carries " + kept.length + " sentences resting on a date; the file this text replaced carried " + fileCount + " (recorded 2026-11-18 with this same function, before the file was withdrawn), of which " + surfaceCount + " are surface prose that row 1.2 removed - the floor is " + floor + ".");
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