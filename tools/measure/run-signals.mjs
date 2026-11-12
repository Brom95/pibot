#!/usr/bin/env node
// What a finished run cost, beyond the question of which tool answered.
//
// The census answers one question well: who answered, the shell or a tool. That question was worth asking
// because a habit was visible. Three others were not visible at all, and the transcript holds numbers for each:
//
//   the context grew fat    how many times the conversation was compressed, and how large it was each time.
//   the run stopped early   whether the last thing in the record is an answer or a tool call waiting for one.
//   something was reread    the same file opened again and again, which is either a lost context or a bad index.
//
// A run's own report cannot see these: the agent inside the run is the thing that would have noticed. These are
// read after the run, from what the harness wrote down, and offered to the reader as a suggestion rather than
// argued as a verdict. Nothing here interrupts a run: the numbers exist so that the conversation at the end of
// one can be about something measured instead of about how things felt.
//
// Usage:
//   node tools/measure/run-signals.mjs [project-filter] [--limit=N] [--since=<iso>] [--json] [--top=N]
// The window filters by the call's own stamp, the same rule the census uses; the newest sessions are read first.
import { readdirSync, readFileSync, statSync } from "node:fs";
import { join } from "node:path";

import { SESSIONS, resolveInstant } from "./bash-census.mjs";
import { pinStdout } from "./cli-io.mjs";

const kb = (n) => Math.round(n / 1024);

/**
 * Fill one session's signals from the lines of its transcript. Pure: the tests hand it lines, and the machine
 * hands it files, and neither can make the other lie.
 */
export function signalsOf(lines) {
	const s = {
		first: null,
		last: null,
		calls: new Map(),
		toolBytes: new Map(),
		largestTool: { bytes: 0, tool: "", what: "" },
		reads: new Map(),
		compactions: 0,
		tokensBeforeMax: 0,
		tokens: { input: 0, output: 0, total: 0, reasoning: 0, cacheRead: 0 },
		endedOn: { role: "", waiting: false, at: "", stopReason: "" },
		errors: new Map(),
		slowest: { ms: 0, tool: "" },
		asks: 0,
	};
	for (const line of lines) {
		if (!line.trim().startsWith("{")) continue;
		let entry;
		try {
			entry = JSON.parse(line);
		} catch {
			continue;
		}
		const at = entry.timestamp ? new Date(entry.timestamp).getTime() : NaN;
		if (!Number.isNaN(at)) {
			if (s.first === null || at < s.first) s.first = at;
			if (s.last === null || at > s.last) s.last = at;
		}
		if (entry.type === "compaction") {
			s.compactions += 1;
			const before = Number(entry.tokensBefore) || 0;
			if (before > s.tokensBeforeMax) s.tokensBeforeMax = before;
			continue;
		}
		const message = entry.message || {};
		if (message.role === "assistant") {
			const use = message.usage || {};
			s.tokens.input += Number(use.input) || 0;
			s.tokens.output += Number(use.output) || 0;
			s.tokens.total += Number(use.totalTokens) || 0;
			s.tokens.reasoning += Number(use.reasoning) || 0;
			s.tokens.cacheRead += Number(use.cacheRead) || 0;
			const parts = Array.isArray(message.content) ? message.content : [];
			for (const part of parts) {
				if (!part || part.type !== "toolCall") continue;
				const name = part.name || "unnamed";
				s.calls.set(name, (s.calls.get(name) || 0) + 1);
				s.asks += 1;
				const arg = part.arguments || {};
				const target = arg.path || arg.file_path || arg.pattern || arg.command || arg.symbol || "";
				if (name === "read" && target) s.reads.set(target, (s.reads.get(target) || 0) + 1);
			}
			// How the model stopped is the harness's own word, and it is better evidence than guessing from the
			// shape of the last message: a message that stopped to wait for a tool, and nothing after it, is a run
			// that broke off in the middle of the work.
			if (message.stopReason) s.endedOn = { role: "assistant", waiting: stopMeansWaiting(message.stopReason), at: entry.timestamp || "", stopReason: String(message.stopReason) };
		} else if (message.role === "user") {
			s.endedOn = { role: "user", waiting: false, at: entry.timestamp || "", stopReason: "" };
		} else if (message.role === "toolResult" || message.role === "tool") {
			const name = message.toolName || message.name || "unnamed";
			const bytes = outputBytes(message.content);
			s.toolBytes.set(name, (s.toolBytes.get(name) || 0) + bytes);
			if (bytes > s.largestTool.bytes) s.largestTool = { bytes, tool: name, what: String(message.toolCallId || "").slice(0, 8) };
			if (message.isError) s.errors.set(name, (s.errors.get(name) || 0) + 1);
			const ms = Number(message.durationMs) || 0;
			if (ms > s.slowest.ms) s.slowest = { ms, tool: name };
			s.endedOn = { role: "toolResult", waiting: true, at: entry.timestamp || "", stopReason: "" };
		}
	}
	return s;
}

/** The harness says why a message stopped; the words worth calling "not finished" are the waiting ones. */
export function stopMeansWaiting(reason) {
	return /tool|function|continue|pause/i.test(String(reason || ""));
}

/** The size of one tool's answer, counting the text it carries rather than the JSON around it. */
export function outputBytes(content) {
	if (typeof content === "string") return content.length;
	if (!Array.isArray(content)) return 0;
	let n = 0;
	for (const part of content) {
		if (!part) continue;
		n += String(part.text || part.content || "").length;
		if (part.data) n += String(part.data).length;
	}
	return n;
}

