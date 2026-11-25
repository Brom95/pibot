// Row 1.1 of tool-catalog-in-the-mode-message-names-what-a-tool-replaces. A run of this session reached for the shell
// although a ready-made tool answered the work: measured 2026-11-19 in one session file of 573 script runs, a shell
// call stood in 396 of them, grep in 246 and sed in 149, while the code-navigation tools the process offered answered
// 2 calls between them. The mode message names the ready-made tools today, but as a flat list of 11 names in one line
// (467 characters) with no word about what any of them does instead of the shell, so nothing in the prompt meets the
// thought the run actually had - 'grep these files'.
//
// The fixture is this machine as the bridge runs it, copied from codemode-mode-notice.test.mjs: pi answers
// getSettings with codemode.mode "only", declares codemode and tool_search, and reports every tool this extension
// registers as registered-but-not-declared. The project holds no OpenSpec root, so any message handed back is the
// mode message under test.
import test from "node:test";
import assert from "node:assert/strict";
import { mkdtempSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, dirname } from "node:path";
import { fileURLToPath } from "node:url";
import { makeDeps, default as activate, toolCatalog, TOOL_CATALOG, TOOL_SHAPES } from "./workbench.ts";

const HERE = dirname(fileURLToPath(import.meta.url));
const SRC = join(HERE, "workbench.ts");
// A directory that is not this extension's: where pi reports the source of a tool another extension registers.
const FOREIGN_DIR = join(tmpdir(), "pi-lens-fixture");
const FOREIGN = ["symbol_search", "ast_grep_search", "read_symbol", "module_report", "vcc_recall", "ask_user_question"];
// Row 1.1 of the-mode-notice-names-the-web-doors. The door set this machine actually reports, copied from the
// live tool table taken 2026-11-25 with PI_TOOL_DUMP=/tmp/tool-dump.json pi -e
// tools/agent-measure/pi-tool-table-probe.mjs --print --thinking off "ok": 39 registered doors, 10 of them
// sourced builtin:, 16 registered by another extension, and 11 of those declared to the model and active.
// The web pair is what the backlog's Q5 is about: installed machine-wide by pi-unsloth-webtools, seen on a
// call entry in 58 of the 99 session files, and named by no line of the mode message this repository writes.
const MACHINE_ACTIVE_FOREIGN = [
	"web_search", "web_fetch", "vcc_recall", "lens_diagnostics", "symbol_search", "effective_config",
	"project_report", "module_report", "read_symbol", "read_enclosing", "pi_lens_activate_tools",
];
// The same dump: doors another extension registers that the harness leaves inactive. Every one of them
// already carries a tag today, so the tail below is about the active pair and nothing else.
const MACHINE_INACTIVE_FOREIGN = ["ast_grep_search", "ast_grep_replace", "ast_grep_outline", "lsp_navigation", "lens_diagnostic_mark"];
const DOORS = [
	"agent_surface", "openspec_change", "openspec_install_state", "openspec_install_update", "openspec_project",
	"openspec_query", "openspec_row_close", "openspec_work", "openspec_write", "restart_own_host", "service_journal",
];

