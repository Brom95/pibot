// A probe extension for tools/agent-measure/lever-price.mjs: it writes, to the path named by PI_TOOL_DUMP, what this pi
// process reports for every tool it holds - name, how it is exposed, whether the session was shown it, and how much
// text the tool's own description and parameter descriptions carry. It reads and writes nothing else, and it changes
// no tool: the measurement is a question asked of the process, not a change to it.
//
// Used as: pi -e tools/agent-measure/pi-tool-table-probe.mjs --print --thinking off "ok"
//          PI_TOOL_DUMP=/tmp/tool-dump.json
import { writeFileSync } from "node:fs";

export default function activate(pi) {
	const dump = process.env.PI_TOOL_DUMP || "";
	if (!dump) return;
	const report = () => {
		const all = typeof pi.getAllTools === "function" ? pi.getAllTools() : [];
		const active = typeof pi.getActiveTools === "function" ? pi.getActiveTools() : [];
		const shown = new Set(active.map((n) => String(n)));
		const rows = all.map((t) => {
			const params = t.parameters && t.parameters.properties ? t.parameters.properties : {};
			const paramLen = Object.values(params).reduce((all2, p) => all2 + String((p && p.description) || "").length, 0);
			return {
				name: String(t.name),
				exposure: String(t.exposure || ""),
				source: String((t.sourceInfo && t.sourceInfo.path) || ""),
				declared: shown.has(String(t.name)),
				description: String(t.description || "").length,
				parameters: paramLen,
				guidelines: Array.isArray(t.promptGuidelines) ? t.promptGuidelines.reduce((a, g) => a + String(g).length, 0) : 0,
				snippet: String(t.promptSnippet || "").length,
			};
		});
		writeFileSync(dump, JSON.stringify({ harnessTools: rows, declaredList: [...shown] }, null, 1));
	};
	// Only inside a run: pi forbids reading the tool table while extensions load ("Extension runtime not initialized.").
	if (typeof pi.on === "function") pi.on("before_agent_start", () => { report(); });
}