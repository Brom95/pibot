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

test("the length of a question is not the tool's to refuse: the chat shows it whole (2026-12-03)", () => {
	// The 600-character bound was measured 2026-11-09 into LIMITS and named in no spec, no parameter
	// description and no test. A question this long is drawn by the bridge as one message today.
	const built = "The card the reader reads is composed twice: once by the tool that asks, once by the bridge that draws it. ".repeat(20);
	const longQuestion = Array.from(built).slice(0, 1500).join("");
	assert.equal(core.chars(longQuestion), 1500, "the question this case asks is 1500 characters");
	const four = [
		{ label: "The bridge", description: "the transport own ceiling is read where the card is composed" },
		{ label: "The tool", description: "the asking side is told the length before anyone is asked" },
		{ label: "No bound", description: "a question the chat can show is never refused for its length" },
		{ label: "Both sides", description: "the tool keeps its bounds, the bridge measures the card" },
	];
	assert.deepEqual(core.questionsProblem([question({ question: longQuestion, options: four })]), []);
	// The four bounds that remain are still refused by name, each with the length that went over.
	assert.match(core.questionsProblem([question({ header: "h".repeat(17) })]).join("; "), /header is 17 characters, the bound is 16/);
	assert.match(core.questionsProblem([question({ options: [{ label: LONG_LABEL, description: "short" }, { label: "second", description: "also short" }] })]).join("; "), /option 1: label is 61 characters, the bound is 60/);
	assert.match(core.questionsProblem([question({ options: [{ label: "first", description: "short" }, { label: "second", description: LONG_DESCRIPTION }] })]).join("; "), /option 2: description is 201 characters, the bound is 200/);
	assert.match(core.questionsProblem([question({ preview: "p".repeat(1201) })]).join("; "), /preview is 1201 characters, the bound is 1200/);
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

// --- the shape of a question that allows several answers (change one-question-several-answers, rows 2.1-2.4):
// one control per option carrying its mark, one done control, and the marks kept between taps. The yes/no queue
// this replaces is the shape the reader answered with "я не могу ответить на вопросы" on 2026-11-13.

test("a question that allows several answers carries a mark on every option and one done control (2.1)", () => {
	const q = question({ multiSelect: true });
	assert.deepEqual(core.toggleOptions(q, []), ["\u2610 The centre", "\u2610 An extension", core.DONE_LABEL, core.OTHER_LABEL]);
	assert.deepEqual(core.toggleOptions(q, ["An extension"]), ["\u2610 The centre", "\u2611 An extension", core.DONE_LABEL, core.OTHER_LABEL]);
	for (const option of core.toggleOptions(q, [])) assert.ok(core.chars(option) <= core.LIMITS.labelChars + 2, "a control would hold a paragraph: " + option);
	assert.equal(core.isDone(core.DONE_LABEL), true);
	assert.equal(core.isDone("The centre"), false);
	assert.equal(core.isOther(core.OTHER_LABEL), true, "the typed row is still recognized under its own name");
	assert.equal(core.stripMark("\u2611 An extension"), "An extension");
	assert.equal(core.stripMark(core.DONE_LABEL), core.DONE_LABEL);
});

test("a tap moves one mark, and the chosen list keeps the order the tool gave (2.2, 2.3)", () => {
	const q = question({ multiSelect: true, options: [{ label: "The centre", description: "one place" }, { label: "An extension", description: "the shape" }, { label: "The archive", description: "already decided" }] });
	assert.deepEqual(core.tappedChosen(q, [], "\u2610 An extension"), ["An extension"]);
	assert.deepEqual(core.tappedChosen(q, ["An extension"], "\u2611 An extension"), [], "a tap on a marked option takes it back out");
	assert.deepEqual(core.tappedChosen(q, ["The archive"], "\u2610 The centre"), ["The centre", "The archive"], "the tool's order, not the order of his taps");
	assert.deepEqual(core.tappedChosen(q, ["The centre"], core.DONE_LABEL), ["The centre"], "the done control moves no mark");
	assert.deepEqual(core.tappedChosen(q, ["The centre"], core.OTHER_LABEL), ["The centre"], "the typed row moves no mark");
});

test("the prompt of a toggled question says where he stands (2.4)", () => {
	const q = question({ multiSelect: true });
	assert.match(core.multiTitle(q, []), /choose any number/i, core.multiTitle(q, []));
	assert.match(core.multiTitle(q, ["The centre"]), /1 chosen/, core.multiTitle(q, ["The centre"]));
	assert.match(core.multiTitle(q, ["The centre", "An extension"]), /2 chosen/, core.multiTitle(q, ["The centre", "An extension"]));
	assert.match(core.multiTitle(q, [], core.NOTHING_CHOSEN_NOTE), /nothing is chosen yet/i, core.multiTitle(q, [], core.NOTHING_CHOSEN_NOTE));
	assert.doesNotMatch(core.multiTitle(q, ["The centre"]), /nothing is chosen yet/);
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

// The bound of a wait is a thing someone has to name. Nothing names one today, and a timer that fires
// without being named is what left a question open with nobody waiting behind it (row 2.7).
test("a wait is armed only when someone names a bound (2.7)", () => {
	assert.equal(core.armsWait(Infinity), false, "the default: no bound named, no timer armed");
	assert.equal(core.armsWait(3600000), true, "a bound someone named is kept");
	assert.equal(core.armsWait(0), false, "a bound of nothing waits for nothing");
	assert.equal(core.armsWait(undefined), false);
	assert.equal(core.armsWait("60000"), false, "a number in a string arms nothing");
});

test("an answer that never came is never written as the reader refusing", () => {
	const q = question();
	assert.match(core.stoppedLine(1, 2, q, "timed-out"), /the wait ran out/, core.stoppedLine(1, 2, q, "timed-out"));
	assert.match(core.stoppedLine(2, 2, q, "no-answer"), /closed without an answer/, core.stoppedLine(2, 2, q, "no-answer"));
	assert.match(core.stoppedLine(1, 2, q, "answered-none"), /typed nothing/, core.stoppedLine(1, 2, q, "answered-none"));
	assert.doesNotMatch(core.stoppedLine(1, 2, q, "timed-out"), /refused/, "a dead interface must not be blamed on the reader");
});

// --- the card the reader reads keeps the lines the asking side wrote, and so does the answer he typed himself
// (the-ask-tool-refuses-only-what-the-transport-cannot-carry, rows 3.1-3.2 and 4.1-4.2). keepLines folds what is
// inside a line - runs of spaces and tabs, blank lines he left between paragraphs, carriage returns - and keeps
// every break; clean stays where a control is written, because a control is one line by shape.

const PARAGRAPHS = "Where must the criterion live?\n\nThe centre holds the rules today.\n\nAn extension would own the shape.";

test("a question written in paragraphs reaches the reader as paragraphs (transport row 3.2)", () => {
	const card = core.questionTitle(question({ question: PARAGRAPHS }));
	const lines = card.split("\n");
	assert.equal(lines[0], "[Criterion] Where must the criterion live?", card);
	assert.equal(lines[2], "The centre holds the rules today.", card);
	assert.equal(lines[4], "An extension would own the shape.", card);
	for (const line of core.optionTexts(question())) {
		assert.ok(lines.includes(line), "every option still begins on its own line: " + line + " || " + card);
		assert.equal(line.includes("\n"), false, "an option line is one line: " + line);
	}
});

test("a preview written as blocks arrives as blocks (transport row 3.2)", () => {
	const preview = "```ts\nlet a = 1;\n\nlet b = 2;\n```\n\nthe shape, in code";
	const card = core.questionTitle(question({ preview }));
	assert.ok(card.includes("\nlet a = 1;\n\nlet b = 2;\n"), card);
	assert.ok(card.endsWith("\n\nthe shape, in code"), card);
	// the same words in a toggled question keep the same blocks
	assert.ok(core.multiTitle(question({ multiSelect: true, preview }), []).endsWith("\n\nthe shape, in code"), core.multiTitle(question({ multiSelect: true, preview }), []));
});

test("what he taps is still one line, whatever the asking side put inside the label (transport row 3.2)", () => {
	const q = question({ options: [{ label: "Archive\nit", description: "the change is\nfiled" }] });
	assert.equal(core.selectOptions(q)[0], "Archive it", JSON.stringify(core.selectOptions(q)));
	assert.equal(core.optionTexts(q)[0], "Archive it - the change is filed", JSON.stringify(core.optionTexts(q)));
	assert.equal(core.toggleOptions(q, ["Archive it"])[0], "\u2611 Archive it", JSON.stringify(core.toggleOptions(q, ["Archive it"])));
});

test("spaces, tabs, blank runs and carriage returns are folded inside the card, its breaks kept (transport row 3.1)", () => {
	const card = core.questionTitle(question({ question: "First  line.\t\tSecond part.\r\n\n\n\nFourth block.\n" }));
	assert.ok(card.includes("First line. Second part."), card);
	assert.equal(card.includes("\r"), false, card);
	assert.equal(card.includes("\n\n\n"), false, "no run of three blank lines reaches the chat: " + JSON.stringify(card));
	const lines = card.split("\n");
	assert.equal(lines[0], "[Criterion] First line. Second part.", card);
	assert.equal(lines[2], "Fourth block.", card);
});

test("the answer the reader typed keeps his line breaks; a one-line answer is written as it always was (transport rows 4.1-4.2)", () => {
	const typed = core.typedLine(1, 1, question(), "in the daemon, where the run lives\nand the row on top of it is the measurement");
	assert.ok(typed.includes("his own words: \"in the daemon, where the run lives\nand the row on top of it is the measurement\""), typed);
	// The record names the question on one compact line, whatever the answer carries.
	assert.equal(typed.split("\n")[0].endsWith("his own words: \"in the daemon, where the run lives"), true, typed);
	assert.equal(
		core.typedLine(2, 2, question(), "ask Koster"),
		"Question 2 of 2 [Criterion] Where must the completion criterion live?: the reader answered in his own words: \"ask Koster\"",
		"a short answer is unchanged",
	);
	// Blank lines he left inside his own answer are folded to one gap; his words keep their order.
	assert.ok(core.typedLine(1, 1, question(), "one\n\n\n\ntwo").endsWith("\"one\n\ntwo\""), core.typedLine(1, 1, question(), "one\n\n\n\ntwo"));
	// The question named on the line stays compact even when the asking side wrote it in paragraphs.
	const long = core.typedLine(1, 1, question({ question: PARAGRAPHS }), "the centre");
	assert.equal(long.split("\n")[0], "Question 1 of 1 [Criterion] Where must the criterion live? The centre holds the rules today. An extension would own the shape.: the reader answered in his own words: \"the centre\"", long);
});
