// Holds the words of tools/agent-extensions/run-guard-core.js: which endings are silent, what gets
// injected, and what the reader is told when the guard stops. Nothing waits on a clock here; the attempt
// count is an argument, so the second and third settle are asserted directly.
//   node --test tools/agent-extensions/

const test = require("node:test");
const assert = require("node:assert/strict");
const core = require("./run-guard-core.js");

const ANSWER = "Готово: строки закрыты, счёт 1 из 10 снят инструментом.";
const HARNESS = "🏁 The run ended without writing an answer. What it thought and did is in the messages above; send your message again to get the answer.";
const WRITTEN_CALL = "Let me run that.\n\n<invoke name=\"bash\">\n<parameter name=\"command\">systemctl --user status pibot.service\n</invoke>";

test("an ordinary answer is not an ending, and nothing is ever injected for it", () => {
	assert.equal(core.reasonOf(ANSWER), "not-silent");
	const s = core.settle(0, ANSWER, ["bash"]);
	assert.equal(s.silent, false);
	assert.equal(s.inject, null);
	assert.equal(s.forReader, null);
});

test("the three silences are named apart", () => {
	assert.equal(core.reasonOf("   \n"), "empty");
	assert.equal(core.reasonOf(HARNESS), "harness-line");
	assert.equal(core.reasonOf(WRITTEN_CALL), "written-out-call");
});

test("the guard speaks once to fix the shape, then once to ask for prose, then stops", () => {
	const first = core.settle(0, HARNESS, ["bash", "codemode"]);
	assert.equal(first.inject, core.NUDGE_CORRECTIVE);
	assert.match(first.inject, /never as text/, first.inject);

	const second = core.settle(1, "", ["bash"]);
	assert.equal(second.inject, core.NUDGE_ANSWER_ONLY);
	assert.match(second.inject, /plain text right now/, second.inject);

	const third = core.settle(2, WRITTEN_CALL, ["bash", "codemode"]);
	assert.equal(third.inject, null, "a third silence gets no injection - the bound is data, not a wait");
	assert.equal(core.MAX_ATTEMPTS, 2);
});

test("what the reader is told at the end never asks him to resend", () => {
	const line = core.settle(2, HARNESS, ["bash", "codemode", "edit", "bash"]).forReader;
	assert.match(line, /stopped twice without writing an answer/, line);
	assert.match(line, /edit, bash/, "the last things it did are named, most recent last: " + line);
	assert.doesNotMatch(line, /again/i, "no sentence that reads as a request to resend: " + line);
	assert.doesNotMatch(line, /send/i, line);
	assert.match(core.readerLine([]), /reached for no tool/, core.readerLine([]));
});

test("the guard's prefix is the sentence pi writes, quoted whole", () => {
	assert.equal(core.HARNESS_PREFIX, "🏁 The run ended without writing an answer");
	assert.equal(core.reasonOf(HARNESS), "harness-line");
	assert.equal(core.reasonOf("🏁 a draft line the agent wrote itself"), "not-silent", "the emoji alone is not enough: the bridge matches the emoji prefix, the guard matches the sentence");
});
