// The words behind pibot's finish guard: what an unfinished run leaves behind, and what to say about it.
// Run: node --test tools/agent-extensions/
//
// Why this exists. Six extensions stood on the edges of pi's loop and none of them decided whether a run goes
// on, while the day this change starts from shows four reports written and stopped with rows still open, and a
// last thing a run did being an edit - with the suite it had been running all session last run before that
// edit. pi gives the moment to an extension (`agent_before_settle`: "Fired before final settlement. May append
// entries and ensure one next provider request", installed pi 1.5.2,
// dist/core/extensions/types.d.ts:799-825, 1106, 1252), and pi also says what it costs: an unconditional
// `continue: true` "is evaluated again after the next response and can create an endless loop". So this file is
// arithmetic about endings: the evidence a run leaves in front of us, the bound on spending, and the words.
// The events, the entries and the journal belong to finish-guard.ts.
//
// Naming note, in the house's own words: the guard asks about **a run that stopped short**. It does not speak
// for **a run that said nothing** - that is run-guard's defect and run-guard's two attempts
// (run-guard-core.js), and the same three endings are recognised here so the two guards never speak at once.

"use strict";

// One run is asked once. pi re-evaluates the boundary after every continuation, so an unbounded ask is a loop.
const MAX_ASKS_PER_RUN = 1;
// One reason is asked twice over the life of the process, then left alone: a run that ignores the ask twice is
// not going to answer it the third time, and each ask is a model request the reader pays for.
const MAX_ASKS_PER_REASON = 2;

// The custom type the entry carries, so a reading of the session can tell our ask from the reader's message.
const CUSTOM_TYPE = "pibot-finish-check";

