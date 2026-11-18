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
import { mkdtempSync, readFileSync } from "node:fs";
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

test("a name no script of this session declares is corrected without a form being invented", async () => {
	// Row 1.2. The trap this closes is the one commit 1ac0616 closed on the Go side: offering tools._read, a form that
	// exists nowhere, because the shape of the name was mistaken for a name. Here the asked name is tools_code_mode,
	// whose inner name nothing declares.
	const f = hostFixture("only");
	activate(f.pi, makeDeps({ log: () => {} }));
	const proposed = await endTurns(f, [turnEvent(writtenCall("tools_code_mode"), 0)]);
	const ask = proposed.find((p) => p.continue === true);
	assert(ask, "an unmapped name of the nested shape was handed no correction at the boundary; the boundary was handed: " + JSON.stringify(proposed));
	const message = (ask.entries || []).find((e) => e && e.type === "custom_message");
	assert(message, "the continuation was asked with no message for the model to read: " + JSON.stringify((ask.entries || []).map((e) => e && e.type)));
	const body = String(message.content);
	for (const reach of ["searchTools", "describeTool", "ALL_TOOLS"]) {
		assert(body.includes(reach), "the correction does not point at what a script can ask of itself (" + reach + "): " + body);
	}
	assert(!body.includes("tools.code_mode("), "the correction invented a form for a name no script of this session declares: " + body);
	assert(!body.includes("tools._code_mode("), "the correction kept an underscore of the shape inside the name: " + body);
	// The two sides read one rule. If the bridge's sentence stops naming these three calls, the sentence the model
	// reads in the two paths no longer says the same thing about the same name.
	const go = readFileSync(join(HERE, "..", "..", "internal", "agent", "pi", "protocol.go"), "utf8");
	for (const reach of ["searchTools", "describeTool", "ALL_TOOLS"]) {
		assert(go.includes(reach), "internal/agent/pi/protocol.go no longer names " + reach + " in the sentence it hands the agent for an unmapped nested name");
	}
});

test("a name the session is declared does not get corrected into a script", async () => {
	// Row 1.2, second arm: the model may call codemode and the finding call as calls of its own. Correcting one of
	// those into a script would send the run the wrong way on purpose.
	const f = hostFixture("only");
	activate(f.pi, makeDeps({ log: () => {} }));
	const proposed = await endTurns(f, [turnEvent(writtenCall("codemode"), 0)]);
	assert.equal(proposed.length, 0, "a call of a tool this session declares was corrected anyway: " + JSON.stringify(proposed));
});

test("a session whose harness is not codemode-only is left alone at that boundary", async () => {
	const f = hostFixture("off");
	activate(f.pi, makeDeps({ log: () => {} }));
	const proposed = await endTurns(f, [turnEvent(writtenCall("tools_write"), 0)]);
	assert.equal(proposed.length, 0, "a session that is not codemode-only was handed a boundary correction: " + JSON.stringify(proposed));
});
