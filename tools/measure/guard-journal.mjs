/**
 * What the route guard said about itself, inside the window a reading is already using.
 *
 * Written because of a mistake made with this repository's own tools on 2026-11-12. A review needed "how many
 * sentences did the guard attach since the change went live", ran `journalctl --user -u pibot.service --since
 * 2026-11-12T09:47:04`, and reported 146 annotations and 5 refusals. Measured a minute later against the same unit:
 * the same instant written `...Z` gives 79 lines and the same instant written bare gives 7 039 - journalctl reads a
 * bare instant in the machine's local zone (here MSK, +03:00), so the window had been three hours wider than the
 * change. The number was not wrong because the guard talks too much; it was wrong because the reading asked the
 * journal by hand.
 *
 * So the counting lives here, next to the census, and takes its window from the census's own bounds: an instant
 * reaches journalctl only in the form `...Z`, the read carries a buffer big enough for a chatty unit (the default
 * megabyte truncates this journal's tail, measured the same day), and a read that fails is reported as a failed
 * read rather than as a window in which the guard said nothing.
 */
import { spawnSync } from "node:child_process";

const KINDS = [
	["processes", /route-guard: watching the shell under mode/],
	["refused", /route-guard: refused one (\S+) call and named (\S+)/],
	["answered", /route-guard: answered one (\S+) call through (.*)/],
	["passed", /route-guard: passed one (\S+) call the caller passed on (\S+) for (\S+)/],
	["will_annotate", /route-guard: will annotate one (\S+) call/],
	["annotated", /route-guard: annotated one call the table routes elsewhere/],
	["labelled", /route-guard: labelled one replaced call/],
	["unbus", /route-guard: this pi host has no event bus/],
];

/**
 * Count the guard's own lines.
 *
 * The sentences do not arrive in the shape the extension wrote them in. The bridge runs pi as a child and forwards
 * its stderr through its own logger, so a live journal line reads
 * `2026-11-12 12:46:18 pibot: pi stderr pid=1064216: route-guard: will annotate one read-a-file call` - measured
 * against the real journal on 2026-11-12, and the reason an earlier version of this file, which anchored on
 * `startsWith("route-guard:")`, reported a window with no guard in it at all. Two kinds of line are therefore
 * passed over: the bridge's own echo of a chat message, which can quote these very words (it is the line that
 * fooled the deploy recorder into reading a conversation as a service start), and the bridge's summary of a dying
 * child - `... ended; its error stream tail follows: route-guard: ...` - which recites sentences already counted
 * when they were spoken.
 *
 * Lines that do not parse are passed over too: a journal read in chunks can end mid-line, and a count that died on
 * a half-written entry would be a count of nothing.
 */
export function summariseGuardLog(raw) {
	const out = { processes: 0, refused: 0, answered: 0, passed: 0, will_annotate: 0, annotated: 0, labelled: 0, unbus: 0, rows: {}, reasons: [] };
	for (const line of String(raw || "").split("\n")) {
		if (!line.trim().startsWith("{")) continue;
		let entry;
		try {
			entry = JSON.parse(line);
		} catch {
			continue;
		}
		let messages = entry && entry.MESSAGE;
		if (Array.isArray(messages)) messages = messages.join(" ");
		const text = String(messages || "");
		if (!text.includes("route-guard:")) continue;
		if (/emit run_block|draft=/.test(text)) continue;
		if (/error stream tail follows/.test(text)) continue;
		for (const [kind, re] of KINDS) {
			const hit = text.match(re);
			if (!hit) continue;
			out[kind]++;
			if (hit[1]) {
				out.rows[kind] = out.rows[kind] || {};
				out.rows[kind][hit[1]] = (out.rows[kind][hit[1]] || 0) + 1;
			}
			if (kind === "passed") {
				const why = text.match(/reason:\s*(.+)/);
				out.reasons.push({ row: hit[1], named: hit[2], why: why ? why[1].slice(0, 200) : "" });
			}
			break;
		}
	}
	out.spoken = out.refused + out.answered + out.passed + out.will_annotate + out.annotated + out.labelled;
	return out;
}

/** An instant journalctl cannot misread: milliseconds since the epoch, written the way it is a fact, not a local habit. */
export function utcInstant(ms) {
	if (ms === null || ms === undefined || !Number.isFinite(ms)) return "";
	return new Date(ms).toISOString();
}

/**
 * Read the unit's journal over a window. `from` and `to` are milliseconds since the epoch; either may be null, and
 * both null means the whole journal, which is a question nobody should ask of a chatty unit without meaning it.
 */
export function guardWindow({ unit = "pibot.service", from = null, to = null, run = spawnSync } = {}) {
	const argv = ["--user", "-u", unit, "-o", "json"];
	const since = utcInstant(from);
	const until = utcInstant(to);
	if (since) argv.push("--since", since);
	if (until) argv.push("--until", until);
	const res = run("journalctl", argv, { encoding: "utf8", maxBuffer: 64 * 1024 * 1024 });
	if (!res || res.status !== 0) {
		const why = res && res.error ? res.error.code || String(res.error.message) : `exit ${res && res.status}`;
		return { ok: false, why, argv, counts: null };
	}
	return { ok: true, why: "", argv, counts: summariseGuardLog(res.stdout) };
}

/**
 * The paragraph in the reading. The rate is the part a change is judged by: an absolute count says how much the
 * guard spoke, and only the rate says whether it spoke more often per call the shell was asked to answer.
 */
export function guardParagraph(read, directBash) {
	if (!read.ok) {
		return `  the guard's own journal was not read (${read.why}); the counts below it are unknown, not zero - a window in which the instrument failed is not a window in which nothing happened`;
	}
	const c = read.counts;
	const rate = (n) => (directBash ? Math.round((1000 * n) / directBash) / 10 : 0);
	const perRow = (kind) => {
		const rows = c.rows[kind] || {};
		const parts = Object.entries(rows).sort((a, b) => b[1] - a[1]).map(([k, v]) => `${v} at ${k}`);
		return parts.length ? ` (${parts.join(", ")})` : "";
	};
	const lines = [];
	lines.push(
		`  the guard's own lines in this window: ${c.spoken} about calls - ${c.will_annotate} sentences attached${perRow("will_annotate")}, ` +
			`${c.refused} refused${perRow("refused")}, ${c.answered} answered in place${perRow("answered")}, ${c.passed} passed with a reason written into the call${perRow("passed")}; ` +
			`the daemon came up ${c.processes} time(s) in it`,
	);
	lines.push(`  per 100 calls the shell was asked to answer (${directBash} in this window): ${rate(c.will_annotate)} sentences attached, ${rate(c.refused)} refused, ${rate(c.answered)} answered in place - the rate is what a change moves, the absolute count moves with the traffic`);
	if (c.unbus) lines.push(`  ${c.unbus} start(s) where this pi host had no event bus, so no call was met at all`);
	if (c.reasons.length) {
		const top = c.reasons.slice(0, 3).map((r) => `"${r.why || "no reason written"}" (${r.named} at ${r.row})`);
		lines.push(`  what the callers said they were passing on: ${top.join("; ")}${c.reasons.length > 3 ? `, and ${c.reasons.length - 3} more` : ""} - this inventory is where the next change is chosen from`);
	}
	return lines.join("\n");
}
