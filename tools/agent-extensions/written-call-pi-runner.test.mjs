// Row 2.1 of unexecuted-calls-are-carried-back-in-the-run, written after three live nested-pi probes spent minutes on
// model behaviour that could not be pinned (each probe 150 s, and the model wrote the markup only in some of its runs).
// This one drives pi's own extension machinery instead: the loader that registers a handler, the runner that decides
// whether a boundary is dispatched at all, and the boundary pi's AgentSession builds (dist/core/extensions/loader.js,
// loadExtensionFromFactory near line 552; dist/core/extensions/runner.js, ExtensionRunner.hasHandlers near line 520 and
// emitBoundary near line 767). The answer comes from the harness code rather than from what a model chose to write.
import test from "node:test";
import assert from "node:assert/strict";
import { mkdtempSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { pathToFileURL } from "node:url";
import { makeDeps, readManagedPiInstall, default as activate } from "./workbench.ts";

// (workbench.ts readManagedPiInstall): the managed install when the machine keeps one, and the pi the
// environment can already find when it does not. Measured 2026-11-25 on this machine, where pi runs
// through bun: there is no install/current-version at all, command -v pi answers /home/brom/.bun/bin/pi,
// and the real target of that link sits under
// /home/brom/.bun/install/global/node_modules/@earendil-works/pi-coding-agent.
const install = readManagedPiInstall(process.env);
const skipWithoutHarness = install
	? false
	: "neither a managed pi install nor a pi reachable through PATH was found, so pi's own loader and runner cannot be driven here";

let createExtensionRuntime, loadExtensionFromFactory, ExtensionRunner;
if (install) {
	const loader = await import(pathToFileURL(join(install.packageDir, "dist/core/extensions/loader.js")).href);
	createExtensionRuntime = loader.createExtensionRuntime;
	loadExtensionFromFactory = loader.loadExtensionFromFactory;
	const runner = await import(pathToFileURL(join(install.packageDir, "dist/core/extensions/runner.js")).href);
	ExtensionRunner = runner.ExtensionRunner;
}

const CWD = mkdtempSync(join(tmpdir(), "written-call-pi-runner-"));
const MARKUP =
	"<tool_call>\n<function=tools_write>\n<parameter=path>/tmp/probe.txt</parameter>\n<parameter=content>x</parameter>\n</function>\n</tool_call>";

async function runnerWithLogs(logs, modeAt, loadout) {
	const runtime = createExtensionRuntime();
	// pi's activate path overwrites deps.sessionMode with a read of the host's getSettings (workbench.ts near line
	// 3230), so the mode has to be answered by the host object itself - which is how the bridge's pi process answers
	// it. modeAt is a function of the moment: "activation" is when extensions are loaded and the surface is built,
	// "run" is when a run starts. getActiveTools is answered too, because the correction asks it before offering any
	// form to a written name.
	let moment = "activation";
	const ext = await loadExtensionFromFactory(
		(pi) => {
			pi.getSettings = () => (moment === "activation" && modeAt === "late" ? undefined : { codemode: { mode: "only" } });
			const declaredForHost = (loadout && loadout.declared) || ["codemode"];
			pi.getActiveTools = () => declaredForHost;
			if (loadout && Array.isArray(loadout.registered)) pi.getAllTools = () => loadout.registered;
			activate(pi, makeDeps({ log: (line) => logs.push(String(line)) }));
		},
		CWD,
		undefined,
		runtime,
		join(process.cwd(), "tools", "agent-extensions", "workbench.ts"),
	);
	// The session manager and model registry are only reached by the doors, not by the boundary under test; an empty
	// stand-in keeps the test about dispatch rather than about pi's storage.
	const runner = new ExtensionRunner([ext], runtime, CWD, { getHeader: () => null, getBranch: () => [], getEntry: () => null }, {});
	return { runner, logs, setMoment: (m) => { moment = m; } };
}

test("pi's loader registers the correction, and pi's runner reaches it at the settle boundary", { skip: skipWithoutHarness }, async () => {
	const logs = [];
	const { runner } = await runnerWithLogs(logs, "activation");
	// pi stores handlers in a Map and asks hasHandlers before it dispatches a boundary at all; a handler registered
	// for neither of these two events means the correction never gets a chance to answer the ending.
	assert(runner.hasHandlers("agent_before_settle"), "the loaded extension registered no handler for agent_before_settle, so pi would not dispatch the boundary at all");
	assert(runner.hasHandlers("message_end"), "the loaded extension registered no message_end handler, so no boundary can read back the closing assistant message");

	await runner.emit({ type: "message_end", message: { role: "assistant", content: [{ type: "text", text: MARKUP }] }, turnIndex: 0 });
	const boundary = await runner.emitBoundary(
		{ type: "agent_before_settle", outcome: "completed" },
		async () => ({ canContinue: true, contextMessages: [], llmMessages: [], pendingMessages: [], contextEntries: [] }),
	);
	const mine = (boundary.entries || []).find((e) => e && e.customType === "written-call-correction");
	assert(mine, "pi dispatched the settle boundary and the correction proposed nothing: entries " + JSON.stringify((boundary.entries || []).map((e) => e && (e.customType || e.type))) + ", continue " + boundary.continue + ", valid " + boundary.valid);
	assert(String(mine.content).includes("tools.write({"), "the correction named no form: " + String(mine.content));
	assert.equal(boundary.continue, true, "pi carried no continuation out of the boundary: " + JSON.stringify(boundary));
	assert(logs.some((l) => l.includes("written-call-caught")), "no journal line came from the correction: " + JSON.stringify(logs));
});

test("a host that answers the mode only after extensions are loaded still gets the correction", { skip: skipWithoutHarness }, async () => {
	// Measured live 2026-11-18 in three probes of this project's own pi process: the mode notice - which asks the mode
	// when a run starts - printed every time, and the boundary corrections never did. The registration of those
	// handlers was gated on reading codemode.mode at activation, and at that moment the host answered nothing. A
	// correction that only exists when the harness happened to be ready early is not a correction.
	const logs = [];
	const { runner, setMoment } = await runnerWithLogs(logs, "late");
	setMoment("run");
	await runner.emit({ type: "message_end", message: { role: "assistant", content: [{ type: "text", text: MARKUP }] }, turnIndex: 0 });
	const boundary = await runner.emitBoundary(
		{ type: "agent_before_settle", outcome: "completed" },
		async () => ({ canContinue: true, contextMessages: [], llmMessages: [], pendingMessages: [], contextEntries: [] }),
	);
	const mine = (boundary.entries || []).find((e) => e && e.customType === "written-call-correction");
	assert(mine, "the host answered codemode.mode only after activation, and the correction was not there: continue " + boundary.continue + ", entries " + JSON.stringify((boundary.entries || []).map((e) => e && (e.customType || e.type))));
	assert(logs.some((l) => l.includes("written-call-caught")), "the correction was asked but wrote no line: " + JSON.stringify(logs));
});

// Row 2.1 of a-written-call-to-a-hidden-tool-name-is-corrected-in-the-run: the same repair through pi's own loader,
// with the host answering what the bridge's pi process really answers. That process declares pi's four script tools
// and records them at direct exposure, which is what pi's loadout hides from the model in mode "only"
// (dist/extensions/codemode/tool.js, prepareCodemodeLoadout near line 284). A fixture that states the exposure
// wrongly teaches the code a wrong rule, which is how the miss reached the reader on 2026-11-19 at 02:43:55.
test("a written call to a name the host declares at direct exposure is repaired at the settle boundary", { skip: skipWithoutHarness }, async () => {
	const logs = [];
	const { runner } = await runnerWithLogs(logs, "activation", {
		declared: ["codemode", "read", "write", "edit", "bash"],
		registered: [
			{ name: "codemode", exposure: "model-only", sourceInfo: { path: "builtin:codemode" } },
			...["read", "write", "edit", "bash"].map((name) => ({ name, exposure: "direct", sourceInfo: { path: "builtin:" + name } })),
		],
	});
	await runner.emit({ type: "message_end", message: { role: "assistant", content: [{ type: "text", text: MARKUP.replace("tools_write", "write") }] }, turnIndex: 0 });
	const boundary = await runner.emitBoundary(
		{ type: "agent_before_settle", outcome: "completed" },
		async () => ({ canContinue: true, contextMessages: [], llmMessages: [], pendingMessages: [], contextEntries: [] }),
	);
	const mine = (boundary.entries || []).find((entry) => entry && entry.customType === "written-call-correction");
	assert(mine, "pi dispatched the settle boundary for a run that wrote a call to a declared, direct-exposure name and the correction proposed nothing: entries " + JSON.stringify((boundary.entries || []).map((entry) => entry && (entry.customType || entry.type))) + ", continue " + boundary.continue + ", valid " + boundary.valid);
	assert(String(mine.content).includes("tools.write({"), "the repair for the hidden name named no script form: " + String(mine.content));
	assert.equal(boundary.continue, true, "pi carried no continuation out of that boundary: " + JSON.stringify(boundary));
	assert(logs.some((l) => l.includes("written-call-caught") && l.includes("name=write") && l.includes("form=tools.write({ ... })")), "the repair wrote no line naming the hidden name and its form: " + JSON.stringify(logs));
});

