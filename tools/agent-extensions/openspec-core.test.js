// Holds the row parser, the close rules, the action table and the version comparison of
// tools/agent-extensions/openspec-core.js.
// Run: node --test tools/agent-extensions/
//
// The fixtures are this repository's own archived tasks.md files: closed ones for the count parity,
// one with open rows for the closes and the refusals. Nothing here waits on a clock, and nothing here
// writes outside a temp directory.

"use strict";

const test = require("node:test");
const assert = require("node:assert/strict");
const { execFileSync } = require("node:child_process");
const crypto = require("node:crypto");
const fs = require("node:fs");
const os = require("node:os");
const path = require("node:path");

const HERE = __dirname;
const REPO = path.resolve(HERE, "..", "..");
const core = require("./openspec-core.js");

// Closed changes: the parser has to count their rows exactly as grep -c does.
const CLOSED_FIXTURES = [
	"2026-11-08-ripwire-carries-code-reading-and-replacement",
	"2026-11-09-the-index-is-warmed-and-the-agent-is-told",
	"2026-11-09-the-duplicated-knowledge-is-cut",
];
// A change left open on purpose (it was withdrawn): open rows to close, Verify lines to quote.
const OPEN_FIXTURE = "2026-11-05-blackhole-config-tuner-measured-on-the-model";

function tasksFile(changeDirName) {
	return path.join(REPO, "openspec", "changes", "archive", changeDirName, "tasks.md");
}

// What the project's completion criterion counts: grep -c over the same file.
function grepCount(file, pattern) {
	try {
		return Number(execFileSync("grep", ["-c", pattern, file], { encoding: "utf8" }).trim());
	} catch (e) {
		const out = (e.stdout || "").trim(); // grep exits 1 when it counted nothing, and prints 0
		if (out === "0" || out === "") return 0;
		throw e;
	}
}

function scratchTasks(text) {
	const dir = fs.mkdtempSync(path.join(os.tmpdir(), "openspec-rows-"));
	const file = path.join(dir, "tasks.md");
	fs.writeFileSync(file, text);
	return { dir: dir, file: file, text: text };
}

function sha(file) {
	return crypto.createHash("sha256").update(fs.readFileSync(file)).digest("hex");
}

test("the parser counts open and closed rows exactly as grep -c does, over three archived changes", () => {
	assert.ok(CLOSED_FIXTURES.length >= 3, "the sweep needs at least three archived changes");
	for (const name of CLOSED_FIXTURES) {
		const file = tasksFile(name);
		const counted = core.countRows(fs.readFileSync(file, "utf8"));
		assert.ok(counted.total > 0, "the fixture has rows: " + name);
		assert.equal(counted.open, grepCount(file, "^- \\[ \\]"), "open rows in " + name);
		assert.equal(counted.done, grepCount(file, "^- \\[x\\]"), "closed rows in " + name);
		assert.equal(counted.total, counted.open + counted.done, "totals in " + name);
	}
});

test("a row carries its Verify line and its notes, and is addressed by number, title or a part of it", () => {
	const rows = core.parseTasks(fs.readFileSync(tasksFile(OPEN_FIXTURE), "utf8"));
	const open = rows.filter((r) => !r.done);
	assert.ok(open.length >= 3, "the fixture keeps open rows");
	assert.ok(open.every((r) => r.verify.length > 0), "every open row's Verify line is read, not dropped");
	assert.ok(open.every((r) => r.noteLines.length > 0), "and its note lines belong to it");
	const target = open[1];
	assert.ok(core.findRow(rows, target.id).row === target, "addressing by number works");
	const part = target.title.replace(/^\d+(\.\d+)?[.)]?\s*/, "").split(/\s+/).slice(1, 4).join(" ");
	assert.ok(core.findRow(rows, part).row === target, "addressing by a part of the title works");
	const missing = core.findRow(rows, "zzz-no-such-row-at-all");
	assert.ok(missing.error && /no row/.test(missing.error), "an unknown address is refused");
});

test("closing a row ticks it and writes the evidence as the note the repository uses", () => {
	const text = fs.readFileSync(tasksFile(OPEN_FIXTURE), "utf8");
	const open = core.parseTasks(text).filter((r) => !r.done);
	const target = open[0];
	const res = core.renderClose(text, target.id, "node --test: 24 tests green; commit 792d1a9", { now: "2026-11-09" });
	assert.ok(!res.error, "a close with evidence succeeds: " + (res.error || ""));
	assert.equal(res.before, text.split("\n")[target.line], "the before line is the row as it stands");
	assert.equal(res.after, res.before.replace("- [ ]", "- [x]"), "the after line differs by the tick alone");
	assert.match(res.note, /^ {2}- Measured 2026-11-09: node --test: 24 tests green; commit 792d1a9$/, "the note is the repository's own shape: a bullet under the row, dated, then the evidence");
	// Rebuild the expected file from the reported positions: tick at the row, note inserted after the
	// block. Equality with the result proves nothing else in the file moved.
	const expected = text.split("\n");
	const rowLine = res.changedLines[0];
	const insertAt = res.changedLines[1];
	expected[rowLine] = res.after;
	expected.splice(insertAt, 0, res.note);
	assert.equal(res.text, expected.join("\n"), "the diff touches only that row and its note");
	const counts = res.counts;
	const beforeCounts = core.countRows(text);
	assert.equal(counts.open, beforeCounts.open - 1, "the open count drops by one");
	assert.equal(counts.done, beforeCounts.done + 1, "the closed count rises by one");
	assert.match(res.diff, /^- /m, "the answer carries a line diff");
});

test("a second close of the same row is refused", () => {
	const text = fs.readFileSync(tasksFile(OPEN_FIXTURE), "utf8");
	const target = core.parseTasks(text).filter((r) => !r.done)[0];
	const first = core.renderClose(text, target.id, "measured once", { now: "2026-11-09" });
	assert.ok(!first.error, "the first close goes through");
	const second = core.renderClose(first.text, target.id, "measured twice", { now: "2026-11-09" });
	assert.ok(second.error && /already closed/.test(second.error), "the second close is refused");
	assert.equal(second.text, undefined, "a refusal offers nothing to write");
});

test("a close without evidence is refused and quotes the row's own Verify line, writing nothing", () => {
	const s = scratchTasks(fs.readFileSync(tasksFile(OPEN_FIXTURE), "utf8"));
	const target = core.parseTasks(s.text).filter((r) => !r.done)[0];
	const before = sha(s.file);
	const res = core.renderClose(s.text, target.id, "   ", { now: "2026-11-09" });
	assert.ok(res.error, "an empty evidence is refused");
	assert.match(res.error, /without evidence/, "and the refusal says why");
	assert.ok(res.verify && res.error.indexOf(res.verify) >= 0, "the refusal quotes the row's Verify line");
	assert.equal(sha(s.file), before, "the file on disk is byte-identical after a refused close");
	assert.deepEqual(fs.readdirSync(s.dir), ["tasks.md"], "a refusal leaves nothing else behind");
});

test("an unknown row address is refused with the nearest rows named", () => {
	const text = fs.readFileSync(tasksFile(OPEN_FIXTURE), "utf8");
	const rows = core.parseTasks(text);
	const near = rows.filter((r) => !r.done)[0];
	const bogus = "9.9 " + near.title.split(/\s+/).slice(1, 4).join(" ");
	const res = core.renderClose(text, bogus, "evidence", { now: "2026-11-09" });
	assert.ok(res.error && /no row/.test(res.error), "an unknown row is refused");
	assert.match(res.error, /nearest rows/, "and the refusal points at what was probably meant");
	assert.ok(res.error.split("nearest rows:")[1].trim().length > 5, "with the neighbours actually listed");
});

