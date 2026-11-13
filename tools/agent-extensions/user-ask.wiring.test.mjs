// Holds tools/agent-extensions/user-ask.ts - the glue over pi's dialogs.
// The seam is pi's ui: a recording fake stands for the host, and every wait bound arrives as an
// argument, so a timeout here is a millisecond and never an hour. Nothing here opens a terminal.
//   node --test tools/agent-extensions/

import test from "node:test";
import assert from "node:assert/strict";
import { ask, makeDeps, default as activate } from "./user-ask.ts";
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

// A host that writes down every control it was shown and answers from a script.
function fakeHost(script) {
	const calls = [];
	return {
		calls,
		ctx: {
			mode: "rpc",
			ui: {
				select: async (title, options) => {
					calls.push({ kind: "select", title, options });
					return script && script.select !== undefined ? script.select : undefined;
				},
				confirm: async (title, detail) => {
					calls.push({ kind: "confirm", title, detail });
					return script && script.confirm !== undefined ? script.confirm : undefined;
				},
				input: async (title, placeholder) => {
					calls.push({ kind: "input", title, placeholder });
					return script && script.input !== undefined ? script.input : undefined;
				},
			},
		},
	};
}

function glue(overrides) {
	const deps = makeDeps(overrides || {});
	let registered = null;
	activate({ registerTool: (tool) => (registered = tool) }, overrides || {});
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

test("several choices become a yes/no per option - the shape the third-party tool got wrong", async () => {
	const host = fakeHost({ confirm: true, input: "" });
	const outcome = await ask(glue().deps, host.ctx, [question({ multiSelect: true })]);
	assert.equal(outcome.ok, true, outcome.detail);
	assert.deepEqual(host.calls.map((c) => c.kind), ["confirm", "confirm", "input"], "one yes/no per option, then his own words");
	assert.match(host.calls[0].title, /\(1 of 2\)/, host.calls[0].title);
	assert.match(host.calls[1].title, /\(2 of 2\)/, host.calls[1].title);
	assert.match(outcome.detail, /chose 2/, outcome.detail);
	assert.equal(host.calls.some((c) => c.kind === "select" && c.options.some((o) => /^\d/.test(o))), false, "the options were never numbered for him to type");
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
