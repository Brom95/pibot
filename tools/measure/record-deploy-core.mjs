// The decisions behind `record-deploy.mjs`, kept apart from the child processes so they can be tested without a
// machine that has a systemd, a git checkout, or a journal.
import { EFFECTS } from "./effect-journal.mjs";

/**
 * The instant the unit last came active, read out of `journalctl -o json`.
 *
 * The µs epoch systemd records (`__REALTIME_TIMESTAMP`) is what is used, never the human-readable
 * `REALTIME_TIMESTAMP` string: "Thu 2026-11-12 09:24:49 MSK" carries the machine's locale and its timezone
 * abbreviation, and an instant that has to be guessed at is the one thing this journal cannot afford.
 */
export function parseJournalStart(jsonl) {
	let best = null;
	for (const line of String(jsonl || "").split("\n")) {
		if (!line.trim().startsWith("{")) continue;
		let entry;
		try {
			entry = JSON.parse(line);
		} catch {
			continue;
		}
		const message = String(entry.MESSAGE || "");
		if (!/\bStarted\b/.test(message)) continue;
		const µs = Number(entry.__REALTIME_TIMESTAMP);
		if (!Number.isFinite(µs) || µs <= 0) continue;
		const at = new Date(Math.round(µs / 1000)).toISOString();
		if (!best || at > best) best = at;
	}
	return best;
}

/**
 * The rows a deploy leaves behind. The surface row is always written: the files are installed, and the next
 * session will hold them whether or not anything was restarted. The restart row is written only when the unit
 * actually came back after this deploy - and an older instant is not evidence of a newer restart, so a unit that
 * predates the deploy is refused here rather than recorded wrongly.
 */
export function rowsFor({ commit = "", appliedAt, activeAt = null } = {}) {
	const short = commitShort(commit);
	const surface = {
		what: `pibot ${short} installed: extensions, skills, the agent environment, the routing table`,
		effect: "new-session",
		at: appliedAt,
		note: "written by the deploy itself",
	};
	if (commit) surface.commit = commit;
	const rows = [surface];
	if (!activeAt) {
		surface.note += "; the unit's start instant is unknown, so no restart is claimed";
		return rows;
	}
	if (new Date(activeAt).getTime() < new Date(appliedAt).getTime()) {
		surface.note += `; the running daemon came up at ${activeAt}, before this deploy, so it does not carry it yet`;
		return rows;
	}
	const restart = {
		what: `the pibot daemon came back running ${short}`,
		effect: "restart",
		at: appliedAt,
		restartIso: activeAt,
		note: "the unit's own journal instant",
	};
	if (commit) restart.commit = commit;
	rows.push(restart);
	return rows;
}

/** A commit to quote, or the honest word for not having one. Never an empty string, which would read as a bug. */
export function commitShort(raw) {
	const trimmed = String(raw || "").trim();
	return trimmed ? trimmed : "no-commit";
}

export { EFFECTS };