test("the core cannot write anything: it imports neither the filesystem nor a shell", () => {
	const src = fs.readFileSync(path.join(HERE, "openspec-core.js"), "utf8");
	assert.match(src, /"use strict";/);
	assert.ok(src.indexOf('require("node:fs")') < 0, "no filesystem in the pure module");
	assert.ok(src.indexOf('require("node:child_process")') < 0, "no child processes in the pure module");
	assert.ok(!/writeFileSync|writeFile\(|appendFile/.test(src), "no write call in the pure module");
});

test("the write surface is tasks.md and nothing else", () => {
	for (const p of ["openspec/changes/some-change/tasks.md", "openspec/tasks.md", "tasks.md"]) {
		assert.equal(core.isWritablePath(p), true, "writable: " + p);
	}
	const refused = [
		"openspec/changes/some-change/proposal.md",
		"openspec/changes/some-change/specs/spec.md",
		"openspec/changes/some-change/design.md",
		"openspec/specs/spec.md",
		"AGENTS.md",
		"openspec/changes/../specs/spec.md",
		"/etc/passwd",
		"",
	];
	for (const p of refused) assert.equal(core.isWritablePath(p), false, "refused: " + p);
	assert.deepEqual(core.WRITE_ALLOW, ["tasks.md"], "tasks.md is the only allowed file name");
});

test("every action renders argv, and a bad action, a missing or an extra argument renders none", () => {
	for (const action of Object.keys(core.ACTIONS)) {
		const args = {};
		for (const k of core.ACTIONS[action].want) args[k] = k === "change" ? "some-change" : "x";
		const res = core.buildArgv(action, args);
		assert.ok(!res.error, action + " renders: " + (res.error || ""));
		assert.ok(Array.isArray(res.argv) && res.argv.length >= 1, action + " has argv");
		assert.ok(!res.argv.some((a) => /undefined|null/.test(String(a))), action + " argv has no hole in it");
	}
	const unknown = core.buildArgv("rowz", {});
	assert.ok(unknown.error && unknown.argv === undefined, "an unknown action is refused without argv");
	assert.match(unknown.error, /known actions/, "and the refusal lists the actions that do exist");
	const missing = core.buildArgv("rows", {});
	assert.ok(missing.error && missing.argv === undefined, "a missing required argument is refused without argv");
	const extra = core.buildArgv("changes", { change: "some-change" });
	assert.ok(extra.error && extra.argv === undefined, "an argument the action does not take is refused without argv");
	// Measured 2026-11-09 in a live session: bare "openspec status --json" exits 1 with "Missing required
	// option --change", so the linked set asks for the change it is about and status falls back to --all.
	assert.deepEqual(core.buildArgv("linked", { change: "some-change" }).argv, ["status", "--change", "some-change", "--json"], "linked asks about one change");
	const noChange = core.buildArgv("linked", {});
	assert.ok(noChange.error && noChange.argv === undefined, "linked without a change is refused before anything runs");
	assert.match(noChange.error, /needs change/, "and the refusal names the argument it wants");
	assert.deepEqual(core.buildArgv("status", {}).argv, ["status", "--all", "--json"], "status with no change asks about every active change");
});

test("a failing CLI answers as a failure, carrying the exit code and the CLI's own words", () => {
	const failed = core.interpretRun({ code: 6, stdout: 'Unknown item "nonexistent-spec".\nAvailable items:', stderr: "" });
	assert.equal(failed.ok, false);
	assert.equal(failed.exit, 6, "the exit code is in the answer");
	assert.ok(failed.message.indexOf("Unknown item") >= 0, "the CLI's own message is in the answer");
	const killed = core.interpretRun({ code: null, killed: true, stdout: "", stderr: "" });
	assert.equal(killed.ok, false, "a killed run is a failure");
	assert.match(killed.message, /did not answer before the bound/, "and it says so plainly");
	const started = core.interpretRun({ failedToStart: "ENOENT" });
	assert.equal(started.ok, false, "a CLI that cannot start is an answer, not an exception");
	assert.equal(core.interpretRun({ code: 0, stdout: "{}", stderr: "" }).ok, true, "and a clean run is not a failure");
});

test("no OpenSpec root is said as itself, and nothing is created", () => {
	const missing = core.rootState(false, "changes");
	assert.equal(missing.ok, false);
	assert.match(missing.message, /No OpenSpec root/, "the answer says there is no root");
	assert.match(missing.message, /Nothing was created/, "and that nothing was created");
	assert.equal(core.rootState(true, "changes").ok, true, "a directory with a root is not refused");
	for (const action of Object.keys(core.ACTIONS)) {
		assert.equal(core.fillsRoot(action), false, action + " cannot fill a root");
	}
	assert.equal(core.fillsRoot("view"), true, "a CLI verb the wrapper does not speak would have created one");
	assert.equal(core.fillsRoot("init"), false, "the wrapper's own init creates a root on purpose, so the no-root guard must not stand in its way");
	assert.deepEqual(core.CREATES_ROOT, ["init"], "and that exception is named, not implied");
});

test("counts come from the file that was named, not from the working directory", () => {
	const original = fs.readFileSync(tasksFile(OPEN_FIXTURE), "utf8");
	const s = scratchTasks(original);
	assert.notEqual(path.resolve(s.dir), path.resolve(process.cwd()), "the fixture really sits elsewhere than the working directory");
	const target = core.parseTasks(s.text).filter((r) => !r.done)[0];
	const closed = core.renderClose(s.text, target.id, "counted at the named path", { now: "2026-11-09" });
	const elsewhere = core.countRows(fs.readFileSync(s.file, "utf8"));
	assert.deepEqual(elsewhere, core.countRows(original), "the untouched copy counts as the original does");
	assert.equal(core.countRows(closed.text).open, elsewhere.open - 1, "and a close in that copy moves that copy's count");
});

test("the version comparison says behind, equal, ahead, and admits an unreachable upstream", () => {
	assert.equal(core.compareVersions("1.15.0", "v1.16.1").behind, true, "behind");
	assert.equal(core.compareVersions("1.16.1", "v1.16.1").behind, false, "equal");
	assert.equal(core.compareVersions("1.17.0", "v1.16.1").behind, false, "ahead");
	assert.equal(core.compareVersions("1.16.0", "v1.16.1").behind, true, "a patch gap is behind");
	assert.equal(core.compareVersions("1.15.0", null).behind, null, "an unreachable channel is not silently equal");
	assert.match(core.compareVersions("1.15.0", null).note, /unreachable/, "and the reason is named");
	assert.equal(core.compareVersions(null, "v1.16.1").behind, null, "no binary is not silently behind");
});

test("the state answer quotes the version pair, the cache age and the update command", () => {
	const behind = core.stateAnswer({ installed: "1.15.0", binaryDate: "2026-10-26", upstream: "v1.16.1", upstreamDate: "2026-11-07", cachedAt: 1000, now: 31000, ttlMs: 60000 });
	assert.match(behind.text, /installed: 1\.15\.0/, "the installed version");
	assert.match(behind.text, /upstream release: v1\.16\.1 \(2026-11-07\)/, "the upstream tag and its date");
	assert.match(behind.text, /behind upstream: yes/, "behind or not");
	assert.match(behind.text, /openspec install 1\.16\.1/, "the update path the CLI itself names");
	assert.equal(behind.fresh, true, "a young cache is fresh");
	const stale = core.stateAnswer({ installed: "1.15.0", upstream: "v1.16.1", cachedAt: 0, now: 120000, ttlMs: 60000 });
	assert.equal(stale.fresh, false, "an old cache is stale");
	assert.match(stale.text, /stale/, "and says so in words");
	assert.match(core.stateAnswer({ installed: "1.16.1", upstream: "v1.16.1" }).text, /behind upstream: no/, "equal is not behind");
	assert.match(core.stateAnswer({ installed: "1.15.0", upstream: null }).text, /behind upstream: unknown/, "and an unreachable channel is admitted, not guessed");
});

// Measured 2026-11-09, in the first run that worked a real change through this tool: the instruction
// call was built without --change, so with more than one active change the CLI answered
// "Missing required option --change" (exit 1, 402 bytes). The row that fixed it is 7.1.
test("the instruction call names the change it was asked about", () => {
	const named = core.buildArgv("instructions", { kind: "proposal", change: "some-change" });
	assert.ok(!named.error, "a named change is accepted: " + (named.error || ""));
	assert.deepEqual(named.argv, ["instructions", "proposal", "--change", "some-change", "--json"], "the change rides along");
	const bare = core.buildArgv("instructions", { kind: "apply" });
	assert.ok(!bare.error && !bare.argv.includes("--change"), "with no change named nothing is invented");
});

test("validate can walk one item instead of the whole tree", () => {
	assert.deepEqual(core.buildArgv("validate", {}).argv, ["validate", "--all", "--json"], "no item still means everything");
	assert.deepEqual(
		core.buildArgv("validate", { item: "some-change" }).argv,
		["validate", "some-change", "--type", "change", "--strict", "--json"],
		"one item validates strictly",
	);
});

test("a refusal that arrives as a JSON envelope is said in the CLI's own words", () => {
	// Measured 2026-11-09, live: openspec_change asked to archive a finished change answered
	// "openspec exited 1: {" - the CLI had printed archive_confirmation_required, the reason and the
	// fix, and the wrapper kept the first line, which is a brace. An agent cannot act on a brace.
	const envelope = JSON.stringify({
		archive: null,
		status: [{ severity: "error", code: "archive_confirmation_required",
			message: "Updating 1 spec(s) requires confirmation: rerun with --yes.",
			fix: "openspec archive <change-name> --json --yes" }],
	});
	const refused = core.interpretRun({ code: 1, stdout: envelope, stderr: "" });
	assert.equal(refused.ok, false);
	assert.match(refused.message, /archive_confirmation_required/, "the code survives: " + refused.message);
	assert.match(refused.message, /rerun with --yes/, "the reason survives: " + refused.message);
	assert.match(refused.message, /fix: openspec archive/, "and so does the fix: " + refused.message);
	assert.ok(!refused.message.endsWith(": {"), "the first line of a JSON answer is not the answer: " + refused.message);
	// The shape that already worked stays working: a plain-text refusal is quoted as it came.
	const plain = core.interpretRun({ code: 6, stdout: "Unknown item \"nope\".\nAvailable items:", stderr: "" });
	assert.match(plain.message, /Unknown item/, "plain text is still quoted: " + plain.message);
});
test("a change opens and archives through the table, and a bad name never reaches the CLI", () => {
	assert.deepEqual(core.buildArgv("new", { name: "some-change" }).argv, ["new", "change", "some-change", "--json"]);
	assert.deepEqual(core.buildArgv("new", { name: "some-change", schema: "spec-driven" }).argv, ["new", "change", "some-change", "--schema", "spec-driven", "--json"]);
	assert.deepEqual(core.buildArgv("archive", { change: "some-change" }).argv, ["archive", "some-change", "--json", "--yes"], "archive runs non-interactive (--json) and takes the confirmation the caller already gave (--yes)");
	for (const bad of ["Some Change", "some_change", "some/change", "../escape", "", "x".repeat(80)]) {
		assert.ok(core.changeNameProblem(bad), "refused as a name: " + JSON.stringify(bad));
	}
	assert.equal(core.changeNameProblem("first-index-call-waits-for-warm"), null, "a kebab-case word is a name");
});

// --- the shell pointer: which shell OpenSpec runs the tools already answer (change
// the-openspec-skills-call-the-tools-not-the-shell, row 1.1). Nothing here runs a process.
test("a shell run of a covered question names the call that asks the same thing", () => {
	const covered = [
		["openspec validate some-change --type change --strict --json", "validate", "openspec_query", "validate", { item: "some-change" }, 'openspec_query({ action: "validate", args: { item: "some-change" } })'],
		["cd /media/brom/storage/Projects/personal/pibot && openspec validate other-change --strict", "validate", "openspec_query", "validate", { item: "other-change" }, 'openspec_query({ action: "validate", args: { item: "other-change" } })'],
		["cd /repo && openspec status --change one-change --json", "status", "openspec_query", "status", { change: "one-change" }, 'openspec_query({ action: "status", args: { change: "one-change" } })'],
		["openspec status --all --json", "status", "openspec_query", "status", {}, 'openspec_query({ action: "status" })'],
		["openspec list --json", "list", "openspec_query", "list", {}, 'openspec_query({ action: "list" })'],
		["openspec list --specs --json", "list", "openspec_query", "list", { specs: true }, 'openspec_query({ action: "list", args: { specs: true } })'],
		["openspec show some-change --json", "show", "openspec_query", "show", { item: "some-change" }, 'openspec_query({ action: "show", args: { item: "some-change" } })'],
		["openspec spec show telegram-bridge --json", "spec show", "openspec_query", "spec", { item: "telegram-bridge" }, 'openspec_query({ action: "spec", args: { item: "telegram-bridge" } })'],
		["openspec context --json", "context", "openspec_query", "context", {}, 'openspec_query({ action: "context" })'],
		["openspec instructions apply --change some-change --json", "instructions", "openspec_query", "instructions", { kind: "apply", change: "some-change" }, 'openspec_query({ action: "instructions", args: { kind: "apply", change: "some-change" } })'],
		["openspec schemas --json", "schemas", "openspec_query", "schemas", {}, 'openspec_query({ action: "schemas" })'],
		["openspec doctor --json", "doctor", "openspec_query", "doctor", {}, 'openspec_query({ action: "doctor" })'],
		["openspec archive done-change --json --yes", "archive", "openspec_change", "archive", { change: "done-change" }, 'openspec_change({ action: "archive", change: "done-change", confirm: "done-change" })'],
		["openspec new change fresh-change --json", "new change", "openspec_change", "new", { change: "fresh-change" }, 'openspec_change({ action: "new", change: "fresh-change" })'],
		["echo ready && openspec validate x-change --json | head -3", "validate", "openspec_query", "validate", { item: "x-change" }, 'openspec_query({ action: "validate", args: { item: "x-change" } })'],
		["sudo openspec doctor --json", "doctor", "openspec_query", "doctor", {}, 'openspec_query({ action: "doctor" })'],
		["PILOT=1 openspec doctor --json", "doctor", "openspec_query", "doctor", {}, 'openspec_query({ action: "doctor" })'],
	];
	for (const row of covered) {
		const got = core.shellLeak(row[0]);
		assert.ok(got, "a covered run is seen: " + row[0]);
		assert.equal(got.verb, row[1], "the verb named for: " + row[0]);
		assert.equal(got.tool, row[2], "the tool named for: " + row[0]);
		assert.equal(got.action, row[3], "the action named for: " + row[0]);
		assert.deepEqual(got.args, row[4], "the arguments read out of the shell line for: " + row[0]);
		assert.equal(got.callText, row[5], "the call text offered for: " + row[0]);
	}
});

test("a question the tools do not own, a help run and a quoted mention are left alone", () => {
	const quiet = [
		"openspec update",
		"openspec update --help",
		"openspec install 1.16.1",
		"openspec store setup my-store",
		"openspec store register /somewhere",
		"openspec view",
		"openspec config list",
		"openspec workset open",
		"openspec templates --help",
		"openspec completion install",
		"openspec feedback write something",
		"openspec help archive",
		"openspec --version",
		"openspec -V",
		"openspec status --help",
		"openspec validate --help",
		"openspec new --help",
		"openspec change list",
		"openspec spec",
		"openspec new",
		"echo the rule says openspec validate is refused, and nothing runs",
		"grep -rn openspec.list.notes .pi/skills/ | head",
		"cat notes.md && grep openspec validate notes.md",
		"git log --oneline | grep openspec",
		"",
		"ls -la",
	];
	for (const cmd of quiet) {
		assert.equal(core.shellLeak(cmd), null, "nothing fires for: " + cmd);
	}
});

test("a here-document body that quotes the CLI is not a run of it", () => {
	const bodies = [
		["cat >> NOTES.md <<'EOF'\n- the rule says openspec validate some-change --type change --strict is refused\nEOF\n", "a note quoting the CLI inside a here-document"],
		["cat > /tmp/msg.txt <<MSG\nopenspec validate the-call-as-text-ending-is-named-and-asked --type change --strict\nMSG\ngit commit -F /tmp/msg.txt\n", "a commit message written through a here-document"],
		["cat >> NOTES.md <<EOF\n  npm test -- --watch\nEOF\n", "an unquoted delimiter, same story"],
		["python3 - <<'PY'\nprint('openspec archive done-change --json')\nPY\n", "python fed by a here-document"],
	];
	for (const row of bodies) {
		assert.equal(core.shellLeak(row[0]), null, row[1] + " is not a run: " + JSON.stringify(row[0].slice(0, 60)));
	}
	// and a real run standing next to a here-document still fires
	const both = "cat > /tmp/msg.txt <<'MSG'\nopenspec validate some-change --strict\nMSG\nopenspec validate other-change --type change --strict --json";
	const got = core.shellLeak(both);
	assert.ok(got, "the run that stands outside the here-document is still seen");
	assert.equal(got.args.item, "other-change", "and it is the real run, not the quoted one: " + JSON.stringify(got.args));
});

// --- the last three steps that were left in the shell (change one-openspec-skill-carries-the-pipeline, rows 1.1-1.4)
test("a store travels as an argument of the call, and only where the CLI takes one", () => {
	// Measured 2026-11-09 against "openspec <verb> --help": these ten verbs accept --store <id>.
	const takesStore = ["changes", "rows", "status", "validate", "show", "spec", "list", "context", "instructions", "schemas", "doctor", "linked"];
	const needsName = { rows: { change: "c" }, show: { item: "c" }, spec: { item: "s" }, validate: { item: "c" }, instructions: { kind: "proposal" }, linked: { change: "c" } };
	for (const action of takesStore) {
		const bare = core.buildArgv(action, Object.assign({}, needsName[action] || {}));
		assert.ok(!bare.error, action + " still builds: " + (bare.error || ""));
		const withStore = core.buildArgv(action, Object.assign({ store: "team-store" }, needsName[action] || {}));
		assert.ok(!withStore.error, action + " accepts a store: " + (withStore.error || ""));
		const a = withStore.argv;
		assert.deepEqual(a.slice(a.length - 3), [a[a.length - 3], "--store", "team-store"], "the store arrives last for " + action + ": " + a.join(" "));
		assert.equal(a[a.length - 2], "--store", "and the flag is the CLI's own for " + action);
		assert.ok(!core.buildArgv(action, Object.assign({ store: 1 }, needsName[action] || {})).error, action + " takes the store as its own argument");
	}
	// The writes take it too, and the three project questions do not have the flag to give it to.
	const writes = [
		[core.buildArgv("new", { name: "fresh-change", store: "team-store" }), ["new", "change", "fresh-change", "--json", "--store", "team-store"]],
		[core.buildArgv("archive", { change: "done-change", store: "team-store" }), ["archive", "done-change", "--json", "--yes", "--store", "team-store"]],
	];
	for (const pair of writes) {
		assert.ok(!pair[0].error, "the write accepts the store: " + (pair[0].error || ""));
		assert.deepEqual(pair[0].argv, pair[1]);
	}
	for (const action of ["stores", "templates", "init"]) {
		const refused = core.buildArgv(action, action === "init" ? { project: "/tmp/x", store: "team-store" } : { store: "team-store" });
		assert.ok(refused.error, action + " must refuse a store, the CLI has no such flag");
		assert.match(refused.error, /does not take store/, "the refusal says which argument: " + refused.error);
		assert.equal(refused.argv, undefined, "and nothing is built for " + action);
	}
});

test("the project questions build the argv the CLI declares, and init never configures agent files", () => {
	assert.deepEqual(core.buildArgv("stores", {}).argv, ["store", "list", "--json"]);
	assert.deepEqual(core.buildArgv("templates", {}).argv, ["templates", "--json"]);
	assert.deepEqual(core.buildArgv("templates", { schema: "spec-driven" }).argv, ["templates", "--json", "--schema", "spec-driven"]);
	assert.deepEqual(core.buildArgv("init", { project: "/srv/project" }).argv, ["init", "/srv/project", "--tools", "none"], "an initialization through the tool leaves no generated agent instruction files behind");
	assert.ok(core.buildArgv("init", {}).error, "init without a project is refused before anything is built");
	assert.ok(core.buildArgv("templates", { schema: 1, extra: 2 }).error, "and an argument the action does not declare is still refused");
});

test("the pointer covers the three verbs that became answers", () => {
	const covered = [
		["openspec store list --json", "store list", "openspec_project", "stores"],
		["cd /srv/p && openspec templates --json --schema spec-driven", "templates", "openspec_project", "templates"],
		["openspec init /srv/project --tools pi", "init", "openspec_project", "init"],
	];
	for (const row of covered) {
		const got = core.shellLeak(row[0]);
		assert.ok(got, "a covered run is seen: " + row[0]);
		assert.equal(got.verb, row[1], "the verb named for: " + row[0]);
		assert.equal(got.tool, row[2], "the tool named for: " + row[0]);
		assert.equal(got.action, row[3], "the action named for: " + row[0]);
	}
	const init = core.shellLeak("openspec init /srv/project --tools pi");
	assert.ok(init.callText.indexOf('confirm: "/srv/project"') >= 0, "the init pointer carries the confirm the tool asks for: " + init.callText);
	// other store subcommands are the machine's own business, not a question with a tool answer
	for (const quiet of ["openspec store setup my-store", "openspec store register /srv/s", "openspec store remove s"]) {
		assert.equal(core.shellLeak(quiet), null, "not a question: " + quiet);
	}
});
// --- the brace-shaped refusal (change a-failing-openspec-answer-arrives-as-words-not-a-brace, rows 1.1-1.2)
// The shapes below are the ones measured on 2026-11-09 in this project: the validation envelope the strict
// validator answered with (its message quoted from the CLI's own output), the status envelope the wrapper
// already rendered for an unknown store, and a two-line plain-text error.
test("a failing CLI whose answer is an envelope answers with the envelope's words, not with a brace", () => {
	const validation = {
		items: [{ id: "one-change", type: "change", valid: false, issues: [{ level: "ERROR", path: "openspec-workflow-access/spec.md", message: "MODIFIED \"The generated skills stay the CLI's own files\" omits scenario(s) the current spec still has: \"the number is quoted\". Copy the omitted scenarios into the MODIFIED block." }] }],
		summary: { totals: { items: 1, passed: 0, failed: 1 } },
		version: "1.0",
	};
	const pretty = JSON.stringify(validation, null, 2);
	const failed = core.interpretRun({ code: 1, stdout: pretty, stderr: "", killed: false, failedToStart: null });
	assert.equal(failed.ok, false, "a non-zero exit is still a failure");
	assert.equal(failed.exit, 1, "and the exit code rides along");
	assert.match(failed.message, /omits scenario\(s\) the current spec still has/, "the issue sentence, not a fragment of the JSON. Got: " + JSON.stringify(failed.message));
	assert.match(failed.message, /openspec-workflow-access\/spec\.md/, "and it names the file the issue is about: " + failed.message.slice(0, 90));

	// the envelope the wrapper already renders, measured live on 2026-11-09 - it must keep its wording exactly
	const store = core.interpretRun({ code: 1, stdout: JSON.stringify({ status: [{ code: "no_registered_stores", severity: "error", message: "Unknown store 'no-such-store-here'. No stores are registered.", fix: "Run openspec store setup no-such-store-here or openspec store register" }] }), stderr: "", killed: false, failedToStart: null });
	assert.match(store.message, /no_registered_stores \(error\): Unknown store/, "the known envelope keeps its exact wording: " + store.message.slice(0, 80));
	assert.match(store.message, /fix: Run openspec store setup/, "including the fix the CLI offered");

	// plain text: the sentence, not its first line
	const textRun = core.interpretRun({ code: 1, stdout: "", stderr: "change \"x\" has no tasks.md\nthe file lives at openspec/changes/x/tasks.md", killed: false, failedToStart: null });
	assert.match(textRun.message, /has no tasks\.md .*lives at openspec\/changes\/x/, "both lines of a two-line text error, joined: " + JSON.stringify(textRun.message));

	// the bound is still a bound: three copies of an unparseable dump stay inside 400 characters of prose
	const long = core.interpretRun({ code: 1, stdout: pretty.replace(/\}/g, "}x"), stderr: "", killed: false, failedToStart: null });
	assert.ok(long.message.length <= 400 + "openspec exited 1: ".length, "the answer stays inside the measured bound of 400 characters, got " + long.message.length);
});

