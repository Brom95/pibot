// Row 1.1 of make-a-run-choose-the-ready-tool-by-wording-or-by-declaring: what the two levers cost, read from this
// machine and not estimated.
//
// The levers the reader named on 2026-11-19: the wording a session is handed (free of new tool text, but it rides
// every request), and the harness selection that decides which tools are declared to the model (their own descriptions
// then ride every request, in a mode that shows declarations). No lever here blocks or rewrites a call.
//
// Run: node tools/agent-measure/lever-price.mjs [--pi <path>] [--dump <path>]
//   --pi     the pi binary to start for the tool-table probe (default: pi on PATH)
//   --dump   an existing dump from tools/agent-measure/pi-tool-table-probe.mjs; when absent, a probe run makes one
import { spawnSync } from "node:child_process";
import { existsSync, mkdtempSync, readFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { buildTools, makeDeps, makeHostRestartState, makeWorkState, modeNoticeText } from "../agent-extensions/workbench.ts";

const NAV_LINE = "When the task is about code you have not read, look at its structure before its text: symbol_search and ast_grep_search read the source by what it is, read_symbol and module_report answer what one symbol or a module holds, effective_config says what a setting resolves to. A grep over the tree is the last resort, not the first move.";
const NAV_TOOLS = ["symbol_search", "ast_grep_search", "ast_grep_outline", "read_symbol", "read_enclosing", "module_report", "project_report", "effective_config", "lsp_navigation"];

function args(argv) {
	const out = { pi: process.env.PIBOT_PI_BIN || "pi", dump: "" };
	for (let i = 0; i < argv.length; i += 1) {
		if (argv[i] === "--pi") { out.pi = argv[i + 1]; i += 1; }
		else if (argv[i] === "--dump") { out.dump = argv[i + 1]; i += 1; }
	}
	return out;
}

function probeDump(piBin) {
	const dir = mkdtempSync(join(tmpdir(), "lever-price-"));
	const dump = join(dir, "tool-table.json");
	const probe = join(import.meta.dirname, "pi-tool-table-probe.mjs");
	const started = Date.now();
	const run = spawnSync(piBin, ["-e", probe, "--print", "--thinking", "off", "reply with the single word ok"], {
		env: { ...process.env, PI_TOOL_DUMP: dump }, cwd: dir, timeout: 120000, stdio: "ignore",
	});
	if (!existsSync(dump)) {
		console.log("the probe run made no tool table (" + piBin + ", exit " + run.status + "); pass --pi <path> or --dump <file>");
		return null;
	}
	console.log("probe run: " + piBin + " -e pi-tool-table-probe.mjs --print --thinking off, " + Math.round((Date.now() - started) / 100) / 10 + " seconds");
	return JSON.parse(readFileSync(dump, "utf8"));
}

const a = args(process.argv.slice(2));
const tools = buildTools(makeDeps({}), makeHostRestartState(), makeWorkState());
const names = tools.map((t) => ({ name: t.name }));
const asIs = modeNoticeText({ ours: names, shown: [], hidden: names, foreign: [] }, true);
const wordsOnly = asIs + "\n\n" + NAV_LINE;
const namedAlso = modeNoticeText({ ours: names, shown: [], hidden: names, foreign: NAV_TOOLS.map((n) => ({ name: n })) }, true);
console.log("wording lever, measured as the extension composes the message:");
console.log("  as it stands now: " + asIs.length + " characters per request of a script-only session");
console.log("  plus one instruction sentence, no new names: " + wordsOnly.length + " characters (+" + (wordsOnly.length - asIs.length) + ")");
console.log("  plus the nine navigation names carried as catalog lines: " + namedAlso.length + " characters (+" + (namedAlso.length - asIs.length) + ")");
const dump = a.dump && existsSync(a.dump) ? JSON.parse(readFileSync(a.dump, "utf8")) : probeDump(a.pi);
if (dump) {
	const declared = dump.harnessTools.filter((t) => t.declared);
	const cost = (list) => list.reduce((all, t) => all + t.description + t.parameters + t.guidelines + t.snippet, 0);
	const nav = dump.harnessTools.filter((t) => NAV_TOOLS.includes(t.name));
	console.log("declaring lever, read from a live process (38 tools are reported; a mode that shows declarations carries their text):");
	console.log("  declared to that process: " + declared.length + " tools, " + cost(declared) + " characters");
	console.log("  the navigation tools in that table: " + nav.length + " tools, " + cost(nav) + " characters, exposure " + [...new Set(nav.map((t) => t.exposure))].join("/"));
	console.log("  of them declared already: " + nav.filter((t) => t.declared).map((t) => t.name).join(", ") + "; shown to the model only where declarations are not hidden");
}
console.log("neither lever blocks or rewrites a call: the reader's rule of 2026-11-19.");