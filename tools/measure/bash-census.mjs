// What the agent reached for, read off the session transcripts, with bash split by the question it answers.
//
// Three questions in one pass:
//   * which tools the model called by name (outer tool names, as pi records them);
//   * what a bash call actually did - the head of each pipeline stage, grouped by the question that head
//     answers, so `grep -rn ... | head` reads as one search rather than as two opaque "bash" calls;
//   * what a codemode script called from inside itself, since under codemode the inner calls never appear
//     as outer tool names (see the tool-choice-audit skill).
//
// A search is split further by what it searched for: an identifier a code-intelligence tool resolves, a
// pattern of code words, or a prose phrase only a text search finds. That split is the number that says how
// much of the shell's search share a tool could take, and how much stays the shell's own.
//
// The reading of a needle is a measurement of habits, not a shell parser: a flag that takes its value in the
// next token can be read as the pattern, and the shape it produces is still a shape, not a fact about the
// argument.
//
// Nothing is written, nothing is spawned.
//
//   node tools/measure/bash-census.mjs                 # every project, newest 40 sessions each
//   node tools/measure/bash-census.mjs pibot           # only cwd slugs containing "pibot"
//   node tools/measure/bash-census.mjs pibot --limit=0 # all sessions of that project
//   node tools/measure/bash-census.mjs --since-days=3  # every project, sessions modified in 3 days

import { readdirSync, readFileSync, statSync, appendFileSync } from "node:fs";
import { homedir } from "node:os";
import { join } from "node:path";

export const SESSIONS = join(homedir(), ".pi/agent/sessions");

/** A report is printed, not returned; stdout is written directly so the report itself is the product. */
function say(text) {
	process.stdout.write(`${text}\n`);
}

/**
 * The classifier lives in the extension that guards the same calls, not here: the rows that count a habit at
 * the end of a run are the rows that meet the call at the moment the call is made, and two copies of them would
 * be allowed to disagree exactly as often as this report would be allowed to lie. The names go back out under
 * the names bash-census.test.mjs holds them by, because a measurement's API is its test's claim on it.
 */
import { BUCKET, GIT_READ_ROW, GIT_READ_VERBS, SEARCH_TOOLS, bucketOf, gitVerb, heads, ignoreNote, needleOf, questionOf, segments, shapeOf, words } from "../agent-extensions/route-guard-core.js";
import { guardParagraph, guardWindow } from "./guard-journal.mjs";
import { UNROUTED, loadGuidanceTable, installedTablePath } from "./tool-guidance.mjs";
import { classifyTool } from "./tool-surface.mjs";
// The journal of applied changes, so a window can be cut at one of them instead of at a date someone remembers.
import { journalPath, read as readJournal, resolve as resolveEffect } from "./effect-journal.mjs";
import { pinStdout } from "./cli-io.mjs";

// Both halves, because the census needs these names as bindings of its own to count with, and its test holds
// them as the module's public names: `export ... from` would hand the names to the test while leaving the
// counting code below without them.
export { BUCKET, GIT_READ_ROW, SEARCH_TOOLS, bucketOf, gitVerb, heads, ignoreNote, needleOf, questionOf, segments, shapeOf, words };
export { UNROUTED, installedTablePath, loadGuidanceTable, parseGuidanceTable, tableDrift } from "./tool-guidance.mjs";

/**
 * What the counting groups by, and the table that says so.
 *
 * A run of the census groups by the rows of the installed table - the file the machine actually runs with, read
 * by `loadGuidanceTable` - so a number in the report and a row of the table are one name and not two names that
 * happen to match. Two things come out of that choice, and both are stated in the report rather than assumed:
 * the table's own `The shell keeps` column routes by command word, so a row added there routes on the machine
 * without a line of code changing; and a head the code routes to a name the installed table does not carry lands
 * in `unrouted` with the disagreement printed, because a bucket the machine's rules do not name is not something
 * the report may print as though it did.
 *
 * `table: null` is the grouper of the map written in code alone. It exists for a machine with no installed table
 * and for a test that wants the counting without the file; the report says which of the two it used.
 */
