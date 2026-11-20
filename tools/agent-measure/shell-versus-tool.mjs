// Row 1.4 of tool-catalog-in-the-mode-message-names-what-a-tool-replaces: how often a run reaches for the shell for
// work the mode-message catalog tags to a ready-made tool. This is the figure the change opened with, kept where the
// next reading can take it again. It is not a test: it counts what runs asked for.
//
// What it reads is the session files the machine already writes. They carry the calls a run made, and result records
// too (pi writes them as { type: "message", message: { role: "toolResult" } }, read off a live file on 2026-11-19 -
// an earlier note here said the results were not in the file, and that was wrong). This reading still counts only the
// calls: it can say a run carried a grep, and cannot say whether a tagged tool would have answered it usefully. The
// tools it counts come from TOOL_CATALOG in the extension itself, so a tool that gains its catalog line is counted by
// this reading without a second list kept here.
//
// One file covers one session, and a session outlives its host process: restart the process and the session keeps
// writing into the same file, so the runs of a process carrying one mode message sit next to the runs of a process
// carrying another. The file marks that boundary itself - each process that starts for a script-only session leaves
// { type: "custom_message", customType: "codemode-mode-notice" } - so the text is cut there and each stretch is counted
// on its own side of it. Row 1.4 of make-a-run-choose-the-ready-tool-by-wording-or-by-declaring is why: without the
// cut, the install of 2026-11-19 could not be seen in this machine's own longest session.
//
// Run: node tools/agent-measure/shell-versus-tool.mjs [--all] [--limit N] [--file PATH] [--since YYYY-MM-DD]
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
//
// countSlices cuts one file's text at each mode-notice record and counts each stretch on its own, which is what lets
// a reading name the process it is describing. Exported for tools/agent-measure/shell-versus-tool.test.mjs.
function openSlice(noticeAt) {
	return { noticeAt: noticeAt, codes: [], calls: {} };
}

// The call form of a tool is matched in the script text with string and template literals and comments taken out.
// A script that writes that form out, or hunts for it, did not make that call: measured 2026-11-19 in the stretch of
// this machine's longest session that begins at the mode notice 11:38:35.911Z, where the one tagged call turned out
// to be a quotation inside the test file being written and a here-doc searching for the very substring.
// Two limits of this scanner are stated rather than hidden. A call written inside a template interpolation
// (${ ... }) is taken out with the template - no such call appeared in the files read on 2026-11-19. And the shell
// work (grep, sed, git inside a command string) is matched in the RAW text, not here: a command string is exactly
// where that work lives.
function callsOnly(code) {
	let out = "";
	let i = 0;
	while (i < code.length) {
		const ch = code[i];
		const next = code[i + 1];
		if (ch === "/" && next === "/") { while (i < code.length && code[i] !== "\n") i += 1; continue; }
		if (ch === "/" && next === "*") { i += 2; while (i < code.length && !(code[i] === "*" && code[i + 1] === "/")) i += 1; i += 2; continue; }
		if (ch === '"' || ch === "'" || ch === "`") {
			const quote = ch;
			i += 1;
			while (i < code.length) {
				if (code[i] === "\\\\") { i += 2; continue; }
				if (code[i] === quote) { i += 1; break; }
				i += 1;
			}
			out += " ";
			continue;
		}
		out += ch;
		i += 1;
	}
	return out;
}

export function countSlices(text) {
	const done = [];
	let cur = openSlice(null);
	for (const line of String(text).split("\n")) {
		let rec;
		try { rec = JSON.parse(line); } catch { continue; }
		if (rec.type === "custom_message" && String(rec.customType || "").indexOf("mode-notice") >= 0) {
			done.push(cur);
			cur = openSlice(rec.timestamp || "");
			continue;
		}
		const content = (rec.message || {}).content;
		if (!Array.isArray(content)) continue;
		for (const blk of content) {
			if (blk.type !== "toolCall") continue;
			if (blk.name === "codemode") cur.codes.push(String((blk.arguments && blk.arguments.code) || ""));
			else cur.calls[blk.name] = (cur.calls[blk.name] || 0) + 1;
		}
	}
	done.push(cur);
	return done.map(function (s) {
		const callForms = s.codes.map(callsOnly);
		// How many scripts carried a call form that the taking-out removed: that is the quotation class the
		// scanner exists for, and the number travels with the line so a reader can see the guard working.
		const setAside = s.codes.filter(function (c, idx) {
			if (callForms[idx].indexOf("tools.") >= 0 && c === callForms[idx]) return false;
			for (const name of TAGGED) {
				if (c.indexOf("tools." + name + "({") >= 0 && callForms[idx].indexOf("tools." + name + "({") < 0) return true;
			}
			return false;
		}).length;
		const scripts = function (needle) { return s.codes.filter(function (c) { return c.indexOf(needle) >= 0; }).length; };
		const callSites = function (needle) { return callForms.filter(function (c) { return c.indexOf(needle) >= 0; }).length; };
		const tagged = new Map();
		let taggedTotal = 0;
		for (const name of TAGGED) {
			const n = callSites("tools." + name + "({") + (s.calls[name] || 0);
			if (n > 0) { tagged.set(name, n); taggedTotal += n; }
		}
		return {
			noticeAt: s.noticeAt, runs: s.codes.length, shell: scripts("tools.bash({"), grep: scripts("grep "),
			sed: scripts("sed "), git: scripts("git "), tagged: tagged, taggedTotal: taggedTotal,
			quotationsSetAside: setAside,
		};
	});
}

// The line for one stretch of one session: its counts, and the boundary it begins at when it begins at one.
export function formatSlice(slice) {
	const tag = [...slice.tagged.entries()].sort(function (a, b) { return b[1] - a[1]; })
		.map(function (pair) { return pair[0] + " " + pair[1]; }).join(", ") || "none";
	return "    stretch runs " + slice.runs + "  shell " + slice.shell + "  grep " + slice.grep + "  sed " + slice.sed +
		"  git " + slice.git + "  | tagged calls " + slice.taggedTotal + ": " + tag +
		"  | quotations set aside " + slice.quotationsSetAside +
		(slice.noticeAt ? "  | after the mode notice at " + slice.noticeAt : "  | before any mode notice in this file");
}

function countFile(path) {
	const slices = countSlices(readFileSync(path, "utf8"));
	const row = { runs: 0, shell: 0, grep: 0, sed: 0, git: 0 };
	const tagged = {};
	let taggedTotal = 0;
	for (const s of slices) {
		for (const k of Object.keys(row)) row[k] += s[k];
		taggedTotal += s.taggedTotal;
		for (const pair of s.tagged.entries()) tagged[pair[0]] = (tagged[pair[0]] || 0) + pair[1];
	}
	return { row: row, tagged: tagged, taggedTotal: taggedTotal, slices: slices };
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
		// A file written by more than one process is printed stretch by stretch as well, so a reading can name
		// which stretch sits on which side of an install. A single-stretch file prints its merged line only.
		if (got.slices.length > 1) for (const s of got.slices) console.log(formatSlice(s));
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