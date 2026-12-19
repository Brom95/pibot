// Holds the question tool - the glue over pi's dialogs - as it stands inside the bridge unit,
// tools/agent-extensions/pibot-integration.ts (row 2.1 of bridge-tools-and-session-handoff took it out of the
// separate `user-ask` extension, so one unit claims one ask_user_question).
// The seam is pi's ui: a recording fake stands for the host, and every wait bound arrives as an
// argument, so a timeout here is a millisecond and never an hour. Nothing here opens a terminal.
//   node --test tools/agent-extensions/

import test from "node:test";
import assert from "node:assert/strict";
import { ask, makeDeps, default as activate } from "./pibot-integration.ts";
import core from "./user-ask-core.js";

function question(overrides) {
	return Object.assign(
		{
			question: "Where must the completion criterion live?",
			header: "Criterion",
			options: [
				{ label: "The centre", description: "one place to read, and the reader's own question answers it" },
				{ label: "An extension", description: "the asking side owns the shape, and every transport has to follow it" },
			],
		},
		overrides || {},
	);
}

const HANGING = { ui: { select: () => new Promise(() => {}), confirm: () => new Promise(() => {}), input: () => new Promise(() => {}) }, mode: "rpc" };

// A host that writes down every control it was shown and answers from a script. A script value may be an
// array, which is answered one entry per dialog - that is how a question the reader toggles is driven.
function fakeHost(script) {
	const calls = [];
	const next = (value) => {
		if (!Array.isArray(value)) return value;
		return value.length === 0 ? undefined : value.shift();
	};
	return {
		calls,
		ctx: {
			mode: "rpc",
			ui: {
				select: async (title, options) => {
					calls.push({ kind: "select", title, options });
					return script && script.select !== undefined ? next(script.select) : undefined;
				},
				confirm: async (title, detail) => {
					calls.push({ kind: "confirm", title, detail });
					return script && script.confirm !== undefined ? next(script.confirm) : undefined;
				},
				input: async (title, placeholder) => {
					calls.push({ kind: "input", title, placeholder });
					return script && script.input !== undefined ? next(script.input) : undefined;
				},
			},
		},
	};
}

// The bridge unit registers three tools, so the fake host keeps every one it is handed and the case takes the
// tool it asks about by name - the last registered object is the journal tool, and a test that read it as the
// question tool would be measuring the wrong tool.
function glue(overrides) {
	const deps = makeDeps(overrides || {});
	const built = [];
	activate({ registerTool: (tool) => built.push(tool) }, overrides || {});
	const registered = built.find((tool) => String(tool.name) === "ask_user_question");
	assert.ok(registered, "the bridge unit registers no ask_user_question tool: " + built.map((tool) => String(tool.name)).join(", "));
	return { registered, deps };
}

test("a single choice is one control, and the typed row sits inside it", async () => {
	const host = fakeHost({ select: "The centre" });
	const outcome = await ask(glue().deps, host.ctx, [question()]);
	assert.equal(outcome.ok, true, outcome.detail);
	assert.deepEqual(host.calls.map((c) => c.kind), ["select"], "one question, one control");
	assert.deepEqual(host.calls[0].options, ["The centre", "An extension", core.OTHER_LABEL]);
	assert.match(outcome.detail, /the reader tapped "The centre"/, outcome.detail);
});

test("the typed row opens a text box, and his words are what comes back", async () => {
	const host = fakeHost({ select: core.OTHER_LABEL, input: "in the daemon, where the run lives" });
	const outcome = await ask(glue().deps, host.ctx, [question()]);
	assert.equal(outcome.ok, true, outcome.detail);
	assert.equal(host.calls[1].kind, "input", "the typed row must be a text box, not a second list");
	assert.match(outcome.detail, /his own words: "in the daemon, where the run lives"/, outcome.detail);
});

test("a typed row answered with nothing is his refusal, not a dead interface", async () => {
	const host = fakeHost({ select: core.OTHER_LABEL, input: "   " });
	const outcome = await ask(glue().deps, host.ctx, [question()]);
	assert.equal(outcome.ok, true, outcome.detail);
	assert.match(outcome.detail, /refused this question/, outcome.detail);
});

// --- a question that allows several answers is one question the reader toggles (change
// one-question-several-answers, rows 2.1-2.6). The yes/no queue this replaces is what the reader answered with
// "the question arrived crooked, I cannot answer the questions" on 2026-11-13 - several questions where one was asked.