export function makeGrouper({ table = null, coreMap = BUCKET } = {}) {
	const parsed = table && table.parsed ? table.parsed : null;
	const keeps = parsed ? parsed.keeps : null;
	const rows = parsed ? parsed.buckets : null;
	// Which rows a tool answers, read out of the table itself rather than from a list kept here. The convention the
	// machine's own rules record: a backticked name in this file "is a name a session of this machine can be given",
	// so a row whose answer cell carries one is answered by a tool, and a row that says "nothing: this is the
	// shell's" is not. Matching the words instead would break the day somebody rephrases the row.
	const routable = parsed && parsed.routable ? parsed.routable : null;
	const drift = parsed ? { codeOnly: [], tableOnly: [] } : null;
	if (parsed) {
		for (const [head, name] of coreMap) if (!rows.has(name)) drift.codeOnly.push(`${head} -> ${name}`);
		// A row a *verb* reaches is a row the guard can route to, whatever the head says: `git` is one word
		// answering two questions. Reading only the heads here would print "the table has a row nothing leads to"
		// about a row calls arrive at every day, and a drift line that is wrong every day is a drift line nobody
		// reads.
		const reached = new Set([...coreMap.values(), GIT_READ_ROW]);
		for (const name of rows) if (name !== UNROUTED && !reached.has(name)) drift.tableOnly.push(name);
		drift.codeOnly = [...new Set(drift.codeOnly)].sort();
		drift.tableOnly.sort();
	}
	const bare = (head) => String(head || "").replace(/^.*\//, "").toLowerCase();
	const groupBucket = (head) => {
		const word = bare(head);
		if (!word) return UNROUTED;
		const fromTable = keeps ? keeps.get(word) : undefined;
		if (fromTable !== undefined) return fromTable;
		const fromCode = coreMap.get(word);
		if (fromCode === undefined) return UNROUTED;
		if (rows && !rows.has(fromCode)) return UNROUTED;
		return fromCode;
	};
	// The row of one segment of a command: the head's row, except for a `git` call, whose verb - and not its head -
	// is what the table asks. The reading verbs of git left the shell's column on 2026-11-13 (the row
	// `history-questions`, change universal-triggers-and-rows-with-owners), and a tally still counting them under
	// the writing verbs would report a habit that had already moved as though it had not, in the same report that
	// says the tool that moved it is answering nothing.
	// The verb's row is honoured only when the installed table carries that row: a row the machine's rules do not
	// name is not a row this report may print as though it did, and the code alone does not make one.
	const rowOfSegment = (seg) => {
		const word = bare(heads(seg)[0] || "");
		if (word === "git" && (!rows || rows.has(GIT_READ_ROW)) && GIT_READ_VERBS.has(gitVerb(words(seg)))) return GIT_READ_ROW;
		return groupBucket(heads(seg)[0]);
	};
	// A command with no head at all is a call nothing in the table can be about, which is what the table's own
	// last row is for. Without a table read, the older label stays, because that is the honest description of what
	// the counting did rather than a claim about a row.
	const noHead = parsed ? UNROUTED : "nothing a head names";
	const groupQuestion = (command) => {
		const asked = segments(command)
			.map(rowOfSegment)
			.filter(Boolean);
		if (asked.length === 0) return noHead;
		return asked.find((b) => b !== "shell-glue") || "shell-glue";
	};
	return {
		bucketOf: groupBucket,
		rowOf: rowOfSegment,
		questionOf: groupQuestion,
		table: parsed ? table.path : "",
		source: parsed
			? `the routing table at ${table.path} (${table.parsed.rows.length} rows read) and the guard's map beside it`
			: `the guard's own map - the table was not read${table ? ` (${table.why} at ${table.path})` : " (none asked for)"}`,
		drift,
		routable: routable ? [...routable].sort() : null,
	};
}

/**
 * Split the shell's calls by the reachability of the question they asked: rows the table answers with a tool,
 * rows the table hands to the shell on purpose, and the row nobody has decided. A change to the mechanism is meant
 * to move the first number and leave the second alone; a reading that mixed them would call a busy build week a
 * failure of the mechanism.
 */
export function countRoutable(t) {
	const routableRows = new Set((t.table && t.table.routable) || []);
	let inRoutable = 0;
	let inShellRows = 0;
	let unroutedCalls = 0;
	for (const [row, n] of t.callBuckets) {
		if (row === UNROUTED) unroutedCalls += n;
		else if (routableRows.size === 0 || routableRows.has(row)) inRoutable += n;
		else inShellRows += n;
	}
	return { inRoutable, inShellRows, unroutedCalls, known: routableRows.size > 0 };
}

/**
 * The history row's own two numbers, printed beside the general ones and not instead of them.
 *
 * This is the first row the machine has ever given a tool of its own and then had to watch, and the watching is
 * the reason the numbers are printed whatever they say (design §2 of universal-triggers-and-rows-with-owners):
 * a row whose shell column does not thin after its owner exists goes back to the shell with a number in the
 * justification, not with an argument. So the line is printed when the owner answered nothing too - that is the
 * case the reader asked to be able to see.
 *
 * `shell` counts the calls still standing in the shell's column at this row, `tool` the calls the owner answered
 * - both as the model asked them, which is the only place a habit can be measured at all.
 */
export function historyRow(t, toolName = "git_history") {
	return {
		// The questions the shell answered, counted the way the report's own table counts them: a row of "what bash
		// answered, by the question each segment answers" is a question the shell was asked, and a compound command
		// that asks two of them asked two. The per-call map cannot be this number: it files one call under the first
		// non-glue thing in it, so `systemctl --user is-active pibot.service; git log --oneline -1` lands under the
		// service manager and the row of asking silently loses the question it is about to be judged thin on.
		// The owner's side stays per call on purpose: one call of the owner is one question it took over.
		shell: t.buckets.get(GIT_READ_ROW) || 0,
		tool: (t.outer.get(toolName) || 0) + (t.inner.get(toolName) || 0),
	};
}

/** The grouper a run uses when nobody handed it one: the installed table if the machine has one. */
export function defaultGrouper({ tablePath = null, env = process.env } = {}) {
	return makeGrouper({ table: loadGuidanceTable({ path: tablePath || installedTablePath(env), env }) });
}

/** The tool calls one transcript line carries, in the order the model asked them.
 *
 * `at` is the instant the transcript stamped the line that carries the call, in milliseconds, or null when the
 * record has no stamp. It belongs to the call and not to the file: a session is a long-lived thing, and the last
 * write of a file says nothing about when the call inside it was made - which is what a window asked of a session
 * that spans the boundary needs to know.
 */
export function callsInLine(line) {
	let rec;
	try {
		rec = JSON.parse(line);
	} catch {
		return [];
	}
	if (rec.type !== "message") return [];
	const content = rec.message?.content;
	if (!Array.isArray(content)) return [];
	const stamp = typeof rec.timestamp === "string" ? Date.parse(rec.timestamp) : NaN;
	const at = Number.isNaN(stamp) ? null : stamp;
	const out = [];
	for (const block of content) {
		if (block.type !== "toolCall" && block.type !== "tool_use") continue;
		let input = block.input ?? block.arguments ?? {};
		if (typeof input === "string") {
			try {
				input = JSON.parse(input);
			} catch {
				input = {};
			}
		}
		out.push({ tool: block.name || "?", input, at });
	}
	return out;
}

/** An empty tally, ready to be filled by countLines. */
export function tally() {
	return { files: 0, filesWithCalls: 0, outer: new Map(), inner: new Map(), heads: new Map(), buckets: new Map(), callBuckets: new Map(), shapes: new Map(), origin: new Map(), surface: new Map(), passes: [], passCount: 0, unrouted: [], window: null, windowAsked: null, table: null, undated: 0, substituted: 0, stampsSeen: 0, uncredited: 0, guardAnswered: new Map(), stampSeen: new Set() };
}

const bump = (m, k) => m.set(k, (m.get(k) || 0) + 1);

// ---------------------------------------------------------------------------
// The calls outside the shell that have an owner among our tools
// ---------------------------------------------------------------------------

// The census counted the shell against the routing table from its first change and nothing else. Measured
// 2026-11-12 over three transcripts: 45 `read`, 42 `edit` and 21 `write` calls named openspec while the tools
// that own parts of that work were called 52 times - and 16 of the edits ticked a row of `tasks.md` by hand,
// which is the one defect openspec_row_close exists to refuse. None of it was visible to the machine's own
// reading, because the reading only looked at the shell. These rows count it, and say plainly where the surface
// has no verb to offer: that is a finding about the surface, not a reason to refuse a call.
const SURFACE_TASKS = /(?:^|\/)openspec\/changes\/([^/]+)\/tasks\.md$/;
const SURFACE_OPENSPEC = /(?:^|\/)openspec\/(?:changes|specs)(\/|$)/;
const SURFACE_ARTIFACT = /(?:^|\/)(?:proposal|design|tasks)\.md$|(?:^|\/)specs\//;
const SURFACE_OPEN = /^\s*[-*+]\s+\[\s\]\s+(\S.*?)\s*$/;
const SURFACE_TICK = /^\s*[-*+]\s+\[[xX]\]\s+(\S.*?)\s*$/;
const SURFACE_EDIT_TOOLS = new Set(["edit", "multiedit", "multi_edit", "str_replace", "str_replace_editor"]);
const SURFACE_WRITE_TOOLS = new Set(["write", "create_file", "write_file"]);

function surfaceKeys(text, re) {
	const found = new Set();
	for (const line of String(text || "").split("\n")) {
		const m = re.exec(line);
		if (m) found.add(m[1]);
	}
	return found;
}

/** Does this call flip the box of a row it can see in the same breath? A whole-file rewrite is not counted
 * here: the transcript does not carry the file as it stood, so "ticked" and "rewritten" are the same bytes. */
function surfaceHandTick(tool, input) {
	if (!SURFACE_EDIT_TOOLS.has(tool)) return false;
	const edits = Array.isArray(input.edits) ? input.edits : [input];
	for (const one of edits) {
		const open = surfaceKeys((one && (one.oldText || one.old_string)) || "", SURFACE_OPEN);
		if (open.size === 0) continue;
		for (const key of surfaceKeys((one && (one.newText || one.new_string)) || "", SURFACE_TICK)) if (open.has(key)) return true;
	}
	return false;
}

/**
 * Who owns this call, when the call is not the shell and its target is the OpenSpec tree.
 *
 * Returns `{ row, owner }`, where `owner` names the tool that answers the same question - or the empty string,
 * which is the honest row: the surface has no verb for what the call came to do. Returns null for a call that
 * has nothing to do with that tree, so the census does not count a thousand ordinary file reads as a finding.
 */
export function surfaceOwner(call) {
	const tool = String((call && call.tool) || "").toLowerCase();
	if (tool === "bash" || tool === "codemode") return null;
	const input = (call && call.input) || {};
	const path = String(input.path || input.file_path || input.filePath || "").replace(/\\/g, "/");
	if (path === "" || !SURFACE_OPENSPEC.test(path)) return null;
	const tasks = SURFACE_TASKS.exec(path);
	if (tasks !== null) {
		if (surfaceHandTick(tool, input)) return { row: "a row of tasks.md ticked by hand", owner: "openspec_row_close" };
		if (tool === "read" || tool === "view") return { row: "a tasks.md read to ask what is still open", owner: "openspec_query (rows, changes)" };
		if (SURFACE_WRITE_TOOLS.has(tool)) return { row: "a whole tasks.md rewritten", owner: "" };
		return { row: "a tasks.md edited in prose, or a new row added", owner: "" };
	}
	if (SURFACE_ARTIFACT.test(path)) return { row: "an artifact body written (proposal, design, a spec delta)", owner: "" };
	if (tool === "read" || tool === "view") return { row: "another file of the tree read", owner: "openspec_query (show, spec, instructions)" };
	return { row: "another file of the tree written", owner: "" };
}

// The line the route guard puts on an answer it produced in place of the shell call the caller asked for. Every
// other sentence the guard writes is meant to be read; this one is meant to be counted, which is why it is an
// HTML comment carrying the row and the call's own id.
const GUARD_STAMP = "pibot:route-guard action=substitute";
const GUARD_STAMP_RE = /<!-- pibot:route-guard action=substitute row=([a-z0-9-]*) call=(\S+) -->/g;

/**
 * Move a call the guard answered in place out of the shell's column and into ours.
 *
 * Without this the share the whole change exists to move is reported wrong, and wrong in the direction that
 * hides the change: the transcript records a `bash` call whose answer came from the index, so the reading counted
 * as shell the very calls our own tool answered. The call id is kept so a transcript repeating the text - a
 * compaction quoting an earlier answer - is the same call, not a second one.
 */
/**
 * The instant written on one transcript line, or null when the line carries none. Read off the entry's own field
 * rather than searched for in the bytes: a tool's answer can contain the word `timestamp` in whatever shape the
 * program it ran chose to print, and an answer placed at the wrong instant moves a call in or out of a window.
 */
export function stampOfLine(line) {
	if (!line.trimStart().startsWith("{")) return null;
	let entry;
	try {
		entry = JSON.parse(line);
	} catch {
		return null;
	}
	if (!entry || !entry.timestamp) return null;
	const at = new Date(entry.timestamp).getTime();
	return Number.isNaN(at) ? null : at;
}

export function creditGuardAnswers(line, t, cut = null) {
	if (!line.includes(GUARD_STAMP)) return 0;
	// A window cuts calls by their own stamp, and an answer belongs to the instant of the call it answered: an
	// answer placed outside the window cannot subtract a call the window never counted, and an answer with no stamp
	// cannot be placed in it at all. The stamp is still counted as read, because a census that says "nothing was
	// substituted" while stamps sat outside its window is telling half the truth.
	const at = cut ? stampOfLine(line) : null;
	const inWindow = !cut || (at !== null && (cut.from === null || at >= cut.from) && (cut.to === null || at <= cut.to));
	let moved = 0;
	for (const hit of line.matchAll(GUARD_STAMP_RE)) {
		const [, row, callId] = hit;
		if (t.stampSeen.has(callId)) continue;
		t.stampSeen.add(callId);
		t.stampsSeen++;
		if (!inWindow) continue;
		if ((t.outer.get("bash") || 0) < 1) {
			t.uncredited++;
			continue;
		}
		t.outer.set("bash", t.outer.get("bash") - 1);
		// The call is not simply taken away from the shell and lost: something answered it, and the something is
		// named. A reading that dropped the call would report fewer calls than the session asked for, and a number
		// that small is easy to mistake for a share.
		bump(t.outer, "route-guard");
		const cameFrom = classifyTool("bash");
		t.origin.set(cameFrom, Math.max(0, (t.origin.get(cameFrom) || 0) - 1));
		bump(t.origin, classifyTool("route-guard"));
		// The row the call was asked under. The command the guard ran is its own, so a call can have landed in
		// `unrouted` rather than in its row - both are the shell's column, and whichever holds it loses one.
		// An answer stamped by a build that had not yet learned to name the row still answered something. The row
		// it was asked under stays unknown rather than being guessed at, because a guess would land on a row whose
		// habits are somebody else's.
		const askedUnder = row || "row not stamped";
		if (row && (t.callBuckets.get(row) || 0) > 0) t.callBuckets.set(row, t.callBuckets.get(row) - 1);
		else if (!row && (t.callBuckets.get(UNROUTED) || 0) > 0) t.callBuckets.set(UNROUTED, t.callBuckets.get(UNROUTED) - 1);
		bump(t.guardAnswered, askedUnder);
		t.substituted++;
		moved++;
	}
	return moved;
}


/** Fill a tally from the transcript lines of one session file.
 *
 * `bounds` is a window in the instant form `resolveInstant` answers, `{ from, to }` with either end null. When one
 * is set, a call is kept by its own stamp: a call outside the window is not counted, and a call with no stamp is
 * not counted either - it cannot be placed - but it is tallied in `undated` so a window can say what it left out.
 * Without a window every call counts, stamped or not, and the covered instants come from the stamps that exist.
 */
export function countLines(lines, t = tally(), group = makeGrouper({}), bounds = null) {
	t.files++;
	if (!t.table) t.table = { source: group.source, path: group.table, drift: group.drift, routable: group.routable || [], calls: 0 };
	const cut = bounds && (bounds.from !== null || bounds.to !== null) ? bounds : null;
	let keptHere = 0;
	const stamp = (at) => {
		if (at === null) return;
		if (t.window === null) t.window = { from: at, to: at };
		else t.window = { from: Math.min(t.window.from, at), to: Math.max(t.window.to, at) };
	};
	for (const line of lines) {
		creditGuardAnswers(line, t, cut);
		for (const call of callsInLine(line)) {
			if (cut) {
				if (call.at === null) {
					t.undated++;
					continue;
				}
				if (cut.from !== null && call.at < cut.from) continue;
				if (cut.to !== null && call.at > cut.to) continue;
			}
			keptHere++;
			stamp(call.at);
			bump(t.outer, call.tool);
			// Where the tool came from, as well as which one it was. A count of shell calls by row says what the
			// shell was asked and nothing about whether the tools this repository installs were used at all; the
			// origin tally is the number the change exists to move, and it has to be read off the same transcript
			// the bash rows are read off, or the two halves of one session can be reported as if they were unrelated.
			bump(t.origin, classifyTool(call.tool));
			if (call.tool !== "bash") {
				const owns = surfaceOwner(call);
				if (owns) bump(t.surface, owns.row + "\t" + owns.owner);
			}
			if (call.tool === "bash" && typeof call.input.command === "string") {
				const passed = ignoreNote(call.input.command);
				if (passed !== null) {
					// The caller wrote the line the refusal hands out, so the machine knows what it was passing on
					// and why. The reason is carried whole into the report: these lines are the only honest inventory
					// of what a session finds missing, and an inventory is what a self-review has to start from.
					t.passCount++;
					if (t.passes.length < 30) {
						t.passes.push(`${group.questionOf(call.input.command)} -> ${passed.named}${passed.why ? `: ${passed.why}` : " (no reason given)"}`);
					}
				}
				t.table.calls++;
				bump(t.callBuckets, group.questionOf(call.input.command));
				const segs = segments(call.input.command);
				for (const seg of segs) {
					const h = heads(seg)[0];
					if (!h) continue;
					bump(t.heads, h);
					// The row of the segment, verb and all - the same question the guard asks of the same call, so the
					// report and the refusal cannot grow two stories about one command.
					bump(t.buckets, group.rowOf(seg));
					if (SEARCH_TOOLS.has(h)) bump(t.shapes, shapeOf(needleOf(seg)));
				}
				const un = segs.map((s) => heads(s)[0]).filter((h) => h && group.bucketOf(h) === "unrouted");
				if (un.length && t.unrouted.length < 20) t.unrouted.push(`${un.join(",")} :: ${call.input.command.replace(/\s+/g, " ").slice(0, 100)}`);
			}
			if (call.tool === "codemode" && typeof call.input.code === "string") {
				for (const m of call.input.code.matchAll(/tools\.([a-zA-Z_][a-zA-Z0-9_]*)\s*\(/g)) bump(t.inner, m[1]);
			}
		}
	}
	if (keptHere > 0) t.filesWithCalls++;
	return t;
}

/** Fill a tally over the transcripts pi stores, newest `perProject` sessions per project directory.
 *
 * `since` and `until` are ISO instants, and they exist because a window a report quotes has to name the two
 * ends it was cut at: the delta row 6.2 of the-tool-surface-pays-for-itself reports is the difference between
 * two readings of the same machine, and a reading without its timestamps is an opinion about habits.
 * `sinceDays` stays as the shorthand a person types when the window's near end is now.
 */
/**
 * Turn what a person typed into an instant.
 *
 * A bare number is days back from the clock, which is what `--since 2` means in the mouth of anyone who is not
 * quoting a timestamp, and it is the form the before/after windows of row 6.2 are cut with. Anything the clock can
 * read is read as it stands. Anything else is NaN and the caller says so by name.
 */
export function resolveInstant(raw, now = Date.now()) {
	const text = String(raw === undefined || raw === null ? "" : raw).trim();
	if (text === "") return NaN;
	if (/^\d+(\.\d+)?$/.test(text)) return now - Number(text) * 86400000;
	return Date.parse(text);
}

/** Fill a tally over the transcripts pi stores, newest `perProject` sessions per project directory.
 *
 * `since` and `until` are an instant the clock can read or a number of days back from now, and they exist because
 * a window a report quotes has to name the two ends it was cut at: the delta row 6.2 of
 * the-tool-surface-pays-for-itself reports is the difference between two readings of the same machine, and a
 * reading without its timestamps is an opinion about habits.
 * `sinceDays` stays as the shorthand a person types when the window's near end is now.
 */
/** When a transcript was born, from the instant written on its first readable line. Null when the file has no
 *  such instant at all: the birthday is then unknown, and an unknown birthday is not a late one. */
export function birthOf(raw) {
	for (const line of raw.split("\n")) {
		if (!line.trim().startsWith("{")) continue;
		let entry;
		try {
			entry = JSON.parse(line);
		} catch {
			continue;
		}
		if (entry && entry.timestamp) {
			const at = new Date(entry.timestamp).getTime();
			if (!Number.isNaN(at)) return at;
		}
	}
	return null;
}

export function countSessions({ filter = "", perProject = 40, sinceDays = 0, since = "", until = "", bornSince = "", bornBefore = "", effect = null, root = SESSIONS, group = null } = {}) {
	const grouper = group || defaultGrouper({});
	const t = tally();
	let from = NaN;
	if (since !== "") from = resolveInstant(since);
	else if (sinceDays) from = resolveInstant(sinceDays);
	const to = until === "" ? NaN : resolveInstant(until);
	if (since && Number.isNaN(from)) throw new Error(`countSessions: --since is neither an instant the clock can read nor a number of days: ${since}`);
	if (until && Number.isNaN(to)) throw new Error(`countSessions: --until is neither an instant the clock can read nor a number of days: ${until}`);
	const bounds = { from: Number.isNaN(from) ? null : from, to: Number.isNaN(to) ? null : to };
	// Which cohort of sessions to count, by the instant each was born. A change to an extension or to the rule
	// file does not reach a session that is already running, so "calls after the change" and "calls by sessions
	// that know about the change" are not the same set - and only the second one says anything about the change.
	const born = { since: bornSince === "" ? null : resolveInstant(bornSince), before: bornBefore === "" ? null : resolveInstant(bornBefore) };
	if (born.since !== null && Number.isNaN(born.since)) throw new Error(`countSessions: --born-since is not an instant the clock can read: ${bornSince}`);
	if (born.before !== null && Number.isNaN(born.before)) throw new Error(`countSessions: --born-before is not an instant the clock can read: ${bornBefore}`);
	if (effect) t.effect = effect;
	// What was asked for, in the two forms it can be asked in, next to what the transcripts actually covered. A
	// window quoted in a report is a claim about a period, and the period is not the same thing as the filter a
	// mistyped flag turned into - which is the mistake this line exists to make visible.
	t.windowAsked = {
		since: since || (sinceDays ? `${sinceDays} days back from the clock` : ""),
		until: until || "",
		from: bounds.from === null ? null : new Date(bounds.from).toISOString(),
		to: bounds.to === null ? null : new Date(bounds.to).toISOString(),
	};
	t.undatedAsk = bounds.from !== null || bounds.to !== null;
	let dirs;
	try {
		dirs = readdirSync(root).sort();
	} catch {
		return t;
	}
	t.filter = filter;
	t.perProject = perProject;
	for (const slug of dirs) {
		if (filter && !slug.includes(filter)) continue;
		const dir = join(root, slug);
		let names = [];
		try {
			names = readdirSync(dir).filter((n) => n.endsWith(".jsonl"));
		} catch {
			continue;
		}
		names.sort();
		// A file whose last write lies before the window's start cannot hold a call inside it, and reading it is
		// the one cut that is safe to make by mtime. There is no matching cut at the far end: a session still being
		// written this minute holds the calls of every hour before that minute, and cutting it away by its last
		// write is how a window asking for "before the install" lost the very session that spans the install.
		if (bounds.from !== null) {
			names = names.filter((n) => statSync(join(dir, n)).mtimeMs >= bounds.from);
		}
		if (perProject > 0) names = names.slice(-perProject);
		for (const name of names) {
			let raw;
			try {
				raw = readFileSync(join(dir, name), "utf8");
			} catch {
				continue;
			}
			if (born.since !== null || born.before !== null) {
				const at = birthOf(raw);
				if (at === null) {
					// A transcript with no readable instant on its first line has no known birthday. It goes into
					// neither cohort and is counted out loud, because a cohort that quietly lost files is a cohort
					// whose share is a guess with a decimal point.
					t.birthUnknown = (t.birthUnknown || 0) + 1;
					continue;
				}
				if (born.since !== null && at < born.since) continue;
				if (born.before !== null && at >= born.before) continue;
			}
			countLines(raw.split("\n"), t, grouper, bounds);
		}
	}
	// The two instants the reading covers, stated once at the end and in the form a report quotes. Inside the
	// counting they are milliseconds, because a window is compared against milliseconds; a caller who wants to read
	// them should not have to know that.
	if (t.window) t.window = { from: new Date(t.window.from).toISOString(), to: new Date(t.window.to).toISOString() };
	return t;
}

const printMap = (title, m, n = 40) => {
	say(`\n${title}`);
	for (const [k, v] of [...m.entries()].sort((a, b) => b[1] - a[1]).slice(0, n)) say(`${String(v).padStart(6)}  ${k}`);
};

/** The report a person reads. Kept separate from the counting so a test can count without printing.
 *
 * `_argv` is the caller's command line. It used to be where the header read its filter and its window back out
 * of the flags; both are recorded on the tally now, because a header rebuilt from argv is a header that can name
 * a filter the counting never applied.
 */
export function report(t, _argv = []) {
	const filter = t.filter || "";
	const limit = t.perProject ? `  (newest ${t.perProject} sessions per project)` : "";
	const held = t.filesWithCalls === t.files ? "" : `, of which ${t.filesWithCalls} hold a call inside the window`;
	say(`session files read: ${t.files}${filter ? `  (filter: ${filter})` : ""}${limit}${held}`);
	say(`grouped by ${t.table ? t.table.source : "a table nobody read"}`);
	if (t.table && t.table.drift && (t.table.drift.codeOnly.length || t.table.drift.tableOnly.length)) {
		if (t.table.drift.codeOnly.length) {
			say(`  counts that fell to ${UNROUTED} because the installed table names no such row: ${t.table.drift.codeOnly.join(", ")}`);
		}
		if (t.table.drift.tableOnly.length) {
			say(`  rows the table has that no command head in the guard's map leads to: ${t.table.drift.tableOnly.join(", ")}`);
		}
	}
	if (t.windowAsked && (t.windowAsked.since || t.windowAsked.until)) {
		say(`window asked for: since ${t.windowAsked.since}${t.windowAsked.from ? ` (${t.windowAsked.from})` : ""}${t.windowAsked.until ? `, until ${t.windowAsked.until}${t.windowAsked.to ? ` (${t.windowAsked.to})` : ""}` : ""}`);
	}
	if (t.window) say(`the reading covers ${t.window.from} .. ${t.window.to} - the first and last call counted, by the stamp the transcript gave it`);
	if (t.undatedAsk && t.undated) say(`  ${t.undated} calls carried no stamp and a window cannot place them, so they are not counted here`);
	printMap("outer tool calls", t.outer);
	printMap("inside codemode scripts", t.inner);
	// Who answered, by where the tool came from. `unclaimed` is printed as its own line when it is not empty, and
	// it is the number to look at after an extension is added: a tool nobody's list names is a tool the report
	// would otherwise have folded into a bucket that means something else.
	printMap("who answered, by where the tool comes from", t.origin, 8);
	const all = [...t.outer.values()].reduce((a, b) => a + b, 0);
	const byOrigin = (name) => [...t.origin.entries()].filter(([k]) => k === name).reduce((a, [, v]) => a + v, 0);
	const pct = (n) => (all ? `${Math.round((n / all) * 100)}%` : "0%");
	const ours = byOrigin("pibot's own") + byOrigin("what the installer brings");
	say(
		`\nthe surface the installer put in front of this session answered ${ours} of ${all} calls (${pct(ours)}): ` +
			`${byOrigin("pibot's own")} from pibot's own extensions (${pct(byOrigin("pibot's own"))}), ` +
			`${byOrigin("what the installer brings")} from what the installer brings (${pct(byOrigin("what the installer brings"))}); ` +
			`pi's own answered ${byOrigin("pi's own")} (${pct(byOrigin("pi's own"))}), of which bash alone ${t.outer.get("bash") || 0} (${pct(t.outer.get("bash") || 0)}).`,
	);
	const reach = countRoutable(t);
	if (reach.known) {
		const shellCalls = reach.inRoutable + reach.inShellRows;
		const pct = (n) => (shellCalls ? Math.round((n / shellCalls) * 100) : 0);
		say(
			`  of the shell's ${shellCalls} call(s), ${reach.inRoutable} (${pct(reach.inRoutable)}%) asked a question this table answers with a tool - the part the mechanism can reach, and the number a change is meant to move; ` +
				`${reach.inShellRows} (${pct(reach.inShellRows)}%) sit in rows the table gives to the shell on purpose (a build, a git verb, the machine itself), ` +
				`${reach.unroutedCalls} in a row nobody has decided${t.substituted ? `, and the ${t.substituted} call(s) the guard answered in place are already out of this count` : ""}`,
		);
	}
	// The row the machine grew an owner for, counted on its own terms. Both numbers, in both directions, printed
	// whether or not the second one is flattering: this is the reading that decides whether the row stays.
	const hist = historyRow(t);
	say(
		`  the four questions about history: ${hist.tool} answered by git_history, ${hist.shell} still asked of the shell` +
			(hist.shell === 0 && hist.tool > 0 ? " - the shell's column at this row is empty, which is what an owner looks like" : "") +
			(hist.tool === 0 ? " - the owner has answered nothing yet, which is the case the row is kept in the report to catch" : ""),
	);
	const unclaimed = byOrigin("unclaimed");
	// The second table, asked for by flag: the census's first half says what the shell answered, and this half says
	// what the generic tools answered when an OpenSpec question was theirs to answer. `--surface` is a flag because
	// the default census is something a person runs to look, and a table about one tree is not what looking means.
	if (_argv.includes("--surface")) {
		const own = [...t.surface.entries()].sort((a, b) => b[1] - a[1]);
		const total = own.reduce((a, [, n]) => a + n, 0);
		say(`\nthe calls outside the shell whose target is the OpenSpec tree, and who owns that question - ${total} of ${all} direct call(s); counted here, and only the hand tick is refused:`);
		if (total === 0) say("  none: no read, edit or write of that tree was recorded in this window");
		for (const [key, n] of own) {
			const [row, owner] = key.split("\t");
			say(`  ${String(n).padStart(4)}  ${row}${owner === "" ? " -> no tool of ours owns this, and the shell's table has no row for it either: the surface has no verb for what the call came to do" : " -> " + owner}`);
		}
	}
	if (t.substituted) {
		say(
			`  of the calls the shell was asked to answer, ${t.substituted} were answered in place by pibot's own route guard (${[...t.guardAnswered.entries()].map(([k, v]) => `${v} at ${k}`).join(", ")}) and are counted here as our tool, not as shell - the stamp they carry is what makes them countable`,
		);
	} else if (t.stampsSeen) {
		// A reading that moved nothing must still say whether the guard answered nothing or answered inside an
		// earlier window: "0 of our own" and "we could not place the 16 answers we read" are different findings,
		// and only the second one says the mechanism is running while the instrument cannot see it.
		say(
			`  the guard answered ${t.stampsSeen} ${t.stampsSeen === 1 ? "call" : "calls"} in place, but no answer could be moved out of the shell's column here: ${t.uncredited} ${t.uncredited === 1 ? "landed" : "landed"} on a call this window did not count, ${t.stampsSeen - t.uncredited} ${t.stampsSeen - t.uncredited === 1 ? "is stamped" : "are stamped"} outside the window - a window cut at a moment leaves the answers before that moment where they were`,
		);
	}
	if (unclaimed) {
		say(`  ${unclaimed} call(s) answered by a tool none of the three lists names - say where it comes from in tools/measure/tool-surface.mjs, or the share above is a share of something else`);
	}
	if (t.passCount) {
		say(`\nthe passes the callers declared themselves (${t.passCount}): what they said was missing, in their words - this is the inventory a self-review starts from`);
		for (const p of t.passes) say(`  ${p}`);
	}
	printMap("bash calls, one row per call, by the first thing in them that is not shell glue", t.callBuckets);
	printMap("what bash answered, by the question each segment answers (a row of the routing table)", t.buckets);
	printMap("what a search command searched for", t.shapes);
	const outerTotal = [...t.outer.values()].reduce((a, b) => a + b, 0);
	const direct = t.outer.get("bash") || 0;
	const indirect = t.inner.get("bash") || 0;
	const share = outerTotal ? Math.round(((direct + indirect) / outerTotal) * 100) : 0;
	say(`\nbash in short: ${direct} direct + ${indirect} from inside codemode = ${direct + indirect} of ${outerTotal} outer calls (${share}%)`);
	if (t.unrouted.length) {
		say("\ncalls no routing row covers (each one either gains a row or keeps the shell, on purpose):");
		for (const u of t.unrouted) say(`  ${u}`);
	}
	return t;
}

/**
 * The numbers one reading keeps, and the difference between two readings.
 *
 * A review that keeps no numbers is an opinion the next review cannot contradict, and that is the whole defect of
 * a self-improvement phase which measures nothing: an agent changes a skill, the next week feels better, and
 * nobody can say whether it was the change or the weather. So a reading of the census is written down as one row
 * of a ledger beside the machine's sessions, and the next reading is printed against it. Four numbers are kept,
 * because four is what a claim about this repository's own surface can be built out of: how much of what was asked
 * the shell answered, how much the surface this installer put in front of the session answered, how much of that
 * was pibot's own rather than what the installer brings, and how many times a caller said out loud that it was
 * passing on a tool. Every one of them is a share as well as a count, because a window of nine hours and a window
 * of one afternoon are not the same size and a delta between them has to be read as a rate.
 *
 * `bashRow` keeps the two rows the routing table was written to move - whole files printed through the shell, and
 * searches for a program-element name - since each is the number a change to the table or the guard is claiming to
 * move. A change that claims something else is a change nobody measured.
 */
export function ledgerRow(t, at = new Date().toISOString()) {
	const all = [...t.outer.values()].reduce((a, b) => a + b, 0);
	const atOrigin = (name) => [...t.origin.entries()].reduce((a, [k, v]) => (k === name ? a + v : a), 0);
	const direct = t.outer.get("bash") || 0;
	// Milliseconds inside the counting, an instant in words on the way out: a tally closes its window while a
	// tally filled straight from lines still holds the raw stamps, and a ledger row is read by a person and by
	// the next reading.
	const stamp = (v) => (typeof v === "number" ? new Date(v).toISOString() : v);
	return {
		at,
		from: t.window ? stamp(t.window.from) : null,
		to: t.window ? stamp(t.window.to) : null,
		files: t.filesWithCalls,
		asked: all,
		bash: direct + (t.inner.get("bash") || 0),
		own: atOrigin("pibot's own"),
		installed: atOrigin("what the installer brings"),
		piOwn: atOrigin("pi's own"),
		unclaimed: atOrigin("unclaimed"),
		passes: t.passCount,
		bashRow: {
			"read-a-file": t.callBuckets.get("read-a-file") || 0,
			"search-symbol-or-literal": t.callBuckets.get("search-symbol-or-literal") || 0,
		},
		bashDirect: direct,
			// How many of the calls standing in the shell's column were answered in place by the guard's own index.
			// Without this line the share the whole change exists to move is reported against the calls the caller
			// asked for and not against the answers that came back, and the direction of the error hides the change.
			substituted: t.substituted || 0,
			stamps_seen: t.stampsSeen || 0,
			shell_calls_in_tool_rows: countRoutable(t).inRoutable,
			shell_calls_in_shell_rows: countRoutable(t).inShellRows,
			// The two numbers of the one row the machine has an owner for and a measurement of. They ride in the
			// ledger because the decision the row lives under - does it thin, or does it go back to the shell - is
			// made from a run of readings and not from one of them.
			history_shell: historyRow(t).shell,
			history_tool: historyRow(t).tool,
			uncredited: t.uncredited || 0,
			guardRow: t.guardAnswered ? Object.fromEntries(t.guardAnswered) : {},
		// Which recorded change this window was cut at, and nothing else. Without it a ledger cannot tell a
		// before-and-after of one change from two unrelated windows, and the arrows it prints would be a verdict
		// about a change neither window measured.
		effect: t.effect ? { id: t.effect.id, what: t.effect.what, live_from: t.effect.live_from, effect: t.effect.effect } : null,
	};
}

/** The rows a ledger holds, oldest first. A file that does not exist is an empty ledger, not an error: the first
 * reading of a machine has nothing to be compared against, and it still gets its own row. */
export function readLedger(path, fs = { readFileSync }) {
	let text = "";
	try {
		text = fs.readFileSync(path, "utf8");
	} catch (e) {
		if (e && e.code === "ENOENT") return [];
		throw e;
	}
	return text
		.split("\n")
		.filter((l) => l.trim())
		.map((l, i) => {
			try {
				return JSON.parse(l);
			} catch {
				throw new Error(`readLedger: line ${i + 1} of ${path} is not JSON - a ledger written by two tools has to be readable by both`);
			}
		});
}

const shareOf = (n, all) => (all ? Math.round((n / all) * 100) : 0);

/** The lines that say whether the last change worked, in the same shape the next one will be judged by. */
export function ledgerDelta(prev, next, lead) {
	const out = [];
	const rate = (row) => ({
		bash: shareOf(row.bash, row.asked),
		ours: shareOf((row.own || 0) + (row.installed || 0), row.asked),
		own: shareOf(row.own || 0, row.asked),
	});
	const a = rate(prev);
	const b = rate(next);
	const move = (name, x, y, betterWhenLower = true) => {
		if (x === y) {
			out.push(`  ${name}: no change`);
			return;
		}
		const movedUp = y > x;
		const sign = movedUp ? "+" : "";
		const gained = betterWhenLower ? !movedUp : movedUp;
		const verdict = gained ? "better" : "worse";
		out.push(`  ${name}: ${x}% -> ${y}% (${sign}${y - x} pp, ${verdict})`);
	};
	out.push(lead || `compared with the reading of ${prev.at || prev.from || "an earlier window"}, which saw ${prev.asked} asks; this one saw ${next.asked}:`);
	move("shell as a share of everything asked", a.bash, b.bash, true);
	move("this installer's tools as a share", a.ours, b.ours, false);
	move("pibot's own extensions as a share", a.own, b.own, false);
	const prevBash = prev.bashDirect || prev.bash || 0;
	const nextBash = next.bashDirect || next.bash || 0;
	for (const row of ["read-a-file", "search-symbol-or-literal"]) {
		const x = shareOf((prev.bashRow || {})[row] || 0, prevBash);
		const y = shareOf((next.bashRow || {})[row] || 0, nextBash);
		move(`${row} as a share of direct bash`, x, y, true);
	}
	out.push(`  the callers declared ${prev.passes || 0} pass(es) then and ${next.passes || 0} now - the inventory of what a session says is missing, which is what the next change should be chosen from`);
	return out;
}

/* c8 ignore start - the CLI entry a person runs; the counting above is what the tests exercise. */
if (process.argv[1] && process.argv[1].endsWith("bash-census.mjs")) {
	pinStdout();
	const argv = process.argv.slice(2);
	// A flag's value may be written attached (`--since=2`) or apart (`--since 2`), and the apart form means the
	// next token is not the project filter. Reading them without that rule is how `--since 2` became a filter for
	// the directory named 2 and still exited 0: the census printed a one-day window it had never been given.
	const needsValue = new Set(["limit", "since-days", "since", "until", "table", "ledger", "effect", "born-since", "born-before", "sessions"]);
	const read = {};
	const positional = [];
	for (let i = 0; i < argv.length; i++) {
		const a = argv[i];
		if (!a.startsWith("--")) {
			positional.push(a);
			continue;
		}
		const name = a.slice(2).split("=")[0];
		let value = a.includes("=") ? a.slice(a.indexOf("=") + 1) : "";
		if (!a.includes("=") && needsValue.has(name) && i + 1 < argv.length && !argv[i + 1].startsWith("--")) value = argv[++i];
		read[name] = value === "" ? true : value;
	}
	const opts = {
			filter: positional[0] || "",
			perProject: read.limit === undefined ? 40 : Number(read.limit),
			sinceDays: read["since-days"] ? Number(read["since-days"]) : 0,
			since: read.since === true || read.since === undefined ? "" : String(read.since),
			until: read.until === true || read.until === undefined ? "" : String(read.until),
			// `--effect=<selector>` cuts the window at a recorded change instead of at a date, and counts the two
			// cohorts apart: the sessions that were born before it (they hold the surface they booted with, so they
			// measure nothing of it) and the ones born after (which is the only set the change reached). The default
			// selector is the newest row in the journal, because "what has the machine done lately" is what anyone
			// who asks this wants numbers about.
			bornSince: read["born-since"] === true || read["born-since"] === undefined ? "" : String(read["born-since"]),
			bornBefore: read["born-before"] === true || read["born-before"] === undefined ? "" : String(read["born-before"]),
			group: defaultGrouper({ tablePath: read.table === true || read.table === undefined ? null : String(read.table) }),
			// The transcripts of another machine, or of a fixture. `--effect=` asks a question about a change, and a
			// question about a change deserves to be testable against a transcript written by hand; without this flag
			// the only way to try the cut is to wait for a real session to grow across it, which is how the block that
			// prints the verdicts got written tonight without a test on it.
			root: read.sessions === true || read.sessions === undefined ? SESSIONS : String(read.sessions),
		};
		// The cut, if one was asked for. Two sessions of the same day are not the same experiment: the one that
		// booted before a change still runs the surface it booted with, and its calls belong to the window before
		// it however late in the day they happen. The journal says when each change became live; the birthday of a
		// transcript says which side of that instant the session is on.
		let effectRow = null;
		if (read.effect !== undefined) {
			const journal = readJournal();
			effectRow = resolveEffect(journal, read.effect === true ? "latest" : String(read.effect));
			if (!effectRow) {
				console.error(`--effect: nothing in ${journalPath()} matches "${read.effect === true ? "latest" : read.effect}"${journal.length ? "" : " - the journal is empty, so nothing has been recorded as applied yet; record it with tools/measure/effect-journal.mjs record, and install.sh does that by itself on a deploy"}.`);
				process.exitCode = 2;
				process.exit(2);
			}
			opts.since = effectRow.live_from;
			opts.bornSince = "";
			opts.effect = effectRow;
		}
		const tallyNow = countSessions(opts);
		report(tallyNow, argv);
		if (effectRow) {
			// The cut is a window first and a cohort second, and the order is not a detail. What decides which
			// surface a session runs is the process carrying it, not the day its transcript began: a long session
			// resumed onto a restarted daemon came here holding the new extension, and calling its calls "before the
			// change" because its first line is old would hide the very calls the change produced. So the windows are
			// compared by the stamp on each call, and the birthday is reported as what it is - how the after-window
			// is made of sessions that resumed onto the change and of sessions made after it.
			const beforeWindow = countSessions({ ...opts, since: "", until: effectRow.live_from, effect: null });
			const resumed = countSessions({ ...opts, bornBefore: effectRow.live_from });
			const fresh = countSessions({ ...opts, bornSince: effectRow.live_from });
			const asked = (x) => [...x.outer.values()].reduce((a, b) => a + b, 0);
			const share = (x, map, key) => {
				const all = asked(x);
				if (!all) return 0;
				const hit = x[map] instanceof Map ? x[map].get(key) || 0 : 0;
				return Math.round((1000 * hit) / all) / 10;
			};
			const line = (label, x) =>
				`  ${label}: ${String(x.filesWithCalls).padStart(3)} session(s), ${String(asked(x)).padStart(5)} direct calls - shell ${share(x, "outer", "bash")}%, pibot's own tools ${share(x, "origin", "pibot's own")}%, the installer's ${share(x, "origin", "what the installer brings")}%`;
			const denominators = "  (the two lines above are shares of the calls made directly to the harness; the verdicts below count everything asked, the calls made inside codemode scripts included - the same windows, two honest denominators, each named where it is used)";
			say(`\ncut at ${effectRow.id}, live from ${effectRow.live_from}: "${effectRow.what}" [${effectRow.effect}]`);
			say(`  ${effectRow.meaning}`);
			say(line("before the cut", beforeWindow));
			say(line("after  the cut", tallyNow));
			say(`  the after-window holds ${resumed.filesWithCalls} session(s) made before the cut and resumed onto it - a resumed session re-attaches to the new daemon, so it carries the new surface - and ${fresh.filesWithCalls} made after it`);
			if (tallyNow.birthUnknown || beforeWindow.birthUnknown) {
				say(`  ${String((tallyNow.birthUnknown || 0) + (beforeWindow.birthUnknown || 0)).padStart(4)}  transcript(s) with no readable instant on the first line, kept out of the birthday line only`);
			}
			if (!asked(tallyNow)) say("  nothing was asked after the cut: no session has carried this change yet, so it has not been measured and no report should claim it was.");
			// The judgment a cut exists for: the same row read twice, on either side of the moment it names. The
			// comparison against the previous entry of the book is a different question - that one is "how does this
			// window compare with the last window we looked at", and it answers nothing about this change.
			if (asked(beforeWindow) && asked(tallyNow)) {
				say(denominators);
				say(`\n${ledgerDelta(ledgerRow(beforeWindow), ledgerRow(tallyNow), `the same cut read on both sides of it - ${effectRow.id}, live from ${effectRow.live_from}: ${[...beforeWindow.outer.values()].reduce((a, b) => a + b, 0)} direct calls before, ${[...tallyNow.outer.values()].reduce((a, b) => a + b, 0)} after`).join("\n")}`);
				say(`  a window is only as wide as the sessions that ran in it: ${tallyNow.filesWithCalls} session(s) after the cut, of which ${fresh.filesWithCalls} started after it and ${resumed.filesWithCalls} resumed onto it${tallyNow.filesWithCalls < 3 ? " - thin, so the words below are a direction, not a verdict" : ""}`);
			}
			// The number this cut exists for when the guard against a hand tick went live: rows closed by hand, on
			// either side of the moment, each against the calls its own window held.
			if (read.surface !== undefined) {
				const tickOf = (x) => [...x.surface.entries()].filter(([k]) => k.startsWith("a row of tasks.md ticked by hand")).reduce((a, [, n]) => a + n, 0);
				const bAll = [...beforeWindow.outer.values()].reduce((a, b) => a + b, 0);
				const aAll = [...tallyNow.outer.values()].reduce((a, b) => a + b, 0);
				say(`\nrows of tasks.md ticked by hand, either side of the same cut - before: ${tickOf(beforeWindow)} of ${bAll} direct call(s), after: ${tickOf(tallyNow)} of ${aAll}`);
				if (aAll === 0) say("  the after-window holds no direct call at all, so this is not a reading of the guard; it is a window that has not happened yet");
				else if (tickOf(beforeWindow) === 0) say("  nothing was ticked by hand before the cut either, so the guard has nothing to reduce - the habit may already be gone, or this window may be too thin to see it");
			}
		}
	// What the guard itself did in the window being read, counted by the instrument rather than by hand. Written on
	// 2026-11-12 after a review ran `journalctl --since <bare instant>` itself and got a window three hours wider than
	// it meant: a bare instant is read in the machine's zone, and this unit logs enough that the difference between
	// 79 lines and 7 039 is one missing `Z`.
	let guardRead = null;
	if (read.guard !== undefined) {
		const unit = read.guard === true || read.guard === "" ? "pibot.service" : String(read.guard);
		// The same bounds the census counted by, read the same way it reads them: an instant, or a bare number of
		// days back from the clock. A guard count over a window wider than the one being reported on is not the same
		// instrument's answer twice; it is two different questions printed next to each other.
		const fromMs = effectRow ? Date.parse(effectRow.live_from) : opts.since ? resolveInstant(opts.since) : opts.sinceDays ? resolveInstant(opts.sinceDays) : null;
		const toMs = opts.until ? resolveInstant(opts.until) : null;
		if (!Number.isFinite(fromMs) && !Number.isFinite(toMs)) {
			say(`\n--guard was asked with no window: give it --effect=<E-id> or --since=<instant>. This unit's journal carries whole assistant messages, so "the whole journal" is not a question worth asking of it - and a count over it is not a rate of anything.`);
		} else {
			guardRead = guardWindow({ unit, from: Number.isFinite(fromMs) ? fromMs : null, to: Number.isFinite(toMs) ? toMs : null });
			say(`\nthe guard's own account of this same window, from the journal of ${unit} (instants written in UTC, the read bounded by the window and not by a line count):`);
			say(guardParagraph(guardRead, tallyNow.outer.get("bash") || 0));
		}
	}
	// The ledger is the part that turns a reading into a comparison, and a comparison is the only thing a change
	// can be judged by. It is opt-in by flag because the default census is something a person runs to look, and
	// looking should not write.
	if (read.ledger && read.ledger !== true) {
		const where = String(read.ledger);
		const t = tallyNow;
		const rows = readLedger(where);
		const row = ledgerRow(t);
		if (guardRead && guardRead.ok) row.guard = { ...guardRead.counts, rows: guardRead.counts.rows };
		// A reading of a different change is not the previous reading of this one. The ledger keeps both, and the
		// line below says so before the arrows are read as a verdict: an improvement is measured against the
		// window in which it was live, and two windows cut at two different effects are two different questions.
		if (row.effect && rows[rows.length - 1]?.effect?.id && rows[rows.length - 1].effect.id !== row.effect.id) {
			console.log(`\nthis reading is cut at ${row.effect.id} ("${row.effect.what}"), the last one at ${rows[rows.length - 1].effect.id} ("${rows[rows.length - 1].effect.what}"): the arrows below compare two windows of two different changes, not the effect of one.`);
		}
		if (rows.length) console.log(`\n${ledgerDelta(rows[rows.length - 1], row).join("\n")}`);
		else console.log(`\nthe ledger at ${where} holds no earlier reading, so this one is the baseline: every later change is measured against these numbers.`);
		appendFileSync(where, `${JSON.stringify(row)}\n`);
		console.log(`row appended to ${where} (${rows.length + 1} reading(s) kept)`);
	}
}
/* c8 ignore stop */
