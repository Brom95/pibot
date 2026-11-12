// What a deploy is allowed to claim it left behind, and the two ways it is not.
import test from "node:test";
import assert from "node:assert/strict";
import { mkdtempSync, existsSync, rmSync } from "node:fs";
import { spawnSync } from "node:child_process";
import { tmpdir } from "node:os";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";

const HERE = dirname(fileURLToPath(import.meta.url));

import { commitShort, parseJournalStart, rowsFor } from "./record-deploy-core.mjs";
import { collect } from "./record-deploy.mjs";
import { read, record } from "./effect-journal.mjs";

// `__REALTIME_TIMESTAMP` is microseconds since the epoch, which is why the production parser divides by 1000 - and
// a fixture written in milliseconds passes right through it into a date in 1970, which is how this line was wrong.
const entry = (atMs, message) => JSON.stringify({ _COMM: "systemd", _SYSTEMD_UNIT: "pibot.service", __REALTIME_TIMESTAMP: String(atMs * 1000), REALTIME_TIMESTAMP: "Thu 2026-11-12 09:24:49 MSK", MESSAGE: message });

// Measured on 2026-11-12: the bridge writes whole assistant messages into the same journal, and one of them quoted
// a plan containing the words "Started pibot.service". Read as prose, that line is newer than the real start and
// would have been recorded as the instant the daemon came up. Read by the writer of the line, it is not a candidate.
const app = (atMs, message) => JSON.stringify({ _COMM: "pibot", _SYSTEMD_UNIT: "pibot.service", __REALTIME_TIMESTAMP: String(atMs * 1000), MESSAGE: message });

test("a line the application wrote about starting something is not the moment a unit started", () => {
	const jsonl = [
		entry(Date.parse("2026-11-12T07:42:55Z"), "Started pibot.service - pi Telegram bot bridge."),
		app(Date.parse("2026-11-12T08:10:10Z"), "2026-11-12 11:10:10 pibot: emit run_block chat=1 first=\"journalctl with --since DOES contain the Started pibot line\""),
	].join("\n");
	assert.equal(parseJournalStart(jsonl, "pibot.service"), "2026-11-12T07:42:55.000Z");
	assert.equal(parseJournalStart(jsonl, "other.service"), null, "a line belonging to another unit is not an answer either");
});

test("the unit's start instant is read from the epoch systemd records, never from the string it prints", () => {
	const jsonl = [
		entry(Date.parse("2026-11-12T06:00:00Z"), "Starting pibot.service - pi Telegram bot bridge..."),
		entry(Date.parse("2026-11-12T06:00:01Z"), "Started pibot.service - pi Telegram bot bridge."),
		entry(Date.parse("2026-11-12T09:24:49Z"), "Started pibot.service - pi Telegram bot bridge."),
	].join("\n");
	// Reverse-ordered input arriving in any order: the newest start wins, not the first line read.
	assert.equal(parseJournalStart(jsonl), "2026-11-12T09:24:49.000Z");
	assert.equal(parseJournalStart(jsonl.split("\n").reverse().join("\n")), "2026-11-12T09:24:49.000Z");
});

test("a journal that never says the unit was started gives no instant, which is not the same as the instant being old", () => {
	assert.equal(parseJournalStart(""), null);
	assert.equal(parseJournalStart("{ broken json\n" + entry(1, "Starting pibot.service - pi Telegram bot bridge...") + "\n"), null, "a start job is not a started unit");
	assert.equal(parseJournalStart(JSON.stringify({ __REALTIME_TIMESTAMP: "not a number", MESSAGE: "Started pibot.service." })), null);
});

test("the surface row is always written, because installed files are a fact whether or not anything restarted", () => {
	const rows = rowsFor({ commit: "392f765", appliedAt: "2026-11-12T06:24:40.000Z", activeAt: null });
	assert.equal(rows.length, 1);
	assert.equal(rows[0].effect, "new-session");
	assert.equal(rows[0].commit, "392f765");
	assert.match(rows[0].note, /start instant is unknown, so no restart is claimed/);
});

test("a daemon that came up before this deploy is not evidence of a restart, and the row says so instead", () => {
	// The shape `install.sh --check` and a rehearsal produce: the unit is running, and its process predates the
	// files that were just written. Recording it as a restart would date the change to a moment before it existed.
	const rows = rowsFor({ commit: "392f765", appliedAt: "2026-11-12T09:00:00.000Z", activeAt: "2026-11-12T04:59:04.000Z" });
	assert.equal(rows.length, 1, "no restart row out of an old process");
	assert.match(rows[0].note, /came up at 2026-11-12T04:59:04\.000Z, before this deploy began at 2026-11-12T09:00:00\.000Z, so it does not carry it yet/);
});

test("a deploy that ended with the unit coming back writes both rows, and the journal accepts both", () => {
	const applied = "2026-11-12T06:24:40.000Z";
	const active = "2026-11-12T06:24:49.000Z";
	const rows = rowsFor({ commit: "392f765", appliedAt: applied, activeAt: active });
	assert.deepEqual(
		rows.map((r) => r.effect),
		["new-session", "restart"],
	);
	// The rows the deploy proposes are not merely well-shaped: `record` is what writes them, and a row it refuses
	// would be a deploy that fails at the moment of writing - the bug this file replaced was exactly that.
	const path = join(mkdtempSync(join(tmpdir(), "record-deploy-")), "effectiveness.jsonl");
	const written = rows.map((row) => record({ ...row, path }));
	assert.deepEqual(
		written.map((r) => [r.effect, r.live_from]),
		[
			["new-session", applied],
			["restart", active],
		],
		"a restart is live when the unit came up, not when the files were written",
	);
	assert.equal(read(path).length, 2);
});

