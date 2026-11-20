#!/usr/bin/env node
// A hand tool: read one pi session JSONL and print what the tools actually got.
//
//   node tools/agent-measure/session-scan.mjs "$PI_SESSION_FILE" 100
//   node tools/agent-measure/session-scan.mjs --reach <session.jsonl|dir>... [--registry <path>]
//
// The first form answers what one session did. The second answers the reach question across sessions: which
// doors this repository registers, which the harness declared to the model, which the agent called. Both read
// only.
//
// Reads only. Writes nothing, so `git status --porcelain` is byte-identical after a run.
//
// The four numbers a tool review asks for, per window and per tool, with the wasted calls spelled out one
// by one: the recommendation comes from reading those lines, never from a verdict this script could not
// have earned. `session-scan.test.mjs` beside it pins the classifiers that were sighted failing elsewhere -
// prose quoting a command counted as a shell run, another tool's error text counted as a refusal of ours, and
// a class named for planning files that matched any path under the planning directory (2026-11-18).

import { readFileSync, readdirSync, statSync } from "node:fs";
import { join, dirname } from "node:path";
import { fileURLToPath } from "node:url";

// The tools of this machine that answer with a refusal by contract, each scoped to the tool whose name its
// refusal begins with. Matching the word "refused" in any tool's output was one of the two sighted failures:
// an editor's own error text is not a refusal of this shape.
export const REFUSALS = [
	{ tool: "openspec_query", prefix: "openspec_query:" },
	{ tool: "openspec_row_close", prefix: "openspec_row_close:" },
	{ tool: "openspec_change", prefix: "openspec_change:" },
	{ tool: "openspec_install_state", prefix: "openspec_install_state:" },
	{ tool: "openspec_install_update", prefix: "openspec_install_update:" },
	{ tool: "openspec_project", prefix: "openspec_project:" },
	{ tool: "ask_user_question", prefix: "ask_user_question refused" },
];

// What the shell is doing when it repeats a call a tool of this machine exists to make. The verb is matched
// where it runs, at the start of a command segment, so a path or a command named inside prose, an argument,
// or a quoted message is not a shell run - the other sighted failure.
//
// The first rule names the files its doors answer, because the rule that came before it named a directory
// instead. Measured 2026-11-18 over this machine's own session: of the commands that rule counted, 36 touched
// a path under openspec/changes/ and named no planning file at all - the session's research note, the two report
// files kept with a change, a spec delta read back after writing it. A number quoted in a report may not be
// wider than the pattern behind it, so a document no door answers now falls to the last rule, which says so.
export const PLANNING_FILES = ["tasks.md", "proposal.md", "design.md", "README.md", "work.json", "spec.md", "the specs directory"];

export const SHELL_FOR_A_TOOL = [
	{
		name: "openspec planning file read by shell",
		pattern: /(?:^|[;&|]\s*)(?:grep|cat|head|sed|ls|find|awk|python\d?|node)\b[^|;&]*(?:openspec\/(?:changes|specs)\/[^|;&\s]*(?:tasks\.md|proposal\.md|design\.md|README\.md|work\.json|spec\.md)|openspec\/specs\b)/,
	},
	{
		name: "openspec CLI by shell",
		pattern: /(?:^|[;&|]\s*)(?:npx\s+--no-install\s+)?openspec\s+(?:list|status|show|validate|instructions|doctor|linked|spec|templates|schemas)\b/,
	},
	{
		name: "openspec change document read by shell, no planning door answers it",
		pattern: /(?:^|[;&|]\s*)(?:grep|cat|head|sed|ls|find|awk|python\d?|node)\b[^|;&]*openspec\/(?:changes|specs)\//,
		// Not a repeat of anything a door answers: printed as its own count, never as a wasted move.
		repeatOfADoorCall: false,
	},
];

/** A session of the harness started from inside another session.
 *
 * The harness token has to begin a command segment, outside any quote, and carry its non-interactive flag.
 * Measured 2026-11-17 on this machine's own session: five bash calls name `pi` where a command could begin
 * (`pi --help`, a commit here-document, two `ls` runs and a grep), and the one that looked like a nested run
 * was a grep whose quoted pattern searched for this very flag. A number that merges a probe session into its
 * parent window makes one figure mean two machines, which is why these are counted apart.
 */

/** Split one command string where a command begins, ignoring separators that sit inside quotes. */
export function segmentsOutsideQuotes(text) {
	const parts = [];
	let current = "";
	let quote = null;
	for (let i = 0; i < text.length; i += 1) {
		const ch = text[i];
		if (quote) {
			current += ch;
			if (ch === quote && text[i - 1] !== "\\") quote = null;
			continue;
		}
		if (ch === "'" || ch === "\"" || ch === "`") {
			quote = ch;
			current += ch;
			continue;
		}
		if (ch === ";" || ch === "\n" || ch === "|" || ch === "&") {
			if (text[i + 1] === ch) i += 1;
			parts.push(current);
			current = "";
			continue;
		}
		current += ch;
	}
	parts.push(current);
	return parts;
}

/** The string literals of a script, so a command written inside one is read the same way as a typed one. */
function stringLiteralsOf(code) {
	const out = [];
	let open = null;
	for (let i = 0; i < code.length; i += 1) {
		const ch = code[i];
		if (open === null) {
			if (ch === "'" || ch === "\"" || ch === "`") open = { quote: ch, text: "" };
			continue;
		}
		if (ch === open.quote && code[i - 1] !== "\\") {
			out.push(open.text);
			open = null;
			continue;
		}
		open.text += ch;
	}
	return out;
}

const HARNESS_AT_START = /^\s*(?:env\s+)?(?:[\w./-]*\/)?pi\s+(?:-p\b|--print\b)/;

/** Does this segment start a harness session, allowing the wrappers that were sighted in front of it?
 *
 * Measured 2026-11-17 on this machine's session: four of the five real probe runs began as `timeout <n> pi -p`,
 * so a pattern anchored on a bare `pi` reports one run where there were four. Leading variable assignments and
 * `env` are allowed for the same reason; a wrapper that was never sighted is not guessed at.
 */
function harnessSessionStart(segment) {
	let rest = segment;
	for (;;) {
		if (HARNESS_AT_START.test(rest)) return true;
		const stripped = rest
			.replace(/^\s*(?:[\w.]+=[^\s]+\s+)+/, "")
			.replace(/^\s*timeout\s+\d+[smhd]?\s+/, "")
			.replace(/^\s*env\s+/, "");
		if (stripped === rest) return false;
		rest = stripped;
	}
}

