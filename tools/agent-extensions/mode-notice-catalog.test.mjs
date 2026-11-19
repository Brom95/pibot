// Row 1.1 of tool-catalog-in-the-mode-message-names-what-a-tool-replaces. A run of this session reached for the shell
// although a ready-made tool answered the work: measured 2026-11-19 in one session file of 573 script runs, a shell
// call stood in 396 of them, grep in 246 and sed in 149, while the code-navigation tools the process offered answered
// 2 calls between them. The mode message names the ready-made tools today, but as a flat list of 11 names in one line
// (467 characters) with no word about what any of them does instead of the shell, so nothing in the prompt meets the
// thought the run actually had - 'grep these files'.
//
// The fixture is this machine as the bridge runs it, copied from codemode-mode-notice.test.mjs: pi answers
// getSettings with codemode.mode "only", declares codemode and tool_search, and reports every door this extension
// registers as registered-but-not-declared. The project holds no OpenSpec root, so any message handed back is the
// mode message under test.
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

function hostFixture(mode, extraDoors) {
	const handlers = {};
	let declared = ["codemode", "tool_search"];
	const registered = DOORS.concat(extraDoors || []).map((name) => ({ name, exposure: "deferred", sourceInfo: { path: SRC } })).concat([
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
	return { pi, handlers, outside: mkdtempSync(join(tmpdir(), "no-openspec-root-")) };
}

async function modeMessage(f) {
	activate(f.pi, makeDeps({ log: () => {} }));
	for (const handler of f.handlers.before_agent_start || []) {
		const out = await handler({ messageType: "user", prompt: "run 1" }, { cwd: f.outside });
		if (out && out.message && String(out.message.customType || "").indexOf("mode") >= 0) return String(out.message.content);
	}
	return null;
}

// The catalog line of one tool: the single message line that carries its name.
function linesNaming(content, name) {
	return content.split("\n").filter((line) => line.indexOf(name) >= 0);
}

test("the mode message carries a catalog line with a tag for every ready-made tool the process reports", async () => {
	const content = await modeMessage(hostFixture("only"));
	assert.ok(content, "no mode message was handed to a script-only run");
	const untagged = DOORS.filter((name) => !linesNaming(content, name).some((line) => /replaces/.test(line)));
	assert.deepEqual(untagged, [], "the mode message names these ready-made tools on a line that says nothing about the shell work they take over: " + untagged.join(", ") + ". The line it makes today: " + JSON.stringify(linesNaming(content, DOORS[0])[0] || "(no line names " + DOORS[0] + ")"));
	assert.match(content, /grep/, "no catalog line names grep as shell work a tool takes over: " + JSON.stringify(content.split("\n").slice(0, 6)));
});

test("the catalog check names a ready-made tool that arrives with no tag", async () => {
	const content = await modeMessage(hostFixture("only", ["service_census"]));
	assert.ok(content, "no mode message was handed to a script-only run");
	const lines = linesNaming(content, "service_census").filter((line) => /no tag/i.test(line));
	assert.deepEqual(lines.length ? [] : ["service_census"], [], "the mode message names service_census without saying that no catalog tag covers it: " + JSON.stringify(linesNaming(content, "service_census")));
	assert.match(content, /a check over this catalog fails|check over the catalog/, "no line says that a check fails for an untagged tool");
});