// The tool surface of this repository, measured as it ships: how much text a session is shown for each tool,
// and what the deferred tools do not cost. The same four parts are counted as tools/agent-extensions/
// tool-surface-budget.test.mjs counts them, so a number quoted in a note can be re-taken by either.
//
// Run: node tools/agent-measure/tool-surface.mjs
// The workbench unit lives in its own repository (change each-extension-stands-in-its-own-repository), so this
// measure reads the sibling checkout the same way tools/agent-extensions/tool-surface-budget.test.mjs reads it.
// The static import of "../agent-extensions/workbench.ts" it carried before named a file this checkout no longer
// holds, and the measure refused to run.
const WORKBENCH_ENTRY = process.env.PI_WORKBENCH_CHECKOUT
	|| resolve(dirname(fileURLToPath(import.meta.url)), "..", "..", "..", "pi-workbench", "units", "workbench", "index.ts");
const workbenchUnit = await import(WORKBENCH_ENTRY);
const { buildTools: buildWorkbenchTools, makeDeps: makeWorkbenchDeps, makeWorkState, modeNoticeText, TOOL_CATALOG } = workbenchUnit;
import { buildTools as buildBridgeTools, makeDeps as makeBridgeDeps, makeHostRestartState } from "../agent-extensions/pibot-integration.ts";
import { readFileSync } from "node:fs";
import { dirname, resolve } from "node:path";
import { fileURLToPath } from "node:url";

// Row 6.3 of bridge-tools-and-session-handoff: this repository registers its tools in two extension units - the
// workbench unit and the bridge unit - and a measure that imported only the first one dropped the bridge tools out of
// the tool set without saying so. Every unit file is read, and each row carries the file its tool was built from.
const UNIT_FILES = [
	resolve(dirname(fileURLToPath(import.meta.url)), "../agent-extensions/workbench.ts"),
	resolve(dirname(fileURLToPath(import.meta.url)), "../agent-extensions/pibot-integration.ts"),
];
const tools = [
	...buildWorkbenchTools(makeWorkbenchDeps({}), makeWorkState()).map((t) => ({ ...t, unit: UNIT_FILES[0] })),
	...buildBridgeTools(makeBridgeDeps({}), makeHostRestartState()).map((t) => ({ ...t, unit: UNIT_FILES[1] })),
];
const parts = (t) => ({
	description: String(t.description || "").length,
	params: Object.values((t.parameters && t.parameters.properties) || {}).reduce((all, p) => all + String((p && p.description) || "").length, 0),
	guidelines: (t.promptGuidelines || []).reduce((all, g) => all + g.length, 0),
	snippet: String(t.promptSnippet || "").length,
});
const rows = tools.map((t) => {
	const p = parts(t);
	return { name: t.name, unit: String(t.unit || ""), exposure: String(t.exposure || "direct"), ...p, total: p.description + p.params + p.guidelines + p.snippet };
});
rows.sort((a, b) => b.total - a.total);
const declared = rows.filter((r) => r.exposure !== "deferred");
const sum = (list) => list.reduce((all, r) => all + r.total, 0);
for (const r of rows) console.log(`  ${r.name.padEnd(26)} ${String(r.unit).split("/").pop().padEnd(21)} ${r.exposure.padEnd(9)} description ${String(r.description).padStart(5)}  parameters ${String(r.params).padStart(5)}  guidelines ${String(r.guidelines).padStart(4)}  snippet ${String(r.snippet).padStart(4)}  = ${r.total}`);
const unitFiles = [...new Set(rows.map((r) => r.unit))];
// Row 2.3 of the-install-record-is-read-for-its-destinations: an entry of surfaceRecords names the record FILE the
// installer left beside what it wrote. Its lines are the destinations - installedPath TAB sha256 TAB sourcePath -
// and only a destination that is code names an extension unit. Before this the line printed "none" on a machine
// where both units are installed, because the filter was applied to the record paths.
const installedDirs = [...new Set((makeWorkbenchDeps({}).surfaceRecords ? makeWorkbenchDeps({}).surfaceRecords() : [])
	.flatMap((rec) => { try { return readFileSync(String((rec && rec.path) || ""), "utf8").split("\n"); } catch { return []; } })
	.map((line) => String((line || "").split("\t")[0] || "").trim())
	.filter((p) => /\.(ts|js|mjs)$/.test(p))
	.map((p) => dirname(p)))];
