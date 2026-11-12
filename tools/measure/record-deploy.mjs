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

export function collect({ repo, service, run = spawnSync } = {}) {
	const git = run("git", ["-C", repo, "rev-parse", "--short", "HEAD"], { encoding: "utf8" });
	const commit = git && git.status === 0 ? git.stdout.trim() : "";
	const journal = run("journalctl", ["--user", "-u", service, "-o", "json", "-n", "200", "--reverse"], { encoding: "utf8" });
	return { commit, active: parseJournalStart(journal && journal.status === 0 ? journal.stdout : "") };
}

if (process.argv[1] && process.argv[1].endsWith("record-deploy.mjs")) {
	const argv = process.argv.slice(2);
	const flags = {};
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
	const { journalPath, record } = await import("./effect-journal.mjs");
	const { commit, active } = collect({ repo: flags.repo || process.cwd(), service: flags.service || "pibot.service" });
	const applied = flags.applied || new Date().toISOString();
	const path = flags.journal || journalPath();
	const written = [];
	for (const row of rowsFor({ commit, appliedAt: applied, activeAt: active })) {
		if (flags.dry) {
			console.log(`would record [${row.effect}] ${row.what} (live from ${row.live_from})`);
			continue;
		}
		written.push(record({ ...row, path }));
	}
	if (!flags.quiet) {
		for (const row of written) console.log(`recorded ${row.id} [${row.effect}] live from ${row.live_from}`);
		if (!written.length) console.log(`nothing recorded from ${path}`);
	}
}
