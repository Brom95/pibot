// Holds the shape rules, the bounds and the answer wording of tools/agent-extensions/user-ask-core.js.
// Run: node --test tools/agent-extensions/
//
// Nothing here waits on a clock and nothing here reaches a dialog: the core is pure, and the walk over the reader's
// dialogs is held by user-ask.wiring.test.mjs.

"use strict";

const test = require("node:test");
const assert = require("node:assert/strict");
const core = require("./user-ask-core.js");

const LONG_LABEL = "x".repeat(61);
const LONG_DESCRIPTION = "d".repeat(201);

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

test("a well-formed questionnaire has nothing to refuse", () => {
	assert.deepEqual(core.questionsProblem([question()]), []);
	assert.deepEqual(core.questionsProblem([question(), question({ header: "" })]), []);
});

test("every bound is refused by name, with the place it failed", () => {
	const problems = core.questionsProblem([
		question({ header: "headers cannot be this long", options: [{ label: LONG_LABEL, description: LONG_DESCRIPTION }, { label: "", description: "" }, { label: "again", description: "x" }, { label: "AGAIN", description: "y" }] , multiSelect: "yes", preview: "p".repeat(1201) }),
	]);
	const all = problems.join("; ");
	assert.match(all, /question 1: header is 27 characters, the bound is 16/, all);
	assert.match(all, /question 1 option 1: label is 61 characters, the bound is 60/, all);
	assert.match(all, /question 1 option 1: description is 201 characters, the bound is 200/, all);
	assert.match(all, /question 1 option 2: label must be a non-empty string/, all);
	assert.match(all, /question 1 option 2: description must be a non-empty string/, all);
	assert.match(all, /question 1: options 3 and 4 carry the same label/, all);
	assert.match(all, /question 1: multiSelect must be true or absent/, all);
	assert.match(all, /preview is 1201 characters, the bound is 1200/, all);
});

test("a question with too few or too many options is refused, and so is a malformed list", () => {
	assert.match(core.questionsProblem([question({ options: [{ label: "only", description: "one" }] })]).join("; "), /offers 1 options, the tool asks 2 to 4/);
	assert.match(core.questionsProblem([]).join("; "), /questions holds 0 entries; the tool asks 1 to 4/);
	assert.match(core.questionsProblem("ask the reader somehow").join("; "), /questions must be a list of 1 to 4 questions/);
	assert.match(core.questionsProblem([null]).join("; "), /question 1 is not a question object/);
});

test("what the reader reads spells every choice, and what he taps stays short", () => {
	const q = question({ preview: "the long design note the reader may want" });
	const title = core.questionTitle(q);
	assert.match(title, /^\[Criterion\] Where must the completion criterion live\?/, title);
	for (const line of core.optionTexts(q)) assert.ok(title.includes(line), "the title lost a whole sentence: " + title);
	assert.ok(title.includes("the long design note"), "the title lost the preview");
	const options = core.selectOptions(q);
	assert.deepEqual(options, ["The centre", "An extension", core.OTHER_LABEL]);
	for (const option of options) assert.ok(core.chars(option) <= core.LIMITS.labelChars, "a control would hold a paragraph: " + option);
	assert.equal(core.isOther(core.OTHER_LABEL), true);
	assert.equal(core.isOther("The centre"), false);
});

test("a header the asking side left out carries no empty brackets", () => {
	const title = core.questionTitle(question({ header: "  " }));
	assert.equal(title.startsWith("Where"), true, title);
});

test("several choices become one yes/no per option, in the order given", () => {
	const plan = core.multiPlan(question({ multiSelect: true }));
	assert.equal(plan.length, 2);
	assert.deepEqual(plan.map((step) => step.label), ["The centre", "An extension"]);
	assert.match(plan[0].title, /\(1 of 2\)/, plan[0].title);
	assert.match(plan[1].title, /\(2 of 2\)/, plan[1].title);
	for (const step of plan) {
		assert.match(step.message, /Answer yes to take it, no to leave it out\./, step.message);
		assert.ok(step.message.includes(" - "), "the sentence of the option is missing: " + step.message);
	}
});

test("the answer names what the reader did, in words the agent can read", () => {
	const q = question();
	assert.equal(core.answerLine(1, 2, q, "The centre"), 'Question 1 of 2 [Criterion] Where must the completion criterion live?: the reader tapped "The centre"');
	assert.equal(core.typedLine(2, 2, q, "ask Koster").includes('his own words: "ask Koster"'), true);
	const many = core.multiAnswerLine(1, 1, question({ multiSelect: true }), ["The centre"], ["An extension"]);
	assert.match(many, /the reader chose 1: "The centre"; left out: "An extension"\./, many);
	const none = core.multiAnswerLine(1, 1, question({ multiSelect: true }), [], ["The centre", "An extension"]);
	assert.match(none, /chose none of 2; left out: "The centre", "An extension"\./, none);
	const all = core.multiAnswerLine(1, 1, question({ multiSelect: true }), ["The centre", "An extension"], []);
	assert.match(all, /chose 2: "The centre", "An extension"\./, all);
});

test("a refusal is one act of the reader, and what was not asked is named as not asked", () => {
	const questions = [question(), question({ question: "And the second one?" }), question({ question: "And the third?" })];
	assert.match(core.refusedLine(1, 3, questions[0]), /the reader refused this question\./);
	const rest = core.notAskedRest(questions, 1);
	assert.equal(rest.length, 2);
	assert.match(rest[0], /Question 2 of 3 \[Criterion\] And the second one\?: not asked after the reader refused\./, rest[0]);
	assert.deepEqual(core.notAskedRest(questions, 3), []);
});

test("an answer that never came is never written as the reader refusing", () => {
	const q = question();
	assert.match(core.stoppedLine(1, 2, q, "timed-out"), /the wait ran out/, core.stoppedLine(1, 2, q, "timed-out"));
	assert.match(core.stoppedLine(2, 2, q, "no-answer"), /closed without an answer/, core.stoppedLine(2, 2, q, "no-answer"));
	assert.match(core.stoppedLine(1, 2, q, "answered-none"), /typed nothing/, core.stoppedLine(1, 2, q, "answered-none"));
	assert.doesNotMatch(core.stoppedLine(1, 2, q, "timed-out"), /refused/, "a dead interface must not be blamed on the reader");
});