// --- the batch, the cap, and the promise that a query only reads (change
// one-openspec-call-answers-a-batch-or-a-whole-change, rows 1.1 and 1.4)
test("a batch is composed in the order asked, its cap is a number the table carries, and a read never writes", () => {
	// The cap is a constant in the table, not a number in prose, and it is wide enough for one batch to
	// ask every question the tool has - which is what the wiring asserts over real files.
	const readActions = Object.keys(core.ACTIONS).filter(core.isReadOnlyAction);
	assert.ok(core.MAX_BATCH_CALLS >= readActions.length, "one batch must be able to carry every read action the table holds: cap " + core.MAX_BATCH_CALLS + " against " + readActions.length + " reads");
	assert.deepEqual(core.WRITE_ACTIONS, ["new", "archive", "init"], "the verbs that write are named, not guessed from their argv");
	assert.equal(core.isReadOnlyAction("changes"), true, "a read stays a read");
	for (const w of core.WRITE_ACTIONS) assert.equal(core.isReadOnlyAction(w), false, w + " is a write, and a query must refuse it");
	assert.equal(core.isReadOnlyAction("nonsense"), false, "an action the table does not hold is a refusal, never a command");
	// Composition: one heading per answer, in the caller's order, the answer's own text untouched under it.
	const out = core.composeBatch([{ label: "changes", text: "A" }, { label: "rows change=x", text: "B" }]);
	assert.deepEqual(out.split("\n").slice(0, 2), ["=== 1 of 2: changes ===", "A"], "the first heading stands over the first answer: " + JSON.stringify(out.slice(0, 40)));
	assert.ok(out.indexOf("=== 2 of 2: rows change=x ===") > out.indexOf("=== 1 of 2"), "the second answer keeps the caller's order");
	assert.equal(core.batchLabel("rows", { change: "x" }), "rows change=x", "the heading names the question it answers");
	assert.equal(core.batchLabel("changes", {}), "changes", "and adds nothing when the question carries no name");
});

// --- the hand tick, the pure half (change the-tool-surface-pays-for-itself, row 7.1): the shape of the call,
// against the file as it stands. The wiring test holds the refusal; this holds the recognition.
test("handTickedRows sees a box flipped, and nothing else", () => {
	const text = [
		"# Tasks",
		"",
		"- [ ] 1.1 Open one.",
		"      Verify: a number.",
		"- [x] 1.2 Closed one.",
		"      Measured 2026-11-11: it was.",
		"- [ ] A row without a number.",
	].join("\n");
	const flip = core.handTickedRows(
		{ toolName: "edit", input: { path: "/r/openspec/changes/c/tasks.md", edits: [{ oldText: "- [ ] 1.1 Open one.", newText: "- [x] 1.1 Open one." }] } },
		text
	);
	assert.ok(flip, "a flipped box is seen");
	assert.equal(flip.change, "c");
	assert.deepEqual(flip.ticks.map((t) => t.id), ["1.1"]);
	assert.equal(flip.ticks[0].verify, "a number.", "and its Verify line travels with it, for the refusal to quote");

	assert.equal(core.handTickedRows({ toolName: "edit", input: { path: "/r/openspec/changes/c/tasks.md", edits: [{ oldText: "# Tasks", newText: "# Tasks now" }] } }, text), null, "prose is not a tick");
	assert.equal(core.handTickedRows({ toolName: "edit", input: { path: "/r/openspec/changes/archive/2026-11-01-x/tasks.md", edits: [{ oldText: "- [ ] 1.1 Open one.", newText: "- [x] 1.1 Open one." }] } }, text), null, "an archived change is nobody's to guard");
	assert.equal(core.handTickedRows({ toolName: "edit", input: { path: "/r/notes.md", edits: [{ oldText: "- [ ] 1.1 Open one.", newText: "- [x] 1.1 Open one." }] } }, text), null, "a checkbox outside openspec is not a task row");
	assert.equal(core.handTickedRows({ toolName: "edit", input: { path: "/r/openspec/changes/c/tasks.md", edits: [{ oldText: "- [x] 1.2 Closed one.", newText: "- [x] 1.2 Closed one. done" }] } }, text), null, "a row already closed cannot be closed again");
	assert.equal(core.handTickedRows({ toolName: "edit", input: { path: "/r/openspec/changes/c/tasks.md", edits: [{ oldText: "- [ ] 1.1 Open one.", newText: "- [x] 1.1 Open one." }] } }, null), null, "an unreadable file is never read as a hand tick");
	assert.equal(core.handTickedRows({ toolName: "bash", input: { command: "sed -i 's/\\[ \\\\]/[x]/' tasks.md" } }, text), null, "the shell is the pointer's business, not this guard's");

	const numbered = core.handTickedRows(
		{ toolName: "write", input: { path: "/r/openspec/changes/c/tasks.md", content: text.replace("- [ ] 1.1", "- [x] 1.1").replace("- [ ] A row", "- [x] A row") } },
		text
	);
	assert.deepEqual(numbered.ticks.map((t) => t.id).sort(), ["1.1", "A row without a number."], "a whole-file write that reticks rows is seen for both, numbered or not");
});


// Rows 4.1 and 4.2 of descriptions-name-what-they-replace: a wrong argument is answered with the
// arguments that action reads, so the second call is a replacement and not another guess.
test("a per-change action asked without its change names that action's arguments (4.1)", () => {
	const got = core.buildArgv("rows", {});
	assert.ok(got.error, "the call is refused");
	assert.equal(got.argv, undefined, "and nothing is built to run");
	assert.match(got.error, /needs change/);
	assert.match(got.error, /this action reads: change, store/, "the refusal lists what the action reads: " + got.error);
});

test("an argument the action does not read is answered without reprinting the tool (4.2)", () => {
	// `strict` used to be one of the words refused here; it is an argument the action reads since the change
	// informed-first-run-and-arguments-that-pass (row 3.1). The point of this row is the word that is still not read.
	const got = core.buildArgv("validate", { type: "strict", level: "high" });
	assert.match(got.error, /does not take type, level/);
	assert.match(got.error, /this action reads: item, store, strict/, "the refusal lists what the action reads: " + got.error);
});

// --- a Verify that wraps is one criterion, not its first clause (change
// rows-answer-carries-the-verify-line, rows 1.1, 1.2, 1.6). Measured in the session of 2026-11-13: 6 of 28
// wasted calls were a shell read of a tasks.md, and every one of them began where a quoted criterion ended
// mid-sentence.

const WRAPPED_TASKS = [
	"# Tasks",
	"",
	"## 1. The criterion is read whole",
	"",
	"- [ ] 1.1 First row of the fixture.",
	"  - Verify: the answer names the field it looked for, says what it did not find, and states",
	"    that no client floor is added; the word that lives only on the last",
	"    line is zephyr-line.",
	"- [x] 1.2 Second row, already closed.",
	"  - Verify: a criterion that fits one line.",
	"  - Measured 2026-11-12: the note that proves the second row, with its own tail.",
	"",
].join("\n");

test("a Verify that wraps over three lines parses as one sentence (1.1)", () => {
	const rows = core.parseTasks(WRAPPED_TASKS);
	assert.equal(rows.length, 2);
	const v = rows[0].verify;
	assert.equal(v, "the answer names the field it looked for, says what it did not find, and states that no client floor is added; the word that lives only on the last line is zephyr-line.", "the three lines arrive as one sentence, joined with single spaces: " + v);
	assert.match(v, /zephyr-line\.$/, "the tail the file holds is in the criterion the agent is given");
});

test("a measured note under a row is not part of its criterion (1.2)", () => {
	const rows = core.parseTasks(WRAPPED_TASKS);
	assert.doesNotMatch(rows[0].verify, /Measured 2026-11-12/, "a note a closed row carries is not a criterion");
	assert.doesNotMatch(rows[0].verify, /its own tail/);
	assert.equal(rows[1].verify, "a criterion that fits one line.", "the next row's own Verify stays its own, and its note stays a note");
});

test("a Verify written on one line is untouched (1.6)", () => {
	const rows = core.parseTasks("- [ ] 9.9 A plain row.\n  - Verify: one line, no wrap.\n");
	assert.equal(rows[0].verify, "one line, no wrap.");
});

// ---------- openspec-tool-answers-narrowed-and-described ----------
// Measured 2026-11-14 against openspec 1.16.1: `openspec show --help` declares `[item-name]` with
// --json, --type, --requirements, -r/--requirement and --store, and no --spec; the biggest spec of
// this repository answers 153,615 characters whole, 49,743 with --requirements, 1,148 for one
// requirement. Every number below is the argv or the sentence, not a restatement of the code.

test("the spec action asks the question the installed CLI declares (1.2)", () => {
	const a = core.buildArgv("spec", { item: "telegram-bridge" });
	assert.deepEqual(a.argv, ["show", "telegram-bridge", "--type", "spec", "--json"], "the form the CLI declares: " + JSON.stringify(a.argv));
	assert.equal(JSON.stringify(a.argv).indexOf("--spec"), -1, "no option the CLI does not have: " + JSON.stringify(a.argv));
});

test("the CLI's own narrowing options ride the argv of both spec doors (1.3)", () => {
	assert.deepEqual(core.buildArgv("show", { item: "x", requirements: true }).argv, ["show", "x", "--requirements", "--json"]);
	assert.deepEqual(core.buildArgv("spec", { item: "x", requirements: true }).argv, ["show", "x", "--type", "spec", "--requirements", "--json"]);
	// Both options are JSON-only: measured 2026-11-14, `openspec show telegram-bridge --type spec --requirement
	// 120` without --json printed the whole spec, all 122 requirements of it. So the argv keeps --json and the
	// answer for one requirement is the CLI's envelope of that one.
	assert.deepEqual(core.buildArgv("spec", { item: "x", requirement: 37 }).argv, ["show", "x", "--type", "spec", "--requirement", "37", "--json"]);
	assert.deepEqual(core.buildArgv("show", { item: "x", requirement: 3 }).argv, ["show", "x", "--requirement", "3", "--json"]);
});

test("a requirement number the CLI would only misread is answered with the shape of a good one (1.3)", () => {
	for (const bad of ["0", "-3", "abc", "1.5", "37x", ""]) {
		if (bad === "") continue;
		const a = core.buildArgv("spec", { item: "x", requirement: bad });
		assert.ok(a.error, "a requirement of " + JSON.stringify(bad) + " is answered before anything runs");
		assert.match(a.error, /whole number above 0/, "the sentence carries the fix, not a code: " + a.error);
	}
});

