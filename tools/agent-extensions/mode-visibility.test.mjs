// Row 2.3 of the-notice-for-an-unexecuted-call-names-the-mode: in the codemode-only mode a session is shown only
// codemode and tool_search. Both come from pi itself, so every door this extension registers has to arrive deferred.
// The fixture below is the machine as it stands: the session this repository installs takes its tool calls through a
// codemode script (measured 2026-11-18: registered includes codemode, and 43 door calls in one session record were
// made from inside scripts). A session of another mode is a second fixture, and it is written when the exposure is a
// function of the mode rather than of the door - design.md decision 4.
import test from "node:test";
import assert from "node:assert";
import { makeDeps, makeWorkState, makeHostRestartState, buildTools, default as activate } from "./workbench.ts";

test("a codemode-only session is handed no declared door of this extension", () => {
	const doors = buildTools(makeDeps({}), makeHostRestartState(), makeWorkState());
	const declared = doors
		.filter((t) => String(t.exposure || "direct") !== "deferred")
		.map((t) => String(t.name));
	assert.deepStrictEqual(
		declared,
		[],
		declared.length + " door(s) of this extension stand declared to a codemode-only session: " + declared.join(", "),
	);
	const chars = doors.reduce(
		(sum, t) =>
			sum +
			String(t.description || "").length +
			(t.promptGuidelines || []).join("\n").length +
			String(t.promptSnippet || "").length,
		0,
	);
	console.log(`codemode-only fixture: ${doors.length} doors registered, ${declared.length} of them declared, ${chars} characters of door text behind the deferral`);
});

// The other half of the rule: outside that mode nothing about the doors changes. The split measured on 2026-11-18
// before the row was worked was four doors deferred by hand at their own definitions (openspec_install_state,
// openspec_install_update, openspec_project, agent_surface) and seven declared, costing 30593 characters on every
// request against the bound of 34000 kept in tools/agent-extensions/tool-surface-budget.test.mjs.
test("a session in another mode keeps the exposure the doors carry today", () => {
	const doors = buildTools(makeDeps({}), makeHostRestartState(), makeWorkState(), "plain-tools");
	const deferred = doors.filter((t) => t.exposure === "deferred").map((t) => String(t.name)).sort();
	assert.deepStrictEqual(
		deferred,
		["agent_surface", "openspec_install_state", "openspec_install_update", "openspec_project"],
		"deferred in another mode: " + deferred.join(", "),
	);
	const declared = doors.filter((t) => t.exposure !== "deferred").map((t) => String(t.name));
	assert.strictEqual(declared.length, 7, "declared in another mode: " + declared.join(", "));
});

// Row 3.2 of the-rules-name-the-way-to-a-tool-not-the-tools: the mode these doors follow is the harness's own, read at
// registration, and not a name this repository keeps to itself. pi spells the script-only mode "only" in codemode.mode;
// activate() maps that onto this repository's "codemode-only", and any other value onto the plain-tools fixture above.
// A host that answers nothing keeps today's surface, which is what the wiring tests whose fake host carries only
// registerTool depend on.
test("the mode the exposure rule follows is read from the harness, not defaulted in the code", () => {
	const surfaces = {};
	const hosts = {
		only: { registerTool: () => undefined, on: () => undefined, getSettings: () => ({ codemode: { mode: "only" } }) },
		on: { registerTool: () => undefined, on: () => undefined, getSettings: () => ({ codemode: { mode: "on" } }) },
		unknown: { registerTool: () => undefined, on: () => undefined },
	};
	for (const name of Object.keys(hosts)) {
		const host = hosts[name];
		const built = [];
		host.registerTool = (t) => built.push({ name: String(t.name), exposure: String(t.exposure || "direct") });
		activate(host, makeDeps({ log: () => {} }));
		surfaces[name] = {
			deferred: built.filter((t) => t.exposure === "deferred").map((t) => t.name).sort(),
			declared: built.filter((t) => t.exposure !== "deferred").map((t) => t.name).sort(),
		};
	}
	const handDeferred = ["agent_surface", "openspec_install_state", "openspec_install_update", "openspec_project"];
	assert.strictEqual(surfaces.only.deferred.length, 11, "a host reporting codemode.mode only got " + surfaces.only.deferred.length + " deferred doors of 11; declared: " + surfaces.only.declared.join(", "));
	assert.deepStrictEqual(surfaces.on.deferred, handDeferred, "a host reporting codemode.mode on deferred the doors its own definitions defer by hand; expected " + handDeferred.join(", ") + ", got " + surfaces.on.deferred.join(", "));
	assert.strictEqual(surfaces.on.declared.length, 7, "a host reporting codemode.mode on declared " + surfaces.on.declared.length + " doors, where its own definitions declare 7: " + surfaces.on.declared.join(", "));
	assert.strictEqual(surfaces.unknown.deferred.length, 11, "a host naming no mode got " + surfaces.unknown.deferred.length + " deferred doors; the surface this repository registers today is the fallback: " + surfaces.unknown.declared.join(", "));
});