const TOGGLED = [question({ multiSelect: true, options: [{ label: "The centre", description: "one place to read" }, { label: "An extension", description: "the asking side owns the shape" }, { label: "The archive", description: "it is already decided there" }] })];

function markRow(options, label) {
	const found = options.find((o) => o.replace(/^[^ ]+ /, "") === label);
	return found === undefined ? "" : found;
}

test("a question that allows several answers is one question, asked once per tap (2.1)", async () => {
	const host = fakeHost({ select: ["\u2610 The centre", core.DONE_LABEL] });
	const outcome = await ask(glue().deps, host.ctx, TOGGLED);
	assert.equal(outcome.ok, true, outcome.detail);
	assert.deepEqual(host.calls.map((c) => c.kind), ["select", "select"], "a question, a tap, the same question again, the done tap - never a new question per option: " + JSON.stringify(host.calls.map((c) => c.kind)));
	assert.deepEqual(host.calls[0].options, ["\u2610 The centre", "\u2610 An extension", "\u2610 The archive", core.DONE_LABEL, core.OTHER_LABEL], "one control per option carrying its mark, the done control, the typed row last");
	assert.equal(markRow(host.calls[1].options, "The centre"), "\u2611 The centre", "the mark he earned is on the control when the question comes back");
	assert.equal(markRow(host.calls[1].options, "An extension"), "\u2610 An extension", "and the marks he did not earn stayed off");
	assert.match(outcome.detail, /chose 1: "The centre"/, outcome.detail);
});

test("a tap on an already marked option clears it, and no answer comes from a tap (2.2)", async () => {
	const host = fakeHost({ select: ["\u2610 The centre", "\u2611 The centre", "\u2610 The centre", core.DONE_LABEL] });
	const outcome = await ask(glue().deps, host.ctx, TOGGLED);
	assert.equal(outcome.ok, true, outcome.detail);
	assert.equal(host.calls.length, 4, "four dialogs asked, and only the last of them ended the question: " + host.calls.length);
	assert.equal(markRow(host.calls[2].options, "The centre"), "\u2610 The centre", "the second tap took the mark off again");
	assert.match(outcome.detail, /chose 1: "The centre"/, "the first tap, the third tap: two taps, one mark: " + outcome.detail);
	assert.equal(outcome.lines.length, 1, "a tap on an option is never an answer by itself: " + outcome.detail);
	assert.doesNotMatch(outcome.detail, /the reader tapped/, "no option tap is written to the agent as a choice of its own");
});

test("the done control answers with what he chose, in the order the tool gave (2.3)", async () => {
	const host = fakeHost({ select: ["\u2610 The archive", "\u2610 The centre", core.DONE_LABEL] });
	const outcome = await ask(glue().deps, host.ctx, TOGGLED);
	assert.equal(outcome.ok, true, outcome.detail);
	assert.match(outcome.detail, /chose 2: "The centre", "The archive"/, "the tool's order, not the order of his taps: " + outcome.detail);
	assert.doesNotMatch(outcome.detail, /\u2611|\u2610/, "the marks never travel to the agent: " + outcome.detail);
});

test("the done control with nothing chosen keeps the question open and says so (2.4)", async () => {
	const host = fakeHost({ select: [core.DONE_LABEL, "\u2610 The centre", core.DONE_LABEL] });
	const outcome = await ask(glue().deps, host.ctx, TOGGLED);
	assert.equal(outcome.ok, true, outcome.detail);
	assert.equal(host.calls.length, 3, "early done keeps the question open, so a third dialog is asked: " + host.calls.length);
	assert.match(host.calls[1].title, /nothing is chosen yet/i, "the chat is told what happened: " + host.calls[1].title);
	assert.match(outcome.detail, /chose 1: "The centre"/, outcome.detail);
});

test("a typed answer ends a question that allows several answers, marks and all (2.5)", async () => {
	const host = fakeHost({ select: ["\u2610 The centre", core.OTHER_LABEL], input: "in the daemon, where the run lives" });
	const outcome = await ask(glue().deps, host.ctx, TOGGLED);
	assert.equal(outcome.ok, true, outcome.detail);
	assert.equal(host.calls[2].kind, "input", "the typed row is a text box, as it is for any other question");
	assert.match(outcome.detail, /his own words: "in the daemon, where the run lives"/, outcome.detail);
	assert.doesNotMatch(outcome.detail, /The centre/, "the marks he had left are not added to his own words: " + outcome.detail);
});