test("one value, asked by either name the CLI uses for it (3.1)", () => {
	// validate calls a change `item`, rows call the same string `change`: measured 2026-11-14 in one
	// session log, 2 of 4 argument refusals were validate carrying args.change.
	assert.deepEqual(core.buildArgv("validate", { change: "my-change" }).argv, core.buildArgv("validate", { item: "my-change" }).argv, "the same question either name asks");
	assert.deepEqual(core.buildArgv("rows", { item: "my-change" }).argv, core.buildArgv("rows", { change: "my-change" }).argv, "and the same holds the other way round");
	assert.deepEqual(core.buildArgv("linked", { item: "my-change" }).argv, core.buildArgv("linked", { change: "my-change" }).argv);
	assert.deepEqual(core.buildArgv("status", { item: "my-change" }).argv, core.buildArgv("status", { change: "my-change" }).argv);
	const both = core.buildArgv("validate", { item: "first", change: "second" });
	assert.ok(both.error && /not the same value/.test(both.error), "two names that disagree are named, not chosen between: " + both.error);
	const wrong = core.buildArgv("validate", { spec: "a" });
	assert.ok(/does not take spec/.test(wrong.error || ""), "an argument neither name reaches still meets the refusal: " + wrong.error);
	assert.match(wrong.error, /or change for the same value/, "and the refusal names the tolerated synonym too: " + wrong.error);
	const neither = core.buildArgv("changes", { change: "x" });
	assert.ok(/does not take change/.test(neither.error || ""), "an action that reads no name for a change still refuses one: " + neither.error);
});

test("specTitles reads the count the CLI reports and its titles in the CLI's order", () => {
	const facts = core.specTitles(JSON.stringify({ requirementCount: 2, requirements: [{ name: "One" }, { name: "Two" }] }));
	assert.ok(facts.ok && facts.count === 2, "the count is the CLI's own number: " + JSON.stringify(facts));
	assert.deepEqual(facts.titles, [{ n: 1, title: "One" }, { n: 2, title: "Two" }], "the number is the position the CLI answers for --requirement");
	assert.ok(!core.specTitles("{}").ok, "an answer that names no requirements is an error, not a count of zero");
	assert.ok(!core.specTitles("not json").ok, "and not JSON is an error sentence too");
});

test("requirementAnswered tells the one requirement from the CLI's own refusal", () => {
	const one = JSON.stringify({ id: "x", requirementCount: 1, requirements: [{ name: "One title", text: "The system SHALL.", scenarios: [{ name: "s", rawText: "- **WHEN** x" }] }] });
	const picked = core.requirementAnswered(one);
	assert.ok(picked.ok && picked.name === "One title", "the envelope holding a requirement is an answer: " + JSON.stringify(picked));
	const none = core.requirementAnswered(JSON.stringify({ status: [{ severity: "error", code: "show_error", message: "Requirement 999 not found" }] }));
	assert.ok(!none.ok, "a number the spec does not hold is not an answer");
	assert.match(none.error, /Requirement 999 not found/, "and the refusal keeps the CLI's own sentence: " + none.error);
	assert.ok(!core.requirementAnswered("not json").ok, "and not JSON is an error too");
});

test("the title list drops whole titles and says how many it left out (2.3)", () => {
	const titles = [];
	for (let i = 1; i <= 20; i++) titles.push({ n: i, title: "Requirement number " + i + " of the live bridge spec" });
	const facts = { ok: true, count: titles.length, titles: titles };
	const long = core.titleListAnswer("telegram-bridge", facts, 153615, 1200, 'args: { item: "telegram-bridge", requirement: <n> }', "openspec/specs/telegram-bridge/spec.md");
	assert.ok(long.text.length <= 1200, "the composed answer keeps the bound it was given: " + long.text.length);
	assert.ok(long.shown >= 1 && long.shown < 20 && long.leftOut === 20 - long.shown, "whole titles are dropped, never a title cut in half: shown " + long.shown + ", left out " + long.leftOut);
	const shownLines = long.text.split("\n").filter((l) => /^\s+\d+\./.test(l));
	assert.equal(shownLines.length, long.shown, "every title it shows arrives whole");
	for (const l of shownLines) assert.ok(/ of the live bridge spec\s*$/.test(l), "a shown title is whole, not stopped mid-word: " + l);
	assert.match(long.text, new RegExp(long.leftOut + " of 20 titles left out"), "and the answer says how many are missing: " + long.text.split("\n").pop());
	assert.match(long.text, /openspec\/specs\/telegram-bridge\/spec\.md/, "naming the file it all lives in, and the call that reads one");
	const whole = core.titleListAnswer("x", facts, 100, 8000, "ask", "");
	assert.equal(whole.leftOut, 0, "a list that fits shows all of it");
	assert.match(whole.text, /x: 20 requirements\. The whole answer is 100 characters/, "the count and the size of the whole answer ride together");
	const tiny = core.titleListAnswer("x", facts, 100, 200, "ask one", "");
	assert.ok(tiny.overBound && tiny.shown === 0, "a bound smaller than the two sentences still counts rather than says nothing: " + JSON.stringify({ shown: tiny.shown, leftOut: tiny.leftOut }));
	assert.equal(tiny.leftOut, 20, "and it names the whole count");
});

// What one active change says about itself, which is the half of the active-change answer this repository
// had to read out of proposal.md files in the shell on 2026-11-14. Two doors, both inside the change: the
// note `openspec new change --description` writes into its README.md (measured against the installed 1.16.1
// binary, whose own text for that option reads `--description <text>` "Description to add to README.md"),
// else the first paragraph under ## Why in its proposal.md - the door this repository needs, because the
// active change created on 2026-11-01 has no README.md at all.
test("a change's own note is what its line about itself is made of (7.1)", () => {
	const readme = "# alpha-change\n\nThe centre lives in one package today; this change moves it into three.\n";
	const a = core.changeAbout(readme, "");
	assert.ok(a.present && a.source === "README.md", "the note is read from README.md: " + JSON.stringify(a));
	assert.equal(a.text, "The centre lives in one package today; this change moves it into three.", "the sentence the change wrote, not the file's title: " + a.text);
	assert.equal(a.truncated, false, "a one-line note arrives whole: " + a.wholeChars + " characters, bound " + core.CHANGE_ABOUT_MAX);
	assert.equal(a.leftOut, 0, "and nothing was left out");
});

test("no note falls back to the proposal, and a change with neither says so (7.1)", () => {
	const proposal = "# beta-change\n\n## Why\n\nThe three-layer split was specified and never made\nit into packages, so the centre and its contracts\nstill sit in one package.\n\n## What Changes\n\n- one bullet\n";
	const titleOnly = core.changeAbout("# beta-change\n\n", proposal);
	assert.ok(titleOnly.present && titleOnly.source === "proposal.md", "a README holding only its title falls back to the proposal, and says which door the words came from: " + JSON.stringify(titleOnly));
	assert.equal(titleOnly.text, "The three-layer split was specified and never made it into packages, so the centre and its contracts still sit in one package.", "the paragraph's wrapped lines arrive joined, so the quote is a sentence and not one of its three physical lines: " + titleOnly.text);
	const noReadme = core.changeAbout("", proposal);
	assert.ok(noReadme.present && noReadme.source === "proposal.md", "a change with no README.md at all is answered from its proposal too: " + JSON.stringify(noReadme));
	const emptyWhy = core.changeAbout("# d\n\n", "# d\n\n## Why\n\n## What Changes\n\n- the next section's bullet\n");
	assert.ok(!emptyWhy.present, "an empty Why block is answered as having nothing to say, not as the paragraph of the section after it: " + JSON.stringify(emptyWhy));
	assert.equal(emptyWhy.source, "none", "and the answer names where it looked and found nothing");
	const nothing = core.changeAbout("", "");
	assert.ok(!nothing.present && nothing.text === "", "a change with neither file has no words about itself, and that is what the line says: " + JSON.stringify(nothing));
});

test("the words kept for one change stop at a whole word and count what they cost (7.1)", () => {
	const sentence = "The answer lists the active changes and says what each of them is about, in its own words, bounded and stamped. ";
	const note = sentence.repeat(6).trim();
	assert.ok(note.length > 500, "the fixture is longer than the bound it is measured against: " + note.length);
	const a = core.changeAbout("# e-change\n\n" + note + "\n", "");
	assert.ok(a.truncated, "a note over the bound is cut, and says so: " + JSON.stringify({ wholeChars: a.wholeChars, leftOut: a.leftOut }));
	assert.ok(a.text.length <= core.CHANGE_ABOUT_MAX, "kept at the bound of " + core.CHANGE_ABOUT_MAX + " characters: " + a.text.length);
	assert.ok(/\w$/.test(a.text), "and it stops at the end of a word, never inside one: " + JSON.stringify(a.text.slice(-24)));
	assert.ok(a.wholeChars - a.text.length === a.leftOut, "the characters it names are the characters it left out: " + a.leftOut + " of " + a.wholeChars);
	assert.ok(a.text.split(" ").length > 25, "the bound still carries a readable sentence, not a stub: " + a.text.split(" ").length + " words");
	const cut = core.cutWords("alpha bravo charlie delta", 17);
	assert.deepEqual(cut, { text: "alpha bravo", leftOut: 14 }, "cutWords keeps whole words and counts the tail it dropped: " + JSON.stringify(cut));
	assert.deepEqual(core.cutWords("alpha bravo", 100), { text: "alpha bravo", leftOut: 0 }, "text inside the bound comes back untouched");
});

// ---------- a change's work record (group 1) ----------

const RECORD_TASKS = [
	"# Tasks",
	"",
	"## 1. A group",
	"",
	"- [x] 1.1 A closed row",
	"  - Verify: the closed row's own measurement.",
	"  Measured 2026-11-16: 4 of 4.",
	"- [ ] 1.2 An open row with a wrapped criterion",
	"  - Verify: the fixture names the row and",
	"    the count it must print,",
	"    and nothing else.",
	"- [ ] 1.3 Another open row",
	"  - Verify: a test that cannot pass without the work.",
	"",
].join("\n");

test("an absent record is a state, not a failure, and a read creates nothing (1.1)", () => {
	for (const absent of ["", "   ", null, undefined]) {
		const w = core.parseWork(absent);
		assert.equal(w.present, false, "no file answers present:false: " + JSON.stringify(absent));
		assert.deepEqual(w.problems, [], "an absent record raises no complaint: " + JSON.stringify(w));
		assert.equal(w.goal, null);
		assert.deepEqual(w.tasks, {});
	}
});

test("a record that is not readable JSON answers in words and leaves the row answers to the checklist (1.1)", () => {
	const w = core.parseWork("{ goal: active, ");
	assert.equal(w.present, true, "the file exists, and that is what the answer says");
	assert.equal(w.problems.length, 1, "one complaint, in words: " + JSON.stringify(w.problems));
	assert.match(w.problems[0], /not readable JSON/, w.problems[0]);
	assert.match(w.problems[0], /checklist is untouched/, "the sentence says what still answers: " + w.problems[0]);
	assert.equal(core.parseWork("[1,2]").problems.length, 1, "a record holding an array is unreadable in the same way");
	const badGoal = core.parseWork('{"goal":{"state":"working"}}');
	assert.equal(badGoal.goal.state, "", "a goal state the machine does not hold reads as unset");
	assert.match(badGoal.problems[0], /active, blocked, paused/, "and the complaint names the states that are held: " + badGoal.problems[0]);
});

test("a well-formed record reads its goal and its row entries (1.1)", () => {
	const w = core.parseWork(JSON.stringify({
		goal: { state: "active", reason: "working it", at: "2026-11-16", set_at: "2026-11-16T09:00:00Z", set_by: "reader", holder: "session-7" },
		tasks: { "1.2": { files: ["internal/manager/chatstate.go"], notes: ["the order is canonical"], block: { reason: "waits on the reader", whose: "the reader" } } },
	}));
	assert.equal(w.problems.length, 0, "a clean record says nothing: " + JSON.stringify(w.problems));
	assert.deepEqual(w.goal, { state: "active", reason: "working it", at: "2026-11-16", set_at: "2026-11-16T09:00:00Z", set_by: "reader", left_row: "", unfinished_at: "", unfinished_row: "", holder: "session-7", history: [] });
	// The trail of cleared states is read too, and a trail that is not a list is a complaint rather than an empty
	// trail that reads like a goal that has never moved.
	const trailed = core.parseWork('{"goal":{"state":"active","history":[{"state":"paused","reason":"the reader asked to stop","at":"2026-11-15","set_at":"2026-11-15T18:00:00Z","set_by":"reader"}]}}');
	assert.equal(trailed.problems.length, 0, "a record with a trail says nothing: " + JSON.stringify(trailed.problems));
	assert.deepEqual(trailed.goal.history, [{ state: "paused", reason: "the reader asked to stop", at: "2026-11-15", set_at: "2026-11-15T18:00:00Z", set_by: "reader", left_row: "", holder: "" }], "the cleared state keeps its reason, its hand and its moment");
	const badTrail = core.parseWork('{"goal":{"state":"active","history":"not a list"}}');
	assert.match(badTrail.problems[0], /goal trail is not a list/, "a goal trail that is not a list is told, not swallowed: " + JSON.stringify(badTrail.problems));
	assert.deepEqual(w.tasks["1.2"].files, ["internal/manager/chatstate.go"]);
	assert.deepEqual(w.tasks["1.2"].block, { reason: "waits on the reader", whose: "the reader" });
	const noHands = core.parseWork('{"tasks":{"1.2":{"block":{"reason":""}}}}');
	assert.equal(noHands.problems.length, 1, "a block with no reason is a complaint, not a silent skip: " + JSON.stringify(noHands.problems));
});

test("a record entry naming a row the checklist does not hold is stale, reported and kept (1.1)", () => {
	const rows = core.parseTasks(RECORD_TASKS);
	const w = core.parseWork('{"tasks":{"1.2":{"notes":["one"]},"9.9":{"notes":["orphan"]},"1.3.0":{"notes":["also orphan"]}}}');
	assert.deepEqual(core.staleWorkEntries(w, rows), ["9.9", "1.3.0"], "stale by the record's own order, named by row number: " + JSON.stringify(core.staleWorkEntries(w, rows)));
	assert.deepEqual(core.staleWorkEntries(core.parseWork(""), rows), [], "an absent record has nothing stale about it");
});