console.log(`\nthis repository's tools: ${rows.length} drawn from ${unitFiles.length} extension directories: ${unitFiles.map((d) => d.split("/").pop()).join(", ")}`);
console.log(`extension directories the installers recorded for this machine (.installed-record): ${installedDirs.join(", ") || "none"}`);
console.log(`tool names per unit: ${unitFiles.map((d) => d.split("/").pop() + " " + rows.filter((r) => r.unit === d).length).join(", ")}`);
console.log(`\ndeclared to the model: ${declared.length} tools, ${sum(declared)} characters`);
console.log(`deferred, shown only after tool_search loads them: ${rows.length - declared.length} tools, ${sum(rows) - sum(declared)} characters not on every request`);
const sub = (list, key) => list.reduce((all, r) => all + r[key], 0);
const partSums = (list) => `descriptions ${sub(list, "description")}, parameter descriptions ${sub(list, "params")}, prompt guidelines ${sub(list, "guidelines")}, prompt snippets ${sub(list, "snippet")}`;
console.log(`parts, so a trim is aimed at one part: every measured tool - ${partSums(rows)}; deferred only - ${partSums(rows.filter((r) => r.exposure === "deferred"))}`);
console.log(`rough tokens: about ${Math.round(sum(declared) / 4)} at 4 characters per token, the divisor this project's notes use`);

// Row 1.3 of tool-catalog-in-the-mode-message-names-what-a-tool-replaces: the message a script-only session is handed
// at the start of its process, measured as workbench.ts composes it rather than counted by hand. This text is not tool
// descriptions: it is the catalog of ready-made work the run is pointed at, and it rides with the standing rules on
// every request of such a session. A tool another extension registers adds its group to the same message; the line
// below states what this extension alone costs, since the measure runs outside a live session.
const names = rows.map((r) => ({ name: r.name }));
const notice = modeNoticeText({ ours: names, shown: [], hidden: names, foreign: [] }, true);
console.log(`mode message as composed: ${notice.length} characters for ${names.length} tools this extension registers, none from another extension`);
console.log(`catalog groups: ${TOOL_CATALOG.length} lines covering ${new Set(TOOL_CATALOG.flatMap((g) => g.tools)).size} tool names`);

// Row 3.2 of the-mode-notice-names-the-web-tools: what the catalog costs on the machine that has one. The tool
// set is this repository's own live reading of the harness - tools/agent-measure/pi-tool-table-probe.mjs run as
// PI_TOOL_DUMP=tools/agent-measure/fixtures/machine-tool-table-2026-11-25.json pi -e
// tools/agent-measure/pi-tool-table-probe.mjs --print --thinking off "ok" on 2026-11-25 - kept as a fixture so
// the figure is re-takable rather than remembered. The two compositions are the same message built the way the
// catalog was built before that change (foreign tools the harness does not declare) and the way it is built now
// (every tool another extension reports, declared or not).
const TABLE = resolve(dirname(fileURLToPath(import.meta.url)), "fixtures/machine-tool-table-2026-11-25.json");
let table = null;
try {
	table = JSON.parse(readFileSync(TABLE, "utf8"));
} catch {
	table = null;
}
if (!table || !Array.isArray(table.harnessTools)) {
	console.log(`mode message over the machine's tool set: the recorded tool table is not readable at ${TABLE} - re-take it with PI_TOOL_DUMP=<that path> pi -e tools/agent-measure/pi-tool-table-probe.mjs --print --thinking off "ok"`);
} else {
	// "ours" is the same test workbench.ts applies to the live table: a tool installed under one of the
	// directories the installers recorded, whatever its name.
	const isOurs = (t) => installedDirs.some((d) => String(t.source || "").startsWith(d));
	const foreign = table.harnessTools
		.filter((t) => !String(t.source || "").startsWith("builtin:") && !isOurs(t))
		.map((t) => ({ name: String(t.name), declared: t.declared === true }));
	const hiddenDoors = rows.map((r) => ({ name: r.name }));
	const beforeBuild = modeNoticeText({ ours: hiddenDoors, shown: [], hidden: hiddenDoors, foreign: foreign.filter((f) => !f.declared) }, true);
	const afterBuild = modeNoticeText({ ours: hiddenDoors, shown: [], hidden: hiddenDoors, foreign }, true);
	const declaredForeign = foreign.filter((f) => f.declared).length;
	// The candidate this change did not take, priced from the same table: declaring the tools the harness
	// hides means paying their own descriptions on every request - descriptions, parameter descriptions, prompt
	// guidelines and snippets, as the harness reports them for each tool.
	const declaredText = table.harnessTools
		.filter((t) => !String(t.source || "").startsWith("builtin:") && !isOurs(t) && t.declared === true)
		.reduce((all, t) => all + String(t.description || "").length + Number(t.parameters || 0) + Number(t.guidelines || 0) + Number(t.snippet || 0), 0);
	console.log(`mode message over the tool set this machine reported on 2026-11-25: ${beforeBuild.length} characters built the way the catalog was built before the change (${foreign.length - declaredForeign} foreign tools named), ${afterBuild.length} characters built as it is built now (${foreign.length} foreign tools, ${declaredForeign} of them declared to the model) - the growth is ${afterBuild.length - beforeBuild.length} characters, about ${Math.round((afterBuild.length - beforeBuild.length) / 4)} tokens at the divisor this project's notes use`);
	console.log(`the candidate not taken, priced from the same table: declaring the ${declaredForeign} hidden tools would put ${declaredText} characters of their own tool text (descriptions, parameter descriptions, prompt guidelines and snippets, as the harness reports them) on every request, against ${afterBuild.length - beforeBuild.length} characters of catalog wording added here`);
}