/** The nested runs among these calls, each with the command that started it.
 *
 * A run started from inside a `codemode` script counts too: the harness call it makes never appears in the
 * transcript as a toolCall of its own, so a counter that reads only bash calls reports a floor. Measured
 * 2026-11-17 on this machine's session: one nested run is visible as a bash call, while the probe sessions
 * started from scripts stay invisible until the script text is read.
 */
export function nestedRuns(calls) {
	const found = [];
	calls.forEach((call) => {
		if (call.name === "bash") {
			const command = String((call.arguments && call.arguments.command) || "");
			if (segmentsOutsideQuotes(command).some((segment) => harnessSessionStart(segment))) found.push({ name: call.name, command: command });
			return;
		}
		if (call.name === "codemode") {
			const code = String((call.arguments && call.arguments.code) || "");
			if (!stringLiteralsOf(code).some((literal) => segmentsOutsideQuotes(literal).some((segment) => harnessSessionStart(segment)))) return;
			found.push({ name: call.name, command: `from a codemode script: ${code.replace(/\s+/g, " ").slice(0, 130)}` });
		}
	});
	return found;
}

function blocksOf(container) {
	// The walker hands this both a session entry and the message inside it.
	const msg = container && typeof container === "object" ? (container.message || container) : {};
	const content = msg.content;
	if (Array.isArray(content)) return content;
	return [{ type: "text", text: String(content == null ? "" : content) }];
}

function textOf(entry) {
	return blocksOf(entry)
		.filter((block) => block && block.type === "text")
		.map((block) => String(block.text || ""))
		.join("\n");
}

/** The doors a session was shown, when its transcript records them.
 *
 * The reach question has two halves and a transcript holds only one of them: which doors were *called* is
 * written in every `toolCall` block, which were *declared* is not written at all on the harness this machine
 * runs. Measured 2026-11-17 on this machine's newest session (5 848 entries): the entry types are message,
 * custom_message, compaction, model_change, thinking_level_change, session and custom, and none of them
 * carries a tool set - the `session` entry holds cwd, id, timestamp, version. So this reads the shapes a
 * harness could record, names the entry and field it read, and answers `null` when nothing is recorded. The
 * reach view prints `declared: not recorded` from that null; it never prints a set it did not read.
 */
export function loadoutOf(lines) {
	for (const line of lines) {
		if (!line.trim()) continue;
		let entry;
		try {
			entry = JSON.parse(line);
		} catch {
			continue;
		}
		if (!entry || typeof entry !== "object") continue;
		// A message entry is skipped unless it carries a tool set of its own: pi 1.5.2 writes none, and the shape
		// the test pins is the one a harness would write, so a `tools` array beside the message is read.
		if (entry.type === "message" && !Array.isArray(entry.tools) && !Array.isArray(entry.toolNames)) continue;
		const names = Array.isArray(entry.toolNames)
			? entry.toolNames.filter((one) => typeof one === "string")
			: Array.isArray(entry.tools)
				? entry.tools.map((one) => (typeof one === "string" ? one : one && one.name)).filter(Boolean)
				: null;
		if (names && names.length) {
			return { names: names, source: `${entry.type} entry ${Array.isArray(entry.toolNames) ? "toolNames" : "tools"}` };
		}
	}
	return null;
}

/** Walk the session once. Returns { windows, results, usageKeys, inFlight }. */
export function walk(lines) {
	const windows = [];
	let current = { reader: "(session start)", calls: [], turns: [], tokens: [0, 0, 0, 0] };
	const results = new Map();
	const usageKeys = new Set();
	const callOrder = [];
	const indexOfCall = new Map();
	let lastResultAt = -1;
	lines.forEach((line, index) => {
		if (!line.trim()) return;
		let entry;
		try {
			entry = JSON.parse(line);
		} catch {
			console.error(`session-scan: line ${index + 1} is not JSON and was skipped`);
			return;
		}
		if (entry.type !== "message") return;
		const msg = entry.message || {};
		if (msg.usage && typeof msg.usage === "object") {
			Object.keys(msg.usage).forEach((key) => usageKeys.add(key));
			current.tokens[0] += Number(msg.usage.input) || 0;
			current.tokens[1] += Number(msg.usage.output) || 0;
			current.tokens[2] += Number(msg.usage.cacheRead) || 0;
			current.tokens[3] += Number(msg.usage.cacheWrite) || 0;
		}
		if (msg.role === "user") {
			const text = blocksOf(msg).map((block) => (block && block.text) || "").join(" ");
			if (!text.trim()) return;
			// The window ending here was opened by the PREVIOUS reader message; this message opens the next
			// one, so it is the next window's label.
			windows.push(current);
			current = { reader: text.replace("[reader]", "").trim().slice(0, 90), calls: [], turns: [], tokens: [0, 0, 0, 0] };
			return;
		}
		if (msg.role === "assistant") {
			for (const block of blocksOf(msg)) {
				if (block && block.type === "toolCall") {
					callOrder.push({ id: block.id, index: callOrder.length });
					indexOfCall.set(block.id, callOrder.length - 1);
					current.calls.push({ id: block.id, name: block.name, arguments: block.arguments, ts: entry.timestamp });
					current.turns.push({ kind: "call", id: block.id });
				} else if (block && block.type === "text" && block.text) {
					// The prose the reader is answered with, kept in the order it was written: the language count of row 5.2
					// reads each answer on its own, and the order is what lets a later run name which answer it means.
					current.turns.push({ kind: "text", text: block.text });
				}
			}
			return;
		}
		if (msg.role === "toolResult") {
			if (indexOfCall.has(msg.toolCallId)) lastResultAt = Math.max(lastResultAt, indexOfCall.get(msg.toolCallId));
			results.set(msg.toolCallId, {
				tool: msg.toolName,
				isError: Boolean(msg.isError),
				text: textOf(msg),
				durationMs: msg.durationMs,
			});
		}
	});
	windows.push(current);
	// A call with no result after the last result the file holds is a call that is still running: the reading is
	// taken while the session is live. Measured 2026-11-18 over this machine's own session: two such calls were
	// printed among the wasted moves of the last-80 window, and a run looked worse the closer the reading sat to
	// its own last call.
	const inFlight = new Set(callOrder.filter((one) => !results.has(one.id) && one.index > lastResultAt).map((one) => one.id));
	return { windows: windows, results: results, usageKeys: usageKeys, inFlight: inFlight };
}