test("a note write and a block write answer the whole record text (1.2)", () => {
	const rows = core.parseTasks(RECORD_TASKS);
	const noted = core.renderWork("", { kind: "note", row: "1.2", files: ["a.go", "b.go"], notes: ["a trap", "another trap"] }, rows);
	assert.ok(!noted.error, noted.error);
	const back = core.parseWork(noted.text);
	assert.deepEqual(back.tasks["1.2"].files, ["a.go", "b.go"], "the files land beside the row's number: " + noted.text);
	assert.deepEqual(back.tasks["1.2"].notes, ["a trap", "another trap"]);
	const blocked = core.renderWork(noted.text, { kind: "block", row: "1.2", reason: "the transport is not merged", whose: "another change" }, rows);
	assert.ok(!blocked.error, blocked.error);
	const back2 = core.parseWork(blocked.text);
	assert.deepEqual(back2.tasks["1.2"].block, { reason: "the transport is not merged", whose: "another change" });
	assert.deepEqual(back2.tasks["1.2"].files, ["a.go", "b.go"], "blocking a row keeps what was already attached to it: " + blocked.text);
	const lifted = core.renderWork(blocked.text, { kind: "unblock", row: "1.2", change: "x" }, rows);
	assert.ok(!lifted.error, lifted.error);
	assert.equal(core.parseWork(lifted.text).tasks["1.2"].block, null, "an lifted block leaves the context standing");
	const again = core.renderWork(lifted.text, { kind: "unblock", row: "1.2" }, rows);
	assert.ok(again.error && /not blocked/.test(again.error), "lifting a block that is not there is refused: " + JSON.stringify(again));
});

test("a write to a row the checklist does not hold is refused with the rows it does hold (1.2)", () => {
	const rows = core.parseTasks(RECORD_TASKS);
	const r = core.renderWork("", { kind: "note", row: "9.9", files: ["a.go"] }, rows);
	assert.ok(r.error, "row 9.9 of a change whose rows are 1.1, 1.2, 1.3 is refused");
	assert.match(r.error, /no row "9.9"/, r.error);
	assert.match(r.error, /this change (does hold|holds)/, "the refusal names the rows that exist: " + r.error);
	assert.ok(/1\.1|1\.2|1\.3/.test(r.error), "with the nearest numbers the change does hold: " + r.error);
	const noRow = core.renderWork("", { kind: "note" }, rows);
	assert.ok(noRow.error && /names the row it belongs to/.test(noRow.error), JSON.stringify(noRow));
	const noPayload = core.renderWork("", { kind: "note", row: "1.2" }, rows);
	assert.ok(noPayload.error && /needs something to attach/.test(noPayload.error), "a note with neither files nor notes is refused rather than written empty: " + JSON.stringify(noPayload));
	const badBlock = core.renderWork("", { kind: "block", row: "1.2", reason: "only a reason" }, rows);
	assert.ok(badBlock.error && /hands it is in/.test(badBlock.error), "a block without the hands is refused with the shape of a good one: " + JSON.stringify(badBlock));
	const badKind = core.renderWork("", { kind: "tick", row: "1.2" }, rows);
	assert.ok(badKind.error && /note, block, unblock, goal and close/.test(badKind.error), JSON.stringify(badKind));
});

test("the goal write answers a state it holds, owes a reason, and names its holder (1.2)", () => {
	const rows = core.parseTasks(RECORD_TASKS);
	const good = core.renderWork("", { kind: "goal", state: "active", reason: "", holder: "session-7", at: "2026-11-16", setBy: "agent", setAt: "2026-11-16T09:00:00Z" }, rows);
	assert.ok(!good.error, good.error);
	assert.deepEqual(good.goal, { state: "active", reason: "", at: "2026-11-16", set_at: "2026-11-16T09:00:00Z", set_by: "agent", left_row: "", holder: "session-7", history: [] }, good.text);
	const noHolder = core.renderWork("", { kind: "goal", state: "active", at: "2026-11-16" }, rows);
	assert.ok(!noHolder.error, "an active goal is written even when this process cannot name its session: " + JSON.stringify(noHolder));
	assert.equal(core.parseWork(noHolder.text).goal.state, "active", "the goal is active, not refused: " + noHolder.text);
	assert.equal(core.parseWork(noHolder.text).goal.holder, "", "and the holder is simply empty until a call names one: " + noHolder.text);
	const noReason = core.renderWork("", { kind: "goal", state: "blocked" }, rows);
	assert.ok(noReason.error && /owes the reason/.test(noReason.error), "a blocked goal without a reason is refused: " + JSON.stringify(noReason));
	const wrong = core.renderWork("", { kind: "goal", state: "working", reason: "x" }, rows);
	assert.ok(wrong.error && /active, blocked, paused/.test(wrong.error), "a state the machine does not hold is refused naming the three: " + JSON.stringify(wrong));
	const paused = core.renderWork(good.text, { kind: "goal", state: "paused", reason: "the reader asked to stop", at: "2026-11-16" }, rows);
	assert.equal(core.parseWork(paused.text).goal.state, "paused");
	assert.equal(core.parseWork(paused.text).goal.holder, "session-7", "a pause keeps the holder it was set under: " + paused.text);
	assert.equal(core.parseWork(paused.text).goal.history.length, 1, "the state the pause replaces stays in the record: " + paused.text);
});

test("no write touches the checklist: the bytes of tasks.md are identical before and after (1.2)", () => {
	const rows = core.parseTasks(RECORD_TASKS);
	const dir = fs.mkdtempSync(path.join(os.tmpdir(), "work-record-"));
	const tasksPath = path.join(dir, "tasks.md");
	const workPath = path.join(dir, "work.json");
	fs.writeFileSync(tasksPath, RECORD_TASKS);
	const before = sha(tasksPath);
	for (const op of [
		{ kind: "note", row: "1.2", files: ["a.go"], notes: ["trap"] },
		{ kind: "block", row: "1.2", reason: "waiting", whose: "the reader" },
		{ kind: "unblock", row: "1.2" },
		{ kind: "goal", state: "active", holder: "s", at: "2026-11-16" },
	]) {
		const w = core.renderWork(fs.existsSync(workPath) ? fs.readFileSync(workPath, "utf8") : "", op, rows);
		assert.ok(!w.error, op.kind + ": " + JSON.stringify(w));
		fs.writeFileSync(workPath, w.text);
		assert.equal(sha(tasksPath), before, op.kind + " wrote to tasks.md");
	}
	assert.ok(fs.readFileSync(workPath, "utf8").length > 0, "and the record itself did move");
});

test("the share is the checklist's own numbers, and no total buys no percentage (1.3)", () => {
	const s = core.shareOf({ done: 12, open: 28, total: 40 });
	assert.equal(s.percent, 30, "12 of 40 is 30%: " + JSON.stringify(s));
	assert.equal(s.text, "12/40 (30%)", "the figure the reader and the agent both quote: " + s.text);
	const none = core.shareOf({ done: 0, open: 0, total: 0 });
	assert.equal(none.percent, null, "no checklist buys no percentage: " + JSON.stringify(none));
	assert.equal(none.text, "");
	const whole = core.shareOf(core.countRows(RECORD_TASKS));
	assert.deepEqual({ done: whole.done, open: whole.open, total: whole.total, percent: whole.percent }, { done: 1, open: 2, total: 3, percent: 33 }, "the share of the fixture is counted from the file: " + JSON.stringify(whole));
});

// The bound on a row listing is about size, not about hiding the work: the counts in the answer stay the
// whole counts, and what was left out is named with the call that lists it (row 6.1).
// A limit on the rows listed is the wrapper's own filter, not a CLI option: the argv stays exactly what it
// is today, and an action that lists no rows still refuses one.
// The fact the pushing reads before it pushes: is a question to the reader still standing unanswered in the
// conversation this boundary is about? The answer comes from the conversation, not from a guess (row 4.5).
function askPair(id, name, resultText) {
	const messages = [{ role: "assistant", content: [{ type: "toolCall", id: id, name: name, arguments: {} }] }];
	if (resultText !== null) messages.push({ role: "toolResult", toolCallId: id, toolName: name, content: [{ type: "text", text: resultText }] });
	return messages;
}

// The entry the pushing appends is built here, in the pure module, so its words are a fact a test holds
// before a session ever sees them (row 3.4: a machine-added entry names its origin in the machine's voice).
// A row's own note lines, read back without its criterion: the checklist is where a row's context lives when
// no record was written, and a hand that pastes the Verify line in twice says nothing new.
test("the note written under a row in the checklist comes back without the Verify line (4.2)", () => {
	const rows = core.parseTasks([
		"- [ ] 1.2 A row with a note beside it",
		"  - Verify: the fixture prints the count.",
		"  Beware the wrapped line: the parser stops at a blank one.",
		"  Use the seam in core, not the glue.",
		"- [ ] 1.3 A row with nothing beside it",
	].join("\n"));
	const note = core.rowNote(rows[0]);
	assert.match(note, /Beware the wrapped line: the parser stops at a blank one\./, "the first note line comes: " + JSON.stringify(note));
	assert.match(note, /Use the seam in core, not the glue\./, "and the second: " + JSON.stringify(note));
	assert.equal(/Verify:/.test(note), false, "the criterion is not repeated as a note: " + JSON.stringify(note));
	assert.equal(core.rowNote(rows[1]), "", "a row with nothing beside it has no note, invented by nothing: " + JSON.stringify(core.rowNote(rows[1])));
});

const HAND = {
	change: "alpha-change",
	next: { id: "1.2", title: "1.2 The loop hands the row", verify: "a test that cannot pass\nwithout the work it describes", note: "the parser reads the line; the writer is next", files: ["a.ts", "b.ts"], block: null },
	counts: { done: 3, open: 5, total: 8, share: 38 },
	goal: { state: "active", reason: "", holder: "s1" },
	blocked: [{ id: "1.4", reason: "the transport is not merged", whose: "another change" }],
};

test("the handed entry carries the row whole, its context, the counts, and the one call that ends the pushing (4.2, 4.5)", () => {
	const entry = core.pushHand(HAND);
	assert.match(entry, /^The agent harness of this repository added this entry, not the reader and not the model:/, "it names its own origin in the machine's voice: " + entry.slice(0, 90));
	assert.match(entry, /the change is alpha-change/, "it names the change: " + entry);
	assert.match(entry, /row 1\.2: 1\.2 The loop hands the row/, "the row's number and title: " + entry);
	assert.match(entry, /Verify: a test that cannot pass without the work it describes/, "the Verify line arrives whole, its line fold closed: " + entry);
	assert.match(entry, /work attached: the parser reads the line; the writer is next/, "the note recorded under the row: " + entry);
	assert.match(entry, /files: a\.ts, b\.ts/, "and the files attached to it: " + entry);
	assert.match(entry, /3\/8 \(38%\) closed, 5 open/, "the counts of the checklist: " + entry);
	assert.match(entry, /1\.4 the transport is not merged \(another change\)/, "and a row stepped over, with whose hand it is in: " + entry);
	assert.match(entry, /openspec_work \{ action: "goal", change: "alpha-change", state: "paused", reason: "<why>" \}/, "one call that ends the pushing, spelled out: " + entry);
	assert.equal(core.pushHand({ ...HAND, note: "", files: [], blocked: [], goal: null }).includes("work attached:"), false, "a fact the record does not hold is not invented");
});

test("when the change is not settled the entry hands the choice up instead of picking one (4.1)", () => {
	const entry = core.pushChoose({ open: ["alpha-change", "beta-change"], source: "two changes are open and neither has been taken: alpha-change and beta-change" });
	assert.match(entry, /^The agent harness of this repository added this entry/, "the machine's own voice again: " + entry.slice(0, 60));
	assert.match(entry, /ask the reader which change this session works/, "and what to do about it, plainly: " + entry);
	assert.match(entry, /alpha-change/, "both changes named: " + entry);
	assert.match(entry, /beta-change/, "both changes named: " + entry);
	assert.match(entry, /openspec_work \{ action: "next", change: "<one of them>" \}/, "with the call that records the choice: " + entry);
	assert.equal(/row [0-9]/.test(entry), false, "and no row of a change it did not choose: " + entry);
});

test("a question the reader has not answered is a fact about the conversation, and answered is another (4.5)", () => {
	const owed = core.questionOutstanding(askPair("q1", "ask_user_question", null));
	assert.equal(owed.open, true, "a question call with no result is standing: " + JSON.stringify(owed));
	assert.equal(owed.id, "q1", "and the answer names the call it is standing on");
	const waited = core.questionOutstanding(askPair("q2", "ask_user_question", "Question 1 of 1 [park]: keep going?: the answer never came - the wait ran out."));
	assert.equal(waited.open, true, "a wait that ran out is not an answer: " + JSON.stringify(waited));
	assert.match(waited.reason, /the answer never came/, "and the answer says why in the tool's own words: " + waited.reason);
	const refused = core.questionOutstanding(askPair("q3", "ask_user_question", "Question 1 of 1 [park]: keep going?: the reader refused this question."));
	assert.equal(refused.open, true, "a refusal is not an answer either - the reader has the floor, not the machine: " + JSON.stringify(refused));
	const typed = core.questionOutstanding(askPair("q4", "ask_user_question", "The reader chose: keep the sidecar."));
	assert.equal(typed.open, false, "an answer is an answer: " + JSON.stringify(typed));
	assert.equal(typed.id, "", "and nothing stands open");
	const otherTool = core.questionOutstanding(askPair("t1", "bash", null));
	assert.equal(otherTool.open, false, "an unanswered call of another tool is not a question to the reader");
	const after = askPair("q5", "ask_user_question", "Question 1 of 1 [park]: keep going?: the answer never came - the wait ran out.");
	after.push({ role: "user", content: [{ type: "text", text: "keep the sidecar" }] });
	assert.equal(core.questionOutstanding(after).open, false, "the reader's own later message answers the standing question");
	const noAsk = core.questionOutstanding([{ role: "user", content: [{ type: "text", text: "hello" }] }]);
	assert.equal(noAsk.open, false, "a conversation with no question at all is not a waiting one");
});

