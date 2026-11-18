// Row 2.3 of the-notice-for-an-unexecuted-call-names-the-mode: in the codemode-only mode a session is shown only
// codemode and tool_search. Both come from pi itself, so every door this extension registers has to arrive deferred.
// The fixture below is the machine as it stands: the session this repository installs takes its tool calls through a
// codemode script (measured 2026-11-18: registered includes codemode, and 43 door calls in one session record were
// made from inside scripts). A session of another mode is a second fixture, and it is written when the exposure is a
// function of the mode rather than of the door - design.md decision 4.
import test from "node:test";
import assert from "node:assert";
import { makeDeps, makeWorkState, makeHostRestartState, buildTools } from "./workbench.ts";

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
