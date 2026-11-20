// Row 3.1 of enforced-drafts-and-mechanical-tool-choice, and the requirement "The tools a coding session needs are
// declared without the model deciding" in this change's spec delta. The lens extension of this machine registers the
// code-pattern tools; measured live in one of its sessions (2026-11-19), a script reached ast_grep_search and
// symbol_search while the other two of the set were not in the list a script was given, and the model was never asked
// to go find them. The fixture is shaped like tools/agent-extensions/codemode-mode-notice.test.mjs: pi answers
// getAllTools and getActiveTools, and the extension's call to setActiveTools is what the test reads.
import test from "node:test";
import assert from "node:assert/strict";
import { mkdtempSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import * as workbench from "./workbench.ts";
import { makeDeps, default as activate } from "./workbench.ts";

// The four names this repository's own work table sends a session to for "searching the source by what it is rather
// than by its text" (tools/agent-extensions/workbench.ts, the table the hidden door reads). They are spelled out here
// so the failure names the tools, and tied to the extension's own list by the last assertion of the first test.
const CODE_PATTERN_TOOLS = ["symbol_search", "ast_grep_search", "ast_grep_outline", "ast_grep_replace"];

function hostFixture(registeredNames) {
	const handlers = {};
	const seen = { declared: [], setActiveTools: 0 };
	const logs = [];
	let declared = ["codemode", "read", "bash"];
	const registered = registeredNames.map((name) => ({
		name,
		// The exposure pi-lens records for its own tools is not what the rule filters on: the rule asks whether the
		// name is offered by this process at all. The value below keeps the fixture honest about a registered tool that
		// is not declared to the model.
		exposure: "codemode",
		sourceInfo: { path: "pi-lens:dist/index.js" },
	}));
	const pi = {
		registerTool: () => undefined,
		on: (name, handler) => { (handlers[name] = handlers[name] || []).push(handler); },
		getSettings: () => ({ codemode: { mode: "only" } }),
		getAllTools: () => registered,
		getActiveTools: () => declared,
		setActiveTools: (names) => { seen.setActiveTools += 1; seen.declared.push(names.slice()); declared = names.slice(); },
	};
	const deps = makeDeps({ log: (m) => logs.push(String(m)) });
	activate(pi, deps);
	return { pi, handlers, seen, logs, declaredNow: () => declared.slice(), outside: mkdtempSync(join(tmpdir(), "no-openspec-root-")) };
}

async function startRun(f) {
	for (const handler of f.handlers.before_agent_start || []) await handler({}, { cwd: f.outside });
}

test("a session whose lens offers the code-pattern tools has them declared before the model is asked anything", async () => {
	const f = hostFixture(CODE_PATTERN_TOOLS.concat(["codemode", "read", "bash"]));
	await startRun(f);
	const missing = CODE_PATTERN_TOOLS.filter((name) => f.declaredNow().indexOf(name) < 0);
	assert(
		missing.length === 0,
		"the code-pattern tools were not declared to the run: absent " + (missing.join(", ") || "(none)") + "; the declared set reads " + f.declaredNow().join(", ") + " and setActiveTools was called " + f.seen.setActiveTools + " time(s). Journal lines: " + f.logs.filter((l) => /code-pattern/.test(String(l))).join(" | ") || "(none)",
	);
	assert(f.seen.declared.length > 0 && CODE_PATTERN_TOOLS.every((name) => f.seen.declared[f.seen.declared.length - 1].includes(name)), "the declared set reached the tools without a call naming them being recorded first; calls read: " + JSON.stringify(f.seen.declared));
	assert(f.logs.some((l) => /code-pattern/.test(String(l)) && CODE_PATTERN_TOOLS.every((name) => String(l).includes(name))), "no journal line names the tools it declared; lines: " + f.logs.join(" | "));
	// The two lists must not drift: the names the test declares are the names the extension acts on.
	assert(Array.isArray(workbench.CODE_PATTERN_TOOLS) && workbench.CODE_PATTERN_TOOLS.join(",") === CODE_PATTERN_TOOLS.join(","), "the extension's own code-pattern list is " + JSON.stringify(workbench.CODE_PATTERN_TOOLS) + " while the test reads " + CODE_PATTERN_TOOLS.join(", "));
});

test("a session whose lens offers nothing keeps its declared set and says so in the journal", async () => {
	const f = hostFixture(["codemode", "read", "bash", "agent_surface"]);
	await startRun(f);
	assert(f.seen.setActiveTools === 0, "the declared set was changed for a session with no lens in the process: calls recorded " + JSON.stringify(f.seen.declared));
	assert(f.logs.some((l) => /code-pattern/.test(String(l)) && /no |none|offers nothing|absent/i.test(String(l))), "no journal line says the lens offered nothing; lines: " + f.logs.join(" | "));
});

// Row 1.3 of guards-declare-instead-of-refusing: a pointer may name only a door this process really carries. The
// session that opened the change was sent by a pointer to ast_grep_search for Go method patterns the tool never
// matches, and the doors that answer a question by name were never named at all.
async function searchResult(f, command, callId) {
	for (const handler of f.handlers["tool_call"] || []) {
		const answer = await handler({ toolName: "bash", toolCallId: callId, toolInput: { command }, input: { command } }, { cwd: f.outside });
		if (answer !== undefined) return { blocked: answer, result: "" };
	}
	let content = [{ type: "text", text: "the shell answered 2 line(s)" }];
	for (const handler of f.handlers["tool_result"] || []) {
		const patch = await handler({ toolName: "bash", toolCallId: callId, input: { command }, content, isError: false }, { cwd: f.outside });
		if (patch && patch.content) content = patch.content;
	}
	return { blocked: undefined, result: content.map((p) => (p && p.text) || "").join(" ") };
}

test("a search for a name is answered by the door that reads names, and only when the process carries it", async () => {
	const f = hostFixture(["codemode", "read", "bash", "symbol_search", "ast_grep_search"]);
	await startRun(f);
	const run = await searchResult(f, 'grep -rn "DocumentSendMaxBytes" internal/telegram/*.go', "name-1");
	assert(run.blocked === undefined, "the call was held back: " + JSON.stringify(run.blocked));
	assert(/symbol_search \{[^}]+\}/.test(run.result), "a search for a name was pointed at a shape tool only: " + run.result);
});

test("a process that carries neither door is told nothing about doors", async () => {
	const f = hostFixture(["codemode", "read", "bash"]);
	await startRun(f);
	const run = await searchResult(f, 'grep -rn "DocumentSendMaxBytes" internal/telegram/*.go', "none-1");
	assert(run.blocked === undefined, "the call was held back: " + JSON.stringify(run.blocked));
	assert(!/ast_grep_search|symbol_search/.test(run.result), "the pointer named a door this process does not carry: " + run.result);
});
