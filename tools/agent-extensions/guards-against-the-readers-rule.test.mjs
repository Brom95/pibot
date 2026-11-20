// Row 1.4 of guards-declare-instead-of-refusing: every guard in this family read against the reader rule of
// 2026-11-20 («Мы вообще не должны блокировать вызов инструмента на нашей стороне… значит мы не правильно
// объявили эти инструменты или неправильно рассказали о них модели»). What each one does after that reading is
// stated here, guard by guard: the shell pointer of the OpenSpec questions runs the call and carries its advice
// with the result; the row-tick guard still refuses, because what it demands - the evidence under the row - is
// something the same call can carry, and it no longer lets a byte-identical repeat through; the marker guard
// still refuses, because a text carrying the escape is refused whatever the call is repeated with.
import test from "node:test";
import assert from "node:assert/strict";
import { mkdirSync, mkdtempSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { makeDeps, default as activate } from "./workbench.ts";

function host(overrides) {
	const handlers = {};
	const logs = [];
	const outside = mkdtempSync(join(tmpdir(), "guards-rule-"));
	const pi = {
		registerTool: () => undefined,
		on: (name, handler) => { (handlers[name] = handlers[name] || []).push(handler); },
		getSettings: () => ({ codemode: { mode: "only" } }),
		getAllTools: () => [
			{ name: "codemode", exposure: "model-only" },
			{ name: "openspec_query", exposure: "deferred" },
			{ name: "openspec_row_close", exposure: "deferred" },
			{ name: "symbol_search", exposure: "codemode" },
			{ name: "ast_grep_search", exposure: "codemode" },
		],
		getActiveTools: () => ["codemode"],
		setActiveTools: () => undefined,
	};
	activate(pi, makeDeps({ cwd: () => outside, ...(overrides || {}) }));
	return { handlers, logs, outside, call: callThroughHandlers.bind(null, handlers) };
}

async function callThroughHandlers(handlers, event, content) {
	for (const handler of handlers["tool_call"] || []) {
		const answer = await handler(event, { cwd: (event.input && event.input.cwd) || process.cwd() });
		if (answer !== undefined) return { blocked: answer, result: null };
	}
	let carried = content || [{ type: "text", text: "the shell answered" }];
	for (const handler of handlers["tool_result"] || []) {
		const patch = await handler({ ...event, content: carried, isError: false }, {});
		if (patch && patch.content) carried = patch.content;
	}
	return { blocked: undefined, result: carried.map((p) => (p && p.text) || "").join(" ") };
}

test("an OpenSpec question asked in the shell runs, and its result carries the call that answers it", async () => {
	const f = host();
	const run = await f.call({ toolName: "bash", toolCallId: "shell-1", toolInput: { command: "openspec validate --strict" }, input: { command: "openspec validate --strict" } });
	assert(run.blocked === undefined, "the call was blocked instead of run: " + JSON.stringify(run.blocked));
	assert(/openspec_[a-z_]+\(\{/.test(run.result), "the result carries no call to make instead: " + run.result);
});

test("a chained command stands with the question it was written beside - nothing is lost with the line", async () => {
	const f = host();
	const run = await f.call({ toolName: "bash", toolCallId: "shell-2", toolInput: { command: "openspec validate --strict && git commit -q -F /tmp/msg.txt" }, input: { command: "openspec validate --strict && git commit -q -F /tmp/msg.txt" } });
	assert(run.blocked === undefined, "the whole line was stopped, the chained command with it: " + JSON.stringify(run.blocked));
});

test("a row ticked without evidence is refused, and the same call again is refused the same way", async () => {
	const root = mkdtempSync(join(tmpdir(), "guards-tasks-"));
	const changeDir = join(root, "openspec", "changes", "demo-change");
	mkdirSync(changeDir, { recursive: true });
	const tasks = "# Tasks\n\n- [ ] 1.1 The row.\n  Verify: a test names the failure.\n";
	writeFileSync(join(changeDir, "tasks.md"), tasks);
	const path = join(changeDir, "tasks.md");
	const f = host({ readFile: (p) => (String(p) === path ? tasks : ""), writeFile: () => undefined });
	const event = { toolName: "edit", toolCallId: "tick-1", input: { path, edits: [{ oldText: "- [ ] 1.1 The row.", newText: "- [x] 1.1 The row." }] } };
	const first = await f.call(event, null);
	assert(first.blocked && first.blocked.block === true, "a row was ticked by hand with no evidence under it and nothing refused it: " + JSON.stringify(first));
	assert(/Verify|evidence/.test(String(first.blocked.reason)), "the refusal does not say what the row owes: " + first.blocked.reason);
	const again = await f.call({ ...event, toolCallId: "tick-2" }, null);
	assert(again.blocked && again.blocked.block === true, "the same hand tick ran on the second attempt, which is the byte-exact retry the reader called wrong: " + JSON.stringify(again));
});

test("a writing door whose text still carries the escape is refused, whatever it is repeated with", async () => {
	const f = host();
	const escape = "${" + "'$'" + "}";
	const leaked = { toolName: "openspec_row_close", toolCallId: "mark-1", toolInput: { change: "demo-change", row: "1.1", evidence: "measured " + escape + " times" }, input: { change: "demo-change", row: "1.1", evidence: "measured " + escape + " times" } };
	const first = await f.call(leaked, null);
	assert(first.blocked && first.blocked.block === true, "a close carrying the escape ran: " + JSON.stringify(first));
	const again = await f.call({ ...leaked, toolCallId: "mark-2" }, null);
	assert(again.blocked && again.blocked.block === true, "the same leak was let through on a repeat: " + JSON.stringify(again));
});