function hostFixture(mode, extraDoors, foreign, installedDir, placedDoors, activeForeign) {
	const handlers = {};
	let declared = ["codemode", "tool_search"];
	// Row 6.1: with a second extension directory named, the extra doors are the units installed there - the
	// bridge unit of this repository, not another extension's tools.
	const registered = DOORS.concat(installedDir ? [] : (extraDoors || [])).map((name) => ({ name, exposure: "deferred", sourceInfo: { path: SRC } })).concat([
		{ name: "codemode", exposure: "model-only", sourceInfo: { path: "builtin:codemode" } },
		{ name: "tool_search", exposure: "direct", sourceInfo: { path: "builtin:tool-search" } },
	]);
	// Row 1.2: registered with pi, its source under a directory that is not this extension's, and not declared
	// to the model - which is how this machine's pi-lens, reader-question and recall tools reach the reading.
	for (const name of foreign || []) {
		registered.push({ name, exposure: "deferred", sourceInfo: { path: join(FOREIGN_DIR, "index.ts") } });
	}
	if (installedDir) {
		for (const name of extraDoors || []) {
			registered.push({ name, exposure: "deferred", sourceInfo: { path: join(installedDir, "pibot-integration.ts") } });
		}
	}
	// Row 1.1 of the-mode-notice-names-the-web-doors: a door another extension registers AND the harness
	// declares - exposure direct and standing in the active list, exactly as this machine's tool table reports its
	// web doors. In the script-only mode the harness hides such a door's own declaration inside the script tool's
	// description, which is why the mode message is the only text that can name it.
	for (const name of activeForeign || []) {
		registered.push({ name, exposure: "direct", sourceInfo: { path: join(FOREIGN_DIR, "index.ts") } });
		declared.push(name);
	}
	// Row 2.2: a door placed under a named directory, whatever that directory is - a code unit or the
	// directory a markdown destination lives in.
	for (const d of placedDoors || []) {
		registered.push({ name: d.name, exposure: "deferred", sourceInfo: { path: join(d.dir, "index.ts") } });
	}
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

async function modeMessage(f, overrides) {
	activate(f.pi, makeDeps(Object.assign({ log: () => {} }, overrides || {})));
	for (const handler of f.handlers.before_agent_start || []) {
		const out = await handler({ messageType: "user", prompt: "run 1" }, { cwd: f.outside });
		if (out && out.message && String(out.message.customType || "").indexOf("mode") >= 0) return String(out.message.content);
	}
	return null;
}

// The catalog line of one tool: the single message line that carries its name.

// Row 1.3 of make-a-run-choose-the-ready-tool-by-wording-or-by-declaring. How a script finds a tool is not free, and
// today the run picks the expensive route: over 86 session files carrying 4 183 codemode calls, ALL_TOOLS appears in
// 15 sessions, describeTool in 9 and searchTools in 7. The prices, read from live processes on 2026-11-19:
// ALL_TOOLS answers 61676 characters for the 27 tools of one session, and in a 38-tool process one run's dump came
// back as "truncated output (original token count: 14284)"; describeTool("symbol_search") answers 1550 characters,
// and searchTools with five results answers 11447 while its own default limit is 8. The message names all three
// routes today and prices none of them, so nothing in the prompt says which of the two cheap ones to take first.
test("the mode message prices the ways a script finds a tool and sends the run to the cheap one first", async () => {
	const content = await modeMessage(hostFixture("only"));
	assert.ok(content, "no mode message was handed to a script-only run");
	const route = content.split("\n").filter((line) => /ALL_TOOLS|describeTool|searchTools/.test(line)).join("\n");
	assert.ok(route, "the message says nothing about how a script finds a tool");
	assert.match(route, /searchTools\([^)]*limit/, "the message sends the run to searchTools without capping how many tools it brings back; its default is 8, measured at 11447 characters for 5: " + JSON.stringify(route));
	assert.match(route, /ALL_TOOLS[^\n]{0,400}([0-9]{4,}|tens of thousands)/, "the message names ALL_TOOLS without a price for it; the dumps measured live were 61676 characters and a 14284-token truncation: " + JSON.stringify(route));
	assert.ok(route.indexOf("searchTools") < route.indexOf("ALL_TOOLS"), "ALL_TOOLS is offered before searchTools, so the whole-list route reads as the ordinary one: " + JSON.stringify(route));
	assert.ok(content.length < 2900, "the mode message grew to " + content.length + " characters; the point of this row is that the compact lever is the one installed, and tools/agent-measure/tool-surface.mjs quotes the figure the file composes today");
});


// Row 2.1 of the-install-record-is-read-for-its-destinations. Row 6.1 of bridge-doors-and-session-handoff promised
// this counting, and its test handed deps.surfaceRecords records ALREADY SHAPED AS DESTINATIONS, so the reading written
// for it never once ran on a real record. deps.surfaceRecords names the record FILES the installers leave beside what
// they wrote; the destinations are the LINES inside one, shaped installedPath TAB sha256 TAB sourcePath. This case
// writes such a file into a temp directory and points the reading at it. Red first the door of the second unit is
// answered as uncounted and the message prints the counts of one directory only.
test("the run-start message counts the doors installed under a second extension directory", async () => {
	const units = mkdtempSync(join(tmpdir(), "pibot-units-"));
	const unitDir = join(units, "pibot-integration");
	const record = join(units, ".pibot-installed");
	// The record exactly as install.sh, tools/agent-extensions/install.sh, agent-skills/install.sh and agent-env.sh
	// write it: one destination per line, TAB-separated, with the checksum and the source it came from.
	writeFileSync(record, [
		join(units, "workbench", "index.ts") + "\t" + "a".repeat(64) + "\t" + SRC,
		join(unitDir, "index.ts") + "\t" + "b".repeat(64) + "\t" + join(HERE, "pibot-integration.ts"),
	].join("\n") + "\n");
	const f = hostFixture("only", ["start_next_session"], [], unitDir);
	const content = await modeMessage(f, { surfaceRecords: () => [{ surface: "extension files", path: record }] });
	assert.ok(content, "no mode message was handed to a script-only run");
	const counts = (content.match(/registered (\d+), declared to the model (\d+), hidden (\d+)/) || [])[0];
	assert.ok(counts, "the mode message carries no surface counts line: " + JSON.stringify(content.split("\n").slice(0, 4)));
	const want = "registered " + (DOORS.length + 1);
	if (counts.indexOf(want) < 0) {
		t_fail(counts, want, unitDir);
	}
	const line = linesNaming(content, "start_next_session").find((l) => /replaces/.test(l));
	assert.ok(line, "the door installed under a second extension directory reaches the run with no catalog line of its own: " + JSON.stringify(linesNaming(content, "start_next_session")));
});

// Row 2.2 of the-install-record-is-read-for-its-destinations. The installers' record convention also holds the
// skills and the rules file. A recorded destination that is not code names no extension unit: the directory of a
// skill file must not become a directory whose tools are counted as this repository's doors, because that sweeps
// every tool under the agent home into the counts. Red first the markdown directory counts as a unit and the door
// placed under it is counted with them.
test("a recorded destination that is not code names no extension unit", async () => {
	const units = mkdtempSync(join(tmpdir(), "pibot-units-"));
	const codeUnit = join(units, "pibot-integration");
	const skillsDir = join(units, "skills");
	const record = join(units, ".pibot-installed");
	writeFileSync(record, [
		join(codeUnit, "index.ts") + "\t" + "a".repeat(64) + "\t" + join(HERE, "pibot-integration.ts"),
		join(skillsDir, "SKILL.md") + "\t" + "b".repeat(64) + "\t" + join(HERE, "..", "agent-skills", "SKILL.md"),
	].join("\n") + "\n");
	const f = hostFixture("only", [], [], null, [
		{ name: "start_next_session", dir: codeUnit },
		{ name: "reader_asks", dir: skillsDir },
	]);
	const content = await modeMessage(f, { surfaceRecords: () => [{ surface: "extension files", path: record }] });
	assert.ok(content, "no mode message was handed to a script-only run");
	const counts = (content.match(/registered (\d+), declared to the model (\d+), hidden (\d+)/) || [])[0];
	const want = "registered " + (DOORS.length + 1);
	if (!counts || counts.indexOf(want) < 0) {
		assert.fail("the directory of a markdown destination counted as an extension unit: the mode message prints \"" + counts + "\" where " + want + " is the count with only the code unit added, so " + JSON.stringify(skillsDir) + " became a directory of this repository");
	}
});

// Row 2.2, the other edge: a machine running the checkout without an install has no readable record. The doors of
// the extension that composes the message are still its doors, and a run is not told nothing about the surface it
// is using.
test("a record that cannot be read still counts the extension that composes the message", async () => {
	const f = hostFixture("only", [], []);
	const content = await modeMessage(f, { surfaceRecords: () => [{ surface: "extension files", path: join(tmpdir(), "no-such-install", ".pibot-installed") }] });
	assert.ok(content, "no mode message was handed to a script-only run that has no install record");
	const counts = (content.match(/registered (\d+), declared to the model (\d+), hidden (\d+)/) || [])[0];
	const want = "registered " + DOORS.length;
	if (!counts || counts.indexOf(want) < 0) {
		assert.fail("an unreadable record emptied the counts: the mode message prints \"" + counts + "\" where " + want + " is what this process registers under its own directory");
	}
});

// Row 2.5 of the-install-record-is-read-for-its-destinations: an answer that counts doors drawn from two extension
// directories while naming none of them sends a session looking for the bridge door in the workbench unit. The counts
// and the directories they were drawn from arrive from one reading, so they belong in the same message.
test("the message that counts this repository's doors names the directories it counted them from", async () => {
	const units = mkdtempSync(join(tmpdir(), "pibot-units-"));
	const codeUnit = join(units, "pibot-integration");
	const ownUnit = join(units, "workbench");
	const record = join(units, ".pibot-installed");
	writeFileSync(record, [
		join(ownUnit, "index.ts") + "\t" + "a".repeat(64) + "\t" + SRC,
		join(codeUnit, "index.ts") + "\t" + "b".repeat(64) + "\t" + join(HERE, "pibot-integration.ts"),
	].join("\n") + "\n");
	const f = hostFixture("only", ["start_next_session"], [], codeUnit);
	const content = await modeMessage(f, { surfaceRecords: () => [{ surface: "extension files", path: record }] });
	assert.ok(content, "no mode message was handed to a script-only run");
	if (content.indexOf(codeUnit) < 0 || content.indexOf(ownUnit) < 0) {
		assert.fail("the message counts doors it drew from two extension directories and names neither: " + JSON.stringify(content.split("\n").slice(0, 3)) + " - " + JSON.stringify([ownUnit, codeUnit]) + " are the directories this reading counted");
	}
});

function t_fail(counts, want, unitDir) {
	assert.fail("the door installed under " + unitDir + " is not counted: the mode message prints \"" + counts + "\" - the counts of one extension directory only, and " + want + " is what the installers' record says this process holds");
}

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

test("the catalog covers a ready-made tool another extension registers, not only this repository's own", async () => {
	const content = await modeMessage(hostFixture("only", [], FOREIGN));
	assert.ok(content, "no mode message was handed to a script-only run");
	const omitted = FOREIGN.filter((name) => !linesNaming(content, name).some((line) => /replaces/.test(line)));
	assert.deepEqual(omitted, [], "the mode message carries no catalog line for a ready-made tool another extension registers: " + omitted.join(", ") + ". The lines it makes today: " + JSON.stringify(content.split("\n").filter((l) => l.startsWith("- ")).map((l) => l.slice(0, 58))));
});

test("the catalog check names a ready-made tool that arrives with no tag", async () => {
	const content = await modeMessage(hostFixture("only", ["service_census"]));
	assert.ok(content, "no mode message was handed to a script-only run");
	const lines = linesNaming(content, "service_census").filter((line) => /no tag/i.test(line));
	assert.deepEqual(lines.length ? [] : ["service_census"], [], "the mode message names service_census without saying that no catalog tag covers it: " + JSON.stringify(linesNaming(content, "service_census")));
	assert.match(content, /a check over this catalog fails|check over the catalog/, "no line says that a check fails for an untagged tool");
});

// Row 1.3 of guards-declare-instead-of-refusing. Two things the change says a pointer may not do: name a door the
// surface does not carry, and name a door without saying the shape a script writes for it. Measured in the session
// that opened this change: the source-search pointer sent the writer to ast_grep_search three times over Go method
// patterns (a method definition, a method call, a member selection) that the tool never matches, while the doors
// that answer a question by NAME - symbol_search, read_symbol - were named nowhere in the mode message.
test("a catalog line states, for every door it names, the arguments a script writes for it", () => {
	// Row 2.3 of the-mode-notice-names-the-web-doors: the four doors the widened catalog brings in are named with
	// the arguments a script writes for them, and this case is what refuses a bare name.
	const lines = toolCatalog(["symbol_search", "ast_grep_search", "read_symbol", "service_journal", "openspec_query", "web_search", "web_fetch", "lens_diagnostics", "pi_lens_activate_tools"]);
	for (const group of TOOL_CATALOG) {
		for (const name of group.tools) {
			assert(TOOL_SHAPES[name], "the catalog carries " + name + " with no shape written for it: " + group.work);
		}
	}
	for (const name of ["web_search", "web_fetch", "lens_diagnostics", "pi_lens_activate_tools"]) {
		assert(new RegExp(name + " \\{[^}]+\\}").test(lines.join(" | ")), "the catalog names " + name + " without stating the shape a script writes for it: " + lines.join(" | "));
	}
	assert(lines.length >= 4, "the catalog printed too few lines to cover the doors reported: " + JSON.stringify(lines));
	for (const line of lines) {
		if (/no tag covers/.test(line)) continue;
		const listed = line.replace(/^.*: /, "").split(" - replaces ")[0];
		const entries = listed.match(/[a-z_][a-z0-9_]*(?: \{[^}]*\})?/g) || [];
		assert(entries.length, "the catalog line names no door: " + line);
		for (const entry of entries) {
			const name = entry.replace(/ \{[^}]*\}$/, "");
			assert(/ \{[^}]+\}$/.test(entry), "the catalog names " + name + " without stating the shape a script writes: " + line);
		}
	}
});

