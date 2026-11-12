// The reading a woken agent makes first: what landed, what is open, what became live, which session is newest -
// over fixtures, so no live run is needed and nothing on this machine is read by these tests.
//   node --test tools/measure/where-i-stood.test.mjs

import test from "node:test";
import assert from "node:assert/strict";
import { mkdtempSync, mkdirSync, writeFileSync, rmSync, readFileSync } from "node:fs";
import { spawnSync } from "node:child_process";
import { tmpdir } from "node:os";
import { join } from "node:path";

const SCRIPT = join(new URL(".", import.meta.url).pathname, "where-i-stood.mjs");
const MARKER = "MARKER-NEVER-PRINTED-6f19";

function tree(files) {
	const root = mkdtempSync(join(tmpdir(), "stood-"));
	for (const [path, text] of Object.entries(files)) {
		const dir = join(root, path.split("/").slice(0, -1).join("/"));
		mkdirSync(dir, { recursive: true });
		writeFileSync(join(root, path), text);
	}
	return root;
}

function reading(root, extra = {}) {
	const args = [`--root=${root}`, `--journal-dir=${extra.journal ?? join(root, "none")}`, `--sessions=${extra.sessions ?? join(root, "none")}`];
	for (const more of extra.args || []) args.push(more);
	const r = spawnSync(process.execPath, [SCRIPT, ...args], { encoding: "utf8" });
	return { out: r.stdout + r.stderr, status: r.status };
}

const CHANGES = {
	"openspec/changes/unfinished/tasks.md": "# Tasks\n\n- [ ] 1.1 The reading.\n- [ ] 1.2 The rule.\n",
	"openspec/changes/finished/tasks.md": "# Tasks\n\n- [x] 1.1 Already closed.\n- [x] 1.2 Also closed.\n",
	"openspec/changes/no-tasks/readme.md": "a change directory with no tasks.md\n",
	"openspec/changes/archive/2026-01-01-old/tasks.md": "- [ ] 9.9 archived, must not be counted\n",
};

test("1.1 the open rows are counted from the files, and nothing else pretends to count them", () => {
	const root = tree(CHANGES);
	const { out, status } = reading(root);
	assert.equal(status, 0, out);
	assert.match(out, /unfinished: 2 open row\(s\) - 1\.1, 1\.2/, "the numbers the fixture holds, with the row numbers");
	assert.match(out, /finished: every row closed/, "an all-ticked change is not given a reassuring number");
	assert.match(out, /no-tasks: tasks\.md no tasks\.md there - not counted, not called finished/);
	assert.ok(!out.includes("9.9") && !out.includes("2026-01-01-old"), `an archived change is not active work: ${out}`);

	// The counting is the guard's, not a second copy: the source says whose arithmetic it reads, and holds none.
	const source = readFileSync(SCRIPT, "utf8");
	assert.match(source, /from "\.\.\/agent-extensions\/finish-guard-core\.js"/, "the reading imports the guard's counting");
	assert.match(source, /core\.openRowsOf/, "and calls it");
	const code = source.replace(/^\t*\/\/.*$/gm, "");
	assert.ok(!/\\\[\\s\\?\]/.test(code), "a second checkbox arithmetic in this file would be a second truth");
	rmSync(root, { recursive: true, force: true });
});

test("1.2 the repository's account: the last commits, and whether anything stands changed", () => {
	const root = tree({ "a.txt": "one\n" });
	const env = { ...process.env, GIT_AUTHOR_NAME: "t", GIT_AUTHOR_EMAIL: "t@t", GIT_COMMITTER_NAME: "t", GIT_COMMITTER_EMAIL: "t@t", GIT_CONFIG_GLOBAL: "/dev/null", GIT_CONFIG_SYSTEM: "/dev/null" };
	const git = (args) => spawnSync("git", ["-C", root, ...args], { encoding: "utf8", env });
	assert.equal(git(["init", "-q"]).status, 0);
	git(["add", "-A"]);
	assert.equal(git(["commit", "-q", "-m", "первый шаг: подложил файл"]).status, 0);
	writeFileSync(join(root, "a.txt"), "two\n");
	git(["add", "-A"]);
	assert.equal(git(["commit", "-q", "-m", "второй шаг: поправил"]).status, 0);
	writeFileSync(join(root, "a.txt"), "wip\n");
	writeFileSync(join(root, "b.txt"), "new\n");

	const dirty = reading(root);
	assert.match(dirty.out, /второй шаг: поправил/, "the last commit, subject and all");
	assert.match(dirty.out, /первый шаг: подложил файл/, "and the one before it");
	assert.match(dirty.out, /after the last commit: 2 file\(s\) stand changed/, "a reboot lands mid-edit more often than the log suggests");

	git(["add", "-A"]);
	git(["commit", "-q", "-m", "третий шаг: записал"]);
	assert.match(reading(root).out, /after the last commit: the tree is clean/);

	const nowhere = mkdtempSync(join(tmpdir(), "nogit-"));
	const no = reading(nowhere, { journal: join(root, "none") });
	assert.equal(no.status, 0, "a directory that is not a repository is a sentence, not a failure");
	assert.match(no.out, /not a repository/);
	rmSync(root, { recursive: true, force: true });
	rmSync(nowhere, { recursive: true, force: true });
});