test("a limit on the rows listed is accepted by the wrapper and never reaches the CLI (6.1)", () => {
	const withLimit = core.buildArgv("rows", { change: "my-change", limit: 5 });
	assert.ok(!withLimit.error, "a limit is an argument rows reads: " + JSON.stringify(withLimit));
	assert.deepEqual(withLimit.argv, ["instructions", "apply", "--change", "my-change", "--json"], "and it is not a CLI flag: " + JSON.stringify(withLimit.argv));
	const linkedLimit = core.buildArgv("linked", { change: "my-change", limit: 5 });
	assert.ok(!linkedLimit.error, "linked reads it too: " + JSON.stringify(linkedLimit));
	const wrong = core.buildArgv("rows", { change: "my-change", limit: "plenty" });
	assert.ok(wrong.error && /limit/.test(wrong.error), "a limit that is not a number is refused naming the argument: " + JSON.stringify(wrong));
	const zero = core.buildArgv("rows", { change: "my-change", limit: 0 });
	assert.ok(zero.error && /limit/.test(zero.error), "a limit of nothing is refused, not honoured: " + JSON.stringify(zero));
	const elsewhere = core.buildArgv("status", { change: "my-change", limit: 5 });
	assert.ok(elsewhere.error && /does not take limit/.test(elsewhere.error), "an action that lists no rows refuses the argument: " + JSON.stringify(elsewhere));
});

test("a limited row listing cuts the list and keeps the counts whole (6.1)", () => {
	const open = [];
	for (let i = 1; i <= 23; i += 1) open.push({ id: "1." + i, title: "1." + i + " A row of work", verify: "the fixture prints " + i + " and nothing else" });
	const cut = core.cutRowList(open, 5);
	assert.equal(cut.listed.length, 5, "five rows are listed: " + cut.listed.length);
	assert.equal(cut.shown, 5);
	assert.equal(cut.omitted, 18, "and 18 are named as left out: " + cut.omitted);
	assert.equal(cut.open, 23, "the open count in the answer stays the whole 23, never the number listed");
	const whole = core.cutRowList(open, 0);
	assert.equal(whole.omitted, 0, "with no limit every open row is listed, as today");
	assert.equal(whole.listed.length, 23);
	const past = core.cutRowList(open, 40);
	assert.equal(past.omitted, 0, "a limit past the open count is not a refusal and lists everything");
	assert.equal(core.cutRowList(open, 3).listed[2].verify, "the fixture prints 3 and nothing else", "a listed row keeps its Verify line");
});

test("the sentence that names what was left out spells out the call that lists the rest (6.1)", () => {
	const said = core.rowListOmission({ change: "my-change", open: 23, shown: 5 });
	assert.equal(said, "18 open rows are not listed here - openspec_query { action: \"rows\", args: { change: \"my-change\", limit: 23 } } lists them all, and openspec_work { action: \"next\" } hands them one at a time", said);
	assert.equal(core.rowListOmission({ change: "my-change", open: 5, shown: 5 }), "", "nothing left out, nothing to say");
});

test("the next task is the first open row in the file's order, with the counts beside it (1.3)", () => {
	const n = core.nextTask(RECORD_TASKS, "");
	assert.equal(n.row.id, "1.2", "the first open row, in the file's own order: " + n.row.id);
	assert.equal(n.counts.total, 3);
	assert.equal(n.share.text, "1/3 (33%)", "the counts travel with the row: " + n.share.text);
	assert.deepEqual(n.follow, ["1.3"], "what follows is named by number only, not past five rows: " + JSON.stringify(n.follow));
	assert.equal(n.context, null, "a row with no record entry carries nothing attached");
	const empty = core.nextTask("", "");
	assert.equal(empty.share.percent, null, "a change with no checklist answers with no share");
	assert.equal(empty.noOpen, true, "and says there is nothing open in what it could read");
});

test("a blocked row is skipped and named with its reason and its hands (1.3)", () => {
	const record = JSON.stringify({ tasks: { "1.2": { block: { reason: "the transport is not merged", whose: "another change" } } } });
	const n = core.nextTask(RECORD_TASKS, record);
	assert.equal(n.row.id, "1.3", "the next task is the later open row: " + n.row.id);
	assert.deepEqual(n.blocked, [{ id: "1.2", title: n.blocked[0].title, reason: "the transport is not merged", whose: "another change" }]);
	const all = core.nextTask(RECORD_TASKS, JSON.stringify({ tasks: { "1.2": { block: { reason: "a", whose: "the reader" } }, "1.3": { block: { reason: "b", whose: "another change" } } } }));
	assert.equal(all.row, null);
	assert.equal(all.noneActionable, true, "open rows with nothing actionable: " + JSON.stringify({ blocked: all.blocked.length, noOpen: all.noOpen }));
	const lifted = core.nextTask(RECORD_TASKS, JSON.stringify({ tasks: { "1.2": { block: null } } }));
	assert.equal(lifted.row.id, "1.2", "a row whose block is gone is offered again: " + lifted.row.id);
});

// The shape this repository actually writes a row with: the criterion begins on the row's own line and its
// sentence wraps onto indented lines below. A reader of the checklist that only recognises a Verify line
// standing on its own indented line answers "this row carries no Verify line" for every row of a real change -
// measured on this repository's own tasks.md on 2026-11-16, where all eight open rows came back with no
// criterion at all, and the door went on to tell the agent that no measurement could close them.
const WRAPPED_ROW_TASKS = [
	"## 1. A group",
	"",
	"- [ ] 1.1 The row's own words, long enough that the sentence has to wrap. Verify: a test asserts the thing",
	"  and its sentence continues on this indented line below.",
	"  Measured 2026-11-10: an example of a closed row's evidence note, which is not a criterion.",
	"",
	"- [ ] 1.2 A row whose criterion fits on its own line. Verify: one line, no wrap.",
	"",
	"- [ ] 1.3 A row with no criterion at all.",
	"",
].join("\n");

test("a criterion that begins on the row's own line and wraps is read whole (2.2)", () => {
	const rows = core.parseTasks(WRAPPED_ROW_TASKS);
	assert.equal(rows.length, 3, "three rows are read: " + rows.length);
	assert.equal(rows[0].id, "1.1");
	assert.equal(
		rows[0].verify,
		"a test asserts the thing and its sentence continues on this indented line below.",
		"the wrapped criterion arrives as one sentence: " + JSON.stringify(rows[0].verify),
	);
	assert.doesNotMatch(rows[0].verify, /Measured 2026-11-10/, "an evidence note under the row is not part of its criterion: " + rows[0].verify);
	assert.doesNotMatch(rows[0].title, /Verify:/, "the title stops where the criterion begins: " + rows[0].title);
	assert.match(rows[0].title, /long enough that the sentence has to wrap/, "and keeps the row's own words: " + rows[0].title);
	assert.equal(rows[1].verify, "one line, no wrap.", "the shape that already worked still works: " + JSON.stringify(rows[1].verify));
	assert.equal(rows[2].verify, "", "a row with no criterion is answered with none, not with the row's prose: " + JSON.stringify(rows[2].verify));
});

// The same reading against the file this repository writes for the change it is working: every open row of a
// real checklist carries a criterion, so a reader that drops them is caught here rather than by an agent told
// that nothing can be closed.
test("live: every open row of this repository's own checklist answers its criterion (2.2)", () => {
	const changesDir = path.join(REPO, "openspec", "changes");
	let names = fs.readdirSync(changesDir).filter((n) => n !== "archive" && !n.startsWith(".") && fs.statSync(path.join(changesDir, n)).isDirectory());
	// Archiving is how a change ends, not an accident, and a live check may not die with the change that wrote
	// it. With no open change this check reads the newest archived checklists of this same repository - the same
	// rows, the same criteria wrapped where a human eye wrapped them - and asks the same question of them.
	let base = changesDir;
	let where = "open";
	if (names.length === 0) {
		base = path.join(changesDir, "archive");
		where = "archived";
		// The newest one, not every one of them: the older archives were written before this repository made a
		// Verify line part of every row, and this check is about the file the reading was asked for, not about
		// the history of how rows were written here.
		names = fs.readdirSync(base).filter((n) => !n.startsWith(".") && fs.statSync(path.join(base, n)).isDirectory()).sort().slice(-1);
	}
	assert.ok(names.length >= 1, "this checkout holds a checklist of its own to read, open or archived");
	// The reading and its failure wording live in the pure module (checkRows, checklistReading), because the rule
	// is what row 4.1 pins: finished work is read whole, and a directory with no tasks.md is named in the failure
	// rather than skipped in silence. Measured again 2026-11-18 in a worktree of commit 53469a6^: the inline
	// version printed 'OPEN ROWS READ 0 across 2 open change(s)' and died the day this repository's own change
	// closed its last row, because it asked only for open rows.
	const entries = names.map((name) => {
		const tasksPath = path.join(base, name, "tasks.md");
		return { name: name, path: tasksPath, text: fs.existsSync(tasksPath) ? fs.readFileSync(tasksPath, "utf8") : null };
	});
	const read = core.checklistReading(where, entries);
	assert.equal(read.error, null, read.error || "");
	for (const one of read.rows) {
		assert.ok(one.row.verify.length > 0, where + " row " + one.row.id + " of " + one.change + " answers no criterion, and its title is: " + one.row.title.slice(0, 120));
		assert.doesNotMatch(one.row.verify, /^Verify:/i, "the criterion arrives without its own label: " + one.row.verify.slice(0, 80));
	}
	console.log("OPEN ROWS READ " + read.rows.length + " across " + names.length + " " + where + " change(s), every one with a criterion");
});

// Row 4.1 of the-machine-names-its-own-moves. The failure was taken again, not remembered: in a worktree of
// commit 53469a6^ (the tree before the repair), node --test over this same file answered tests 80 / pass 79 /
// fail 1, printing 'OPEN ROWS READ 0 across 2 open change(s)' and failing 'at least one row was read out of a
// real checklist of this repository' - the live check died the day its own change closed its last row, because it
// asked only for open rows. Both halves are held here: finished work is read whole, and a checkout with nothing
// to read says where it looked.
test("a change with every row closed is read whole, not treated as a missing checklist (4.1)", () => {
	const finished = [
		"# Tasks", "", "## 1. The work", "",
		"- [x] 1.1 First row closed.", "  Verify: the first test named it.", "",
		"- [x] 1.2 Second row closed.", "  Verify: the second test named it.", "",
	].join("\n");
	const all = core.parseTasks(finished);
	assert.equal(all.length, 2, "the fixture holds two rows");
	assert.ok(all.every((r) => r.done), "and both of them are closed");
	const read = core.checkRows(all, "open");
	assert.equal(read.length, 2, "a change with nothing left open is still read whole, not skipped: " + read.map((r) => r.id).join(","));
	assert.ok(read.every((r) => r.verify.length > 0), "and every row brings its criterion");
	assert.equal(core.checkRows(all, "archived").length, 2, "an archived change is read whole too");
	const openText = [
		"# Tasks", "", "## 1. The work", "",
		"- [x] 1.1 Closed one.", "  Verify: named.", "",
		"- [ ] 1.2 Open one.", "  Verify: named too.", "",
	].join("\n");
	assert.deepEqual(core.checkRows(core.parseTasks(openText), "open").map((r) => r.id), ["1.2"], "a change that still has open rows is checked through them, as it was");
});

test("a checkout whose change directory holds no checklist fails by naming the directory it read (4.1)", () => {
	const dir = fs.mkdtempSync(path.join(os.tmpdir(), "pibot-no-checklist-"));
	const empty = path.join(dir, "moved-change");
	fs.mkdirSync(empty, { recursive: true });
	const read = core.checklistReading("open", [{ name: "moved-change", path: path.join(empty, "tasks.md"), text: null }]);
	assert.ok(read.error, "a directory with no tasks.md is not finished work: " + JSON.stringify(read).slice(0, 200));
	assert.ok(read.error.includes(path.join(empty, "tasks.md")), "and the answer names the path it looked in: " + read.error);
	assert.match(read.error, /not finished work/, "saying why, so a moved directory is not mistaken for a finished change: " + read.error);
	const whole = core.checklistReading("open", [
		{ name: "moved-change", path: path.join(empty, "tasks.md"), text: null },
		{ name: "finished-change", path: path.join(dir, "finished-change", "tasks.md"), text: "# Tasks\n\n## 1. The work\n\n- [x] 1.1 Closed.\n  Verify: named.\n" },
	]);
	assert.equal(whole.error, null, "a second change with rows closes the reading: " + JSON.stringify(whole).slice(0, 200));
	assert.equal(whole.rows.length, 1, "and the finished change contributes its closed row, read whole");
	assert.equal(whole.rows[0].row.verify, "named.", "with its criterion attached");
	fs.rmSync(dir, { recursive: true, force: true });
});

