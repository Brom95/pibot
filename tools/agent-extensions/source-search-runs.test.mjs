// Row 1.2 of guards-declare-instead-of-refusing. The reader word of 2026-11-20, answering which analysis outcome
// to open first: «Мы вообще не должны блокировать вызов инструмента на нашей стороне. Если модель вызывает
// что-то, чего мы не хотим, чтобы она вызывала или способом, который мы не хотим, чтобы она использовала,
// значит мы не правильно объявили эти инструменты или неправильно рассказали о них модели». A call is therefore
// not held back here: the pointer to the ready-made doors is said, and the call runs on the first attempt.
import test from "node:test";
import assert from "node:assert/strict";
import { mkdtempSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { makeDeps, default as activate } from "./workbench.ts";

function host() {
	const handlers = {};
	const logs = [];
	const pi = {
		registerTool: () => undefined,
		on: (name, handler) => { (handlers[name] = handlers[name] || []).push(handler); },
		getSettings: () => ({ codemode: { mode: "only" } }),
		getAllTools: () => [],
		getActiveTools: () => ["codemode"],
	};
	activate(pi, makeDeps({ log: (m) => logs.push(String(m)) }));
	return { handlers, logs, outside: mkdtempSync(join(tmpdir(), "no-openspec-root-")) };
}

async function ask(f, command) {
	for (const handler of f.handlers.tool_call || []) {
		const answer = await handler({ toolName: "bash", toolInput: { command }, input: { command } }, { cwd: f.outside });
		if (answer !== undefined) return answer;
	}
	return undefined;
}

test("a text search aimed at source files runs, and the pointer to the ready-made doors is said beside it", async () => {
	const f = host();
	const answer = await ask(f, 'grep -rn "DocumentSendMaxBytes" internal/telegram/*.go');
	assert(answer === undefined, "the call was blocked instead of run: " + JSON.stringify(answer));
	assert(f.logs.some((l) => /source-search/.test(l)), "the pointer to the doors was not said: " + f.logs.join(" | "));
});

test("a second search is not a retry of the first: nothing about it is held back", async () => {
	const f = host();
	const first = await ask(f, 'grep -rn "DocumentSendMaxBytes" internal/telegram/*.go');
	const second = await ask(f, 'grep -rn "DocumentSendMaxBytes" internal/telegram/*.go | head -4');
	assert(first === undefined && second === undefined, "a search was held back: " + JSON.stringify([first, second]));
});