test("1.3 the effect book and the settle account, last rows only, and a bad line counted rather than obeyed", () => {
	const effect = JSON.stringify({ id: "E22", effect: "new-session", what: "охрана границы", meaning: "живёт с момента, когда новый процесс pi загрузил surface", live_from: "2026-11-12T11:33:50.101Z" });
	const ask = JSON.stringify({ at: "2026-11-12T11:36:13.804Z", asked: true, reasons: ["open-rows:check-the-run-before-it-settles"], changes: ["c"], open_rows: 3, unread: [], outcome: "completed" });
	const root = tree({
		".pibot/journal/effectiveness.jsonl": `${JSON.stringify({ id: "E21", effect: "restart", what: "первая запись", live_from: "2026-11-12T09:00:00.000Z" })}\n${effect}\n`,
		".pibot/journal/settles.jsonl": `${ask}\n{not json at all}\n`,
	});
	const { out, status } = reading(root, { journal: join(root, ".pibot/journal") });
	assert.equal(status, 0, out);
	assert.match(out, /E22 \[new-session\] охрана границы - живёт с момента, когда новый процесс pi загрузил surface \(live from 2026-11-12T11:33:50\.101Z\)/, "the last deploy, with its effect and its meaning");
	assert.ok(!out.includes("E21 "), "the book's older rows are not the reading's subject");
	assert.match(out, /asked for a continuation \(open-rows:check-the-run-before-it-settles; 3 open row\(s\); completed\)/);
	assert.match(out, /1 line\(s\) of it were not read as JSON/, "a malformed trailing line is counted, and does not stop the reading");

	const empty = tree({ "x.txt": "x\n" });
	const none = reading(empty);
	assert.equal(none.status, 0, "journals that are not there yet are a cold machine, not a broken one");
	assert.match(none.out, /the effect book .* is not there - no deploy recorded on this machine/);
	assert.match(none.out, /the account .* is not there - the guard has seen no settle yet/);
	rmSync(root, { recursive: true, force: true });
	rmSync(empty, { recursive: true, force: true });
});

test("1.4 the turns stay behind the harness's door: the session is named, never read", () => {
	const sessions = mkdtempSync(join(tmpdir(), "sessions-"));
	mkdirSync(join(sessions, "proj"), { recursive: true });
	writeFileSync(join(sessions, "proj", "2026-11-11T10-00-00-000Z_old.jsonl"), `${JSON.stringify({ message: { content: `${MARKER} old turns` } })}\n`);
	writeFileSync(join(sessions, "proj", "2026-11-12T10-00-00-000Z_new.jsonl"), `${JSON.stringify({ message: { content: `${MARKER} newest turns` } })}\n`);
	const root = tree({ "x.txt": "x\n" });
	const { out, status } = reading(root, { sessions: sessions });
	assert.equal(status, 0, out);
	assert.match(out, /newest transcript: 2026-11-12T10-00-00-000Z_new\.jsonl - \d+ KB, 2 on this machine/, "named and sized, so a woken agent knows which run he is in");
	assert.match(out, /vcc_recall mode='touched'/, "and pointed at the door that can read them, compacted ones included");
	assert.ok(!out.includes(MARKER), `the transcript's text must never reach this output: ${out}`);

	const noSessions = reading(root, { sessions: join(root, "nowhere") });
	assert.equal(noSessions.status, 0);
	assert.match(noSessions.out, /no session directory at/);
	rmSync(root, { recursive: true, force: true });
	rmSync(sessions, { recursive: true, force: true });
});

test("1.5 the reading survives a reader who leaves the pipe half-read", () => {
	const root = tree(CHANGES);
	const errFile = join(root, "stderr.txt");
	// The crash this row closes was found by hand, piping the real output through head - the reading must
	// answer the ones still listening and say nothing to the ones who left.
	const sh = spawnSync("sh", ["-c", `node "${SCRIPT}" --root="${root}" --journal-dir="${join(root, "none")}" --sessions="${join(root, "none")}" 2>"${errFile}" | head -2`], { encoding: "utf8" });
	assert.match(sh.stdout, /where I stood/);
	const err = readFileSync(errFile, "utf8");
	assert.ok(!/EPIPE/.test(err), `stderr carries EPIPE: ${err}`);
	assert.ok(!/Unhandled/.test(err), `an unhandled error escaped: ${err}`);
	rmSync(root, { recursive: true, force: true });
});

test("a flag this reading does not take is refused by name, and --help answers instead of guessing", () => {
	const root = tree({ "x.txt": "x\n" });
	const bad = spawnSync(process.execPath, [SCRIPT, "--wat"], { encoding: "utf8" });
	assert.equal(bad.status, 2, bad.stdout + bad.stderr);
	assert.match(bad.stdout + bad.stderr, /an argument this reading does not take: --wat/);
	const help = spawnSync(process.execPath, [SCRIPT, "--help"], { encoding: "utf8" });
	assert.equal(help.status, 0);
	assert.match(help.stdout, /usage: node tools\/measure\/where-i-stood\.mjs/);
	rmSync(root, { recursive: true, force: true });
});