test("a question that allows several answers is refused as one question (2.5)", async () => {
	const host = fakeHost({ select: ["\u2610 The centre", undefined] });
	const outcome = await ask(glue().deps, host.ctx, TOGGLED);
	assert.equal(outcome.ok, false, "a question nobody answered is not an answer");
	assert.match(outcome.detail, /closed without an answer|refused/, outcome.detail);
	assert.doesNotMatch(outcome.detail, /chose \d/, "no list of marks is sent as an answer: " + outcome.detail);
});

test("a question that allows one answer grows neither marks nor a done control (2.6)", async () => {
	const host = fakeHost({ select: "The centre" });
	const outcome = await ask(glue().deps, host.ctx, [question()]);
	assert.equal(outcome.ok, true, outcome.detail);
	assert.deepEqual(host.calls[0].options, ["The centre", "An extension", core.OTHER_LABEL], "the single-answer controls are exactly what they were: " + JSON.stringify(host.calls[0].options));
	assert.equal(host.calls.length, 1, "one dialog, one answer");
});

test("no interface attached is said plainly instead of asking nobody in silence", async () => {
	const outcome = await ask(glue().deps, { mode: "rpc" }, [question(), question({ header: "Shape" })]);
	assert.equal(outcome.ok, false);
	assert.match(outcome.detail, /nobody was asked - 0 of 2 questions/, outcome.detail);
});

test("an answer that never comes is given up on at the bound, not held for an hour", async () => {
	const outcome = await ask(makeDeps({ boundMs: () => 1 }), HANGING, [question()]);
	assert.equal(outcome.ok, false);
	assert.match(outcome.detail, /the wait ran out/, outcome.detail);
});

// Row 2.7: the harm was a question that outlived the wait for it. The cure starts where the wait is:
// by default no bound is named, so nobody gives up on a reader who stepped away.
test("a question he has not answered stays open instead of dying at a bound nobody named (2.7)", async () => {
	const waiting = ask(makeDeps(), HANGING, [question()]);
	const seen = await Promise.race([waiting.then(() => "settled"), new Promise((done) => setTimeout(() => done("waiting"), 25))]);
	assert.equal(seen, "waiting", "the default wait arms no timer: the question is still open when he comes back");
});

test("typed words answer a question that allows several answers, and his marks are not added (2.x)", async () => {
	const host = fakeHost({ select: [core.MARK_OFF + "The centre", "not in either place, in the rules"] });
	const outcome = await ask(makeDeps(), host.ctx, [question({ multiSelect: true })]);
	assert.equal(outcome.ok, true, outcome.detail);
	assert.match(outcome.detail, /the reader answered in his own words: "not in either place, in the rules"/, outcome.detail);
	assert.doesNotMatch(outcome.detail, /the reader chose/, "the marks he left behind are not added to his words: " + outcome.detail);
	assert.equal(host.calls.length, 2, "one tap moved a mark, his words closed the question: " + host.calls.map((c) => c.kind).join(","));
});

test("a caller who aborts is not left waiting on a dialog nobody will answer", async () => {
	const controller = new AbortController();
	setTimeout(() => controller.abort(), 1);
	const outcome = await ask(makeDeps(), HANGING, [question()], controller.signal);
	assert.equal(outcome.ok, false);
	assert.match(outcome.detail, /closed without an answer/, outcome.detail);
});

test("the questions the refusal stopped are named as not asked", async () => {
	const host = fakeHost({ select: undefined });
	const outcome = await ask(glue().deps, host.ctx, [question(), question({ header: "Shape" })]);
	assert.equal(outcome.ok, false);
	assert.match(outcome.detail, /Question 1 of 2/, outcome.detail);
	assert.match(outcome.detail, /Question 2 of 2 .*not asked after the reader refused/, outcome.detail);
});

test("a malformed questionnaire is refused before a single control is shown", async () => {
	const host = fakeHost({ select: "x" });
	const outcome = await ask(glue().deps, host.ctx, [question({ header: "a header far too long for a control" })]);
	assert.equal(outcome.ok, false);
	assert.match(outcome.detail, /refused the questionnaire/, outcome.detail);
	assert.match(outcome.detail, /header is \d+ characters, the bound is 16/, outcome.detail);
	assert.equal(host.calls.length, 0, "a refused question must not tap the reader");
});

