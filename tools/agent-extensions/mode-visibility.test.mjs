// Row 2.3 of the-notice-for-an-unexecuted-call-names-the-mode: in the codemode-only mode a session is shown only
// codemode and tool_search. Both come from pi itself, so every machine door this repository registers has to arrive
// deferred. The fixture below is the machine as it stands: the session this repository installs takes its tool calls
// through a codemode script (measured 2026-11-18: registered includes codemode, and 43 door calls in one session
// record were made from inside scripts). A session of another mode is a second fixture, and it is written when the
// exposure is a function of the mode rather than of the door - design.md decision 4.
//
// Row 2.1 of bridge-doors-and-session-handoff split the surface across two units, so every number below says which
// unit it was measured on: nine doors from the workbench, two machine doors from the bridge unit, and the question
// door the bridge unit registers outside buildTools. The pair of counts a session reads about its own process
// (agent_surface action=counts) still speaks of one extension; row 6.1 of the same change moves it to the process.
import test from "node:test";
import assert from "node:assert";
import { makeDeps, makeHostRestartState, buildTools, default as activate } from "./pibot-integration.ts";

// The doors each unit builds, in a given mode. Both units read the mode from the harness, and both keep the same
// reach rule for the doors they build, so a session's declared set is one answer across the split and not two.
function doorsOf(mode) {
	const bridge = buildTools(makeDeps({}), makeHostRestartState(), mode);
	return { bridge, all: bridge };
}

test("a codemode-only session is handed no declared machine door of either unit", () => {
	const doors = doorsOf();
	const declared = doors.all
		.filter((t) => String(t.exposure || "direct") !== "deferred")
		.map((t) => String(t.name));
	assert.deepStrictEqual(
		declared,
		[],
		declared.length + " machine door(s) stand declared to a codemode-only session: " + declared.join(", "),
	);
	const chars = doors.all.reduce(
		(sum, t) =>
			sum +
			String(t.description || "").length +
			(t.promptGuidelines || []).join("\n").length +
			String(t.promptSnippet || "").length,
		0,
	);
	console.log(
		"codemode-only fixture: " + doors.all.length + " machine doors registered by the bridge unit, " +
		declared.length + " of them declared, " + chars + " characters of door text behind the deferral",
	);
});

// The other half of the rule: outside that mode nothing about the doors changes. The split measured on 2026-11-18
// before the row was worked was four doors deferred by hand at their own definitions (openspec_install_state,
// openspec_install_update, openspec_project, agent_surface) and seven declared, costing 30593 characters on every
// request against the bound of 34000 kept in tools/agent-extensions/tool-surface-budget.test.mjs. Row 2.1 moved two
// of those seven declared doors (restart_own_host, service_journal) to the bridge unit, which is why the workbench
// now declares five and the bridge unit declares two.
test("a session in another mode keeps the exposure the doors carry today, unit by unit", () => {
	const doors = doorsOf("plain-tools");
	const bridgeDeferred = doors.bridge.filter((t) => t.exposure === "deferred").map((t) => String(t.name));
	assert.deepStrictEqual(bridgeDeferred, [], "the bridge unit defers nothing of its own in another mode: " + bridgeDeferred.join(", "));
	const bridgeDeclared = doors.bridge.map((t) => String(t.name)).sort();
	assert.deepStrictEqual(bridgeDeclared, ["restart_own_host", "service_journal", "start_next_session"], "the bridge unit declares in another mode: " + bridgeDeclared.join(", "));
});

// Row 3.2 of the-rules-name-the-way-to-a-tool-not-the-tools: the mode these doors follow is the harness's own, read at
// registration, and not a name this repository keeps to itself. pi spells the script-only mode "only" in codemode.mode;
// activate() maps that onto this repository's "codemode-only", and any other value onto the plain-tools fixture above.
// A host that answers nothing keeps today's surface, which is what the wiring tests whose fake host carries only
// registerTool depend on. Row 2.1: both extensions are activated on the same fake host, because the question a session
// asks is about its process, not about one file - and the question door keeps the direct reach its own definition
// gives it in every mode, which is the one name in the declared column.
test("the mode the exposure rule follows is read from the harness, not defaulted in the code", () => {
	const surfaces = {};
	const hosts = {
		only: { registerTool: () => undefined, on: () => undefined, getSettings: () => ({ codemode: { mode: "only" } }) },
		on: { registerTool: () => undefined, on: () => undefined, getSettings: () => ({ codemode: { mode: "on" } }) },
		unknown: { registerTool: () => undefined, on: () => undefined },
	};
	for (const name of Object.keys(hosts)) {
		// One fake host for both units: the mode is a fact about the process the session runs in, and a fixture that
		// handed the second extension a host without settings would be measuring the test's own wiring.
		const host = hosts[name];
		const built = [];
		host.registerTool = (t) => built.push({ name: String(t.name), exposure: String(t.exposure || "direct") });
		activate(host, makeDeps({ log: () => {} }));
		surfaces[name] = {
			deferred: built.filter((t) => t.exposure === "deferred").map((t) => t.name).sort(),
			declared: built.filter((t) => t.exposure !== "deferred").map((t) => t.name).sort(),
		};
	}
	// In that mode every machine door this unit registers stands deferred, and only the question door keeps its own
	// direct reach. The workbench unit's half of the same rule is held by its own suite in its own repository
	// (pi-workbench, units/workbench/mode-visibility.test.mjs) - measured 2026-11-26 against this unit alone.
	const machineDeferred = ["restart_own_host", "service_journal", "start_next_session"];
	assert.strictEqual(surfaces.only.deferred.length, 3, "a host reporting codemode.mode only got " + surfaces.only.deferred.length + " deferred doors of the bridge unit's 3 machine doors; declared: " + surfaces.only.declared.join(", "));
	assert.deepStrictEqual(surfaces.only.deferred, machineDeferred, "the machine doors a codemode-only session is not shown: " + surfaces.only.deferred.join(", "));
	assert.deepStrictEqual(surfaces.only.declared, ["ask_user_question"], "the one name declared to a codemode-only session: " + surfaces.only.declared.join(", "));
	assert.deepStrictEqual(surfaces.on.deferred, [], "the bridge unit defers nothing of its own outside that mode: " + surfaces.on.deferred.join(", "));
	assert.deepStrictEqual(surfaces.on.declared, ["ask_user_question", "restart_own_host", "service_journal", "start_next_session"], "a host reporting codemode.mode on declared: " + surfaces.on.declared.join(", "));
	assert.strictEqual(surfaces.unknown.deferred.length, 3, "a host naming no mode got " + surfaces.unknown.deferred.length + " deferred doors; the surface this repository registers today is the fallback: " + surfaces.unknown.declared.join(", "));
});
