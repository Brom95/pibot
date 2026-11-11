// Holds artifact-hints.ts - the subscription, the patch it returns, and everything it leaves alone.
// A fake pi records the handler and fires it by hand, so no run is real, nothing streams and no model waits.
//   node --test tools/agent-extensions/

import test from "node:test";
import assert from "node:assert/strict";
import { default as activate, hintFor } from "./artifact-hints.ts";

function fakePi() {
	const handlers = {};
	return {
		handlers,
		on(event, fn) { (handlers[event] = handlers[event] || []).push(fn); },
		async fire(event, arg) {
			let out;
			for (const fn of handlers[event] || []) out = await fn(arg, {});
			return out;
		},
	};
}

function host() {
	const logged = [];
	const pi = fakePi();
	activate(pi, { configDir: "/tmp/pi-agent-dir", log: (line) => logged.push(line) });
	return { pi, logged };
}

function event(over) {
	return Object.assign({
		toolName: "write",
		toolCallId: "t1",
		input: { path: "/repo/openspec/changes/c/tasks.md" },
		content: [{ type: "text", text: "wrote tasks.md" }],
		isError: false,
	}, over || {});
}

test("the extension subscribes to tool_result and to nothing else", () => {
	const h = host();
	assert.deepEqual(Object.keys(h.pi.handlers), ["tool_result"]);
});

test("a write of a change's rows comes back with its own text first and the pointer after", async () => {
	const h = host();
	const out = await h.pi.fire("tool_result", event());
	assert.equal(out.content[0].text, "wrote tasks.md", "what the tool returned is left where it was");
	assert.match(out.content[1].text, /Verify line naming what FAILS/);
	assert.ok(out.content[1].text.includes("/tmp/pi-agent-dir/skills/"), "the pointer names the skill directory: " + out.content[1].text);
	assert.equal(out.isError, undefined, "an unrelated field of the result is not rewritten");
	assert.equal(h.logged.length, 1, "the pointer says out loud, once, what it attached");
});

test("a structured result keeps it: a pointer is not worth losing what a renderer was going to read", async () => {
	const h = host();
	const out = await h.pi.fire("tool_result", event({ structuredContent: { data: "x", mimeType: "text/plain" } }));
	assert.deepEqual(out.structuredContent, { data: "x", mimeType: "text/plain" });
});

test("one change is reminded once, and another change still hears it", async () => {
	const h = host();
	assert.ok(await h.pi.fire("tool_result", event()));
	assert.equal(await h.pi.fire("tool_result", event()), undefined, "a second touch of the same file of the same change says nothing");
	const other = await h.pi.fire("tool_result", event({ input: { path: "/repo/openspec/changes/other/tasks.md" } }));
	assert.ok(other, "another change of the same repository still gets its own pointer");
});

test("a failed call, a bash call and a file outside a change are left exactly as they came", async () => {
	const h = host();
	const misses = [
		event({ isError: true }),
		event({ toolName: "bash", input: { command: "grep -n Verify openspec/changes/c/tasks.md" } }),
		event({ toolName: "read", input: { path: "/repo/internal/bot/bot.go" } }),
		event({ toolName: "read", input: { path: "/repo/openspec/specs/telegram-bridge/spec.md" } }),
	];
	for (const miss of misses) {
		assert.equal(await h.pi.fire("tool_result", miss), undefined, JSON.stringify(miss.input));
	}
	assert.deepEqual(h.logged, [], "nothing was attached, so nothing was said");
});

test("a result with no content array still gets its one line", () => {
	const logged = [];
	const patched = hintFor(
		{ toolName: "read", input: { path: "/r/openspec/changes/c/proposal.md" }, content: undefined },
		{ configDir: "/x", log: (line) => logged.push(line) },
		new Set(),
	);
	assert.equal(patched.content.length, 1, "the pointer is the only thing there, and nothing was displaced");
	assert.match(patched.content[0].text, /Why \/ What Changes/);
});

test("a path named by another key is still a path", () => {
	const seen = new Set();
	const cases = [
		{ key: "file", change: "keyfile" },
		{ key: "filePath", change: "keyfilepath" },
	];
	for (const c of cases) {
		const input = {};
		input[c.key] = "/r/openspec/changes/" + c.change + "/proposal.md";
		assert.ok(hintFor({ toolName: "edit", input, content: [] }, { configDir: "/x", log: () => {} }, seen), c.key);
	}
});

test("a host without an event bus says so once and installs nothing", () => {
	const logged = [];
	activate({}, { configDir: "/x", log: (line) => logged.push(line) });
	assert.equal(logged.length, 1);
	assert.match(logged[0], /no event bus/);
});

test("the directory the pointer names is pi's own directory, not the one this file was written in", () => {
	const patched = hintFor(
		{ toolName: "read", input: { path: "/r/openspec/changes/envchange/tasks.md" }, content: [] },
		{ configDir: "/var/tmp/other-pi", log: () => {} },
		new Set(),
	);
	assert.ok(patched.content[0].text.includes("/var/tmp/other-pi/skills/"), patched.content[0].text);
});

test("when pi says where its directory is, that is the directory the pointer names", async () => {
	const was = process.env.PI_CONFIG_DIR;
	process.env.PI_CONFIG_DIR = "/var/tmp/env-pi";
	try {
		const pi = fakePi();
		activate(pi, { log: () => {} });
		const out = await pi.fire("tool_result", event({ input: { path: "/r/openspec/changes/fromenv/tasks.md" } }));
		assert.ok(out.content[1].text.includes("/var/tmp/env-pi/skills/"), out.content[1].text);
	} finally {
		if (was === undefined) delete process.env.PI_CONFIG_DIR;
		else process.env.PI_CONFIG_DIR = was;
	}
});
