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
});