test("a checkout without a commit says so in the row, rather than leaving a hole where a name should be", () => {
	assert.equal(commitShort("392f765\n"), "392f765");
	assert.equal(commitShort(""), "no-commit");
	assert.equal(commitShort(undefined), "no-commit");
	const rows = rowsFor({ commit: "", appliedAt: "2026-11-12T06:24:40.000Z", activeAt: null });
	assert.match(rows[0].what, /pibot no-commit installed/);
	assert.equal(rows[0].commit, undefined, "the row does not claim a commit the machine does not have");
});

// The deploy of 068ea39 came up at 07:42:55.242Z and its own recorder ran at 07:42:55.315Z, so the restart row
// was refused for being 73 ms older than the record of it - a row saying "the daemon does not carry this deploy"
// about the very restart that installed it. A deploy knows when it began, and that is the instant to compare with.
test("a restart the deploy itself caused is not treated as a process that predates it", () => {
	const deployedSince = "2026-11-12T07:42:35.065Z";
	const activeAt = "2026-11-12T07:42:55.242Z";
	const appliedAt = "2026-11-12T07:42:55.315Z";
	const rows = rowsFor({ commit: "068ea39", appliedAt, activeAt, deployedSince });
	assert.deepEqual(rows.map((r) => r.effect), ["new-session", "restart"], "73 ms of installer's own latency is not evidence of an older process");
	assert.equal(rows[1].restartIso, activeAt);

	const older = rowsFor({ commit: "068ea39", appliedAt, activeAt: "2026-11-11T05:00:00.000Z", deployedSince });
	assert.equal(older.length, 1, "a daemon that came up the day before this deploy began is still refused");
	assert.match(older[0].note, /before this deploy began at 2026-11-12T07:42:35\.065Z/);

	const withoutSince = rowsFor({ commit: "068ea39", appliedAt, activeAt });
	assert.equal(withoutSince.length, 1, "with no start instant given, the conservative reading stands: compared with the moment of writing");
});

test("the tail of the journal is bounded by the deploy, so a unit started eight minutes ago is still found", () => {
	const seen = [];
	const run = (cmd, args) => {
		seen.push([cmd, args.join(" ")]);
		if (cmd === "git") return { status: 0, stdout: "068ea39\n" };
		return {
			status: 0,
			stdout: '{"__REALTIME_TIMESTAMP":"1763041375242000","__STREAM_TIMESTAMP":"1763041375242000","_COMM":"systemd","_SYSTEMD_UNIT":"pibot.service","MESSAGE":"Started pibot.service - pi Telegram bot bridge."}\n',
		};
	};
	const { commit, active } = collect({ repo: "/r", service: "pibot.service", since: "2026-11-12T07:42:35Z", run });
	assert.equal(commit, "068ea39");
	assert.equal(active, "2025-11-13T13:42:55.242Z", "the instant the journal gives, in UTC, down to the millisecond");
	const journal = seen.find(([cmd]) => cmd === "journalctl");
	assert.ok(journal, "the unit's journal is read");
	assert.ok(journal[1].includes("--since 2026-11-12T07:42:35Z"), `the tail is bounded by the deploy, and it was: ${journal[1]}`);
});

// The recorder of moments is only as good as the flags it reads. Measured 2026-11-12: a rehearsal asked for as
// `--dry-run` parsed as a flag named "dry-run", matched nothing in the file, and wrote a row for a deploy that had
// not happened (the journal kept it as E25); the same shape swallowed `--what=`, `--effect=`, `--meaning=`, which
// belong to `effect-journal.mjs record` and not here at all. A silent unread flag in an instrument is the defect,
// not the typo - so an unknown flag now stops the run and names itself.
test("a rehearsal rehearses, and a flag this recorder does not read stops it by name", () => {
	const dir = mkdtempSync(join(tmpdir(), "record-deploy-flags-"));
	const journal = join(dir, "effectiveness.jsonl");
	const script = join(HERE, "record-deploy.mjs");
	const run = (extra) => spawnSync(process.execPath, [script, "--repo", dir, "--service", "no-such-unit.service", "--journal", journal, ...extra], { encoding: "utf8", timeout: 30000 });

	const rehearsal = run(["--dry-run"]);
	assert.match(rehearsal.stdout, /would record/, `a rehearsal says what it would do: ${rehearsal.stdout}`);
	assert.ok(!existsSync(journal), "and a rehearsal writes no row");

	const stranger = run(["--what=some change", "--effect=new-process"]);
	assert.equal(stranger.status, 2, `an unread flag is not swallowed: ${stranger.stdout}${stranger.stderr}`);
	assert.match(stranger.stderr, /--what .*--effect .* not a flag this recorder reads|--what, --effect are not a flag/, stranger.stderr);
	assert.match(stranger.stderr, /--repo, --service, --applied, --journal, --since, --dry, --quiet/, "and the vocabulary is named where the caller reads it");
	assert.ok(!existsSync(journal), "nothing was written by the run that was refused");

	const empty = spawnSync(process.execPath, [script], { encoding: "utf8", timeout: 30000 });
	assert.equal(empty.status, 2, "and being asked for nothing is also refused rather than guessed");
	rmSync(dir, { recursive: true, force: true });
});
