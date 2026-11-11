// Holds tools/agent-extensions/run-guard.ts - the subscription and the injection, over a fake pi.
// The seam is pi's event bus: handlers are recorded and fired by hand, so nothing waits, nothing streams,
// and no run is real. The attempt bound is counted, not raced.
//   node --test tools/agent-extensions/

import test from "node:test";
import assert from "node:assert/strict";
import { observe, default as activate } from "./run-guard.ts";

function fakePi() {
	const handlers = {};
	return {
		handlers,
		on(event, fn) { (handlers[event] = handlers[event] || []).push(fn); },
		async fire(event, arg) { for (const fn of handlers[event] || []) await fn(arg, { isIdle: () => true }); },
	};
}

function host() {
	const sent = [];
	const logged = [];
	const pi = fakePi();
	activate(pi, { sendUserMessage: async (text) => { sent.push(text); }, log: (line) => logged.push(line) });
	return { pi, sent, logged };
}

function assistant(text) {
	return { message: { role: "assistant", content: [{ type: "text", text }] } };
}

const HARNESS = "🏁 The run ended without writing an answer. What it thought and did is in the messages above; send your message again to get the answer.";
const WRITTEN_CALL = "<invoke name=\"bash\"><parameter name=\"command\">journalctl --user -u pibot -n 5</parameter></invoke>";

test("an ordinary answer leaves the reader's message exactly as it was", async () => {
	const h = host();
	await h.pi.fire("agent_start", {});
	await h.pi.fire("message_end", assistant("Готово, коммит в дереве."));
	await h.pi.fire("agent_settled", {});
	assert.deepEqual(h.sent, [], "an answer that exists gets nothing added");
	assert.deepEqual(h.logged, []);
});

test("a written-out tool call is caught, and the correction goes back into the session once", async () => {
	const h = host();
	await h.pi.fire("agent_start", {});
	await h.pi.fire("tool_execution_end", { toolName: "bash" });
	await h.pi.fire("message_end", assistant("Сейчас посмотрю журнал.\n" + WRITTEN_CALL));
	await h.pi.fire("agent_settled", {});
	assert.equal(h.sent.length, 1, "one correction, not a loop");
	assert.match(h.sent[0], /never as text/, h.sent[0]);
	await h.pi.fire("agent_settled", {});
	assert.equal(h.sent.length, 2, "the second silence asks for prose");
	assert.match(h.sent[1], /plain text right now/, h.sent[1]);
	await h.pi.fire("agent_settled", {});
	assert.equal(h.sent.length, 2, "a third silence is not injected into");
	assert.match(h.logged[0], /stopped twice without writing an answer/, h.logged[0]);
});

test("the pi harness sentence is the second thing caught, and a new run resets the count", async () => {
	const h = host();
	await h.pi.fire("agent_start", {});
	await h.pi.fire("message_end", assistant(HARNESS));
	await h.pi.fire("agent_settled", {});
	assert.equal(h.sent.length, 1);
	await h.pi.fire("agent_start", {});
	await h.pi.fire("message_end", assistant(HARNESS));
	await h.pi.fire("agent_settled", {});
	assert.equal(h.sent.length, 2, "a new run gets its own two attempts, starting with the correction");
	assert.match(h.sent[1], /never as text/, h.sent[1]);
	await h.pi.fire("agent_settled", {});
	assert.match(h.sent[2], /plain text right now/, h.sent[2]);
});

test("an aborted run is left alone - the reader stopped it on purpose", async () => {
	const h = host();
	await h.pi.fire("agent_start", {});
	await h.pi.fire("message_end", assistant(""));
	await h.pi.fire("agent_settled", { aborted: true });
	assert.deepEqual(h.sent, []);
});

test("a host without an event bus is named, not guessed at", () => {
	const logged = [];
	activate({ registerTool: () => {} }, { log: (l) => logged.push(l), sendUserMessage: async () => {} });
	assert.equal(logged.length, 1);
	assert.match(logged[0], /cannot subscribe events/, logged[0]);
});

test("the guard registers no tools, so it cannot shadow anything the reader taps", () => {
	const names = [];
	activate({ on: () => {}, registerTool: (t) => names.push(t.name) }, { log: () => {} });
	assert.deepEqual(names, []);
});