// A command that is a test suite. The verbs are the ones this repository's own runs use; a command that only
// mentions a test file (`grep -rn x tools/foo.test.mjs`) is not a suite.
const TEST_PATTERNS = [
  /(^|[\s;|&(])node\s+(--\S+\s+)*--test(\s|$)/,
  /(^|[\s;|&(])node\s+\S*(test|spec)\.m?js(\s|$)/,
  /(^|[\s;|&(])npm\s+(run\s+)?test(\s|$)/,
  /(^|[\s;|&(])pnpm\s+(run\s+)?test(\s|$)/,
  /(^|[\s;|&(])yarn\s+test(\s|$)/,
  /(^|[\s;|&(])go\s+test(\s|$)/,
  /(^|[\s;|&(])pytest(\s|$)/,
  /(^|[\s;|&(])python3?\s+-m\s+pytest(\s|$)/,
  /(^|[\s;|&(])cargo\s+test(\s|$)/,
  /(^|[\s;|&(])make\s+(\S+\s+)*test(\s|$)/,
];

// A tool call that changes a file. `repo_edit` is ours; `apply_patch` is what some harnesses call an edit.
const WRITE_TOOLS = new Set(["edit", "write", "multiedit", "multi_edit", "apply_patch", "repo_edit", "notebook_edit"]);

// The three endings run-guard treats as "no answer written": empty, pi's own harness sentence, a tool call
// written out as text. Mirrored on purpose - the fixtures in fixtures/silent-endings.json are what keep the
// two copies from parting, and a shared import across two installed extension directories is not a thing.
const HARNESS_PREFIX = "🏁 The run ended without writing an answer";
const CALL_FORMS = ["<invoke", "<parameter", "[tool_call"];

function clean(value) {
	return value === undefined || value === null ? "" : String(value);
}

/** Is this text an ending that carries no answer? Same three reasons as run-guard-core.js. */
function isSilence(text) {
	const t = clean(text).trim();
	if (t === "") return "empty";
	if (t.indexOf(HARNESS_PREFIX) === 0) return "harness-line";
	for (const form of CALL_FORMS) {
		if (t.indexOf(form) !== -1) return "written-out-call";
	}
	return null;
}

/** Which changes of this project a call named - by directory, by the `change` argument, or by `--change=`. */
function changesNamedBy(input) {
	const hay = typeof input === "string" ? input : JSON.stringify(input || {});
	const found = new Set();
	for (const m of hay.matchAll(/openspec\/changes\/([a-z0-9][a-z0-9-]*)\//g)) {
		// `archive` is a directory of archived changes, never a change: the pattern below names the change
		// inside it, and reading `openspec/changes/archive/tasks.md` would only put noise in the journal.
		if (m[1] === "archive") continue;
		found.add(m[1]);
	}
	for (const m of hay.matchAll(/"change"\s*:\s*"([a-z0-9][a-z0-9-]*)"/g)) found.add(m[1]);
	for (const m of hay.matchAll(/--change[=\s]+"?([a-z0-9][a-z0-9-]*)"?/g)) found.add(m[1]);
	// An archive directory names the same change, without the trailing slash.
	for (const m of hay.matchAll(/openspec\/changes\/archive\/[0-9-]+-([a-z0-9][a-z0-9-]*)/g)) found.add(m[1]);
	return [...found];
}

/** Is this command a test suite? Returns the command itself when it is, null when it is not. */
function testCommandOf(command) {
	const c = clean(command);
	if (c === "") return null;
	for (const re of TEST_PATTERNS) if (re.test(c)) return c.split("\n")[0].trim().slice(0, 80);
	return null;
}

/**
 * The open rows of one `tasks.md`: the count, their numbers where the row has one, and the file's own shape.
 * A checkbox row is `- [ ] 1.2 Title`; a ticked one is `- [x]`. The guard counts what the file holds - it never
 * invents a number, and a row without a number is named by its title instead.
 */
function openRowsOf(tasksText) {
	const open = [];
	for (const line of clean(tasksText).split("\n")) {
		const m = line.match(/^\s*[-*]\s+\[ \]\s*(.*)$/);
		if (!m) continue;
		const rest = m[1].trim();
		const num = rest.match(/^(\d+(?:\.\d+)*)\s+/);
		open.push(num ? num[1] : rest.replace(/\s+/g, " ").slice(0, 40));
	}
	return { count: open.length, rows: open };
}

/** The reason's identity, in one home: the wiring counts asks by it, and `decide` refuses the third of them.
 *  Two runs of the same evidence give the same string; a closed row or a new write changes it. */
function signatureOf(evidence) {
	const e = evidence || {};
	const parts = [];
	for (const r of (Array.isArray(e.rows) ? e.rows : [])) {
		if (!r || !(Number(r.count) > 0)) continue;
		parts.push(`rows:${r.change}:${r.rows.slice(0, 8).sort().join(",")}`);
	}
	if (e.staleAfterWrite && e.testCommand) parts.push(`tests:${e.testCommand}:${Number(e.writesAfterTest) || 0}`);
	return parts.length === 0 ? null : parts.join(";");
}

/** What the run left open, from what the run did in front of us. Returns reasons, the note, and its signature. */
function decide(evidence) {
	const e = evidence || {};
	if (e.outcome && e.outcome !== "completed") {
		return { ask: false, reasons: [`outcome:${e.outcome}`], note: null, signature: null };
	}
	const reasons = [];
	const parts = [];

	const open = (Array.isArray(e.rows) ? e.rows : []).filter((r) => r && Number(r.count) > 0);
	for (const r of open) {
		reasons.push(`open-rows:${r.change}`);
		const listed = r.rows.slice(0, 6).join(", ") + (r.count > 6 ? ` and ${r.count - 6} more` : ""); 
		parts.push(
			"`openspec/changes/" + r.change + "/tasks.md` holds " + r.count + " open row" + (r.count === 1 ? "" : "s") +
			" (" + listed + "). Close " + (r.count === 1 ? "it" : "them") + " with `openspec_row_close` and the evidence " +
			"each row's Verify line asked for" +
			", or write in your final message why " + (r.count === 1 ? "the row stays" : "the rows stay") + " open. Do not tick a box by hand."
		);
	}
	if (e.staleAfterWrite && e.testCommand) {
		reasons.push("tests-before-the-last-write");
		parts.push(
			"The last thing this run did was change " + (Number(e.writesAfterTest) || 1) + " file" +
			(Number(e.writesAfterTest) === 1 ? "" : "s") + " after its own last test run (`" + e.testCommand +
			"`). Run that command again and report what it printed, or say why it does not apply to these files."
		);
	}
	if (reasons.length === 0) return { ask: false, reasons: ["nothing-open"], note: null, signature: null };
	const signature = signatureOf(e);

	const askedFor = Number(e.askedForReason) || 0;
	if (askedFor >= MAX_ASKS_PER_REASON) {
		return { ask: false, reasons: reasons.concat([`cap:reason:${askedFor}`]), note: null, signature: signature };
	}
	if ((Number(e.spentThisRun) || 0) >= MAX_ASKS_PER_RUN) {
		return { ask: false, reasons: reasons.concat([`cap:run:${Number(e.spentThisRun) || 0}`]), note: null, signature: signature };
	}
	return { ask: true, reasons: reasons, note: noteOf(parts), signature: signature };
}

/** The ask's words. Extension-authored and short: pi says a `custom_message` contributes no hooks, commands,
 *  skills or templates, so what is written here is all the run gets. */
function noteOf(parts) {
	return (
		"pibot finish check: this run is about to settle with the work it started left open.\n" +
		parts.map((p) => `- ${p}`).join("\n") +
		"\nEither answer what is open now, or say plainly in your final message what you left and why - the reader " +
		"reads that, a silent stop does not."
	);
}

module.exports = {
	CUSTOM_TYPE,
	HARNESS_PREFIX,
	MAX_ASKS_PER_RUN,
	MAX_ASKS_PER_REASON,
	TEST_PATTERNS,
	WRITE_TOOLS,
	changesNamedBy,
	decide,
	isSilence,
	noteOf,
	openRowsOf,
	signatureOf,
	testCommandOf,
};
