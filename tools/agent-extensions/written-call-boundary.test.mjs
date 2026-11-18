// Row 1.1 of unexecuted-calls-are-carried-back-in-the-run. A run of a codemode-only session that writes its whole
// tool call as text ends today with the reader told about it and the agent told afterwards. This fixture asks the
// turn boundary pi offers instead: the machine hands the model the script form inside the same run and asks for one
// further provider request, so the run answers and the reader hears nothing about the ending.
//
// The markup shape is the one the bridge already recognizes: <tool_call> / <function=NAME>, and the whole-message test
// is the bridge's own rule (internal/ui/telegram/bot.go harnessCallIsWhole) - a message that is nothing but call
// markup. Prose that quotes markup is a different case and is left to today's line beside the answer.
import test from "node:test";
import assert from "node:assert/strict";
import { mkdtempSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, dirname } from "node:path";
import { fileURLToPath } from "node:url";
import { makeDeps, default as activate } from "./workbench.ts";

const HERE = dirname(fileURLToPath(import.meta.url));
const SRC = join(HERE, "workbench.ts");
const DOORS = [
	"agent_surface", "openspec_change", "openspec_install_state", "openspec_install_update", "openspec_project",
	"openspec_query", "openspec_row_close", "openspec_work", "openspec_write", "restart_own_host", "service_journal",
];

function hostFixture(mode) {
	const handlers = {};
	const logs = [];
	let declared = ["codemode", "tool_search"];
	const registered = DOORS.map((name) => ({ name, exposure: "deferred", sourceInfo: { path: SRC } })).concat([
		{ name: "codemode", exposure: "model-only", sourceInfo: { path: "builtin:codemode" } },
		{ name: "tool_search", exposure: "direct", sourceInfo: { path: "builtin:tool-search" } },
	]);
	const pi = {
		registerTool: () => undefined,
		on: (name, handler) => { (handlers[name] = handlers[name] || []).push(handler); },
		getSettings: () => (mode === null ? undefined : { codemode: { mode } }),
		getAllTools: () => registered,
		getActiveTools: () => declared,
		setActiveTools: (names) => { declared = names.slice(); },
	};
	return { pi, handlers, logs, outside: mkdtempSync(join(tmpdir(), "no-openspec-root-")) };
}

// The turn boundary as pi hands it: the finalized assistant message, the turn's tool results (none, in every case
// here - the call never became a call), and the fields a boundary handler is asked to return alongside its entries.
function turnEvent(text, turnIndex) {
	return {
		turnIndex,
		messageEntryId: "entry-" + turnIndex,
		toolResultEntryIds: [],
		outcome: "completed",
		toolResults: [],
		message: { role: "assistant", content: [{ type: "text", text }] },
		entries: [],
		context: {},
	};
}

function writtenCall(name, body) {
	return "<tool_call>\n<function=" + name + ">\n" + (body || "<parameter=x>1</parameter>") + "\n</function>\n</tool_call>";
}

// Every turn_end handler in load order; returns what each one proposed, so the test reads the boundary's
// proposal rather than the extension's internals.
async function endTurns(f, events) {
	const proposed = [];
	for (const event of events) {
		let carried = event.entries;
		for (const handler of f.handlers.turn_end || []) {
			const out = await handler({ ...event, entries: carried }, { cwd: f.outside, cwd2: undefined });
			if (out) proposed.push(out);
			if (out && Array.isArray(out.entries)) carried = out.entries;
		}
	}
	return proposed;
}

test("a codemode-only run that writes the whole call as text is corrected inside the run", async () => {
	const f = hostFixture("only");
	activate(f.pi, makeDeps({ log: (line) => f.logs.push(line) }));
	const proposed = await endTurns(f, [turnEvent(writtenCall("tools_write"), 0)]);
	const ask = proposed.find((p) => p.continue === true);
	assert(ask, "nothing asked this run for one more provider request after it wrote the whole call as text; the boundary was handed: " + JSON.stringify(proposed));
	const entries = ask.entries || [];
	const message = entries.find((e) => e && e.type === "custom_message");
	assert(message, "the continuation was asked without a machine-authored message for the model to read; the entries proposed were: " + JSON.stringify(entries.map((e) => e && e.type)));
	const body = String(message.content);
	assert(body.includes("tools.write({"), "the message does not name the script form that reaches the tool (expected tools.write({ ... })): " + body);
	assert(body.includes("<tool_call>") || body.includes("written as text"), "the message does not say what the run just did, so the model cannot tell which of its own messages is being answered: " + body);
});

test("a session whose harness is not codemode-only is left alone at that boundary", async () => {
	const f = hostFixture("off");
	activate(f.pi, makeDeps({ log: () => {} }));
	const proposed = await endTurns(f, [turnEvent(writtenCall("tools_write"), 0)]);
	assert.equal(proposed.length, 0, "a session that is not codemode-only was handed a boundary correction: " + JSON.stringify(proposed));
});
