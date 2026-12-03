"use strict";

// user-ask-core.js - the shape rules of ask_user_question, the question tool this repository ships for pi.
//
// The bounds and the answer wording live here so they are plain JavaScript under node --test; the walk over the
// reader's dialogs lives in user-ask.ts. The split is the same one workbench.ts and openspec-core.js use.
//
// Why the split between what the reader reads and what he taps is a rule and not a taste: the third-party provider of
// this tool name (measured 2026-11-09, @juicesharp/rpiv-ask-user-question 2.15.0) hands ui.select the whole line
// "N. label - description", which on the questions of the day ran to some 280 characters, and asks a multiSelect
// question as ui.input - a free-text numbers field. A control is not a paragraph and a text question has no choices,
// so the reader was left typing.

const LIMITS = {
	questionsMin: 1,
	questionsMax: 4,
	optionsMin: 2,
	optionsMax: 4,
	headerChars: 16,
	labelChars: 60,
	descriptionChars: 200,
	previewChars: 1200,
};

// The entry that hands the question back to the reader's own words. It is asked as a control, so the reader reaches
// free text by tapping, never by being shown a bare prompt.
const OTHER_LABEL = "Other (type an answer)";

// The marks a question that allows several answers puts in front of each of its options: the box he has kept and
// the box he left out. They are the state of one question rather than a different question, which is why the
// bridge that draws the question again in the chat compares the controls without them (design decision 2 of
// one-question-several-answers).
const MARK_ON = "\u2611 ";
const MARK_OFF = "\u2610 ";

// The control that turns the marks into an answer. Until he taps it, a tap on an option only moves a mark - which
// is the whole difference from the one-yes/no-per-option queue this replaces, where every option was a question
// of its own and the reader answered "я не могу ответить на вопросы" (2026-11-13).
const DONE_LABEL = "Done - send these";

// What the chat is told when he taps the done control with nothing kept. It belongs to the question's own prompt,
// so he reads it where the question is, and it never becomes part of the answer - he did not choose nothing, he
// tapped early.
const NOTHING_CHOSEN_NOTE = "Nothing is chosen yet - tap an option to keep it, type your own answer, or refuse.";

function chars(value) {
	return Array.from(String(value === undefined || value === null ? "" : value)).length;
}

function clean(value) {
	return String(value === undefined || value === null ? "" : value).replace(/\s+/g, " ").trim();
}

// keepLines keeps the line structure the asking side wrote: the ends are trimmed, spaces and tabs inside a
// line are folded, a run of more than one blank line is folded to one, carriage returns are dropped, and every
// line break survives. clean() folds those breaks too, which is right for what a reader taps - a control is one
// line - and wrong for what a reader reads: a question written in paragraphs arrived as one long line, and a
// preview written as markdown arrived as a block of nothing but spaces (measured 2026-12-03).
function keepLines(value) {
	const lines = String(value === undefined || value === null ? "" : value)
		.replace(/\r\n?/g, "\n")
		.split("\n")
		.map((line) => line.replace(/[\t\v\f ]+/g, " ").trim());
	return lines.join("\n").replace(/\n{3,}/g, "\n\n").replace(/^\n+|\n+$/g, "");
}

function headerPart(question) {
	const head = clean(question && question.header);
	return head === "" ? "" : "[" + head + "] ";
}

// The whole sentence of a choice, for the text the reader reads.
function optionTexts(question) {
	const list = Array.isArray(question && question.options) ? question.options : [];
	return list.map((option) => clean(option && option.label) + " - " + clean(option && option.description));
}

// What the reader reads: the question, every option spelled out, and the preview under it.
function questionTitle(question) {
	const lines = [headerPart(question) + keepLines(question.question)];
	const body = optionTexts(question);
	if (body.length > 0) lines.push("", ...body);
	const preview = keepLines(question.preview);
	if (preview !== "") lines.push("", preview);
	return lines.join("\n");
}

// What the reader taps: the short labels, in the order he was given, and the typed-answer entry last.
function selectOptions(question) {
	const list = Array.isArray(question && question.options) ? question.options : [];
	const labels = list.map((option) => clean(option.label));
	labels.push(OTHER_LABEL);
	return labels;
}

function isOther(label) {
	return clean(label) === OTHER_LABEL;
}

