#!/usr/bin/env node
// A hand tool: read one pi session JSONL and print what the tools actually got.
//
//   node tools/measure/session-scan.mjs "$PI_SESSION_FILE" 100
//
// Reads only. Writes nothing, so `git status --porcelain` is byte-identical after a run.
//
// The four numbers a tool review asks for, per window and per tool, with the wasted calls spelled out one
// by one: the recommendation comes from reading those lines, never from a verdict this script could not
// have earned. `session-scan.test.mjs` beside it pins the two classifiers that were sighted failing
// elsewhere - prose quoting a command counted as a shell run, and another tool's error text counted as a
// refusal of ours.

import { readFileSync } from "node:fs";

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
export const SHELL_FOR_A_TOOL = [
	{
		name: "openspec read by shell",
		pattern: /(?:^|[;&|]\s*)(?:grep|cat|head|sed|ls|find|awk|python\d?|node)\b[^|;&]*openspec\/(?:changes|specs)/,
	},
	{
		name: "openspec CLI by shell",
		pattern: /(?:^|[;&|]\s*)(?:npx\s+--no-install\s+)?openspec\s+(?:list|status|show|validate|instructions|doctor|linked|spec|templates|schemas)\b/,
	},
	{
		name: "tasks.md read by shell",
		pattern: /(?:^|[;&|]\s*)(?:grep|cat|head|sed)\b[^|;&]*tasks\.md/,
	},
];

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
		if (!entry || typeof entry !== "object" || entry.type === "message") continue;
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

/** Walk the session once. Returns { windows, results, usageKeys }. */
export function walk(lines) {
	const windows = [];
	let current = { reader: "(session start)", calls: [], tokens: [0, 0, 0, 0] };
	const results = new Map();
	const usageKeys = new Set();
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
			current = { reader: text.replace("[reader]", "").trim().slice(0, 90), calls: [], tokens: [0, 0, 0, 0] };
			return;
		}
		if (msg.role === "assistant") {
			for (const block of blocksOf(msg)) {
				if (block && block.type === "toolCall") {
					current.calls.push({ id: block.id, name: block.name, arguments: block.arguments, ts: entry.timestamp });
				}
			}
			return;
		}
		if (msg.role === "toolResult") {
			results.set(msg.toolCallId, {
				tool: msg.toolName,
				isError: Boolean(msg.isError),
				text: textOf(msg),
				durationMs: msg.durationMs,
			});
		}
	});
	windows.push(current);
	return { windows: windows, results: results, usageKeys: usageKeys };
}

/** Name the wasted move, or null when the call did what it was called for. */
export function classify(call, result) {
	if (!result) return "no result recorded";
	const head = result.text.trim();
	const scoped = REFUSALS.find((one) => one.tool === result.tool && head.startsWith(one.prefix));
	if (scoped) return "refusal by one of our own tools: " + head.slice(0, 150).replace(/\n/g, " ");
	if (result.isError) return "tool reported an error: " + head.slice(0, 150).replace(/\n/g, " ");
	if (call.name === "bash") {
		const command = String((call.arguments && call.arguments.command) || "");
		for (const rule of SHELL_FOR_A_TOOL) {
			if (rule.pattern.test(command)) return rule.name + ": " + command.slice(0, 150).replace(/\n/g, " ");
		}
	}
	return null;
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

/**
 * The pair a cost claim needs on one line: how many calls went to a planning door, and how many readings of
 * the planning files the shell still did. Before this, the script counted only the second half, so the claim
 * that a door took a shell reading away was argued from two separate runs. Counted for a window and for the
 * session, the numbers say where the reading still happens.
 */
export function planningPair(calls, results) {
	let doors = 0;
	let shellReads = 0;
	for (const call of calls) {
		if (PLANNING_DOORS.indexOf(call.name) !== -1) {
			doors += 1;
			continue;
		}
		const reason = classify(call, results.get(call.id));
		if (reason && SHELL_FOR_A_TOOL.some((rule) => reason.startsWith(rule.name + ":"))) shellReads += 1;
	}
	return { doors: doors, shellReads: shellReads };
}

function plural(count, word) {
	return `${count} ${word}${count === 1 ? "" : "s"}`;
}

/** The report: a histogram of the last `depth` calls, the wasted ones, and the windows. */
export function report(walked, depth) {
	const flat = walked.windows.reduce((all, window) => all.concat(window.calls), []);
	const tail = flat.slice(Math.max(0, flat.length - depth));
	const lines = [];
	lines.push(`tool calls: ${flat.length} in the session, the last ${tail.length} looked at here`);
	lines.push(`usage fields the file carries: ${[...walked.usageKeys].sort().join(", ") || "none"}`);

	const histogram = new Map();
	tail.forEach((call) => histogram.set(call.name, (histogram.get(call.name) || 0) + 1));
	lines.push(`\n=== calls in the last ${tail.length}, by tool ===`);
	[...histogram.entries()]
		.sort((a, b) => b[1] - a[1])
		.forEach(([name, count]) => lines.push(`  ${name.padEnd(24)} ${count}`));

	const wasted = [];
	tail.forEach((call, offset) => {
		const reason = classify(call, walked.results.get(call.id));
		if (reason) wasted.push([flat.length - tail.length + offset + 1, call.name, reason]);
	});
	lines.push(`\n=== wasted moves in the window: ${wasted.length} of ${tail.length} ===`);
	wasted.forEach(([position, name, reason]) => lines.push(`  #${String(position).padEnd(4)} ${name.padEnd(20)} ${reason}`));

	const pairWindow = planningPair(tail, walked.results);
	const pairSession = planningPair(flat, walked.results);
	lines.push("\n=== the planning pair: the doors called, and the shell readings of planning files they were to replace ===");
	lines.push(`  window (the last ${tail.length} calls): ${plural(pairWindow.doors, "door call")}, ${plural(pairWindow.shellReads, "shell reading")} of planning files`);
	lines.push(`  session (${flat.length} calls): ${plural(pairSession.doors, "door call")}, ${plural(pairSession.shellReads, "shell reading")} of planning files`);

	lines.push("\n=== the last 12 windows, split at every message the reader sent ===");
	walked.windows.slice(-12).forEach((window) => {
		const bad = window.calls.filter((call) => classify(call, walked.results.get(call.id))).length;
		const pair = planningPair(window.calls, walked.results);
		const tokens = window.tokens;
		lines.push(
			`  ${String(window.calls.length).padStart(2)} calls, ${bad} wasted, ` +
				`in=${tokens[0]} out=${tokens[1]} cacheR=${tokens[2]} | doors ${pair.doors}, shell ${pair.shellReads} | ${window.reader}`
		);
	});
	return lines.join("\n");
}

// Run only when invoked as a program, so the test file can import the parts above.
if (process.argv[1] && process.argv[1].endsWith("session-scan.mjs")) {
	const path = process.argv[2];
	const depth = Number(process.argv[3] || 100);
	if (!path) {
		console.error("usage: node tools/measure/session-scan.mjs <session.jsonl> [depth=100]");
		process.exit(2);
	}
	let raw;
	try {
		raw = readFileSync(path, "utf8");
	} catch (failure) {
		console.error(`session-scan: the history could not be read: ${failure.message}`);
		process.exit(1);
	}
	console.log(report(walk(raw.split("\n")), depth));
}