// What the description says is product prose a run reads, not a sentence a test patrols. The name the asking
// side calls and the shape pi's validator accepts are presences the machine has to keep, so those are what is
// asserted here.
test("the question tool is registered under the name the asking side calls", () => {
	assert.equal(glue().registered.name, "ask_user_question");
});

test("the schema speaks JSON Schema in its own case, or pi refuses a well-formed call", () => {
	const p = glue().registered.parameters;
	assert.equal(p.type, "object", "a capital \"Object\" is what made pi answer: root: expected Object, got object");
	assert.equal(p.properties.questions.type, "array");
	assert.deepEqual([p.properties.questions.minItems, p.properties.questions.maxItems], [1, 4]);
	assert.equal(p.properties.questions.items.type, "object");
	assert.deepEqual(p.properties.questions.items.required, ["question", "options"]);
	const options = p.properties.questions.items.properties.options;
	assert.equal(options.type, "array");
	assert.deepEqual([options.minItems, options.maxItems], [2, 4]);
	assert.deepEqual(options.items.required, ["label", "description"]);
	assert.equal(options.items.properties.preview.type, "string");
});

test("the answer comes back in the shape pi expects: content plus details", async () => {
	const host = fakeHost({ select: "The centre" });
	const { registered } = glue();
	const result = await registered.execute("id-1", { questions: [question()] }, undefined, undefined, host.ctx);
	assert.equal(result.content[0].type, "text");
	assert.equal(result.details.ok, true);
	assert.equal(result.details.questions, 1);
	assert.match(result.details.previews, /no side pane/, "over RPC a preview panel cannot be rendered, and the agent is told so");
});