// Several answers in one question: one control per option carrying its mark, one done control, and the typed row
// last. The marks are the only thing that changes between the steps of one question, so the bridge can tell that
// the same question came back and draw it on the message it is already on.
function toggleOptions(question, chosen) {
	const kept = new Set((Array.isArray(chosen) ? chosen : []).map(clean));
	const list = Array.isArray(question && question.options) ? question.options : [];
	const labels = list.map((option) => (kept.has(clean(option.label)) ? MARK_ON : MARK_OFF) + clean(option.label));
	labels.push(DONE_LABEL);
	labels.push(OTHER_LABEL);
	return labels;
}

function isDone(label) {
	return clean(label) === DONE_LABEL;
}

// stripMark reads a control the way the question's own options are read: the mark he earned is not part of what
// the option is called.
function stripMark(label) {
	return clean(label).replace(/^[\u2610\u2611]\s*/, "");
}

// tappedChosen moves one mark and hands back what is kept, in the order the tool gave the options - not the order
// he tapped them in, which is his business and not the agent's. The done control and the typed row move nothing:
// they are the end of the question, not a choice inside it.
function tappedChosen(question, chosen, tapped) {
	const before = Array.isArray(chosen) ? chosen.map(clean).filter((x) => x !== "") : [];
	const bare = stripMark(tapped);
	const list = (Array.isArray(question && question.options) ? question.options : []).map((option) => clean(option.label));
	if (list.indexOf(bare) === -1) return before;
	const kept = new Set(before);
	if (kept.has(bare)) kept.delete(bare);
	else kept.add(bare);
	return list.filter((label) => label !== "" && kept.has(label));
}

// multiTitle is what he reads while the question is open: the question, where he stands, every option spelled
// out, and - only when he tapped done too early - why the question came back.
function multiTitle(question, chosen, note) {
	const kept = Array.isArray(chosen) ? chosen.filter((x) => clean(x) !== "").length : 0;
	const lines = [headerPart(question) + keepLines(question.question)];
	lines.push(kept === 0 ? "Choose any number of these, then tap \"" + DONE_LABEL + "\"." : kept + " chosen - tap an option to change it, then tap \"" + DONE_LABEL + "\".");
	const body = optionTexts(question);
	if (body.length > 0) lines.push("", ...body);
	const preview = keepLines(question.preview);
	if (preview !== "") lines.push("", preview);
	if (clean(note) !== "") lines.push("", clean(note));
	return lines.join("\n");
}

function askedAbout(position, total, question) {
	return "Question " + position + " of " + total + " " + headerPart(question) + clean(question.question);
}

function answerLine(position, total, question, chosen) {
	return askedAbout(position, total, question) + ": the reader tapped \"" + clean(chosen) + "\"";
}

function typedLine(position, total, question, typed) {
	// The words the reader typed are his own text, carried as he wrote them.
	return askedAbout(position, total, question) + ": the reader answered in his own words: \"" + keepLines(typed) + "\"";
}

function multiAnswerLine(position, total, question, chosen, declined) {
	const took = Array.isArray(chosen) ? chosen.map(clean).filter((x) => x !== "") : [];
	const left = Array.isArray(declined) ? declined.map(clean).filter((x) => x !== "") : [];
	const quoted = (list) => list.map((x) => "\"" + x + "\"").join(", ");
	if (took.length === 0) {
		return askedAbout(position, total, question) + ": the reader chose none of " + (took.length + left.length) + "; left out: " + quoted(left) + ".";
	}
	const head = askedAbout(position, total, question) + ": the reader chose " + took.length + ": " + quoted(took);
	return left.length === 0 ? head + "." : head + "; left out: " + quoted(left) + ".";
}

// How long a question waits before the tool gives up on it. By default it does not give up: a reader who
// stepped away answers when he comes back, and the question is still there for him. A bound is only armed
// when someone names one, and a wait that runs out must never leave the question open behind it - that is
// the shape the reader met on 2026-11-14, when his words at 05:48 went to a question the tool had abandoned
// at 02:35 and nothing moved (row 2.7).
function armsWait(boundMs) {
	return typeof boundMs === "number" && Number.isFinite(boundMs) && boundMs > 0;
}

// The answer that never arrived has its own wording: it is not the reader refusing, and an agent that
// reads "the reader refused" would ask him again instead of looking for a dead interface.
const STOP_REASONS = {
	"timed-out": "the answer never came - the wait ran out",
	"no-answer": "the interface closed without an answer",
	errored: "the interface refused the question",
	"answered-none": "the reader took none of the choices and typed nothing either",
};

