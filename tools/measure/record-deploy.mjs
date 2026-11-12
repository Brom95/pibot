#!/usr/bin/env node
// Write into the journal of effects the two facts a deploy leaves behind: what this machine now has installed,
// and when the running daemon started carrying it.
//
// This file exists because the same two lines, written in shell inside install.sh, died on `set -u` for a
// variable that was never set: the deploy succeeded, the restart happened, and the journal stayed silent - which
// is the exact failure mode this instrument was built to prevent, arriving as a silent hole in the ladder. Shell
// quoting and unset-variable traps are not a place to test that; a node file with pure functions in it is.
//
// Usage:
//   node tools/measure/record-deploy.mjs --repo=<checkout> --service=<unit> [--applied=<iso>] [--journal=<path>] [--dry]
//
// The applied instant defaults to now, the moment the installer finished. The daemon's start instant is read
// from the journal of the unit - from the µs epoch systemd records, not from the human-readable string it
// prints, which is locale-dependent and unparseable ("Thu 2026-11-12 09:24:49 MSK" is not an instant any parser
// is obliged to read). When the unit is not running, or its journal says nothing, only the surface row is
// written: the files are installed and a later session will hold them, and no restart is invented to fill a gap.
import { spawnSync } from "node:child_process";
import { parseJournalStart, rowsFor } from "./record-deploy-core.mjs";
import { pinStdout } from "./cli-io.mjs";

export function collect({ repo, service, since = "", run = spawnSync } = {}) {
	const git = run("git", ["-C", repo, "rev-parse", "--short", "HEAD"], { encoding: "utf8" });
	const commit = git && git.stdout ? git.stdout.trim() : "";
	// A tail of the journal is bounded by the deploy, not by a line count: this unit logs enough that two hundred
	// lines cover the last minute, and the minute it started in was eight minutes ago. Measured on the deploy of
	// 068ea39: the recorder read a tail, found no start in it, and wrote a row claiming the instant was unknown.
	const tail = ["--user", "-u", service, "-o", "json", "-n", "4000", "--reverse"];
	if (since) tail.push("--since", String(since));
	// 64 MB, not the megabyte spawnSync allows by default: this unit's journal carries whole assistant messages,
	// so 1312 lines of it - the amount one bounded tail read held, measured 2026-11-12 - overflowed the default
	// buffer, the read came back as no status and no stdout, and the row claimed the unit's instant was unknown.
	const journal = run("journalctl", tail, { encoding: "utf8", maxBuffer: 64 * 1024 * 1024 });
	const read = journal && journal.status === 0 ? journal.stdout : "";
	return {
		commit,
		active: parseJournalStart(read, service),
		note: journal && journal.status === 0 ? "" : `the journal of ${service} was not read (${journal && journal.error ? journal.error.code : `exit ${journal && journal.status}`})`,
	};
}

if (process.argv[1] && process.argv[1].endsWith("record-deploy.mjs")) {
	pinStdout();
	const argv = process.argv.slice(2);
	const flags = {};
	const DECLARED = ["repo", "service", "applied", "journal", "dry", "quiet", "since"];
	const unknown = [];
	for (const a of argv) {
		if (!a.startsWith("--")) continue;
		const eq = a.indexOf("=");
		// A flag with no `=` carries no value, and reading it as one is how `--dry` became `--dr=` with an empty
		// value: the dry run recorded a deploy that had not happened, and the journal had to be told to forget it.
		if (eq === -1) {
			flags[a.slice(2)] = true;
			continue;
		}
		flags[a.slice(2, eq)] = a.slice(eq + 1);
	}
	// The same hole, one spelling away, measured 2026-11-12: `--dry-run` - the form a person reaches for by habit -
	// parsed as a flag named "dry-run", matched nothing, and the rehearsal wrote a row into the journal for a deploy
	// that had not happened. A recorder of moments that silently accepts a flag it does not read cannot be trusted
	// with the moments; and `--dry-run` is not a typo to be punished, it is the other name of the same request.
	if (flags["dry-run"] !== undefined) {
		if (flags.dry === undefined) flags.dry = flags["dry-run"];
		delete flags["dry-run"];
	}
	for (const name of Object.keys(flags)) if (DECLARED.indexOf(name) === -1) unknown.push(`--${name}`);
	if (unknown.length > 0) {
		console.error(`record-deploy: ${unknown.join(", ")} ${unknown.length === 1 ? "is" : "are"} not a flag this recorder reads. It asks for --repo, --service, --applied, --journal, --since, --dry, --quiet. Nothing was written.`);
		process.exitCode = 2;
	} else if (Object.keys(flags).length === 0) {
		console.error("record-deploy: nothing asked of it. It asks for --repo, --service, --applied, --journal, --since, --dry, --quiet. Nothing was written.");
		process.exitCode = 2;
	}
	const { journalPath, record } = await import("./effect-journal.mjs");
	if (process.exitCode === 2) process.exit(2);
	const { commit, active, note = "" } = collect({ repo: flags.repo || process.cwd(), service: flags.service || "pibot.service", since: typeof flags.since === "string" ? flags.since : "" });
	const applied = flags.applied || new Date().toISOString();
	const path = flags.journal || journalPath();
	const written = [];
	// `--since` is when the deploy began. The installer restarts the unit and only then writes this row, so the
	// unit's own instant always lands a little before the moment of writing - and compared with the wrong one of
	// the two, the deploy's own restart reads as a process that predates the deploy.
	for (const row of rowsFor({ commit, appliedAt: applied, activeAt: active, deployedSince: typeof flags.since === "string" ? flags.since : null, note })) {
		if (flags.dry) {
			console.log(`would record [${row.effect}] ${row.what} (live from ${row.restartIso || row.at})`);
			continue;
		}
		written.push(record({ ...row, path, since: typeof flags.since === "string" ? flags.since : "" }));
	}
	if (!flags.quiet) {
		for (const row of written) console.log(`recorded ${row.id} [${row.effect}] live from ${row.live_from}`);
		if (!written.length) console.log(`nothing recorded from ${path}`);
	}
}