/** A check written to prove an absence: it asks for a count, exits nonzero, and prints zero. That is the wanted
 *  answer, not a mistake. Measured 2026-11-18: one of the nine wasted lines in a session's last-80 window was
 *  `grep -c` printing 0 for a phrase a rule had just stopped carrying. Counting it punishes a run for checking
 *  its own invariants, so it gets its own line in the report instead.
 */
export function expectedAbsence(call, result) {
	if (!result || !result.isError || call.name !== "bash") return null;
	const command = String((call.arguments && call.arguments.command) || "");
	// The exit code of a chained line belongs to its last chunk, and so does the answer. Splitting on `;` and
	// `&` (not on `|`, so `... | wc -l` stays one chunk) keeps the reading honest about which question was asked.
	const chunks = command.split(/[;&]+/).map((chunk) => chunk.trim()).filter(Boolean);
	if (!countQuestion(chunks[chunks.length - 1] || "")) return null;
	const lines = String(result.text || "")
		.split("\n")
		.map((line) => line.trim())
		// The harness writes its own last line into every bash result. Reading it as the answer hid the count:
		// measured 2026-11-18, that cost nine expected absences their class and left them in the wasted list.
		.filter((line) => line && !/^Command exited with code \d+$/.test(line));
	if (!lines.length) return null;
	// The wanted answer is a zero: a bare 0, or a per-file `name:0` count.
	return /(?:^|:)\s*0\s*$/.test(lines[lines.length - 1]) ? { count: lines.length } : null;
}

