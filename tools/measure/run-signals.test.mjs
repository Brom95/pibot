// What a finished run cost, read out of the record the harness wrote: the three things a run cannot see from
// inside itself - the context growing fat, the work breaking off before the answer, the same file opened again.
import test from "node:test";
import assert from "node:assert/strict";

import { describeSignals, outputBytes, signalsOf, stopMeansWaiting } from "./run-signals.mjs";

const at = (n) => `2026-11-12T0${n}:00:00.000Z`;
const json = (o) => JSON.stringify(o);
const callMessage = (n, parts, stopReason) => json({ type: "message", timestamp: at(n), message: { role: "assistant", content: parts, usage: { input: 1000, output: 20, totalTokens: 1020, reasoning: 5, cacheRead: 900 }, stopReason } });
const toolResult = (n, toolName, text, extra = {}) => json({ type: "message", timestamp: at(n), message: { role: "toolResult", toolCallId: `c${n}`, toolName, content: [{ type: "text", text }], isError: false, durationMs: 12, ...extra } });

const FIXTURE = [
	json({ type: "session", timestamp: at(1) }),
	callMessage(1, [{ type: "toolCall", id: "c1", name: "read", arguments: { path: "tools/measure/run-signals.mjs" } }], "toolUse"),
	toolResult(1, "read", "x".repeat(500)),
	callMessage(2, [{ type: "toolCall", id: "c2", name: "read", arguments: { path: "tools/measure/run-signals.mjs" } }], "toolUse"),
	toolResult(2, "read", "y".repeat(300), { isError: true, durationMs: 4200 }),
	json({ type: "compaction", timestamp: at(3), tokensBefore: 242000, firstKeptEntryId: "c2" }),
	callMessage(3, [{ type: "toolCall", id: "c3", name: "bash", arguments: { command: "node tools/measure/run-signals.mjs" } }], "toolUse"),
	toolResult(3, "bash", "z".repeat(100)),
	callMessage(4, [{ type: "text", text: "Done; the numbers are above." }], "stop"),
].join("\n");

test("a run's cost is counted from the record: tokens asked, times the context was compressed, the size it held", () => {
	const s = signalsOf(FIXTURE.split("\n"));
	assert.equal(s.asks, 3, "three tool calls were asked");
	assert.equal(s.compactions, 1, "the conversation was compressed once");
	assert.equal(s.tokensBeforeMax, 242000, "and the number printed is the size it held before the compression, not after");
	assert.deepEqual(s.tokens, { input: 4000, output: 80, total: 4080, reasoning: 20, cacheRead: 3600 }, "the usage the harness wrote per message is summed, not averaged");
});

test("a record that stops on a waiting message says the work broke off, and one that ends on text says it finished", () => {
	const finished = signalsOf(FIXTURE.split("\n"));
	assert.equal(finished.endedOn.waiting, false, "the last message stopped on its own words, so the run ended where it meant to");
	assert.equal(finished.endedOn.stopReason, "stop");

	const cutOff = signalsOf(FIXTURE.split("\n").slice(0, 2));
	assert.equal(cutOff.endedOn.waiting, true, "a tool asked with nothing after it: the record ends mid-work");
	assert.equal(cutOff.endedOn.role, "assistant");
	assert.equal(cutOff.endedOn.stopReason, "toolUse", "the harness's own word is kept, so the line can name what it stopped waiting for");

	const afterTool = signalsOf([...FIXTURE.split("\n").slice(0, 4), toolResult(9, "read", "tail")]);
	assert.equal(afterTool.endedOn.role, "toolResult", "a record whose last line is a tool's answer also stopped short of an answer");
});

test("the calls that failed and the call that took the longest are named, because that is where a run hurt", () => {
	const s = signalsOf(FIXTURE.split("\n"));
	assert.equal(s.errors.get("read"), 1, "one read came back as an error");
	assert.equal(s.errors.get("bash"), undefined, "the rest came back clean");
	assert.deepEqual(s.slowest, { ms: 4200, tool: "read" }, "the slowest single call is the one that failed slowly");
	const text = describeSignals(s).join("\n");
	assert.match(text, /1 failed read/);
	assert.match(text, /4\.2 s \(read\)/);
});

test("the same file opened twice is reported as the churn it is, and one file is not", () => {
	const s = signalsOf(FIXTURE.split("\n"));
	assert.equal(s.reads.get("tools/measure/run-signals.mjs"), 2);
	const text = describeSignals(s).join("\n");
	assert.match(text, /2x measure\/run-signals\.mjs/);
	assert.match(text, /1 file\(s\) read more than once/);
	assert.doesNotMatch(describeSignals(signalsOf([callMessage(1, [{ type: "toolCall", id: "c1", name: "read", arguments: { path: "a.go" } }], "toolUse")].join("\n").split("\n"))).join("\n"), /opened again/);
});

test("what filled the context is counted per tool, and a big single answer is named by size", () => {
	const s = signalsOf(FIXTURE.split("\n"));
	assert.equal(s.toolBytes.get("read"), 800, "two reads of 500 and 300 characters");
	assert.deepEqual({ ...s.largestTool, what: "" }, { bytes: 500, tool: "read", what: "" });
	const text = describeSignals(s).join("\n");
	assert.match(text, /what filled it: read 1k, bash 0k/);
	assert.match(text, /the largest single answer 0k from read/, "sizes under a kilobyte round down and say so, rather than disappearing");
});

test("the harness's own word for why a message stopped is read as waiting or as finished", () => {
	assert.equal(stopMeansWaiting("toolUse"), true);
	assert.equal(stopMeansWaiting("stop"), false);
	assert.equal(stopMeansWaiting("endTurn"), false);
	assert.equal(stopMeansWaiting(""), false);
});

test("the size of a tool's answer is the text it carries, not the JSON wrapped around it", () => {
	assert.equal(outputBytes("hello"), 5);
	assert.equal(outputBytes([{ type: "text", text: "abc" }, { type: "text", text: "de" }]), 5);
	assert.equal(outputBytes([{ type: "image", data: "AAAA" }]), 4);
	assert.equal(outputBytes(null), 0);
});
