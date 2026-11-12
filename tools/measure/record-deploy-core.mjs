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
export function parseJournalStart(jsonl, unit = "") {
	let best = null;
	for (const line of String(jsonl || "").split("\n")) {
		if (!line.trim().startsWith("{")) continue;
		let entry;
		try {
			entry = JSON.parse(line);
		} catch {
			continue;
		}
		// Only systemd's own line is read. A text search for "Started pibot" was found on 2026-11-12 to match the
		// bridge's log of a chat message - which quoted a plan containing the words "Started pibot.service" - and the
		// instant of a conversation was recorded as the instant a daemon started. The writer of the start line is
		// systemd, so the writer is matched, and the unit is matched by the field rather than by the prose.
		if (entry._COMM !== "systemd") continue;
		const message = String(entry.MESSAGE || "");
		// The unit a message *about* is not the unit that logged it: in a user journal, the line "Started
		// pibot.service - pi Telegram bot bridge." is logged by user@1000.service, so `_SYSTEMD_UNIT` says
		// `user@1000.service` and matching the unit by that field finds nothing. Measured on the machine, 2026-11-12.
		// systemd's own wording is `Started <unit> - <description>`, so the unit is read out of the message it wrote.
		if (unit) {
			const head = `Started ${unit}`;
			if (!message.startsWith(head)) continue;
			const rest = message.slice(head.length);
			if (rest !== "." && !rest.startsWith(" -") && !rest.startsWith(".")) continue;
		} else if (!/^Started /.test(message)) continue;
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
export function rowsFor({ commit = "", appliedAt, activeAt = null, deployedSince = null, note = "" } = {}) {
	const short = commitShort(commit);
	const surface = {
		what: `pibot ${short} installed: extensions, skills, the agent environment, the routing table`,
		effect: "new-session",
		at: appliedAt,
		note: "written by the deploy itself",
	};
	if (commit) surface.commit = commit;
	if (note) surface.note += `; ${note}`;
	const rows = [surface];
	if (!activeAt) {
		surface.note += "; the unit's start instant is unknown, so no restart is claimed";
		return rows;
	}
	// Which instant the unit's start is compared against is the whole question, and getting it wrong puts a lie in
	// the ladder. The deploy of 068ea39 came up at 07:42:55.242Z and the recorder ran at 07:42:55.315Z - 73 ms
	// later, because the installer restarts the unit and only then writes this row. Measured against the instant of
	// writing, that restart read as "a process that predates the deploy", about the very restart that installed it.
	// A deploy knows when it began; measured against that, the ordering is exact again.
	const floor = deployedSince || appliedAt;
	if (new Date(activeAt).getTime() < new Date(floor).getTime()) {
		surface.note += `; the running daemon came up at ${activeAt}, before this deploy began at ${floor}, so it does not carry it yet`;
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