// The shape of a question that asks how many, rather than one that asks for a thing to happen.
function countQuestion(chunk) {
	return /(?:\s-\w*c\b|\s--count\b|\|\s*wc\b|\btest\s+\S|\[\s\S|(?:^|\s)!\s*grep\b)/.test(chunk);
}

/** The harness words its send-backs in prose, not in a flag: the call comes back so the agent can make it again
 *  with a fresher read or a corrected anchor. Measured 2026-11-18 over this machine's own transcript: 5 of the
 *  8 wasted moves in the last-80 window were these (calls 3325, 3330, 3331, 3333 and 3345), and each one was
 *  followed by a call that did the work. Booking a retry as a wasted move punishes the careful part of a run,
 *  the same error the expected-absence class fixes. The list of words is dated; if the harness rewords them,
 *  the call falls back to `tool reported an error` - the behaviour this class replaced, visible as an
 *  unexplained error count in the next reading.
 */
export const SENT_BACK_CLASS = "sent back by the harness for another attempt";
const SEND_BACK_WORDS = ["RETRYABLE", "RE-READ REQUIRED", "PARTIAL APPLY"]; // sighted 2026-11-18

// The marker stands at the head of the result text, with an emoji and spaces in front of it. One other shape is
// the same event one layer down: a codemode run that fails because a tool call inside it was sent back, where
// the marker follows the harness's own "Error:" (measured 2026-11-18: 38 direct results and 6 such runs in this
// session). Words in the middle of anything else - this instrument's own table, grepped by a later run - do not
// make a send-back, which is what a first version of the rule got wrong.
function markerAt(text, word) {
	if (new RegExp("^[^\\p{L}\\p{N}]*" + word + "\\b", "u").test(text)) return true;
	const nested = text.search(new RegExp("Error: [^\\p{L}\\p{N}]*" + word + "\\b", "u"));
	return nested >= 0 && nested < 120;
}

export function sentBack(result) {
	if (!result || !result.isError) return null;
	const head = String(result.text || "").trim();
	const word = SEND_BACK_WORDS.find((one) => markerAt(head, one));
	if (!word) return null;
	const at = head.indexOf(word);
	const dash = head.indexOf("\u2014", at);
	return { word: word, detail: (dash > at ? head.slice(dash + 1) : head.slice(at + word.length)).trim().replace(/\s+/g, " ").slice(0, 90) };
}

/** Is this call a wasted move - an error, a refusal, a lost result, or the shell asking a question a door of
 *  this machine answers? A read of a document no door answers is not one, and a call the live transcript has
 *  not finished yet is not one either.
 */
function wastedReason(call, result, inFlight) {
	if (inFlight.has(call.id)) return null;
	const reason = classify(call, result);
	if (!reason) return null;
	const rule = SHELL_FOR_A_TOOL.find((one) => reason.startsWith(one.name + ":"));
	if (rule && rule.repeatOfADoorCall === false) return null;
	// A call the harness asked to make again was retried, not wasted; the class is printed in its own line.
	if (reason.startsWith(SENT_BACK_CLASS + ":")) return null;
	return reason;
}

/** Name the wasted move, or null when the call did what it was called for. */
export function classify(call, result) {
	if (!result) return "no result recorded";
	const head = result.text.trim();
	const scoped = REFUSALS.find((one) => one.tool === result.tool && head.startsWith(one.prefix));
	if (scoped) return "refusal by one of our own tools: " + head.slice(0, 150).replace(/\n/g, " ");
	if (expectedAbsence(call, result)) return null;
	const back = sentBack(result);
	if (back) return SENT_BACK_CLASS + ": " + back.word + " - " + back.detail;
	if (result.isError) return "tool reported an error: " + head.slice(0, 150).replace(/\n/g, " ");
	if (call.name === "bash") {
		const command = String((call.arguments && call.arguments.command) || "");
		for (const rule of SHELL_FOR_A_TOOL) {
			if (rule.pattern.test(command)) return rule.name + ": " + command.slice(0, 150).replace(/\n/g, " ");
		}
	}
	return null;
}

/** The doors this repository registers, read from the extension source that registers them.
 *
 * The loader hands `pi.registerTool` objects built in this file, and each object carries its `name` at two
 * tabs of indentation; a namespace object carries its name at one and is not a door. A door also carries
 * `exposure: "deferred"` when the model is not shown it, so the same read says what is hidden as well as what
 * exists. The source is named in the answer because it is one of three sources the reach view prints.
 */
export function registeredFromSource(path, text) {
	const lines = text.split("\n");
	const doors = [];
	lines.forEach((line, index) => {
		const found = /^\t\tname: "([a-z_]+)",\s*$/.exec(line);
		if (found) doors.push({ name: found[1], line: index });
	});
	const deferred = doors
		.filter((door, position) => {
			// A door's own block: from its name to the next door's name (or the end of the file). Measured on this
			// machine, agent_surface writes its exposure key 44 lines under its name, so a fixed window of lines
			// called a deferred door declared and the reach table disagreed with the budget test.
			const end = position + 1 < doors.length ? doors[position + 1].line : lines.length;
			return /^\t\texposure: "deferred",\s*$/m.test(lines.slice(door.line + 1, end).join("\n"));
		})
		.map((door) => door.name);
	return { names: doors.map((door) => door.name), deferred: deferred, source: `${path} registerTool names` };
}

/**
 * Three counts per tool, from three places, for the sessions of a window: registered (this repository's own
 * source), declared (a loadout entry in the transcript, when the harness wrote one), called (the toolCall
 * blocks). A loadout entry names the whole set the model was shown, so a tool it leaves out was not shown in
 * that session; a session whose transcript holds no entry answers nothing either way, and `reachText` says how
 * many sessions are like that instead of averaging them away.
 */
export function reachView(sessions, registered) {
	const rows = new Map();
	const row = (name) => {
		if (!rows.has(name)) rows.set(name, { name: name, registered: false, deferred: false, yes: new Set(), no: new Set(), called: 0 });
		return rows.get(name);
	};
	(registered.names || []).forEach((name) => {
		const one = row(name);
		one.registered = true;
		one.deferred = (registered.deferred || []).indexOf(name) !== -1;
	});
	let noEntry = 0;
	sessions.forEach((session) => {
		const load = loadoutOf(session.lines);
		if (load) {
			const named = new Set(load.names);
			const judged = new Set([...rows.keys(), ...named]);
			judged.forEach((name) => (named.has(name) ? row(name).yes.add(session.id) : row(name).no.add(session.id)));
		} else {
			noEntry += 1;
		}
		walk(session.lines).windows.forEach((window) => window.calls.forEach((call) => (row(call.name).called += 1)));
	});
	return {
		rows: [...rows.values()].sort((a, b) => a.name.localeCompare(b.name)),
		sessions: sessions.length,
		noEntry: noEntry,
		source: registered.source,
	};
}

/** The reach view as text, every number naming the place it was read from. */
export function reachText(view) {
	const known = view.sessions - view.noEntry;
	const lines = [];
	lines.push(`=== the reach view: ${view.sessions} session(s); three numbers, each with its own source ===`);
	lines.push(
		`  registered: read from ${view.source} - ${view.rows.filter((one) => one.registered).length} of ${view.rows.length} tools named there, ` +
			`${view.rows.filter((one) => one.deferred).length} of them marked deferred`
	);
	lines.push(
		`  declared:   read from a loadout entry in ${known} of ${view.sessions} session(s)` +
		(view.noEntry ? `; ${view.noEntry} of ${view.sessions} sessions carry no loadout entry, so declared is not recorded for them` : "")
	);
	lines.push("  called:     counted from toolCall blocks in the transcripts");
	view.rows.forEach((one) => {
		lines.push(
			`  ${one.name.padEnd(26)} registered=${one.registered ? (one.deferred ? "yes, deferred" : "yes") : "no"}  ` +
				`declared=${known ? `${one.yes.size}/${known}` : "not recorded"}  called=${one.called}`
		);
	});
	return lines.join("\n");
}

/** The same three counts, grouped by the project a session file belongs to.
 *
 * A claim that a door is never called is a claim about many projects, and a number that averages them hides
 * the one project where the door was asked for. Each group names its session count and says where its declared
 * number came from: a project whose transcripts recorded no tool set answers `not recorded`, not zero.
 */
export function reachProjects(files, registeredNames) {
	const order = [];
	const byProject = new Map();
	files.forEach((file) => {
		const slug = /--([^/]+)--/.exec(file.path);
		const project = slug ? slug[1] : file.path.replace(/\/[^/]*$/, "");
		let one = byProject.get(project);
		if (!one) {
			one = { project: project, sessions: 0, declared: new Set(), declaredFiles: 0, called: {} };
			byProject.set(project, one);
			order.push(one);
		}
		one.sessions += 1;
		const load = loadoutOf(file.lines);
		if (load) {
			one.declaredFiles += 1;
			load.names.forEach((name) => one.declared.add(name));
		}
		walk(file.lines).windows.forEach((window) => window.calls.forEach((call) => (one.called[call.name] = (one.called[call.name] || 0) + 1)));
	});
	return order.map((one) => ({
		project: one.project,
		sessions: one.sessions,
		registered: registeredNames.length,
		declared: one.declaredFiles ? one.declared.size : null,
		declaredSource: one.declaredFiles ? { kind: "recorded", files: one.declaredFiles } : { kind: "not recorded" },
		called: one.called,
	}));
}

/** The doors this machine offers for its planning questions. */
export const PLANNING_DOORS = [
	"openspec_query",
	"openspec_row_close",
	"openspec_change",
	"openspec_work",
	"openspec_project",
	"openspec_install_state",
	"openspec_install_update",
];

/** The registry every door of this machine is declared in, found beside this script rather than by the
 * working directory a caller happens to run from.
 */
export const REGISTRY_SOURCE = join(dirname(fileURLToPath(import.meta.url)), "..", "agent-extensions", "workbench.ts");

/** The planning doors out of the registry the extension declares: a door of this machine's planning capability
 * is named by the capability, so the set is read rather than remembered. Row 1.5 of wrapper-aware-session-counts
 * is why: the hand-written PLANNING_DOORS below left out `openspec_write`, a door this repository registers, and
 * one live record named 59 of its calls to the deeper reading while this script never named the door at all.
 */
export function planningDoorsOf(registry) {
	return (registry && registry.names ? registry.names : []).filter((name) => name.startsWith("openspec_"));
}

/** The registry read from the source above, with its failure carried in the answer rather than swallowed: the
 * report prints which door list it counted from, and a fallback that says so is honest in a way a silent one is not.
 */
export function readPlanningRegistry() {
	try {
		return registeredFromSource(REGISTRY_SOURCE, readFileSync(REGISTRY_SOURCE, "utf8"));
	} catch (failure) {
		return { names: [], deferred: [], source: REGISTRY_SOURCE, error: failure.message };
	}
}

/**
 * The pair a cost claim needs on one line: how many calls went to a planning door, and how many readings of
 * the planning files the shell still did. Before this, the script counted only the second half, so the claim
 * that a door took a shell reading away was argued from two separate runs. Counted for a window and for the
 * session, the numbers say where the reading still happens.
 */
export function planningPair(calls, results, registeredDoors) {
	const doorList = Array.isArray(registeredDoors) && registeredDoors.length ? registeredDoors : PLANNING_DOORS;
	let doors = 0;
	let shellReads = 0;
	let planningFiles = 0;
	let cliVerbs = 0;
	let otherDocs = 0;
	for (const call of calls) {
		if (doorList.indexOf(call.name) !== -1) {
			doors += 1;
			continue;
		}
		const reason = classify(call, results.get(call.id));
		if (!reason) continue;
		const rule = SHELL_FOR_A_TOOL.find((each) => reason.startsWith(each.name + ":"));
		if (!rule) continue;
		// A document no door answers is not a reading this machine's doors were meant to take away, so it is
		// counted in its own line and never added to the pair.
		if (rule.repeatOfADoorCall === false) {
			otherDocs += 1;
			continue;
		}
		shellReads += 1;
		if (rule.name === "openspec CLI by shell") cliVerbs += 1;
		else planningFiles += 1;
	}
	return { doors: doors, shellReads: shellReads, planningFiles: planningFiles, cliVerbs: cliVerbs, otherDocs: otherDocs };
}

/** The tool a wrapper-only session shows its model: one script tool, and every real call sits inside it. */
export const WRAPPER_TOOL = "codemode";

const INNER_DOOR_CALL = /\btools\.([A-Za-z_][A-Za-z0-9_]*)\s*\(/g;

/** How much of a session's calls are the wrapper tool. `only` is the case the outer counts cannot read: every
 * call is one script, so a door count taken from the call names counts scripts, not doors. Measured live on
 * 2026-11-20: 701 of 701 calls were the wrapper in one session of this machine, and the pair line that reads the
 * call names answered 0 while the scripts held 1290 door calls.
 */
export function wrapperShare(calls) {
	const total = calls.length;
	const wrapper = calls.filter((call) => call.name === WRAPPER_TOOL).length;
	return { total: total, wrapper: wrapper, only: total > 0 && wrapper === total };
}

/** The planning pair read out of the wrapper scripts instead of out of the call names: the doors each script
 * called, named one by one, and the readings of planning files whose command sits in a script's literal.
 *
 * The doors that rode in a script which came back an error are counted apart (`deadDoors`), because a door call
 * in a script that died asked for nothing to happen afterwards: measured the same day, bash 669 with 47 in dead
 * scripts and edit 164 with 35, so a reading that folds them in counts work that produced nothing. The deeper
 * reading - the one naming each dead script and the error it died on - is
 * tools/agent-measure/wrapper-call-scan.py, and the report points at it rather than repeating it.
 */
export function innerPlanningPair(calls, results, registeredDoors) {
	const doorList = Array.isArray(registeredDoors) && registeredDoors.length ? registeredDoors : PLANNING_DOORS;
	let doors = 0;
	let deadDoors = 0;
	let shellReads = 0;
	let planningFiles = 0;
	let cliVerbs = 0;
	let otherDocs = 0;
	const byDoor = new Map();
	for (const call of calls) {
		if (call.name !== WRAPPER_TOOL) continue;
		const code = call.arguments && call.arguments.code;
		if (code === undefined) continue;
		const died = Boolean(results.get(call.id) && results.get(call.id).isError);
		for (const match of String(code).matchAll(INNER_DOOR_CALL)) {
			const door = match[1];
			if (doorList.indexOf(door) === -1) continue;
			doors += 1;
			byDoor.set(door, (byDoor.get(door) || 0) + 1);
			if (died) deadDoors += 1;
		}
		if (died) continue;
		// The script is prose to the shell; only a command literal inside it can be a reading, the same rule the
		// prose section already applies to a codemode call.
		const counted = new Set();
		for (const literal of stringLiteralsOf(String(code))) {
			// One reading is one reading: the rules overlap (a change document matches both the planning-file rule
			// and the catch-all), and the outer pair counts a call once through classify(). The specific rule comes
			// first in SHELL_FOR_A_TOOL, so first match is the honest attribution.
			const rule = SHELL_FOR_A_TOOL.find((each) => each.pattern.test(literal));
			if (!rule || counted.has(literal)) continue;
			counted.add(literal);
			shellReads += 1;
			if (rule.repeatOfADoorCall === false) otherDocs += 1;
			else if (rule.name === "openspec CLI by shell") cliVerbs += 1;
			else planningFiles += 1;
		}
	}
	return { doors: doors, deadDoors: deadDoors, shellReads: shellReads, planningFiles: planningFiles, cliVerbs: cliVerbs, otherDocs: otherDocs, byDoor: [...byDoor.entries()] };
}

/** The prose language rule and the shell's source searches: the two counts row 1.1 of
 * enforced-drafts-and-mechanical-tool-choice built, retargeted by row 5.2 of the same change. Row 1.1 paired a long
 * non-English answer with a record that a draft had been measured for it, because a gate was going to refuse the answer
 * without one; the gate was taken back out on the reader's word of 2026-11-19 and the language of the answer is now one
 * line in the user-level context file, so the count answers the rule that stands: how many long answers are not in
 * English, and how many long answers there were to choose from. Every part of the counting rule - the length threshold,
 * the source-file patterns, the language test - arrives as a named argument, so the same numbers come back from another
 * session tree, and the rule is printed beside them. Nothing here is keyed to this repository's own file names.
 */
export const PROSE_RULE_DEFAULTS = {
	minWords: 120,
	sourceGlobs: ["*.go", "*.ts", "*.tsx", "*.mjs", "*.js", "*.py"],
	nonLatinShare: 0.5,
};

export function proseRule(args) {
	const rule = {
		minWords: PROSE_RULE_DEFAULTS.minWords,
		sourceGlobs: [],
		nonLatinShare: PROSE_RULE_DEFAULTS.nonLatinShare,
	};
	const list = Array.isArray(args) ? args : [];
	for (let i = 0; i < list.length; i += 1) {
		const flag = String(list[i]);
		if (flag !== "--min-words" && flag !== "--source-glob" && flag !== "--non-latin-share") {
			throw new Error("session-scan: " + flag + " is not a part of the prose rule (--min-words, --source-glob, --non-latin-share)");
		}
		const value = list[i + 1];
		if (value === undefined || String(value).startsWith("--")) {
			throw new Error("session-scan: " + flag + " names a part of the rule and needs a value beside it");
		}
		i += 1;
		if (flag === "--source-glob") rule.sourceGlobs.push(String(value));
		if (flag === "--min-words") rule.minWords = Number(value);
		if (flag === "--non-latin-share") rule.nonLatinShare = Number(value);
	}
	if (!rule.sourceGlobs.length) rule.sourceGlobs = PROSE_RULE_DEFAULTS.sourceGlobs.slice();
	// "*.go" names the kind, so the test below is the suffix with its dot: a token that ends in it is a file of
	// that kind, whether the command wrote the path, a glob beside --include, or a quoted path.
	rule.sourceSuffixes = rule.sourceGlobs.map((glob) => (glob.startsWith("*") ? glob.slice(1) : glob));
	return rule;
}

/** The length of an answer is counted in words, because the threshold asks a reader's question about an answer
 * rather than a byte question about a message. The language test is the share of letters written outside the
 * Latin script: in the transcripts this instrument reads that is what tells the reader's own language apart
 * from English, and it is stated as a number the caller can move. */
function proseShapeOf(text, rule) {
	const words = String(text).trim().split(/\s+/).filter(Boolean).length;
	const letters = String(text).match(/\p{L}/gu) || [];
	const latin = letters.filter((ch) => /\p{Script=Latin}/u.test(ch)).length;
	const nonLatinShare = letters.length ? (letters.length - latin) / letters.length : 0;
	return { words: words, nonLatinShare: nonLatinShare, long: words >= rule.minWords, nonEnglish: nonLatinShare >= rule.nonLatinShare };
}

/** The two counts of the language rule and of the shell: how many answers were long, how few of them were in
 * English, and how many text searches were aimed at files of a source kind. A run of the prose instrument is no longer
 * paired with an answer - nothing writes the marker the pairing used to read, so a count built on it would measure
 * hand-written notes rather than any instrument's behaviour.
 */
export function proseLanguageCount(walked, rule) {
	let longAnswers = 0;
	let longNotInEnglish = 0;
	let sourceFileSearches = 0;
	(walked.windows || []).forEach((window) => {
		const turns = window.turns || [];
		const callsById = new Map((window.calls || []).map((one) => [one.id, one]));
		turns.forEach((turn) => {
			if (turn.kind === "call") {
				const call = callsById.get(turn.id);
				if (!call) return;
				const argument = call.name === "bash" ? (call.arguments && call.arguments.command) : (call.name === "codemode" ? call.arguments && call.arguments.code : undefined);
				if (argument === undefined) return;
				// A codemode run carries its shell inside a script, so the literals are read, not the script: the
				// script itself is prose to the shell, and counting it would count a mention as a run.
				const haystack = call.name === "codemode" ? stringLiteralsOf(String(argument)).join("\n") : String(argument);
				if (shellSourceSearch(haystack, rule)) sourceFileSearches += 1;
				return;
			}
			const shape = proseShapeOf(turn.text, rule);
			if (!shape.long) return;
			longAnswers += 1;
			if (shape.nonEnglish) longNotInEnglish += 1;
		});
	});
	return { longAnswers: longAnswers, longNotInEnglish: longNotInEnglish, sourceFileSearches: sourceFileSearches };
}

const SEARCH_VERB_AT_START = /^\s*(?:env\s+)?(?:[\w./-]*\/)?(?:grep|rg|ag|fgrep)\b/;

/** A search verb where a command segment begins, aimed at a file of a named kind. The verb is matched at the
 * start of a segment for the same reason the planning pair matches it there: an answer describing a search used
 * to be counted as one (measured 2026-11-17), and a path named inside prose is not a run. A search over files
 * the rule does not name is not this count, so reading a log or a work record with the same verb stays out of
 * the number - which is also the case the enforcement row must not block. */
function shellSourceSearch(command, rule) {
	return segmentsOutsideQuotes(command).some((segment) => {
		if (!SEARCH_VERB_AT_START.test(segment)) return false;
		return segment.split(/\s+/).some((token) => rule.sourceSuffixes.some((suffix) => token.includes(suffix)));
	});
}
function plural(count, word) {
	return `${count} ${word}${count === 1 ? "" : "s"}`;
}

/** Every call of the session, in transcript order. The 1-based position in this list is the `#N` the wasted
 *  list prints, and that is the number a report quotes - so it must also be the number the reader can ask back.
 */
const flatten = (walked) => walked.windows.reduce((all, one) => all.concat(one.calls), []);

/** The call a quoted number means, with `span` calls on each side of it, or null when the number falls outside
 *  the transcript. A report that quotes `#3167` is only evidence if the same file gives that call back: the
 *  archived change quoted the shell line whose refusal lost a chained commit, and re-taking that quote needed a
 *  second, untested script whose numbering nobody had pinned.
 */
export function callAt(walked, n, span = 1) {
	const flat = flatten(walked);
	const wanted = Number(n);
	if (!Number.isInteger(wanted) || wanted < 1 || wanted > flat.length) return null;
	const wide = Number.isInteger(span) ? Math.max(0, span) : 1;
	const out = [];
	for (let i = Math.max(1, wanted - wide); i <= Math.min(flat.length, wanted + wide); i += 1) {
		const call = flat[i - 1];
		out.push({ n: i, call: call, result: walked.results.get(call.id) || null });
	}
	return out;
}

/** The text for those calls: the arguments as sent, the answer as it came back, and what the counter booked the
 *  call as, so a quoted sighting can be re-read without deriving the class by hand again.
 */
export function callWindowText(walked, numbers, span = 1) {
	const total = flatten(walked).length;
	const cut = (value, wide) => (value.length > wide ? value.slice(0, wide) + " […]" : value);
	const lines = [];
	for (const n of numbers) {
		const at = callAt(walked, n, span);
		if (!at) return { ok: false, message: `no call number ${n} of ${total} in this transcript` };
		lines.push(`\n=== call ${n} of ${total}: ${at.length} call${at.length === 1 ? "" : "s"} printed, asked with ${span} on each side ===`);
		for (const one of at) {
			lines.push(`  #${one.n} ${one.call.name}`);
			lines.push(`     arguments: ${cut(JSON.stringify(one.call.arguments || {}), 900)}`);
			if (!one.result) {
				lines.push("     answer: none recorded - the transcript ends inside this call");
				continue;
			}
			lines.push(`     answer${one.result.isError ? " (an error)" : ""}: ${cut(String(one.result.text || "").replace(/\s+/g, " "), 900)}`);
			lines.push(`     booked as: ${classify(one.call, one.result)}`);
		}
	}
	return { ok: true, lines: lines };
}

/** The report: a histogram of the last `depth` calls, the wasted ones, and the windows. */
export function report(walked, depth, rule) {
	const flat = flatten(walked);
	const tail = flat.slice(Math.max(0, flat.length - depth));
	const lines = [];
	lines.push(`tool calls: ${flat.length} in the session, the last ${tail.length} looked at here`);
	lines.push(`usage fields the file carries: ${[...walked.usageKeys].sort().join(", ") || "none"}`);

	const histogram = (calls) => {
		const counts = new Map();
		calls.forEach((one) => counts.set(one.name, (counts.get(one.name) || 0) + 1));
		return [...counts.entries()].sort((a, b) => b[1] - a[1]);
	};
	const printHistogram = (title, calls) => {
		lines.push(`\n=== ${title} ===`);
		histogram(calls).forEach(([name, count]) => lines.push(`  ${name.padEnd(24)} ${count}`));
	};
	printHistogram(`calls in the last ${tail.length}, by tool`, tail);
	// The session-wide figure belongs here too: the reading written on 2026-11-17 quoted «1602 bash calls of
	// 3183», and a report that prints only the window cannot be compared with that number when it is re-taken.
	printHistogram("calls in the session, by tool", flat);

	const wasted = [];
	tail.forEach((call, offset) => {
		const reason = wastedReason(call, walked.results.get(call.id), walked.inFlight);
		if (reason) wasted.push([flat.length - tail.length + offset + 1, call.name, reason]);
	});
	lines.push(`\n=== wasted moves in the window: ${wasted.length} of ${tail.length} ===`);
	wasted.forEach(([position, name, reason]) => lines.push(`  #${String(position).padEnd(4)} ${name.padEnd(20)} ${reason}`));
	const absences = (list) => list.filter((call) => expectedAbsence(call, walked.results.get(call.id))).length;
	lines.push(`  expected absences (a check that asked for zero and got it): ${absences(flat)} in the session, ${absences(tail)} in the window`);
	const running = (list) => list.filter((call) => walked.inFlight.has(call.id)).length;
	lines.push(`  calls with no result yet, at the end of a live transcript: ${running(flat)} in the session, ${running(tail)} in the window (not wasted, the session is still writing)`);
	const sent = (list) => list.filter((call) => String(classify(call, walked.results.get(call.id)) || "").startsWith(SENT_BACK_CLASS + ":")).length;
	lines.push(`  ${SENT_BACK_CLASS}: ${sent(flat)} in the session, ${sent(tail)} in the window (the call was asked for again, and the next one usually did the work)`);

	// Row 1.5 of wrapper-aware-session-counts: the doors are named by the registry the extension declares, read
	// beside this script - not remembered in a list here. The hand-written PLANNING_DOORS left out openspec_write
	// (59 calls in one live record, named by the deeper reading and never by this one), so the list it falls back to
	// is printed as what it is when the registry cannot be read.
	const registry = readPlanningRegistry();
	const countedDoors = planningDoorsOf(registry);
	const pairWindow = planningPair(tail, walked.results, countedDoors);
	const pairSession = planningPair(flat, walked.results, countedDoors);
	lines.push("\n=== the planning pair: the doors called, and the shell readings of planning files they were to replace ===");
	lines.push(
		countedDoors.length
			? `  door list: ${countedDoors.length} planning doors read from ${registry.source}: ${countedDoors.join(", ")}`
			: `  door list: the built-in ${PLANNING_DOORS.length} names (${PLANNING_DOORS.join(", ")}); the registry at ${REGISTRY_SOURCE} was not readable (${registry.error})`
	);
	lines.push(`  window (the last ${tail.length} calls): ${plural(pairWindow.doors, "door call")}, ${plural(pairWindow.shellReads, "shell reading")} of planning files`);
	lines.push(`  session (${flat.length} calls): ${plural(pairSession.doors, "door call")}, ${plural(pairSession.shellReads, "shell reading")} of planning files`);
	// The pair split out, because one number over three classes cannot be quoted honestly: it used to gather
	// research notes and reports under the same words as a checklist read.
	lines.push(`  planning files read by shell (${PLANNING_FILES.join(", ")}): ${pairSession.planningFiles} in the session, ${pairWindow.planningFiles} in the window`);
	lines.push(`  planning CLI verbs run in the shell: ${pairSession.cliVerbs} in the session, ${pairWindow.cliVerbs} in the window`);
	lines.push(`  documents under the planning tree that no planning door answers: ${pairSession.otherDocs} in the session, ${pairWindow.otherDocs} in the window - a research note, a report kept with a change, a drafted artifact`);
	// Row 1.1 of wrapper-aware-session-counts: in a wrapper-only session the two pair lines above count scripts, not
	// doors, and they read 0 while the scripts hold hundreds of door calls (measured: 0 answered beside 1290). The
	// mode is named where the zeros stand, the doors are read out of the scripts, and the deeper reading - the one
	// naming every dead script and its error - is pointed at, not repeated here.
	const share = wrapperShare(flat);
	if (share.wrapper > 0) {
		const inside = innerPlanningPair(flat, walked.results, countedDoors);
		const named = inside.byDoor.map(([name, count]) => `${name} ${count}`).join(", ");
		lines.push(
			`  wrapper-only session: ${share.wrapper} of ${share.total} calls are the wrapper tool (${WRAPPER_TOOL}), so the two lines above count the wrapper and cannot see the doors; ` +
				`read out of the scripts: ${inside.doors} planning door calls` +
				(inside.deadDoors ? `, ${inside.deadDoors} of them in scripts that died` : "") +
				(named ? ` (${named})` : "") +
				`, ${plural(inside.shellReads, "shell reading")} of planning files`
		);
		lines.push("  the deeper reading names every script that died and the error it died on: tools/agent-measure/wrapper-call-scan.py <session.jsonl> --top 12 --show-failures");
	}

	const gateRule = Array.isArray(rule) ? proseRule(rule) : rule && typeof rule === "object" ? rule : proseRule([]);
	const gateSession = proseLanguageCount(walked, gateRule);
	lines.push("\n=== the prose language rule and the shell's source searches: what a rule carried only as text costs ===");
	lines.push(`  prose language rule: ${gateSession.longNotInEnglish} long answers not in English, of ${gateSession.longAnswers} long answers read in the session`);
	lines.push(`  source-file text searches: ${gateSession.sourceFileSearches} in the session`);
	lines.push(`  rule: min-words=${gateRule.minWords} non-latin-share>=${gateRule.nonLatinShare} source-glob=${gateRule.sourceGlobs.join(",")}`);
	const nestedWindow = nestedRuns(tail);
	const nestedSession = nestedRuns(flat);
	lines.push("\n=== the harness sessions started inside this one: counted apart, so one number never means two machines ===");
	lines.push(
		`  window (the last ${tail.length} calls): ${plural(nestedWindow.length, "nested run")}; ` +
			`session (${flat.length} calls): ${plural(nestedSession.length, "nested run")}`
	);
	nestedWindow.forEach((one) => lines.push(`  started by: ${one.command.slice(0, 140).replace(/\n/g, " ")}`));

	lines.push("\n=== the last 12 windows, split at every message the reader sent ===");
	walked.windows.slice(-12).forEach((window) => {
		const bad = window.calls.filter((call) => wastedReason(call, walked.results.get(call.id), walked.inFlight)).length;
		const pair = planningPair(window.calls, walked.results, countedDoors);
		const insideWindow = share.wrapper > 0 ? innerPlanningPair(window.calls, walked.results, countedDoors) : null;
		const pairWords = insideWindow
			? `doors ${pair.doors} outer / ${insideWindow.doors} inside the wrapper, shell ${pair.shellReads} outer / ${insideWindow.shellReads} inside`
			: `doors ${pair.doors}, shell ${pair.shellReads}`;
		const tokens = window.tokens;
		lines.push(
			`  ${String(window.calls.length).padStart(2)} calls, ${bad} wasted, ` +
				`in=${tokens[0]} out=${tokens[1]} cacheR=${tokens[2]} | nested ${nestedRuns(window.calls).length}, ${pairWords} | ${window.reader}`
		);
	});
	return lines.join("\n");
}

// Run only when invoked as a program, so the test file can import the parts above.
if (process.argv[1] && process.argv[1].endsWith("session-scan.mjs")) {
	const args = process.argv.slice(2);
	if (args[0] === "--reach") {
		const rest = args.slice(1);
		const targets = [];
		let registryPath = "tools/agent-extensions/workbench.ts";
		for (let i = 0; i < rest.length; i += 1) {
			if (rest[i] === "--registry") {
				registryPath = rest[i + 1];
				i += 1;
			} else {
				targets.push(rest[i]);
			}
		}
		if (!targets.length) {
			console.error("usage: node tools/agent-measure/session-scan.mjs --reach <session.jsonl|dir>... [--registry <path>]");
			process.exit(2);
		}
		let registry;
		try {
			registry = registeredFromSource(registryPath, readFileSync(registryPath, "utf8"));
		} catch (failure) {
			console.error(`session-scan: the registry could not be read from ${registryPath}: ${failure.message}`);
			process.exit(1);
		}
		const files = [];
		targets.forEach((target) => {
			let shape;
			try {
				shape = statSync(target);
			} catch (failure) {
				console.error(`session-scan: ${target} could not be read: ${failure.message}`);
				return;
			}
			if (shape.isDirectory()) {
				readdirSync(target)
					.filter((name) => name.endsWith(".jsonl"))
					.sort()
					.forEach((name) => files.push(join(target, name)));
			} else {
				files.push(target);
			}
		});
		const sessions = files.map((file) => ({ id: file, lines: readFileSync(file, "utf8").split("\n") }));
		console.log(reachText(reachView(sessions, registry)));
		const perProject = reachProjects(sessions.map((one) => ({ path: one.id, lines: one.lines })), registry.names);
		console.log("\n=== the same three counts per project, with the sessions behind each ===");
		perProject.forEach((one) => {
			const calls = Object.values(one.called).reduce((sum, n) => sum + n, 0);
			console.log(
				`  ${one.project.padEnd(52)} sessions=${String(one.sessions).padStart(3)}  registered=${one.registered}  ` +
					`declared=${one.declared === null ? "not recorded" : one.declared}  calls=${calls}`
			);
		});
		process.exit(0);
	}
	// A quoted "#N" has to come back from the file that printed it, so the flag may sit on either side of the
	// file name: `<file> --call 3167`, widened with `--span 3` when the calls around it matter.
	const positional = args.slice();
	const takeFlag = (name) => {
		const at = positional.indexOf(name);
		if (at === -1) return null;
		const value = positional[at + 1];
		positional.splice(at, 2);
		return value;
	};
	const callValue = takeFlag("--call");
	const spanValue = takeFlag("--span");
	// The prose rule arrives as named arguments and is echoed beside the numbers it produced, so a figure taken
	// from this report cannot be quoted wider than the rule that made it (row 1.1 of
	// enforced-drafts-and-mechanical-tool-choice, retargeted at the language rule by row 5.2). --source-glob may be
	// repeated.
	const proseRuleArgs = [];
	["--min-words", "--source-glob", "--non-latin-share"].forEach((flag) => {
		let value = takeFlag(flag);
		while (value !== null) {
			proseRuleArgs.push(flag, value);
			value = takeFlag(flag);
		}
	});
	const path = positional[0];
	const depth = Number(positional[1] || 100);
	if (!path) {
		console.error("usage: node tools/agent-measure/session-scan.mjs <session.jsonl> [depth=100] [--call N[,N...]] [--span 1] [--min-words N] [--source-glob GLOB] [--non-latin-share SHARE]");
		process.exit(2);
	}
	let raw;
	try {
		raw = readFileSync(path, "utf8");
	} catch (failure) {
		console.error(`session-scan: the history could not be read: ${failure.message}`);
		process.exit(1);
	}
	const walked = walk(raw.split("\n"));
	if (callValue !== null && callValue !== undefined) {
		const numbers = String(callValue).split(",").map((one) => Number(one.trim()));
		if (!numbers.length || numbers.some((one) => !Number.isInteger(one))) {
			console.error("session-scan: --call takes the numbers the wasted list prints, eg --call 3167 or --call 3167,3168");
			process.exit(2);
		}
		const shown = callWindowText(walked, numbers, spanValue === null ? 1 : Number(spanValue));
		if (!shown.ok) {
			console.error(`session-scan: ${shown.message}`);
			process.exit(2);
		}
		shown.lines.forEach((line) => console.log(line));
		process.exit(0);
	}
	console.log(report(walked, depth, proseRuleArgs));
}
