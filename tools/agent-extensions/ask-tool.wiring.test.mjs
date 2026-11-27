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
// "вопрос дошел криво, я не могу ответить на вопросы" on 2026-11-13 - several questions where one was asked.

const TOGGLED = [question({ multiSelect: true, options: [{ label: "The centre", description: "one place to read" }, { label: "An extension", description: "the asking side owns the shape" }, { label: "The archive", description: "it is already decided there" }] })];

function markRow(options, label) {
	const found = options.filter((o) => o.replace(/^[^ ]+ /, "") === label)[0];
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

test("the registered tool carries the warning the reader had to give twice", () => {
	const { registered } = glue();
	assert.equal(registered.name, "ask_user_question");
	assert.match(registered.description, /as a tap/, "the description must say the answer comes back as a tap");
	assert.match(registered.description, /never write a tool call out as text/, "the reader asked for the written-out call to stop");
	assert.match(registered.promptGuidelines.join(" "), /never write a tool call out as text/i);
	assert.match(registered.parameters.properties.questions.description, /2-4 options/);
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

// Row 2.2 of descriptions-name-what-they-replace: the description carries the calling form, because a
// question written as answer text is the call this tool exists to replace.
test("the question tool names the calling form it replaces (2.2)", () => {
	const { registered } = glue();
	assert.match(registered.description, /from inside the script as `tools\.ask_user_question\(\{/, "the description names the calling form for a run with no direct tool calls");
	assert.match(registered.description, /no dialog opens/, "and says what a question written as text fails to do");
});

test("the question description carries the two bounds that cost two calls (11)", () => {
	// Measured 2026-11-14: two ask_user_question calls in one session were refused for an option
	// description of 215 and one of 284 characters. The refusal itself is a good lesson - it names
	// the field, the length and the bound - but the number lived only in the parameter schema, which
	// is read after the questionnaire is composed. So both bounds belong in the description too.
	const { registered } = glue();
	const d = String(registered.description);
	assert.match(d, /over 60 characters/, "the label bound is in the description");
	assert.match(d, /over 200/, "and the description bound is: " + d.slice(-300));
	assert.match(d, /before anyone is asked|refuses the whole call/, "and it says the whole call is refused, not one question");
});

// The description check of openspec-tool-answers-narrowed-and-described, applied to the tool this file holds:
// what the tool answers, the form of calling it replaces, what each argument does, and what it does not answer
// and where that belongs - the four parts the outside guides ask a definition to carry.
test("the question tool's description carries the four parts (4.2)", () => {
	const d = String(glue({}).registered.description);
	assert.match(d, /Ask the reader one or more structured questions/, "what it does, in its own words");
	assert.match(d, /it is the tool for a decision[^\n]{0,260}not for a fact/, "when it should be used, and when a read is the tool instead");
	assert.match(d, /Never write the question into prose|written as answer text instead calls nothing/, "the calling form it replaces, and what that form fails to do");
	for (const name of ["multiSelect", "preview", "label", "options", "question"]) {
		assert.ok(d.includes(name), "the argument " + name + " is named in the text the agent reads");
	}
	const sentences = d.split(/(?<=[.!?])\s+/).length;
	assert.ok(sentences >= 4, "a definition of " + sentences + " sentences");
	console.log("DESCRIPTION LENGTH ask_user_question now=" + d.length + " (before this change: 1715)");
});
