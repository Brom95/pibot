// The tool surface of this repository, measured as it ships: how much text a session is shown for each door,
// and what the deferred doors do not cost. The same four parts are counted as tools/agent-extensions/
// tool-surface-budget.test.mjs counts them, so a number quoted in a note can be re-taken by either.
//
// Run: node tools/agent-measure/tool-surface.mjs
import { buildTools, makeDeps, makeHostRestartState, makeWorkState, modeNoticeText, TOOL_CATALOG } from "../agent-extensions/workbench.ts";

const tools = buildTools(makeDeps({}), makeHostRestartState(), makeWorkState());
const parts = (t) => ({
	description: String(t.description || "").length,
	params: Object.values((t.parameters && t.parameters.properties) || {}).reduce((all, p) => all + String((p && p.description) || "").length, 0),
	guidelines: (t.promptGuidelines || []).reduce((all, g) => all + g.length, 0),
	snippet: String(t.promptSnippet || "").length,
});
const rows = tools.map((t) => {
	const p = parts(t);
	return { name: t.name, exposure: String(t.exposure || "direct"), ...p, total: p.description + p.params + p.guidelines + p.snippet };
});
rows.sort((a, b) => b.total - a.total);
const declared = rows.filter((r) => r.exposure !== "deferred");
const sum = (list) => list.reduce((all, r) => all + r.total, 0);
for (const r of rows) console.log(`  ${r.name.padEnd(26)} ${r.exposure.padEnd(9)} description ${String(r.description).padStart(5)}  parameters ${String(r.params).padStart(5)}  guidelines ${String(r.guidelines).padStart(4)}  snippet ${String(r.snippet).padStart(4)}  = ${r.total}`);
console.log(`\ndeclared to the model: ${declared.length} doors, ${sum(declared)} characters`);
console.log(`deferred, shown only after tool_search loads them: ${rows.length - declared.length} doors, ${sum(rows) - sum(declared)} characters not on every request`);
const sub = (list, key) => list.reduce((all, r) => all + r[key], 0);
const partSums = (list) => `descriptions ${sub(list, "description")}, parameter descriptions ${sub(list, "params")}, prompt guidelines ${sub(list, "guidelines")}, prompt snippets ${sub(list, "snippet")}`;
console.log(`parts, so a trim is aimed at one part: every measured door - ${partSums(rows)}; deferred only - ${partSums(rows.filter((r) => r.exposure === "deferred"))}`);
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