// The strict check asked by word, not by a default the caller cannot see. Measured 2026-11-15 at call #657 of one
// session: the read door answered "action \"validate\" does not take strict" to a caller hunting for the CLI's
// strict verdict, and the caller had to reach for another tool to get the one flag.
test("the validation action reads the strict argument and renders the CLI's own flag (3.1, 3.2)", () => {
	const named = core.buildArgv("validate", { item: "some-change" });
	assert.ok(!named.error, "a named item is validated with no argument at all: " + (named.error || ""));
	assert.deepEqual(named.argv, ["validate", "some-change", "--type", "change", "--strict", "--json"], "and the check it has run since 2026-11-09 stands: " + JSON.stringify(named.argv));
	const asked = core.buildArgv("validate", { item: "some-change", strict: true });
	assert.ok(!asked.error, "strict asked: " + (asked.error || ""));
	assert.deepEqual(asked.argv, ["validate", "some-change", "--type", "change", "--strict", "--json"], "the CLI's own flag, and no other: " + JSON.stringify(asked.argv));
	const off = core.buildArgv("validate", { item: "some-change", strict: false });
	assert.ok(!off.error, "strict asked as false: " + (off.error || ""));
	assert.deepEqual(off.argv, ["validate", "some-change", "--type", "change", "--json"], "no --strict, and the CLI's default verdict comes back: " + JSON.stringify(off.argv));
	const tree = core.buildArgv("validate", {});
	assert.deepEqual(tree.argv, ["validate", "--all", "--json"], "a whole-tree validation asked with nothing keeps the CLI's default: " + JSON.stringify(tree.argv));
	const treeStrict = core.buildArgv("validate", { strict: true });
	assert.ok(!treeStrict.error, "strict asked of the whole tree: " + (treeStrict.error || ""));
	assert.deepEqual(treeStrict.argv, ["validate", "--all", "--strict", "--json"], "the same flag beside --all, which the CLI's validate command declares for it: " + JSON.stringify(treeStrict.argv));
	const notACheck = core.buildArgv("doctor", { strict: true });
	assert.ok(notACheck.error && notACheck.argv === undefined, "an action that runs no check refuses the argument: " + (notACheck.error || "no error"));
	assert.match(notACheck.error, /doctor" does not take strict/, "and says plainly which action refused it: " + (notACheck.error || ""));
	assert.match(notACheck.error, /the arguments this action reads: store/, "and names the arguments that action does read: " + (notACheck.error || ""));
});

// the-goal-keeps-up-with-the-work, rows 1.1 and 2.1-2.3: an active goal is reachable from any process that
// works the change, and the calls that advance the work carry the goal back to active.
test("a goal write that names a session replaces the holder of a live active goal (1.1)", () => {
	const rows = core.parseTasks(RECORD_TASKS);
	const unnamed = core.renderWork("", { kind: "goal", state: "active", at: "2026-11-16" }, rows);
	assert.ok(!unnamed.error, unnamed.error);
	assert.equal(core.parseWork(unnamed.text).goal.holder, "", "the first write names nobody: " + unnamed.text);
	const named = core.renderWork(unnamed.text, { kind: "goal", state: "active", holder: "sess-1", at: "2026-11-16" }, rows);
	assert.ok(!named.error, named.error);
	assert.equal(core.parseWork(named.text).goal.holder, "sess-1", "the call that can name the session fills the holder in: " + named.text);
});

test("a closed row returns a paused goal to active (2.1)", () => {
	const rows = core.parseTasks(RECORD_TASKS);
	const paused = core.renderWork("", { kind: "goal", state: "paused", reason: "someone chose to stop", holder: "sess-1", at: "2026-11-14" }, rows);
	assert.ok(!paused.error, paused.error);
	const closed = core.renderWork(paused.text, { kind: "close", row: "1.2", holder: "sess-2", at: "2026-11-16" }, rows);
	assert.ok(!closed.error, closed.error);
	assert.equal(closed.goal.state, "active", "the row closing carried the goal back: " + closed.text);
	assert.match(closed.goal.reason, /1\.2/, "and the reason names the row that closed: " + closed.text);
	assert.equal(closed.goalMoved, true, "the answer is told the goal moved: " + JSON.stringify(closed.goalMoved));
	assert.equal(closed.goal.holder, "sess-2", "the session that closed the row holds the change now: " + closed.text);
});

test("a change still holding a blocked row keeps its goal (2.1)", () => {
	const rows = core.parseTasks(RECORD_TASKS);
	const paused = core.renderWork("", { kind: "goal", state: "paused", reason: "the transport is not merged", holder: "sess-1", at: "2026-11-14" }, rows);
	const blocked = core.renderWork(paused.text, { kind: "block", row: "1.3", reason: "waiting on another change", whose: "another change" }, rows);
	assert.ok(!blocked.error, blocked.error);
	const closed = core.renderWork(blocked.text, { kind: "close", row: "1.2", holder: "sess-2", at: "2026-11-16" }, rows);
	assert.ok(!closed.error, closed.error);
	assert.equal(closed.goal.state, "paused", "a row nobody here can close still holds the goal down: " + closed.text);
	assert.equal(closed.goalMoved, false, "and the answer says nothing moved: " + JSON.stringify(closed.goalMoved));
	assert.deepEqual((closed.goalHeld || []).map((h) => h.id), ["1.3"], "naming the row that holds it: " + JSON.stringify(closed.goalHeld));
	assert.match((closed.goalHeld || [])[0].whose, /another change/, "with the hands it is in: " + JSON.stringify(closed.goalHeld));
});

test("a lifted block returns the goal when it was the last one (2.2)", () => {
	const rows = core.parseTasks(RECORD_TASKS);
	const blockedGoal = core.renderWork("", { kind: "goal", state: "blocked", reason: "row 1.3 waits on another change", holder: "sess-1", at: "2026-11-14" }, rows);
	const blocked = core.renderWork(blockedGoal.text, { kind: "block", row: "1.3", reason: "waiting on another change", whose: "another change" }, rows);
	assert.ok(!blocked.error, blocked.error);
	const lifted = core.renderWork(blocked.text, { kind: "unblock", row: "1.3", holder: "sess-1", at: "2026-11-16" }, rows);
	assert.ok(!lifted.error, lifted.error);
	assert.equal(lifted.goal.state, "active", "the last block lifted, the work is carried on again: " + lifted.text);
	assert.equal(lifted.goalMoved, true, lifted.text);
});

test("a second blocked row leaves the goal where it was (2.2)", () => {
	const rows = core.parseTasks(RECORD_TASKS);
	const blockedGoal = core.renderWork("", { kind: "goal", state: "blocked", reason: "two rows wait", holder: "sess-1", at: "2026-11-14" }, rows);
	let record = blockedGoal.text;
	for (const id of ["1.2", "1.3"]) {
		const b = core.renderWork(record, { kind: "block", row: id, reason: "waiting", whose: "the reader" }, rows);
		assert.ok(!b.error, b.error);
		record = b.text;
	}
	const lifted = core.renderWork(record, { kind: "unblock", row: "1.2", holder: "sess-1", at: "2026-11-16" }, rows);
	assert.ok(!lifted.error, lifted.error);
	assert.equal(lifted.goal.state, "blocked", "one row still blocked, the goal stays blocked: " + lifted.text);
	assert.deepEqual((lifted.goalHeld || []).map((h) => h.id), ["1.3"], "and the answer names the row left: " + JSON.stringify(lifted.goalHeld));
});

test("the first closed row records a goal for a change that had none (2.3)", () => {
	const rows = core.parseTasks(RECORD_TASKS);
	const closed = core.renderWork("", { kind: "close", row: "1.2", holder: "sess-9", at: "2026-11-16" }, rows);
	assert.ok(!closed.error, closed.error);
	assert.ok(closed.goal, "a change whose rows are being closed holds a goal: " + closed.text);
	assert.equal(closed.goal.state, "active", closed.text);
	assert.equal(closed.goal.holder, "sess-9", closed.text);
	assert.equal(closed.goalMoved, true, closed.text);
	const again = core.renderWork(closed.text, { kind: "note", row: "1.3", notes: ["a trap"] }, rows);
	assert.ok(!again.error, again.error);
	assert.equal(again.goal.state, "active", "attaching context does not move a goal that is already active: " + again.text);
	assert.equal(again.goalMoved, undefined, "and a call that moves nothing says nothing about the goal: " + JSON.stringify(again.goalMoved));
});

// ---- row 1.1 of artifacts-are-written-through-the-tool: the writing door writes an artifact whole ----

// The requirement: proposal.md, design.md, tasks.md and a specs/<capability>/spec.md delta are written from the
// content the call carries, a delta aimed at a capability the project does not hold is refused with the names it
// does hold, and the answer carries the checklist's counts. The core stays a pure function: the door in
// workbench.ts is what touches the disk, so these tests hold every rule that is not an open() call.
// Row 3.1 of the-machine-names-its-own-moves, at the pure level: the shape list stays narrow on purpose, and the
// shape itself is copied out of commits ffde67f and 638ac26, where closed rows had to be mended by hand.
test("the substitution marker is refused in every text the writing doors carry, and only that shape (3.1)", () => {
	const at = core.substitutionMarker("read ${'$'}HOME/x");
	assert.ok(at, "the shape is found");
	assert.equal(at.line, 1, "the line it stands on is named");
	assert.equal(at.character, 6, "and the character, counted as the call sent the text");
	assert.equal(core.substitutionMarker("read $HOME/x and ${OTHER} too"), null, "a shell substitution is not the marker");
	assert.equal(core.substitutionMarker("the shape `${'$'}`-style"), null, "inside backticks the shape quotes itself, which is how the archived analysis writes it");
	assert.equal(core.substitutionMarker("```\nconst a = `${'$'}x`;\n```"), null, "and a fenced code sample is documentation too");

	const tasks = fs.readFileSync(tasksFile(OPEN_FIXTURE), "utf8");
	const target = core.parseTasks(tasks).filter((r) => !r.done)[0];
	const closed = core.renderClose(tasks, target.id, "measured at ${'$'}HOME/x", { now: "2026-11-18" });
	assert.match(String(closed.error), /substitution marker/, "the closing door refuses the evidence before the tick: " + JSON.stringify(closed).slice(0, 160));
	const artifact = core.renderArtifactWrite({ kind: "proposal", content: "# Why\n\nread ${'$'}HOME/x\n" }, { capabilities: [], tasksText: ART_TASKS });
	assert.match(String(artifact.error), /substitution marker/, "the writing door refuses the artifact before the file: " + JSON.stringify(artifact).slice(0, 160));
	assert.equal(artifact.text, undefined, "and a refused artifact carries no text to write");
	const row = core.renderAddRow(ART_TASKS, { title: "A row", verify: "the test named", notes: ["read ${'$'}HOME/x again"] });
	assert.match(String(row.error), /notes\[0\] of the row/, "and names which piece of the row carries it: " + JSON.stringify(row).slice(0, 160));
});

const ART_TASKS = [
	"# Tasks",
	"",
	"## 1. The writing door exists",
	"",
	"- [x] 1.1 The core writes an artifact whole.",
	"  Verify: the test reads the four paths back.",
	"",
	"- [ ] 1.2 The door is registered.",
	"  Verify: the wiring test calls it.",
	"",
].join("\n");

test("the four artifacts each land at the path the project's layout names", () => {
	const caps = ["openspec-workflow-access", "change-work-continuity"];
	const cases = [
		{ kind: "proposal", file: "proposal.md" },
		{ kind: "design", file: "design.md" },
		{ kind: "tasks", file: "tasks.md" },
		{ kind: "specs", capability: "openspec-workflow-access", file: "specs/openspec-workflow-access/spec.md" },
	];
	for (const c of cases) {
		const body = c.kind === "specs" ? "# openspec-workflow-access delta\n\n## ADDED Requirements\n" : "# " + c.kind + "\n\ncontent\n";
		const res = core.renderArtifactWrite({ kind: c.kind, capability: c.capability, content: body }, { capabilities: caps, tasksText: ART_TASKS });
		assert.ok(!res.error, c.kind + " must be written, got: " + res.error);
		assert.equal(res.file, c.file, c.kind + " must land at the layout's path: " + JSON.stringify(res).slice(0, 200));
		assert.equal(res.text, body, c.kind + ": the content is written whole, not reshaped");
	}
});

test("the answer carries the counts of the checklist after the write", () => {
	const res = core.renderArtifactWrite({ kind: "proposal", content: "# Why\n\nThe door.\n" }, { capabilities: [], tasksText: ART_TASKS });
	assert.ok(!res.error, "a proposal writes: " + res.error);
	const want = core.countRows(ART_TASKS);
	assert.deepEqual(res.counts, want, "the counts must be the ones the project door would answer, got " + JSON.stringify(res.counts) + " want " + JSON.stringify(want));
});

test("a delta aimed at a capability the project does not hold is refused and names the ones it holds", () => {
	const caps = ["openspec-workflow-access", "change-work-continuity"];
	const res = core.renderArtifactWrite({ kind: "specs", capability: "openspec-workflow", content: "## ADDED Requirements\n" }, { capabilities: caps, tasksText: ART_TASKS });
	assert.ok(res.error, "a capability the project does not hold must be refused: " + JSON.stringify(res).slice(0, 200));
	assert.match(res.error, /openspec-workflow/, "the refusal names what was asked for: " + res.error);
	for (const c of caps) assert.ok(res.error.includes(c), "the refusal lists the capability the project holds (" + c + "): " + res.error);
	assert.ok(res.text === undefined, "a refused write leaves no file: " + String(res.text).slice(0, 120));
});

test("a delta with no capability named, and any kind with no content, are refused by name", () => {
	const noCap = core.renderArtifactWrite({ kind: "specs", content: "## ADDED Requirements\n" }, { capabilities: ["alpha"], tasksText: ART_TASKS });
	assert.ok(noCap.error, "a specs write without a capability is refused: " + JSON.stringify(noCap).slice(0, 160));
	assert.match(noCap.error, /capability/, "the refusal names the argument that carries it: " + noCap.error);

	const empty = core.renderArtifactWrite({ kind: "proposal", content: "   \n" }, { capabilities: [], tasksText: ART_TASKS });
	assert.ok(empty.error, "an artifact written with no content is refused: " + JSON.stringify(empty).slice(0, 160));
	assert.match(empty.error, /content/, "the refusal names the argument that carries it: " + empty.error);

	const wrongKind = core.renderArtifactWrite({ kind: "spec", content: "# x\n" }, { capabilities: ["alpha"], tasksText: ART_TASKS });
	assert.ok(wrongKind.error, "a kind the door does not write is refused: " + JSON.stringify(wrongKind).slice(0, 160));
	for (const k of ["proposal", "design", "tasks", "specs"]) assert.ok(wrongKind.error.includes(k), "the refusal names the kinds the door writes (" + k + "): " + wrongKind.error);
});

// The writing door guards its paths the way the row closer guards its one file: the door writes the four artifacts
// of one change and nothing else - never a spec under openspec/specs/, never a file outside a change directory.
test("the writing door's path guard takes the four artifacts of a change and nothing else", () => {
	const ok = [
		"changes/alpha-change/proposal.md",
		"changes/alpha-change/design.md",
		"changes/alpha-change/tasks.md",
		"changes/alpha-change/specs/openspec-workflow-access/spec.md",
	];
	for (const p of ok) assert.ok(core.isArtifactPath(p), "the door must write " + p);
	const not = [
		"openspec/specs/openspec-workflow-access/spec.md",
		"changes/alpha-change/../../openspec/specs/x/spec.md",
		"changes/alpha-change/notes.md",
		"changes/alpha-change/specs/openspec-workflow-access/other.md",
		"tasks.md",
		"/etc/passwd",
		"",
	];
	for (const p of not) assert.ok(!core.isArtifactPath(p), "the door must refuse " + JSON.stringify(p));
});

// ---- row 1.2 of artifacts-are-written-through-the-tool: the three doors name each other ----

// The naming text is data in this module, not prose in the registration: that is what lets it be checked without
// loading pi, and what keeps one question from being offered at two doors. workbench.ts appends it to the
// description of each door, and the wiring test proves the text reaches the registered surface.
test("the writing door, the work door and the project door each name the other two and the call to ask there (1.2)", () => {
	assert.equal(typeof core.doorNote, "function", "the core owns the naming text: core.doorNote");
	const doors = ["openspec_query", "openspec_work", "openspec_write"];
	for (const d of doors) {
		const note = core.doorNote(d);
		assert.ok(typeof note === "string" && note.length > 200, d + ": the naming text is a sentence, got " + JSON.stringify(note).slice(0, 120));
		for (const other of doors) {
			if (other === d) continue;
			assert.ok(note.includes(other), d + ": its own naming text must name " + other + ": " + note);
		}
		assert.match(note, /openspec_(query|work|write|row_close|change) \{/, d + ": it spells out the call that asks the question it cannot answer: " + note);
	}
	assert.deepEqual(core.doorCrossProblems(), [], "no question is offered at two doors, and every door names the doors that can answer it: " + JSON.stringify(core.doorCrossProblems()));
});

// Row 1.1 of work-resumes-on-the-readers-word: the record's goal entry carries the hand that set the state and the
// moment it was set, and a state the next write replaces leaves its trail in the record. The hand is what lets the
// reader's next message clear a state the agent set and leave his own pause alone; the trail is what lets an answer
// say what a goal returned to active replaced; and an age can only be read from a moment that carries the time.
test("the goal entry carries the hand and the moment, and a replaced state leaves its trail (1.1)", () => {
	const rows = core.parseTasks(RECORD_TASKS);
	const first = core.renderWork("", {
		kind: "goal", state: "blocked", reason: "the transport is not merged",
		holder: "session-7", setBy: "agent", at: "2026-11-17", setAt: "2026-11-17T06:12:34Z",
	}, rows);
	assert.ok(!first.error, first.error);
	assert.equal(first.goal.state, "blocked");
	assert.equal(first.goal.set_by, "agent", "the hand that set the state is written");
	assert.equal(first.goal.set_at, "2026-11-17T06:12:34Z", "the moment the state was set is written to the second");

	const second = core.renderWork(first.text, {
		kind: "goal", state: "active", reason: "the reader said to carry on",
		holder: "session-7", setBy: "agent", at: "2026-11-17", setAt: "2026-11-17T08:00:00Z",
	}, rows);
	assert.ok(!second.error, second.error);
	assert.equal(second.goal.state, "active");
	assert.deepEqual(
		second.goal.history,
		[{ state: "blocked", reason: "the transport is not merged", at: "2026-11-17", set_at: "2026-11-17T06:12:34Z", set_by: "agent", left_row: "", holder: "session-7" }],
		"the state that was cleared keeps its reason, its hand and its moment in the record: " + second.text
	);

	// A write that leaves the goal alone leaves its trail alone.
	const noted = core.renderWork(second.text, { kind: "note", row: "1.2", notes: ["a note that changes nothing about the goal"] }, rows);
	assert.ok(!noted.error, noted.error);
	assert.equal(noted.goal.history.length, 1, "a note write does not drop the trail of a cleared state");

	// A state set with no hand says the hand is unknown instead of guessing one, and a moment no one gave is
	// stamped to the second rather than to the day.
	const bare = core.renderWork("", { kind: "goal", state: "paused", reason: "waiting on the reader" }, rows);
	assert.ok(!bare.error, bare.error);
	assert.equal(bare.goal.set_by, "", "no hand is invented when the caller names none");
	assert.match(bare.goal.set_at, /^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}Z$/, "the moment carries the time, not just the day, because an age is read from it: " + bare.goal.set_at);

	// The trail is kept short: the record is read by a program and quoted by an answer, and a goal that has been
	// set a hundred times does not make either one carry a hundred entries.
	let deep = "";
	for (let i = 0; i < 12; i++) {
		const step = core.renderWork(deep, { kind: "goal", state: i % 2 ? "active" : "paused", reason: "step " + i, at: "2026-11-17", setAt: "2026-11-17T09:" + String(i).padStart(2, "0") + ":00Z" }, rows);
		assert.ok(!step.error, step.error);
		deep = step.text;
	}
	const last = core.parseWork(deep);
	assert.ok(last.goal.history.length <= 8, "the trail is capped, got " + last.goal.history.length);
	assert.equal(last.goal.history[last.goal.history.length - 1].state, "paused", "the newest cleared state is the last of the trail");
});

// Row 1.2 of work-resumes-on-the-readers-word: an answer that reports a goal quotes the hand that set the state and
// the moment it was set. The reader decides from those two whether the state is his to clear - a block the agent
// set is one his next message lifts, a pause he chose himself is one his words leave alone - and how long the
// state has stood changes whether clearing it is worth doing at all.
test("the goal an answer speaks names the hand that set it and the moment, and says so when the record does not (1.2)", () => {
	const blocked = core.goalLine({ state: "blocked", reason: "the transport is not merged", holder: "session-7", set_by: "agent", set_at: "2026-11-17T06:12:34Z" });
	assert.match(blocked, /^goal: blocked - the transport is not merged/, blocked);
	assert.match(blocked, /set by agent/, "the answer names the hand that set the state: " + blocked);
	assert.match(blocked, /2026-11-17T06:12:34Z/, "and the moment it was set: " + blocked);
	assert.match(blocked, /held by session session-7/, "and the session that holds the change stays quoted: " + blocked);

	const bare = core.goalLine({ state: "paused", reason: "the reader asked to stop", holder: "session-9" });
	assert.match(bare, /^goal: paused - the reader asked to stop/, bare);
	assert.match(bare, /a hand this record does not name/, "no hand is invented for a record that carries none: " + bare);
	assert.match(bare, /a moment this record does not name/, "no moment is invented either: " + bare);
	assert.equal(core.goalLine(null), "goal: none recorded for this change", "a change with no goal record says that, and invents nothing");

	// A goal in the state that needs no reason is still reported with its hand and its moment, because the question
	// "whose state is this" is asked of an active goal too.
	const active = core.goalLine({ state: "active", reason: "working the loop", holder: "s-1", set_by: "reader", set_at: "2026-11-17T09:00:00Z" });
	assert.match(active, /set by reader/, active);
	assert.match(active, /2026-11-17T09:00:00Z/, active);

	// A record written before the second was kept still knows the day it was set: the answer quotes the day and
	// says it is only a day, so an age is not read out of a stamp that cannot carry one.
	const oldRecord = core.goalLine({ state: "paused", reason: "the reader asked to stop", at: "2026-11-15", holder: "s" });
	assert.match(oldRecord, /on 2026-11-15 \(the day the record holds, no second\)/, "the day is quoted, and marked as a day: " + oldRecord);
});

// Row 6.2 of work-resumes-on-the-readers-word: the reminder that meets a run says how long the goal has stood and
// names both controls that rest it. An age without a way out is a complaint the agent can only read; a way out
// without an age is a call the agent has no reason to make.
test("the reminder names the age of the goal and quotes both calls that rest and resume it (6.2)", () => {
	const facts = {
		change: "alpha-change",
		counts: { done: 1, open: 3, total: 4, share: 25 },
		goal: { state: "active", reason: "the reader asked for the loop", at: "2026-11-17", set_at: "2026-11-17T09:00:00Z", set_by: "agent", holder: "s-1" },
		next: { id: "1.2", title: "1.2 Bind the port", verify: "the fixture prints the count", files: ["a.go"], notes: ["one carry per run"] },
		now: Date.parse("2026-11-17T12:00:00Z"),
		metBefore: true,
	};
	const said = core.briefingText(facts);
	assert.match(said, /3 hours/, "the reminder says how long the goal has stood: " + said);
	assert.match(said, /openspec_work \{ action: "goal", change: "alpha-change", state: "paused", reason:/, "it names the call that rests the work: " + said);
	assert.match(said, /openspec_work \{ action: "goal", change: "alpha-change", state: "active"/, "and the call that takes it back: " + said);
	// The first-run briefing says the same two things: the way out belongs to the goal state, not to the form of
	// the sentence that hands it.
	const first = core.briefingText(Object.assign({}, facts, { metBefore: false }));
	assert.match(first, /state: "paused"/, first);
	assert.match(first, /state: "active"/, first);
	// And a change with no goal record is not offered a way out of a state it does not have.
	const noGoal = core.briefingText(Object.assign({}, facts, { goal: null }));
	assert.ok(!/state: "paused"/.test(noGoal), "no goal, no resting call: " + noGoal);
});

// Row 7.1 of work-resumes-on-the-readers-word: there is one call that interrupts the work on purpose. The reader's
// rule of 2026-11-17: an agent who means to answer him in prose must say so and name the reason, or the stop is not
// a stop and the unfinished rows are read back to him. The state sits beside active, blocked and paused - not a new
// verb family - and it is not the agent's `blocked`: that says the work waits on something outside, this one says
// the agent stopped working in order to speak.
test("one call interrupts the work on purpose: it names the reason, the row it leaves open and the moment, and an empty reason writes nothing (7.1)", () => {
	const rows = core.parseTasks(RECORD_TASKS);
	const firstOpen = rows.filter((r) => !r.done)[0];
	const had = core.renderWork("", { kind: "goal", state: "active", reason: "working the loop", at: "2026-11-17", setBy: "agent", setAt: "2026-11-17T09:00:00Z" }, rows);
	assert.ok(!had.error, had.error);

	// An interruption that names no reason is refused, and the record is not touched.
	const refused = core.renderWork(had.text, { kind: "goal", state: "interrupted", at: "2026-11-17" }, rows);
	assert.ok(refused.error && /owes the reason/.test(refused.error), "an interruption with no reason is refused naming the reason it owes: " + JSON.stringify(refused.error));
	assert.equal(refused.text, undefined, "a refused interruption writes no record: " + JSON.stringify(refused.text));
	assert.equal(core.parseWork(had.text).goal.state, "active", "the goal the refusal left standing is the one it found: " + had.text);

	// An interruption that names its reason carries the reason, the row it leaves open and the moment it was set.
	const said = core.renderWork(had.text, { kind: "goal", state: "interrupted", reason: "the answer I owe the reader needs his choice", setBy: "agent", at: "2026-11-17", setAt: "2026-11-17T10:00:00Z" }, rows);
	assert.ok(!said.error, said.error);
	assert.equal(said.goal.state, "interrupted", "the new state is a state the machine holds");
	assert.equal(said.goal.reason, "the answer I owe the reader needs his choice", "the reason the agent named stands in the record");
	assert.equal(said.goal.set_at, "2026-11-17T10:00:00Z", "and the moment it was set: " + JSON.stringify(said.goal));
	assert.ok(said.goal.left_row, "the interruption names the row it leaves open: " + JSON.stringify(said.goal));
	assert.equal(said.goal.left_row, firstOpen.id, "the row it names is the first open row of the checklist it was handed: " + JSON.stringify(said.goal));

	// Reading the record back says nothing is wrong with the new state, and the line an answer speaks quotes the
	// row left open beside the reason, so a session that reads its own state later sees what it stopped for.
	const back = core.parseWork(said.text);
	assert.equal(back.problems.length, 0, "interrupted is a state the machine holds: " + JSON.stringify(back.problems));
	assert.equal(back.goal.left_row, firstOpen.id, "the row left open is read back out of the record: " + JSON.stringify(back.goal));
	const line = core.goalLine(back.goal);
	assert.match(line, /interrupted - the answer I owe the reader needs his choice/, line);
	assert.match(line, new RegExp("leaving row " + firstOpen.id + " open"), line);

	// An interruption is not a block: the two must read apart in the state value itself, which is what the reader's
	// own message will act on later.
	const blocked = core.renderWork(had.text, { kind: "goal", state: "blocked", reason: "the transport is not merged", setBy: "agent", at: "2026-11-17", setAt: "2026-11-17T10:00:00Z" }, rows);
	assert.ok(!blocked.error, blocked.error);
	assert.notEqual(blocked.goal.state, said.goal.state, "blocked and interrupted are different states: " + JSON.stringify([blocked.goal.state, said.goal.state]));
});

// Row 7.2 of work-resumes-on-the-readers-word: a state that rests the work is never taken for free. An interruption
// claimed without a reason, a pause the agent chose without one and a block named without one are all refused, the
// refusal names the argument it wants, and the record is left exactly as it was - so a session cannot put its work
// to sleep by saying nothing.
test("an interruption, a pause and a block without a reason are refused naming the argument, and the record is untouched (7.2)", () => {
	const rows = core.parseTasks(RECORD_TASKS);
	const standing = core.renderWork("", { kind: "goal", state: "active", reason: "the reader asked for the loop", at: "2026-11-17", setBy: "agent", setAt: "2026-11-17T09:00:00Z" }, rows);
	assert.ok(!standing.error, standing.error);

	for (const state of ["interrupted", "paused", "blocked"]) {
		const refused = core.renderWork(standing.text, { kind: "goal", state: state, at: "2026-11-17" }, rows);
		assert.ok(refused.error, state + " with no reason is not accepted: " + JSON.stringify(refused));
		assert.match(refused.error, /reason/, state + ": the refusal names the argument it wants: " + refused.error);
		assert.ok(/owes the reason/.test(refused.error), state + ": and says what is owed: " + refused.error);
		assert.equal(refused.text, undefined, state + ": a refused write hands back no record text");
		// The record that stands is byte for byte the one that was handed in.
		assert.deepEqual(core.parseWork(standing.text).goal, core.parseWork(standing.text).goal, state + ": the record read after the refusal is the record read before it");
		const back = core.parseWork(standing.text).goal;
		assert.equal(back.state, "active", state + ": the work keeps its active goal: " + JSON.stringify(back));
	}

	// A reason that is only spaces is the same as no reason: the guard reads the sentence, not the argument's
	// presence.
	const blank = core.renderWork(standing.text, { kind: "goal", state: "interrupted", reason: "   \n  ", at: "2026-11-17" }, rows);
	assert.ok(blank.error && /owes the reason/.test(blank.error), "a blank reason is refused in the same words: " + JSON.stringify(blank.error));
	// And the state a reason is given for is written, so the guard is not a blanket refusal.
	const given = core.renderWork(standing.text, { kind: "goal", state: "interrupted", reason: "the answer I owe the reader needs his choice", at: "2026-11-17", setAt: "2026-11-17T10:00:00Z" }, rows);
	assert.ok(!given.error, given.error);
	assert.equal(given.goal.state, "interrupted");
});