// The same guard fixture as tools/agent-extensions/source-search-guard.test.mjs: one shell call, its tool_call
// handlers, then its tool_result handlers.
function guardHost(mode) {
	const handlers = {};
	const logs = [];
	const pi = {
		registerTool: () => undefined,
		on: (name, handler) => { (handlers[name] = handlers[name] || []).push(handler); },
		getSettings: () => ({ codemode: { mode: mode || "only" } }),
		getAllTools: () => [{ name: "codemode", exposure: "model-only" }, { name: "symbol_search", exposure: "codemode" }, { name: "ast_grep_search", exposure: "codemode" }],
		getActiveTools: () => ["codemode"],
	};
	activate(pi, makeDeps({ log: (m) => logs.push(String(m)) }));
	return { handlers, logs, outside: mkdtempSync(join(tmpdir(), "catalog-guard-")) };
}

async function runSearch(f, command, callId) {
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

test("the doors a pointer names are doors the catalog carries, each stated with its shape", async () => {
	const f = guardHost();
	const run = await runSearch(f, 'grep -rn "DocumentSendMaxBytes" internal/telegram/*.go', "cat-1");
	assert(run.blocked === undefined && run.result, "the search was held back or carried nothing: " + JSON.stringify(run));
	const lines = toolCatalog(["symbol_search", "ast_grep_search", "read_symbol", "service_journal", "openspec_query"]);
	const carried = lines.join(" | ");
	for (const name of ["ast_grep_search", "symbol_search", "read_symbol"]) {
		if (!new RegExp("\\b" + name + "\\b").test(run.result)) continue;
		assert(new RegExp(name + " \\{[^}]+\\}").test(carried), "the pointer names " + name + " while the catalog states no shape for it: " + carried);
	}
});

// Row 1.1 of the-mode-notice-names-the-web-doors, written red on purpose against the reading as it stands:
// surfaceReading keeps only the foreign doors the harness does NOT declare, so the two doors this machine
// declares never reach the catalog at all. The failure quotes the composed length of the message, because the
// row that prices the message reads the before figure out of this run.
test("the mode message names a ready-made door the harness declares", async () => {
	const content = await modeMessage(hostFixture("only", [], [], null, null, MACHINE_ACTIVE_FOREIGN));
	assert.ok(content, "no mode message was handed to a script-only run of this door set");
	const missing = ["web_search", "web_fetch"].filter((name) => !linesNaming(content, name).some((line) => /replaces/.test(line)));
	assert.deepEqual(missing, [], "the mode message carries no tagged catalog line for a ready-made door this machine declares: " + missing.join(", ") + ". The message composed over this door set is " + content.length + " characters, and its catalog lines are: " + JSON.stringify(content.split("\n").filter((l) => l.startsWith("- ")).map((l) => l.slice(0, 96))));
});

// Row 2.2 of the-mode-notice-names-the-web-doors. Naming the doors the harness declares (the row before this
// one) brings the doors pi-lens registers that no catalog group carries into the tail the check over the
// catalog refuses. Copied from the same live tool table: lens_diagnostics and pi_lens_activate_tools are
// registered and active on this machine, ast_grep_search, ast_grep_replace, ast_grep_outline, lsp_navigation
// and lens_diagnostic_mark are registered and inactive. Red first the tail names the two.
test("no door this machine reports is left without a tag", async () => {
	const f = hostFixture("only", [], MACHINE_INACTIVE_FOREIGN, null, null, MACHINE_ACTIVE_FOREIGN);
	const content = await modeMessage(f);
	assert.ok(content, "no mode message was handed to a script-only run of this door set");
	const tailLines = content.split("\n").filter((line) => /no tag covers/.test(line));
	assert.deepEqual(tailLines, [], "the catalog leaves doors this machine reports without a line and a tag: " + JSON.stringify(tailLines.map((l) => l.slice(0, 140))) + " - the message composed over this door set is " + content.length + " characters.");
});

// Row 3.1 of the-mode-notice-names-the-web-doors. The catalog is built from what the process reports, so a
// machine with no web extension installed is handed no web line and no lens line either. The absence is the
// answer the requirement asks for, so this case is reported as a check that answered.
test("a door this process does not report is not named", async () => {
	const content = await modeMessage(hostFixture("only"));
	assert.ok(content, "no mode message was handed to a script-only run");
	const named = ["web_search", "web_fetch", "lens_diagnostics", "pi_lens_activate_tools"].filter((name) => linesNaming(content, name).length);
	assert.deepEqual(named, [], "the mode message names doors this process reports nowhere: " + named.join(", ") + ". The catalog it composed: " + JSON.stringify(content.split("\n").filter((l) => l.startsWith("- ")).map((l) => l.slice(0, 90))));
});