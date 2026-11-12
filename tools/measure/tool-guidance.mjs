// Read the machine's routing table from the file the machine actually runs with.
//
// The routing table is one markdown table in `AGENTS.md`: one row per kind of question, the tool that answers
// it, and what the shell keeps for itself. Until this file existed, the numbers and the table were held together
// by a comparison in a test: `tools/agent-extensions/route-guard-core.js` carries a map of command heads to row
// names, and `bash-census.test.mjs` checked that every name in that map also appears somewhere in the table's
// source copy under `tools/agent-rules/`. A table that is read by neither the counting nor the guard is a
// decoration beside a program, and the machine runs the installed copy, not the source one - so a row added to
// the installed table without a code edit changed nothing anybody measured.
//
// This file parses the installed table. It answers three questions and nothing else: which rows the table has,
// which command words the table itself assigns to which row, and where that disagrees with the map written in
// the guard's core. The census asks them once per run and prints the answers beside its numbers, so a report
// says out loud which table it counted with.
//
//   node --test tools/measure/bash-census.test.mjs   (the parse and the drift are held there)
//
// The guard's core deliberately does NOT read this file. It meets every bash call, and a file read on the way to
// an answer is a new way to be slow and a new way to fail; the core carries its map and the drift line is what
// tells a person the day the two have parted.

import { existsSync, readFileSync } from "node:fs";
import { homedir } from "node:os";
import { join } from "node:path";

/** The row no command head belongs to, and the name the census prints for it. The table names the same word in
 * its own last row, which is what the drift check reads it for. */
export const UNROUTED = "unrouted";

/**
 * Where the installed table is.
 *
 * `PIBOT_AGENT_RULES_TABLE` names the file outright, which is how a test points the census at a fixture and how
 * a rehearsal in a temporary HOME points it at the copy that rehearsal wrote. `PI_CONFIG_DIR` is the directory
 * pibot's installer already honours, so a machine moved off `$HOME/.pi/agent` is not a machine that lost its
 * table. The default is the path `tools/agent-extensions/install.sh`'s neighbour writes.
 */
export function installedTablePath(env = process.env) {
	if (env.PIBOT_AGENT_RULES_TABLE) return env.PIBOT_AGENT_RULES_TABLE;
	const agent = env.PI_CONFIG_DIR || join(homedir(), ".pi", "agent");
	return join(agent, "AGENTS.md");
}

/** One cell of the table, with the markup a person writes around a name taken off. */
const cell = (text) =>
	String(text || "")
		.trim()
		.replace(/^`+|`+$/g, "")
		.trim();

/** A command word the table puts in a row: a single backticked word, lower-cased, nothing around it. Phrases in
 * backticks ("a git diff") are prose about what the shell keeps, not a head to route by, and they are dropped -
 * which is the difference between reading the table and pretending to. */
const KEEPS_WORD = /^[a-z][a-z0-9_.+@/-]*$/;
const keepsWords = (text) =>
	[String(text || "").match(/`([^`]*)`/g) || []].flat()
		.map((span) => span.slice(1, -1).trim().toLowerCase())
		.filter((w) => KEEPS_WORD.test(w));

/**
 * The table, read. `rows` carries every row in the order the file has them; `buckets` is the set of names the
 * report may print; `keeps` maps a command word the table itself assigned to the row it lives in.
 *
 * The header row and the `---` row are skipped by shape, not by counting lines, so a table moved down the page
 * or repeated under a second heading is still read. A row without a name is not a row.
 */
export function parseGuidanceTable(text) {
	const rows = [];
	const keeps = new Map();
	for (const line of String(text || "").split("\n")) {
		const trimmed = line.trim();
		if (!trimmed.startsWith("|") || !trimmed.endsWith("|")) continue;
		const parts = trimmed.slice(1, trimmed.lastIndexOf("|")).split("|");
		if (parts.length < 3) continue;
		const bucket = cell(parts[0]);
		if (!bucket || /^-+$/.test(bucket.replace(/\s/g, ""))) continue;
		if (/^the question$/i.test(bucket)) continue;
		const answer = String(parts[1] || "").trim();
		const keepList = keepsWords(parts[2]);
		const row = { bucket, answer, keeps: keepList };
		rows.push(row);
		for (const word of keepList) {
			// The first row a word appears in wins, except against `unrouted`: that row names what nothing covers, so a
			// table that ever listed a real command in its column would not be allowed to swallow the whole table.
			if (!keeps.has(word) || keeps.get(word) === UNROUTED) keeps.set(word, bucket);
		}
	}
	// Which rows a tool answers, read the way the table says to read it. The convention this machine's own rules
	// record: "everything this file puts in backticks is a name a session of this machine can be given" - so a row
	// whose answer cell carries a backticked name is answered by a tool, and a row whose cell says "nothing: this is
	// the shell's" is not. Reading the wording instead ("shell", "nothing") would break the day somebody rephrases it.
	const routable = new Set(rows.filter((r) => /`[^`]+`/.test(String(r.answer || ""))).map((r) => r.bucket));
	routable.delete(UNROUTED); // a row nobody has decided is nobody's tool either
	return { rows, buckets: new Set(rows.map((r) => r.bucket)), keeps, routable };
}

/**
 * Where the table and the map written in code disagree.
 *
 * `codeOnly` is the serious half: heads the code routes to a name the installed table does not carry, which means
 * the report prints a bucket the machine's own rules do not name. `tableOnly` is the quiet half: a row the table
 * has and no command head in the code leads to, which is a row the counting cannot reach and may mean the row is
 * about something other than a command head - a thing to read, not automatically to fix.
 */
export function tableDrift(parsed, coreBuckets) {
	const codeOnly = [];
	for (const [head, bucket] of coreBuckets) {
		if (!parsed.buckets.has(bucket)) codeOnly.push(`${head} -> ${bucket}`);
	}
	const reached = new Set(coreBuckets.values());
	const tableOnly = [...parsed.buckets].filter((b) => b !== UNROUTED && !reached.has(b));
	return { codeOnly: [...new Set(codeOnly)].sort(), tableOnly: tableOnly.sort() };
}

/**
 * Read the table the machine runs with.
 *
 * `null` text means the file was not there, and the caller decides what that is worth: the census says so in its
 * own report and groups by the core's map instead, because a census that refuses to run on a fresh clone is a
 * census nobody runs.
 */
export function loadGuidanceTable({ path = installedTablePath(), env = process.env } = {}) {
	const where = path || installedTablePath(env);
	let text = null;
	let why = "";
	try {
		if (existsSync(where)) text = readFileSync(where, "utf8");
		else why = "no such file";
	} catch (e) {
		why = String(e && e.message ? e.message : e);
	}
	if (text === null) return { path: where, read: false, why, parsed: null };
	const parsed = parseGuidanceTable(text);
	if (parsed.rows.length === 0) return { path: where, read: false, why: "the file holds no routing table", parsed: null };
	return { path: where, read: true, why: "", parsed };
}