function stoppedLine(position, total, question, reason) {
	const said = Object.prototype.hasOwnProperty.call(STOP_REASONS, reason) ? STOP_REASONS[reason] : "stopped without an answer (" + clean(reason) + ")";
	return askedAbout(position, total, question) + ": " + said + ".";
}

function refusedLine(position, total, question) {
	return askedAbout(position, total, question) + ": the reader refused this question.";
}

// A refusal is one act of the reader, not a per-question skip: what was not asked is named as not asked.
function notAskedRest(questions, fromIndex) {
	const total = Array.isArray(questions) ? questions.length : 0;
	const lines = [];
	for (let i = fromIndex; i < total; i += 1) {
		lines.push("Question " + (i + 1) + " of " + total + " " + headerPart(questions[i]) + clean(questions[i].question) + ": not asked after the reader refused.");
	}
	return lines;
}

// Refuse a malformed questionnaire before the reader is touched: a refusal costs the agent one call, a malformed
// question costs the reader one, and every problem is named so one call is enough to fix the shape.
function questionsProblem(questions) {
	if (!Array.isArray(questions)) {
		return ["questions must be a list of " + LIMITS.questionsMin + " to " + LIMITS.questionsMax + " questions"];
	}
	const problems = [];
	if (questions.length < LIMITS.questionsMin || questions.length > LIMITS.questionsMax) {
		problems.push("questions holds " + questions.length + " entries; the tool asks " + LIMITS.questionsMin + " to " + LIMITS.questionsMax);
	}
	questions.forEach((question, index) => {
		const where = "question " + (index + 1);
		if (!question || typeof question !== "object") {
			problems.push(where + " is not a question object");
			return;
		}
		if (clean(question.question) === "") problems.push(where + ": question must be a non-empty string");
		if (chars(question.header) > LIMITS.headerChars) problems.push(where + ": header is " + chars(question.header) + " characters, the bound is " + LIMITS.headerChars);
		if (question.multiSelect !== undefined && typeof question.multiSelect !== "boolean") problems.push(where + ": multiSelect must be true or absent");
		if (chars(question.preview) > LIMITS.previewChars) problems.push(where + ": preview is " + chars(question.preview) + " characters, the bound is " + LIMITS.previewChars);
		const options = Array.isArray(question.options) ? question.options : null;
		if (!options || options.length < LIMITS.optionsMin || options.length > LIMITS.optionsMax) {
			problems.push(where + ": offers " + (options ? options.length : 0) + " options, the tool asks " + LIMITS.optionsMin + " to " + LIMITS.optionsMax);
			return;
		}
		const seen = new Map();
		options.forEach((option, position) => {
			const at = where + " option " + (position + 1);
			if (!option || typeof option !== "object") {
				problems.push(at + " is not an option object");
				return;
			}
			const label = clean(option.label);
			if (label === "") problems.push(at + ": label must be a non-empty string");
			if (chars(option.label) > LIMITS.labelChars) problems.push(at + ": label is " + chars(option.label) + " characters, the bound is " + LIMITS.labelChars);
			if (clean(option.description) === "") problems.push(at + ": description must be a non-empty string");
			if (chars(option.description) > LIMITS.descriptionChars) problems.push(at + ": description is " + chars(option.description) + " characters, the bound is " + LIMITS.descriptionChars);
			if (label !== "") {
				const key = label.toLowerCase();
				if (seen.has(key)) problems.push(where + ": options " + seen.get(key) + " and " + (position + 1) + " carry the same label");
				else seen.set(key, position + 1);
			}
		});
	});
	return problems;
}

module.exports = {
	LIMITS,
	OTHER_LABEL,
	DONE_LABEL,
	NOTHING_CHOSEN_NOTE,
	MARK_ON,
	MARK_OFF,
	armsWait,
	chars,
	clean,
	keepLines,
	questionsProblem,
	questionTitle,
	selectOptions,
	optionTexts,
	isOther,
	toggleOptions,
	isDone,
	stripMark,
	tappedChosen,
	multiTitle,
	askedAbout,
	stoppedLine,
	answerLine,
	typedLine,
	multiAnswerLine,
	refusedLine,
	notAskedRest,
};