/** One session, in the lines a person reads. The point is the three numbers a run cannot see from inside. */
export function describeSignals(s, { name = "", top = 3 } = {}) {
	const out = [];
	const minutes = s.first && s.last ? Math.round((s.last - s.first) / 60000) : 0;
	const reread = [...s.reads.entries()].filter(([, n]) => n > 1).sort((a, b) => b[1] - a[1]);
	out.push(name ? `--- ${name} (${minutes} min, ${s.asks} calls)` : `--- (${minutes} min, ${s.asks} calls)`);
	out.push(
		`  context: ${s.compactions} compaction(s), the largest held ${kb(s.tokensBeforeMax)} thousand tokens before it was compressed; ${s.tokens.total.toLocaleString("en-US")} tokens asked for (${kb(s.tokens.input)}k in, ${kb(s.tokens.output)}k out)`,
	);
	const waiting = s.endedOn.stopReason ? `on an ${s.endedOn.role} message still waiting for a tool (${s.endedOn.stopReason}) - the record stops where the work did` : "on an assistant message waiting for a tool - the record stops where the work did";
	const finished = `on ${s.endedOn.role} text at ${s.endedOn.at || "an unstamped instant"}`;
	out.push(`  it ended: ${s.endedOn.waiting ? waiting : finished}`);
	const errors = [...s.errors.entries()].sort((a, b) => b[1] - a[1]);
	if (errors.length || s.slowest.ms) {
		out.push(
			`${errors.length ? errors.map(([n, c]) => `${c} failed ${n}`).join(", ") : "nothing failed"}${s.slowest.ms ? `; the slowest single call ${Math.round(s.slowest.ms / 100) / 10} s (${s.slowest.tool})` : ""}`,
		);
	}
	const topTools = [...s.toolBytes.entries()].sort((a, b) => b[1] - a[1]).slice(0, top);
	out.push(`  what filled it: ${topTools.map(([n, b]) => `${n} ${kb(b)}k`).join(", ") || "nothing large"}; the largest single answer ${kb(s.largestTool.bytes)}k from ${s.largestTool.tool || "none"}`);
	if (reread.length) out.push(`  opened again: ${reread.slice(0, top).map(([p, n]) => `${n}x ${p.split("/").slice(-2).join("/")}`).join(", ")} (${reread.length} file(s) read more than once)`);
	const calls = [...s.calls.entries()].sort((a, b) => b[1] - a[1]).slice(0, top);
	out.push(`  calls: ${calls.map(([n, c]) => `${c} ${n}`).join(", ")}`);
	return out;
}

export function countRuns({ filter = "", perProject = 5, since = "", root = SESSIONS } = {}) {
	const from = since === "" ? null : resolveInstant(since);
	const sessions = [];
	for (const slug of readdirSync(root).sort()) {
		if (filter && !slug.includes(filter)) continue;
		const dir = join(root, slug);
		let names;
		try {
			names = readdirSync(dir).filter((n) => n.endsWith(".jsonl"));
		} catch {
			continue;
		}
		names.sort((a, b) => statSync(join(dir, b)).mtimeMs - statSync(join(dir, a)).mtimeMs);
		for (const name of names.slice(0, perProject)) {
			const s = signalsOf(readFileSync(join(dir, name), "utf8").split("\n"));
			if (from !== null && (s.last === null || s.last < from)) continue;
			sessions.push({ slug, name, signals: s });
		}
	}
	return sessions;
}

if (process.argv[1] && process.argv[1].endsWith("run-signals.mjs")) {
	pinStdout();
	const argv = process.argv.slice(2);
	const flags = {};
	const positional = [];
	for (let i = 0; i < argv.length; i++) {
		const a = argv[i];
		if (!a.startsWith("--")) {
			positional.push(a);
			continue;
		}
		const eq = a.indexOf("=");
		if (eq === -1) {
			flags[a.slice(2)] = true;
			continue;
		}
		flags[a.slice(2, eq)] = a.slice(eq + 1);
	}
	const sessions = countRuns({ filter: positional[0] || "", perProject: flags.limit === undefined ? 5 : Number(flags.limit), since: flags.since === true || flags.since === undefined ? "" : String(flags.since), top: flags.top === undefined ? 3 : Number(flags.top) });
	if (flags.json) {
		console.log(JSON.stringify(sessions.map((x) => ({ ...x, signals: { ...x.signals, calls: Object.fromEntries(x.signals.calls), toolBytes: Object.fromEntries(x.signals.toolBytes), reads: Object.fromEntries(x.signals.reads) } }))));
	} else {
		for (const x of sessions) console.log(describeSignals(x.signals, { name: `${x.slug.replace(/^-+|-+$/g, "")} ${x.name.slice(0, 19)}`, top: flags.top === undefined ? 3 : Number(flags.top) }).join("\n"));
		const totals = sessions.reduce(
			(a, x) => {
				a.sessions += 1;
				a.compactions += x.signals.compactions;
				a.tokens += x.signals.tokens.total;
				a.asks += x.signals.asks;
				a.stoppedEarly += x.signals.endedOn.waiting ? 1 : 0;
				a.failed += [...x.signals.errors.values()].reduce((n, c) => n + c, 0);
				return a;
			},
			{ sessions: 0, compactions: 0, tokens: 0, asks: 0, stoppedEarly: 0, failed: 0 },
		);
		console.log(`\nover ${totals.sessions} session(s): ${totals.asks} calls, ${totals.tokens.toLocaleString("en-US")} tokens asked for, ${totals.compactions} compaction(s), ${totals.stoppedEarly} record(s) that stop with the answer unwritten`);
	}
}
