// Rows 3.1 and 3.3 of the-rules-name-the-way-to-a-tool-not-the-tools. A session whose harness runs every tool call
// through a script is told so, by a message handed at the start of its first run, and the model-side finding call is
// taken out of the tools that session is declared - the doors it would load are callable from the script already.
//
// The fixture is this machine as the bridge runs it: pi answers getSettings with codemode.mode "only", declares
// codemode and tool_search, and reports every door this extension registers as registered-but-not-declared. The three
// readings the notice owes are the two pi calls the surface-counts door already uses - getAllTools and getActiveTools -
// so the fixture hands those two and nothing else about the surface.
//
// Measured 2026-11-18 in one session of this bridge, which is why the fixture is shaped this way: one call to the
// model-side finding call declared all eleven doors, and the surface counts of that process then answered "declared to
// this session 11" and "hidden 0" - 37432 characters of door text back in every later request. In the same session a
// script reached a tool that had never been declared to the model and it answered, and ALL_TOOLS in that script listed
// 27 script-callable tools.
import test from "node:test";
import assert from "node:assert/strict";
import { mkdtempSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, dirname } from "node:path";
import { fileURLToPath } from "node:url";
import { makeDeps, default as activate } from "./workbench.ts";

const HERE = dirname(fileURLToPath(import.meta.url));
// The path pi reports as the source of a door this extension registers, and the path the counts reading filters on.
const SRC = join(HERE, "workbench.ts");
const DOORS = [
	"agent_surface", "openspec_change", "openspec_install_state", "openspec_install_update", "openspec_project",
	"openspec_query", "openspec_row_close", "openspec_work", "openspec_write", "restart_own_host", "service_journal",
];

function hostFixture(mode) {
	const handlers = {};
	const seen = { declared: [], setActiveTools: 0 };
	let declared = ["codemode", "tool_search"];
	const registered = DOORS.map((name) => ({ name, exposure: "deferred", sourceInfo: { path: SRC } })).concat([
		{ name: "codemode", exposure: "model-only", sourceInfo: { path: "builtin:codemode" } },
		{ name: "tool_search", exposure: "direct", sourceInfo: { path: "builtin:tool-search" } },
	]);
	const pi = {
		registerTool: () => undefined,
		on: (name, handler) => {
			(handlers[name] = handlers[name] || []).push(handler);
		},
		getSettings: () => (mode === null ? undefined : { codemode: { mode } }),
		getAllTools: () => registered,
		getActiveTools: () => declared,
		setActiveTools: (names) => {
			seen.setActiveTools += 1;
			seen.declared.push(names.slice());
			declared = names.slice();
		},
	};
	return {
		pi, handlers, seen, outside: mkdtempSync(join(tmpdir(), "no-openspec-root-")),
		// A session resumed under its own transcript restores the tool loadout that transcript records, so a second
		// run of one process starts with the finding call back in the declared set.
		restoreFindingCall: () => { declared = ["codemode", "tool_search"]; },
	};
}

// Every before_agent_start handler, in the order pi runs them, for 'runs' runs of one process. Each run stands for one
// prompt from the reader in a project holding no OpenSpec root, so the work briefing answers quietly and any message
// about a mode that arrives is the thing under test.
async function startRuns(f, runs) {
	const handed = [];
	for (let i = 1; i <= runs; i += 1) {
		for (const handler of f.handlers.before_agent_start || []) {
			const out = await handler({ messageType: "user", prompt: "run " + i }, { cwd: f.outside });
			if (out && out.message) handed.push(out.message);
		}
	}
	return handed;
}

function modeMessages(handed) {
	return handed.filter((m) => String(m.customType || "").indexOf("mode") >= 0);
}

test("a codemode-only run is handed its mode, the ready-made doors it is not shown, and this process's counts", async () => {
	const f = hostFixture("only");
	activate(f.pi, makeDeps({ log: () => {} }));
	const handed = await startRuns(f, 1);
	const notice = modeMessages(handed)[0];
	assert(notice, "no mode message was handed at the start of a codemode-only run; the run was handed: " + JSON.stringify(handed.map((m) => m.customType)));
	const body = String(notice.content);
	assert(body.includes("codemode-only"), "the message does not name the mode it reports: " + body);
	for (const door of DOORS) {
		assert(body.includes(door), "the message leaves out a ready-made tool the model is not shown (" + door + "): " + body);
	}
	for (const reach of ["ALL_TOOLS", "searchTools", "bash"]) {
		assert(body.includes(reach), "the message never names " + reach + " as the way to the rest: " + body);
	}
	for (const count of ["registered 11", "declared to the model 0", "hidden 11"]) {
		assert(body.includes(count), "the message does not state the surface as this process reports it (" + count + "): " + body);
	}
	assert(f.seen.setActiveTools >= 1, "the harness was never asked to change the declared set, so the model-side finding call stayed where it was");
	assert(!f.seen.declared[0].includes("tool_search"), "the declared set handed to the harness still carries tool_search: " + JSON.stringify(f.seen.declared[0]));
});

test("one process hands the mode message once, and withdraws the finding call on every run", async () => {
	const f = hostFixture("only");
	activate(f.pi, makeDeps({ log: () => {} }));
	const first = await startRuns(f, 1);
	assert.strictEqual(modeMessages(first).length, 1, "the first run of the process was handed no mode message");
	// A resumed session starts where its transcript says it left off, finding call declared and all, so a second run
	// takes it out again rather than trusting that an earlier run of the same process already did.
	f.restoreFindingCall();
	const second = await startRuns(f, 1);
	assert.strictEqual(modeMessages(second).length, 0, "a second run of one process was handed the mode message again: once per process is what the session reads, and the transcript keeps it");
	assert.strictEqual(f.seen.setActiveTools, 2, "the second run did not withdraw the finding call again: " + JSON.stringify(f.seen.declared));
});

test("a session of another mode is handed no mode message and keeps the finding call declared", async () => {
	const f = hostFixture("on");
	activate(f.pi, makeDeps({ log: () => {} }));
	const handed = await startRuns(f, 1);
	assert.strictEqual(modeMessages(handed).length, 0, "a codemode.mode on session was handed a mode message: " + JSON.stringify(modeMessages(handed).map((m) => String(m.content).slice(0, 120))));
	assert.strictEqual(f.seen.setActiveTools, 0, "the declared set of a session in another mode was changed: " + JSON.stringify(f.seen.declared));
});

test("a harness that names no mode is told nothing about one", async () => {
	const f = hostFixture(null);
	activate(f.pi, makeDeps({ log: () => {} }));
	const handed = await startRuns(f, 1);
	assert.strictEqual(modeMessages(handed).length, 0, "a host answering no getSettings was handed a mode message it cannot be checked against");
	assert.strictEqual(f.seen.setActiveTools, 0, "the declared set was changed on a host whose mode is unknown: " + JSON.stringify(f.seen.declared));
});
