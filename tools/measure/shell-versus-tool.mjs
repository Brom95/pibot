// Row 1.4 of tool-catalog-in-the-mode-message-names-what-a-tool-replaces: how often a run reaches for the shell for
// work the mode-message catalog tags to a ready-made tool. This is the figure the change opened with, kept where the
// next reading can take it again. It is not a test: it counts what runs asked for.
//
// What it reads is the session files the machine already writes. Those records hold the calls a run made, not their
// results: the reading can say a run carried a grep, and cannot say whether a tagged tool would have answered it
// usefully. The tools it counts come from TOOL_CATALOG in the extension itself, so a tool that gains its catalog line
// is counted by this reading without a second list kept here.
//
// Run: node tools/measure/shell-versus-tool.mjs [--all] [--limit N] [--file PATH] [--since YYYY-MM-DD]
//   default   the 15 newest session files
//   --all     every session file the directory holds
//   --limit N the N newest session files
//   --file P  one file, whatever its date
//   --since D files newer than a date
import { existsSync, readFileSync, readdirSync, statSync } from "node:fs";
import { homedir } from "node:os";
import { join } from "node:path";
import { TOOL_CATALOG } from "../agent-extensions/workbench.ts";

// The figure this change starts from, printed with every run so a later reading compares against a number and not
// against somebody's memory of one. It was counted by hand over one session file of one bridge conversation, with the
// same substring rules this script uses: a script is counted once for a word it carries, not once per occurrence.
const BASELINE = {
	taken: "2026-11-19, counted by hand in the change that opened this reading",
	file: "2026-11-18T23-06-29-513Z_01a1f0e9-6308-72f1-a349-31705f495b03.jsonl",
	runs: 573, shell: 396, grep: 246, sed: 149, git: 59,
	tagged: "symbol_search 1, project_report 1, ast_grep_search 0, read_symbol 0, read_enclosing 0, module_report 0",
};

const TAGGED = [...new Set(TOOL_CATALOG.flatMap(function (g) { return g.tools; }))];
// Which catalog line a counted call answers, so the grep figure and the calls that would have replaced it sit on the
// same line of the reading. A name is tagged by the first group that carries it.
const GROUP_OF = {};
for (const g of TOOL_CATALOG) for (const n of g.tools) if (!GROUP_OF[n]) GROUP_OF[n] = g.work;

function sessionFiles(dir) {
	const out = [];
	const walk = function (d) {
		for (const e of readdirSync(d, { withFileTypes: true })) {
			if (e.isDirectory()) walk(join(d, e.name));
			else if (e.name.endsWith(".jsonl")) out.push(join(d, e.name));
		}
	};
	if (existsSync(dir)) walk(dir);
	return out.sort(function (a, b) { return statSync(b).mtimeMs - statSync(a).mtimeMs; });
}

// One run of the script tool is one code text. A record also carries calls a model made outside a script, which a
// session in another tool mode can do; those count as calls to a tagged tool too.
function countFile(path) {
	const codes = [];
	const calls = {};
	for (const line of readFileSync(path, "utf8").split("\n")) {
		let rec;
		try { rec = JSON.parse(line); } catch { continue; }
		const content = (rec.message || {}).content;
		if (!Array.isArray(content)) continue;
		for (const blk of content) {
			if (blk.type !== "toolCall") continue;
			if (blk.name === "codemode") {
				codes.push(String((blk.arguments && blk.arguments.code) || ""));
			} else {
				calls[blk.name] = (calls[blk.name] || 0) + 1;
			}
		}
	}
	const scripts = function (needle) {
		return codes.filter(function (c) { return c.indexOf(needle) >= 0; }).length;
	};
	const row = {
		runs: codes.length,
		shell: scripts("tools.bash({"),
		grep: scripts("grep "),
		sed: scripts("sed "),
		git: scripts("git "),
	};
	const tagged = {};
	let taggedTotal = 0;
	for (const name of TAGGED) {
		const inside = scripts("tools." + name + "({");
		const outside = calls[name] || 0;
		if (inside + outside > 0) {
			tagged[name] = inside + outside;
			taggedTotal += inside + outside;
		}
	}
	return { row: row, tagged: tagged, taggedTotal: taggedTotal };
}

function fmt(where, got) {
	const tag = Object.keys(got.tagged).sort(function (a, b) { return got.tagged[b] - got.tagged[a]; })
		.map(function (n) { return n + " " + got.tagged[n]; }).join(", ") || "none";
	return where + "  runs " + got.row.runs + "  shell " + got.row.shell + "  grep " + got.row.grep +
		"  sed " + got.row.sed + "  git " + got.row.git + "  | tagged calls " + got.taggedTotal + ": " + tag;
}

function main(argv) {
	const dir = join(homedir(), ".pi", "agent", "sessions");
	let files = [];
	let since = null;
	let limit = 15;
	for (let i = 0; i < argv.length; i += 1) {
		const a = argv[i];
		if (a === "--all") limit = 0;
		else if (a === "--limit") { limit = Number(argv[i + 1]); i += 1; }
		else if (a === "--since") { since = new Date(argv[i + 1]).getTime(); i += 1; }
		else if (a === "--file") { files.push(argv[i + 1]); i += 1; }
	}
	if (!files.length) {
		files = sessionFiles(dir);
		if (since !== null) files = files.filter(function (p) { return statSync(p).mtimeMs >= since; });
		if (limit > 0) files = files.slice(0, limit);
	}
	console.log("tools the extension tags in its catalog: " + TAGGED.join(" "));
	let tot = { runs: 0, shell: 0, grep: 0, sed: 0, git: 0 };
	let taggedTotal = 0;
	const merged = {};
	const byGroup = {};
	for (const f of files) {
		const got = countFile(f);
		for (const k of Object.keys(tot)) tot[k] += got.row[k];
		taggedTotal += got.taggedTotal;
		for (const n of Object.keys(got.tagged)) {
			merged[n] = (merged[n] || 0) + got.tagged[n];
			const g = GROUP_OF[n] || "untagged in the catalog";
			byGroup[g] = (byGroup[g] || 0) + got.tagged[n];
		}
		console.log(fmt(f.replace(/^.*sessions\//, ""), got));
	}
	console.log("over " + files.length + " file(s):  runs " + tot.runs + "  shell " + tot.shell + "  grep " + tot.grep +
		"  sed " + tot.sed + "  git " + tot.git + "  | tagged calls " + taggedTotal);
	console.log("tagged calls by the work the catalog line names:");
	for (const g of Object.keys(byGroup).sort(function (a, b) { return byGroup[b] - byGroup[a]; })) {
		console.log("  " + g + ": " + byGroup[g]);
	}
	console.log("baseline (" + BASELINE.taken + "): file " + BASELINE.file + "  runs " + BASELINE.runs + "  shell " + BASELINE.shell +
		"  grep " + BASELINE.grep + "  sed " + BASELINE.sed + "  git " + BASELINE.git + "  | tagged: " + BASELINE.tagged);
	const hit = files.filter(function (p) { return p.indexOf(BASELINE.file) >= 0; })[0];
	if (hit) {
		const again = countFile(hit);
		const same = again.row.runs === BASELINE.runs && again.row.shell === BASELINE.shell && again.row.grep === BASELINE.grep &&
			again.row.sed === BASELINE.sed && again.row.git === BASELINE.git;
		console.log("baseline file re-taken now: " + (same ? "the same five counts" : "counts moved, as they do while the session it reads is still running") + " -- " + fmt(hit, again));
	} else {
		console.log("baseline file not among the files read here; ask for it with --file");
	}
}

main(process.argv.slice(2));