// --- the answer the reader typed comes back as he typed it (the-ask-tool-refuses-only-what-the-transport-cannot-carry,
// rows 4.1-4.2). The text box is pi's own ctx.ui.input, and its editor keeps the Enter key for a new line rather
// than sending, so a multi-line answer arrives in one piece and the record carries it whole.
test("a typed answer reaches the run with every line he typed, in order (transport row 4.2)", async () => {
	const typed = [
		"in the daemon, where the run lives",
		"the row on top of it is the measurement",
		"not the note the agent wrote afterwards",
	];
	const host = fakeHost({ select: core.OTHER_LABEL, input: typed.join("\n") });
	const outcome = await ask(glue().deps, host.ctx, [question()]);
	assert.equal(outcome.ok, true, outcome.detail);
	// One dialog asked for words - a multi-line answer must not be split across two of them.
	assert.deepEqual(host.calls.map((c) => c.kind), ["select", "input"], "one text box for a multi-line answer: " + JSON.stringify(host.calls.map((c) => c.kind)));
	for (const line of typed) assert.ok(outcome.detail.includes(line), "his line is missing from the record: " + line + " || " + outcome.detail);
	// A short answer reads exactly as it did before this change.
	const plain = fakeHost({ select: core.OTHER_LABEL, input: "in the daemon, where the run lives" });
	const before = await ask(glue().deps, plain.ctx, [question()]);
	assert.match(before.detail, /his own words: "in the daemon, where the run lives"/, before.detail);
	// The whole answer sits inside one pair of quotes, in the order he typed it.
	assert.ok(outcome.detail.includes("his own words: \"" + typed.join("\n") + "\""), "the whole typed answer, quoted once: " + outcome.detail);
	// The question named on that line stays the compact line askedAbout writes.
	assert.match(outcome.detail.split("\n")[0], /^Question 1 of 1 \[Criterion\] Where must the completion criterion live\?: the reader answered in his own words: "in the daemon, where the run lives$/, outcome.detail);
});

test("a typed answer decides a toggled question over any press he could have made (transport row 4.2)", async () => {
	const typed = ["both of them, but the centre first", "the extension only as a fallback"];
	const host = fakeHost({ select: ["\u2610 The centre", core.OTHER_LABEL], input: typed.join("\n") });
	const outcome = await ask(glue().deps, host.ctx, TOGGLED);
	assert.equal(outcome.ok, true, outcome.detail);
	// The first select is his tap on a mark, the second his tap on the typed row, then the text box - and
	// nothing after it: his words closed the question, the way a press never would have.
	assert.deepEqual(host.calls.map((c) => c.kind), ["select", "select", "input"], "the typed answer closed the question, so no dialog was asked after it: " + JSON.stringify(host.calls.map((c) => c.kind)));
	for (const line of typed) assert.ok(outcome.detail.includes(line), "his line is missing from the record: " + line + " || " + outcome.detail);
	assert.doesNotMatch(outcome.detail, /chose/, "the mark he left behind is not written as part of the answer: " + outcome.detail);
	assert.equal(outcome.lines.length, 1, "one question, one answer: " + outcome.detail);
});

test("a multi-line typed answer is one answer, and the rest of the questionnaire is still asked (transport row 4.2)", async () => {
	const typed = ["a two-line answer to the first question", "and the second line is not a new question"];
	const host = fakeHost({ select: [core.OTHER_LABEL, "An extension"], input: typed.join("\n") });
	const outcome = await ask(glue().deps, host.ctx, [question(), question({ header: "Gate", question: "Which gate says the step is done?" })]);
	assert.equal(outcome.ok, true, outcome.detail);
	assert.equal(outcome.lines.length, 2, "two questions asked, two answers written: " + outcome.detail);
	assert.match(outcome.detail, /1 of 2/, outcome.detail);
	for (const line of typed) assert.ok(outcome.detail.includes(line), "his line is missing from the record: " + line + " || " + outcome.detail);
	assert.match(outcome.detail, /the reader tapped "An extension"/, "the second question was asked as usual: " + outcome.detail);
});
// --- the answer says the shape it arrives in (the-ask-tool-refuses-only-what-the-transport-cannot-carry, row 7).
// Measured 2026-12-03: the reader tapped an option, the daemon wrote the tap down as resolved, the call returned
// its line, and the script that asked read answer / label / decision fields out of that text, found none, and
// reported an empty answer over a question the reader had already answered. The line is what carries the answer,
// so the tool names its shape and these cases keep the line standing.
test("what the asking side is handed is the answer line itself, and no field carries it (row 7.2)", async () => {
	const host = fakeHost({ select: "The centre" });
	const { registered } = glue();
	const result = await registered.execute("id-7a", { questions: [question()] }, undefined, undefined, host.ctx);
	const text = result.content[0].text;
	assert.equal(typeof text, "string", "the answer travels as text: " + JSON.stringify(result.content));
	assert.equal(
		text,
		'Question 1 of 1 [Criterion] Where must the completion criterion live?: the reader tapped "The centre"',
		text,
	);
	assert.equal(result.details.answer, undefined, "no details field carries the answer: " + JSON.stringify(result.details));
	assert.equal(result.details.answered, 1, "details counts the answers and does not carry them: " + JSON.stringify(result.details));
});

test("a typed answer reaches the asking side inside the same line shape (row 7.2)", async () => {
	const host = fakeHost({ select: core.OTHER_LABEL, input: "in the daemon, where the run lives" });
	const { registered } = glue();
	const result = await registered.execute("id-7c", { questions: [question()] }, undefined, undefined, host.ctx);
	assert.ok(
		result.content[0].text.endsWith('the reader answered in his own words: "in the daemon, where the run lives"'),
		result.content[0].text,
	);
});

test("a question that got nothing reaches the asking side as the line that names why (row 7.2)", async () => {
	const { registered } = glue({ boundMs: () => 1 });
	const result = await registered.execute("id-7b", { questions: [question()] }, undefined, undefined, HANGING);
	assert.ok(result.content[0].text.endsWith(": the answer never came - the wait ran out."), result.content[0].text);
	assert.equal(result.details.ok, false, JSON.stringify(result.details));
});

test("the tool's own text names the shape the answer arrives in (row 7.1)", () => {
	const { registered } = glue();
	const guidelines = (registered.promptGuidelines || []).join("\n");
	assert.ok(guidelines.includes("arrives as text, not as fields"), guidelines);
	assert.ok(guidelines.includes("the label he tapped or in the words he typed"), guidelines);
	assert.ok(guidelines.includes("a question that got nothing names why"), guidelines);
	// The added line lives in the guidelines, so the description stays under the bound this surface holds (1900).
	assert.ok(String(registered.description).length <= 1900, String(registered.description).length);
});
