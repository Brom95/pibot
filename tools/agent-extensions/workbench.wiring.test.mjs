// Holds tools/agent-extensions/workbench.ts - the pi glue over openspec-core.js.
// The seam is pi and the child process: the test builds scratch OpenSpec projects on disk and fakes
// the CLI call, the binary facts and the network, so a refusal, a count or a written note is asserted
// against real files, not against a mock of the file layer.
//   node --test tools/agent-extensions/

import test from "node:test";
import assert from "node:assert/strict";
import { createHash } from "node:crypto";
import { mkdtempSync, mkdirSync, readFileSync, writeFileSync, existsSync, rmSync, readdirSync, statSync } from "node:fs";
import { tmpdir } from "node:os";
import { dirname, join, relative } from "node:path";
import { fileURLToPath } from "node:url";
import { buildTools, makeDeps, makeHostRestartState, hostSettledGuard, makeWorkState, boundaryContinue, workBriefing, default as activate } from "./workbench.ts";
import core from "./openspec-core.js";

const HERE = dirname(fileURLToPath(import.meta.url));
const REPO = join(HERE, "..", "..");
// A change the repository withdrew and left open on purpose: open rows to close, Verify lines to quote.
const OPEN_FIXTURE = join(REPO, "openspec", "changes", "archive", "2026-11-05-blackhole-config-tuner-measured-on-the-model", "tasks.md");
const FIXTURE_TEXT = readFileSync(OPEN_FIXTURE, "utf8");
// What grep -c over the same fixture reports, so the wrapper and the shell are held to one number.
const FIXTURE_OPEN = FIXTURE_TEXT.split("\n").filter((l) => /^- \[ \]/.test(l)).length;
const FIXTURE_DONE = FIXTURE_TEXT.split("\n").filter((l) => /^- \[x\]/.test(l)).length;

function text(result) {
	return result.content.map((c) => c.text).join("");
}

function shaOf(file) {
	return createHash("sha256").update(readFileSync(file)).digest("hex");
}

function scratchProject(changes) {
	const root = mkdtempSync(join(tmpdir(), "openspec-project-"));
	for (const name of changes) {
		mkdirSync(join(root, "openspec", "changes", name), { recursive: true });
		writeFileSync(join(root, "openspec", "changes", name, "tasks.md"), FIXTURE_TEXT);
	}
	return root;
}

// Everything the glue needs is an argument: the CLI call, the filesystem, the version facts, the
// network, the clock. The test drives all five.
function fakeDeps(opts) {
	const o = opts || {};
	const dir = mkdtempSync(join(tmpdir(), "openspec-tool-"));
	const binaryFile = join(dir, "fake-openspec-binary");
	writeFileSync(binaryFile, "fake binary v1\n");
	const calls = { cli: [], cwd: [], install: [], upstream: 0, log: [] };
	const deps = {
		binary: "openspec",
		runCli: async (argv, _timeoutMs, _signal, cwd) => {
			calls.cli.push(argv.slice());
			calls.cwd.push(cwd === undefined ? null : cwd);
			if (o.cliAnswer) return o.cliAnswer(argv, cwd);
			if (o.cliFail) return { code: o.cliFail.code, stdout: o.cliFail.stdout || "", stderr: o.cliFail.stderr || "", killed: false, failedToStart: null };
			if (o.cliHang) return { code: null, stdout: "", stderr: "", killed: true, failedToStart: null };
			return { code: 0, stdout: o.cliStdout || "{\"ok\":true}", stderr: "", killed: false, failedToStart: null };
		},
		cwd: () => dir,
		log: (line) => { calls.log.push(String(line)); },
		readFile: (p) => readFileSync(p, "utf8"),
		writeFile: (p, t) => writeFileSync(p, t),
		existsDir: (p) => {
			try {
				return statSync(p).isDirectory();
			} catch {
				return false;
			}
		},
		listDir: (p) => {
			try {
				return readdirSync(p);
			} catch {
				return [];
			}
		},
		// The writing door makes the parent directory of the one file it writes; the fixture does it on the real
		// disk, as the default dependency does.
		mkdir: (p) => { mkdirSync(p, { recursive: true }); },
		installedVersion: () => (o.installed === null ? null : o.installed || "1.15.0"),
		binaryDate: () => o.binaryDate || "2026-10-26",
		fetchUpstream: async () => {
			calls.upstream++;
			return o.upstream === undefined ? { tag: "v1.16.1", date: "2026-11-07" } : o.upstream;
		},
		stateFile: join(dir, "state.json"),
		// The marker restart_own_host leaves outside the process (D4 of the-agent-restarts-its-own-host). The
		// directory is made here because the real default dependency makes it too; a test that wants the write to
		// fail says so itself.
		restartMarkerFile: () => join(dir, "self-restart", "marker.json"),
		selfRestartWindowMs: o.windowMs === undefined ? 600000 : o.windowMs,
		readJson: (p) => {
			try {
				return JSON.parse(readFileSync(p, "utf8"));
			} catch {
				return null;
			}
		},
		writeJson: (p, v) => writeFileSync(p, JSON.stringify(v)),
		ttlMs: o.ttlMs === undefined ? 60000 : o.ttlMs,
		now: () => (o.clock ? o.clock.value : 1000),
		binPath: () => binaryFile,
		runInstall: (version) => {
			calls.install.push(version);
			writeFileSync(binaryFile, "fake binary v" + version + "\n");
			return { code: 0, stdout: "installed " + version, stderr: "", killed: false, failedToStart: null };
		},
		callTimeoutMs: 5000,
		maxAnswerChars: 24000,
		// The session this process belongs to, which the record names as the holder of a change.
		sessionId: () => (o.sessionId === undefined ? "test-session" : o.sessionId),
		// Row 3.1: the shared fixture answers "no installer record anywhere" unless a test points it at one, so a test
		// that reaches the map door fails on an assertion of its own rather than on a missing function.
		surfaceRecords: () => (o.records === undefined ? [] : o.records),
		// Row 3.2: what the harness says about its own tools. A fixture that never asks gets the same answer the
		// default gives on a harness with no tool lists: nothing, which the door refuses rather than counts.
		sessionToolInventory: () => (o.inventory === undefined ? null : o.inventory),
		// The seam row 2.1 added, carried by the fake as an explicit answer rather than left missing: measured
		// 2026-11-17, a fake that did not know it turned the counts answer into "deps.harnessInstall is not a
		// function". Paths a fake names are marked as its own, so no test can read them as this machine's.
		harnessInstall: () => (o.harnessInstall === undefined ? null : o.harnessInstall),
	};
	return { deps: deps, tools: buildTools(deps), dir: dir, binaryFile: binaryFile, calls: calls };
}

function tool(f, name) {
	const found = f.tools.find((t) => t.name === name);
	assert.ok(found, "the tool is built: " + name);
	return found;
}

test("the extension registers exactly the eleven tools the project keeps", () => {
	const registered = [];
	activate({ registerTool: (t) => registered.push(t.name) }, {
		runCli: async () => ({ code: 0, stdout: "{}", stderr: "", killed: false, failedToStart: null }),
		cwd: () => process.cwd(),
		stateFile: join(tmpdir(), "openspec-activate-" + process.pid + ".json"),
	});
	assert.deepEqual(registered.sort(), ["agent_surface", "openspec_change", "openspec_project", "openspec_query", "openspec_row_close", "openspec_write", "openspec_work", "openspec_install_state", "openspec_install_update", "restart_own_host", "service_journal"].sort());
});

test("and it subscribes to the events its guards and its settle probe need", () => {
	const events = [];
	activate({ registerTool: () => undefined, on: (name) => events.push(name) }, {
		runCli: async () => ({ code: 0, stdout: "{}", stderr: "", killed: false, failedToStart: null }),
		stateFile: join(tmpdir(), "openspec-events-" + process.pid + ".json"),
	});
	assert.deepEqual(
		events.sort(),
		[
			"agent_before_settle",
			"agent_before_settle",
			"agent_end",
			"agent_settled",
			"agent_start",
			"agent_start",
			"before_agent_start",
			"before_agent_start",
			"before_agent_start",
			"message_end",
			"tool_call",
			"turn_end",
			"turn_end",
		],
		"tool_call for the two pointers; before_agent_start three times - the mode notice of row 3.1 and the work briefing, because one run-start handler injects one message, and the standing machine rules of row 1.1 of the-machine-rules-come-from-the-extension, which mutates systemPromptOptions.sections in place instead of injecting a message; agent_end, agent_before_settle and agent_settled for the settle events whose arrival the loop and the probe write down; and for rows 1.1-1.4 of unexecuted-calls-are-carried-back-in-the-run a second agent_before_settle, plus message_end, turn_end and agent_start - the written-call correction reads the closing assistant message at message_end, asks at both boundaries because pi dispatches turn_end only when the loop continues, and clears its own bound at agent_start. Row 2.1 of enforced-drafts-and-mechanical-tool-choice adds the prose gate's second turn_end (its ask) and its second agent_start (the bound it clears per run); its draft watcher is not a subscription, because the extension keeps one tool_call subscription and asks its guard list, so the watcher joined that list"
	);
});

test("changes: every active change comes back with its open and closed row counts", async () => {
	const f = fakeDeps();
	const root = scratchProject(["alpha-change", "beta-change"]);
	const res = await tool(f, "openspec_query").execute("c1", { action: "changes", project: root });
	const body = text(res);
	assert.ok(body.indexOf("alpha-change: " + FIXTURE_OPEN + " open of " + (FIXTURE_OPEN + FIXTURE_DONE) + " tasks (" + FIXTURE_DONE + " closed)") >= 0, "the counts come from the rows, not the CLI: " + body.split("\n")[1]);
	assert.ok(body.indexOf("beta-change: " + FIXTURE_OPEN + " open") >= 0, "every change is listed");
	assert.ok(body.indexOf("open rows across active changes: " + 2 * FIXTURE_OPEN) >= 0, "and the total across changes is counted in the same call");
	assert.equal(res.details.openRows, 2 * FIXTURE_OPEN, "the total is in the details too");
	rmSync(root, { recursive: true, force: true });
	rmSync(f.dir, { recursive: true, force: true });
});

// The half of that answer this repository read out of three proposal.md files in the shell on 2026-11-14: what
// each active change is about. The words come from the change's own files, and the answer says which file they
// came from, because a proposal is the plan as written and not a summary of the work done since.
test("the active-change answer carries each change's own words about itself (7.2)", async () => {
	const root = scratchProject(["alpha-change", "beta-change", "gamma-change", "delta-change"]);
	const dir = (n) => join(root, "openspec", "changes", n);
	writeFileSync(join(dir("alpha-change"), "README.md"), "# alpha-change\n\nThe centre lives in one package today; this change moves it into three.\n");
	writeFileSync(join(dir("beta-change"), "README.md"), "# beta-change\n\n");
	writeFileSync(join(dir("gamma-change"), "proposal.md"), "# gamma-change\n\n## Why\n\nA change made by hand keeps no note, so its proposal\nis the only place its purpose is written down at all.\n\n## What Changes\n\n- a bullet\n");
	const longNote = "The answer lists the active changes and says what each of them is about, in its own words, bounded and stamped. ".repeat(6).trim();
	writeFileSync(join(dir("delta-change"), "README.md"), "# delta-change\n\n" + longNote + "\n");
	const f = fakeDeps();
	const res = await tool(f, "openspec_query").execute("c1b", { action: "changes", project: root });
	const body = text(res);
	assert.match(body, /alpha-change: \d+ open of \d+ tasks/, "the row counts keep their place in the line");
	assert.ok(body.indexOf("what it is about: The centre lives in one package today; this change moves it into three.") >= 0, "alpha's own note arrives under its counts: " + body);
	assert.ok(body.indexOf("what it is about: A change made by hand keeps no note, so its proposal is the only place its purpose is written down at all.") >= 0, "gamma, which has no README.md at all, is answered from the opening of its proposal: " + body);
	assert.match(body, /written down at all\. - words from proposal\.md, the plan as it was written/, "and the answer says in words that those words came from the proposal, not from a note: " + body);
	assert.match(body, /what it is about: this change keeps no words about itself - no note in its README\.md, no opening paragraph under ## Why in its proposal\.md/, "beta, whose README holds only its title and which has no proposal at all, is answered in words rather than as a blank: " + body);
	const cutLine = body.split("\n").find((l) => l.indexOf("what it is about: The answer lists the active changes") >= 0);
	assert.ok(cutLine, "delta's long note is kept as far as the bound, not dropped whole: " + body);
	const bound = /\(kept to (\d+) of (\d+) characters; (\d+) left out\)/.exec(cutLine);
	assert.ok(bound, "and the line counts what the bound cost: " + cutLine);
	assert.equal(Number(bound[1]), core.CHANGE_ABOUT_MAX, "the bound it names is the bound the tool keeps: " + bound[1]);
	const kept = cutLine.slice("      what it is about: ".length, cutLine.length - bound[0].length - 1);
	assert.ok(kept.length <= core.CHANGE_ABOUT_MAX, "the kept text is inside that bound: " + kept.length);
	assert.ok(/\w$/.test(kept), "and it stops at the end of a word, never inside one: " + JSON.stringify(kept.slice(-24)));
	assert.equal(Number(bound[3]), Number(bound[2]) - kept.length, "the characters it names left out are the characters that are missing: " + bound[3] + " of " + bound[2]);
	assert.equal(res.details.aboutNote, 2, "two changes answered from their own note: " + JSON.stringify(res.details));
	assert.equal(res.details.aboutProposal, 1, "one answered from its proposal");
	assert.equal(res.details.aboutNone, 1, "one had neither, and the answer says which change that was by counting them");
	assert.equal(f.calls.cli.length, 1, "the words and the counts cost no second CLI run: " + JSON.stringify(f.calls.cli));
	assert.equal(res.details.cliRuns, 1, "and the answer's own count says one command");
	rmSync(root, { recursive: true, force: true });
	rmSync(f.dir, { recursive: true, force: true });
});

test("rows: the open rows arrive with their Verify lines", async () => {
	const root = scratchProject(["one-change"]);
	const f = fakeDeps();
	const res = await tool(f, "openspec_query").execute("c2", { action: "rows", args: { change: "one-change" }, project: root });
	const body = text(res);
	assert.ok(body.indexOf("one-change: " + FIXTURE_OPEN + " open of " + (FIXTURE_OPEN + FIXTURE_DONE) + " tasks") >= 0, "the header counts the rows");
	assert.ok(body.indexOf("Store each result") >= 0, "an open row is quoted with its title");
	assert.ok(body.indexOf("Verify: ") >= 0, "and its Verify line travels with it");
	assert.equal(res.details.open, FIXTURE_OPEN, "the wrapper and grep agree about this file");
	rmSync(root, { recursive: true, force: true });
	rmSync(f.dir, { recursive: true, force: true });
});

test("a failing CLI is an answer that carries the exit code and the CLI's own words", async () => {
	const root = scratchProject(["one-change"]);
	const f = fakeDeps({ cliFail: { code: 6, stdout: 'Unknown item "no-such-thing". Available items:', stderr: "" } });
	const res = await tool(f, "openspec_query").execute("c3", { action: "show", args: { item: "no-such-thing" }, project: root });
	const body = text(res);
	assert.equal(res.details.refused, true, "a CLI failure is reported as a refusal, not as a success");
	assert.ok(body.indexOf("exited 6") >= 0, "the exit code is in the answer");
	assert.ok(body.indexOf("Unknown item") >= 0, "and so is the CLI's own message");
	rmSync(root, { recursive: true, force: true });
	rmSync(f.dir, { recursive: true, force: true });
});

test("a directory without an OpenSpec root is named as one, and nothing is created there", async () => {
	const bare = mkdtempSync(join(tmpdir(), "openspec-noroot-"));
	const f = fakeDeps();
	const res = await tool(f, "openspec_query").execute("c4", { action: "changes", project: bare });
	assert.ok(text(res).indexOf("No OpenSpec root") >= 0, "the answer says there is no root");
	assert.equal(existsSync(join(bare, "openspec")), false, "and the directory still has no openspec folder");
	assert.equal(f.calls.cli.length, 0, "the CLI was never called where there is no root, so it could not fill one");
	const close = await tool(f, "openspec_row_close").execute("c5", { change: "x", row: "7.1", evidence: "e", project: bare });
	assert.ok(text(close).indexOf("No OpenSpec root") >= 0, "the close refuses for the same reason");
	assert.equal(existsSync(join(bare, "openspec")), false, "and the close created nothing either");
	rmSync(bare, { recursive: true, force: true });
	rmSync(f.dir, { recursive: true, force: true });
});

test("a named path answers about that repository, not the one this process sits in", async () => {
	const here = scratchProject(["this-repo-change"]);
	const there = scratchProject(["elsewhere-change"]);
	const f = fakeDeps();
	f.deps.cwd = () => here;
	const res = await tool(f, "openspec_query").execute("c6", { action: "changes", project: there });
	const body = text(res);
	assert.ok(body.indexOf("elsewhere-change") >= 0, "the answer names the repository that was asked about");
	assert.ok(body.indexOf("this-repo-change") < 0, "and the working repository does not leak into the answer");
	assert.ok(body.indexOf(there) >= 0, "the answer says where it looked");
	rmSync(here, { recursive: true, force: true });
	rmSync(there, { recursive: true, force: true });
	rmSync(f.dir, { recursive: true, force: true });
});

test("a close ticks the row, writes the evidence note, and its diff touches nothing else", async () => {
	const root = scratchProject(["one-change"]);
	const file = join(root, "openspec", "changes", "one-change", "tasks.md");
	const before = readFileSync(file, "utf8");
	const f = fakeDeps();
	const res = await tool(f, "openspec_row_close").execute("c7", { change: "one-change", row: "7.1", evidence: "node --test: 24 tests green; commit eb4d594", project: root });
	const after = readFileSync(file, "utf8");
	const body = text(res);
	assert.ok(body.indexOf("Closed row 7.1") >= 0, "the answer names the row it closed");
	assert.ok(body.indexOf("before: - [ ] 7.1") >= 0, "with the line as it was");
	assert.ok(body.indexOf("after:  - [x] 7.1") >= 0, "and as it is now");
	assert.ok(after.indexOf("- [x] 7.1 Store each result") >= 0, "the tick is on disk");
	assert.match(after, /^ {2}- Measured .*node --test: 24 tests green; commit eb4d594$/m, "the note is on disk in the repository shape");
	const beforeLines = before.split("\n");
	const afterLines = after.split("\n");
	assert.equal(afterLines.length, beforeLines.length + 1, "one line added");
	// What left the file and what entered it: the unticked line out, the ticked line and the note in.
	// Anything else that had been in the file is still in it, line for line.
	const removed = beforeLines.filter((l) => afterLines.indexOf(l) < 0);
	const added = afterLines.filter((l) => beforeLines.indexOf(l) < 0);
	assert.equal(removed.length, 1, "exactly one line left the file: got " + JSON.stringify(removed));
	assert.match(removed[0], /^- \[ \] 7\.1 Store each result/, "and it is the addressed row as it was");
	assert.equal(added.length, 2, "exactly two lines entered the file: got " + JSON.stringify(added));
	assert.match(added[0], /^- \[x\] 7\.1 Store each result/, "the ticked row");
	assert.match(added[1], /^ {2}- Measured \d{4}-\d{2}-\d{2}: node --test/, "and the note under it");
	assert.ok(body.indexOf("counts now: " + (FIXTURE_OPEN - 1) + " open, " + (FIXTURE_DONE + 1) + " closed, " + (FIXTURE_OPEN + FIXTURE_DONE) + " total") >= 0, "the new counts come back in the same answer");
	assert.equal(res.details.open, FIXTURE_OPEN - 1);
	rmSync(root, { recursive: true, force: true });
	rmSync(f.dir, { recursive: true, force: true });
});

test("a close without evidence, a repeated close, an unknown row and an escaping name are refused, and the file keeps its bytes", async () => {
	const root = scratchProject(["one-change"]);
	const file = join(root, "openspec", "changes", "one-change", "tasks.md");
	const digest = shaOf(file);
	const f = fakeDeps();
	const noEvidence = await tool(f, "openspec_row_close").execute("c8", { change: "one-change", row: "7.1", evidence: "   ", project: root });
	assert.equal(noEvidence.details.refused, true, "an empty evidence is refused");
	assert.ok(text(noEvidence).indexOf("without evidence") >= 0, "and the refusal says why");
	assert.ok(text(noEvidence).indexOf("Verify line: ") >= 0, "quoting the row's Verify line");
	const first = await tool(f, "openspec_row_close").execute("c9", { change: "one-change", row: "1.1", evidence: "measured once", project: root });
	assert.match(text(first), /already closed/, "a row the fixture had closed refuses a second close");
	const again = await tool(f, "openspec_row_close").execute("c10", { change: "one-change", row: "1.1", evidence: "measured twice", project: root });
	assert.ok(text(again).indexOf("already closed") >= 0, "the same row refuses a second close");
	const unknown = await tool(f, "openspec_row_close").execute("c11", { change: "one-change", row: "99.9 nothing resembling a row here at all", evidence: "e", project: root });
	assert.ok(text(unknown).indexOf("no row") >= 0, "an unknown row is refused");
	const escaped = await tool(f, "openspec_row_close").execute("c12", { change: "one-change/../..", row: "7.1", evidence: "e", project: root });
	assert.match(text(escaped), /no tasks.md|No OpenSpec root|refusing to write/, "a change name that points outside its own directory is refused: " + text(escaped).split("\n")[0]);
	assert.equal(shaOf(file), digest, "the file on disk is exactly what it was before any refusal");
	const noFile = await tool(f, "openspec_row_close").execute("c13", { change: "no-such-change", row: "7.1", evidence: "e", project: root });
	assert.match(text(noFile), /no tasks.md/, "a change with no tasks.md is named as such");
	assert.equal(shaOf(file), digest, "and that refusal wrote nothing either");
	rmSync(root, { recursive: true, force: true });
	rmSync(f.dir, { recursive: true, force: true });
});

test("the state answer reads the version pair once and states the age of its upstream facts", async () => {
	const f = fakeDeps();
	const first = await tool(f, "openspec_install_state").execute("s1", {});
	assert.ok(text(first).indexOf("installed: 1.15.0") >= 0, "the installed version");
	assert.ok(text(first).indexOf("upstream release: v1.16.1 (2026-11-07)") >= 0, "the newest upstream tag and its date");
	assert.ok(text(first).indexOf("behind upstream: yes") >= 0, "behind or not");
	assert.equal(f.calls.upstream, 1, "the first call asked the network");
	const second = await tool(f, "openspec_install_state").execute("s2", {});
	assert.equal(f.calls.upstream, 1, "the second call used the cache instead of the network");
	assert.ok(text(second).indexOf("upstream data age") >= 0, "and the answer states the age it used");
	rmSync(f.dir, { recursive: true, force: true });

	const stale = fakeDeps({ ttlMs: 1, clock: { value: 1000 } });
	await tool(stale, "openspec_install_state").execute("s3", {});
	stale.deps.now = () => 5000;
	const afterBound = await tool(stale, "openspec_install_state").execute("s4", {});
	assert.equal(stale.calls.upstream, 2, "past the freshness bound the facts are fetched again");
	assert.ok(text(afterBound).indexOf("upstream data age") >= 0, "and the answer names the age it worked with");
	rmSync(stale.dir, { recursive: true, force: true });

	const dark = fakeDeps({ upstream: { tag: null, date: null } });
	assert.ok(text(await tool(dark, "openspec_install_state").execute("s5", {})).indexOf("behind upstream: unknown") >= 0, "an unreachable channel is admitted, not guessed");
	const none = fakeDeps({ installed: null });
	assert.ok(text(await tool(none, "openspec_install_state").execute("s6", {})).indexOf("not installed") >= 0, "and a missing binary is said as missing");
	rmSync(dark.dir, { recursive: true, force: true });
	rmSync(none.dir, { recursive: true, force: true });
});

test("the update plan runs nothing: two calls leave the installed binary byte-identical", async () => {
	const f = fakeDeps();
	const digest = shaOf(f.binaryFile);
	const plan1 = text(await tool(f, "openspec_install_update").execute("u1", {}));
	const plan2 = text(await tool(f, "openspec_install_update").execute("u2", {}));
	assert.equal(plan1, plan2, "the plan is the same answer every time it is asked");
	assert.ok(plan1.indexOf("plan: openspec install 1.16.1") >= 0, "it names the command the CLI itself declares");
	assert.ok(plan1.indexOf("effect: replaces " + f.binaryFile) >= 0, "and the file it would replace");
	assert.ok(plan1.indexOf("only after the reader names the update") >= 0, "and says whose word runs it");
	assert.equal(f.calls.install.length, 0, "no install ran");
	assert.equal(shaOf(f.binaryFile), digest, "the binary is byte-identical after two plan calls");

	const wrong = await tool(f, "openspec_install_update").execute("u3", { confirm: "yes" });
	assert.equal(wrong.details.refused, true, "a confirm that is not the target version is refused");
	assert.equal(f.calls.install.length, 0, "and still nothing ran");

	// The reader's named word: the exact target version. The answer carries the before/after pair.
	f.deps.installedVersion = () => (f.calls.install.length === 0 ? "1.15.0" : "1.16.1");
	const applied = await tool(f, "openspec_install_update").execute("u4", { confirm: "1.16.1" });
	assert.deepEqual(f.calls.install, ["1.16.1"], "the approved run installs exactly that version");
	assert.ok(text(applied).indexOf("version before: 1.15.0") >= 0, "the answer names the version before");
	assert.ok(text(applied).indexOf("version after:") >= 0 && text(applied).indexOf("1.16.1") >= 0, "and the version after");
	rmSync(f.dir, { recursive: true, force: true });
});

// Measured 2026-11-09, in the first run that worked a real change through this tool. Two places it
// still reached for the shell: the instruction call, which the CLI refuses without --change while a
// second change is active, and opening or archiving a change, which had no action in the table at all.
test("an instruction names its change: refused among several, filled in when one is active", async () => {
	const many = fakeDeps();
	const root = scratchProject(["one-change", "two-change"]);
	const res = await tool(many, "openspec_query").execute("i1", { action: "instructions", args: { kind: "proposal" }, project: root });
	assert.match(text(res), /belong to one change/, "the refusal says an instruction belongs to one change: " + text(res).slice(0, 90));
	assert.ok(text(res).indexOf("one-change") >= 0 && text(res).indexOf("two-change") >= 0, "and it lists the active changes");
	assert.equal(many.calls.cli.length, 0, "nothing ran while the question was ambiguous");
	const one = fakeDeps();
	const solo = scratchProject(["only-change"]);
	await tool(one, "openspec_query").execute("i2", { action: "instructions", args: { kind: "proposal" }, project: solo });
	assert.deepEqual(one.calls.cli[0], ["instructions", "proposal", "--change", "only-change", "--json"], "one active change is named for the caller");
});

test("a change opens only on a name that is a name, and never over an existing one", async () => {
	const f = fakeDeps();
	const root = scratchProject(["taken-change"]);
	for (const bad of ["Bad Name", "snake_case", "with/slash", ".."]) {
		const res = await tool(f, "openspec_change").execute("n-" + bad, { action: "new", change: bad, project: root });
		assert.match(text(res), /kebab-case/, "refused " + JSON.stringify(bad) + ": " + text(res).slice(0, 80));
	}
	const taken = await tool(f, "openspec_change").execute("n5", { action: "new", change: "taken-change", project: root });
	assert.match(text(taken), /already exists/, "an existing change is refused, not merged into");
	const reserved = await tool(f, "openspec_change").execute("n6", { action: "new", change: "archive", project: root });
	assert.match(text(reserved), /not a change name/, "and the archive directory is not a name to take");
	assert.equal(f.calls.cli.length, 0, "none of that reached the CLI");
	await tool(f, "openspec_change").execute("n7", { action: "new", change: "fresh-change", project: root });
	assert.deepEqual(f.calls.cli[0], ["new", "change", "fresh-change", "--json"], "a clean name makes exactly one call, the argv the table builds");
});

test("an archive waits for the change name repeated and quotes the open rows first", async () => {
	const f = fakeDeps();
	const root = scratchProject(["one-change"]);
	const asked = await tool(f, "openspec_change").execute("a1", { action: "archive", change: "one-change", project: root });
	assert.match(text(asked), /needs confirm/, "the refusal says what it wants");
	assert.ok(text(asked).indexOf(String(FIXTURE_OPEN)) >= 0, "and it quotes the open rows: " + text(asked).slice(0, 160));
	assert.equal(f.calls.cli.length, 0, "nothing moved");
	const wrong = await tool(f, "openspec_change").execute("a2", { action: "archive", change: "one-change", confirm: "one-changes", project: root });
	assert.match(text(wrong), /needs confirm/, "a near miss is not the repeat");
	assert.equal(f.calls.cli.length, 0, "and still nothing moved");
	await tool(f, "openspec_change").execute("a3", { action: "archive", change: "one-change", confirm: "one-change", project: root });
	assert.deepEqual(f.calls.cli[0], ["archive", "one-change", "--json", "--yes"], "the exact name lets exactly one non-interactive confirmed call through");
});

// A query argument that belongs under args used to be dropped when it arrived at the top level, and the call
// then answered a different question than the one asked: measured 2026-11-09, validate given a top-level
// `item` ran `validate --all` and a one-change check reported the whole tree as its answer. A refusal costs
// a call; that shape costs an agent its confidence in every number it quoted from the run.
test("openspec_query refuses an argument that arrived at the top level", async () => {
	const f = fakeDeps();
	const root = scratchProject(["one-change"]);
	const shape = await tool(f, "openspec_query").execute("q1", { action: "validate", item: "one-change", project: root });
	assert.match(text(shape), /top level/, "the refusal names the shape that failed");
	assert.match(text(shape), /args/, "and says where the argument belongs");
	assert.equal(f.calls.cli.length, 0, "and nothing ran, so no wrong answer is possible");
	await tool(f, "openspec_query").execute("q2", { action: "validate", args: { item: "one-change" }, project: root });
	assert.equal(f.calls.cli.length, 1, "the right shape is taken at its word");
	assert.equal(f.calls.cli[0][0], "validate");
	assert.equal(f.calls.cli[0][1], "one-change", "one item, not --all");
	assert.equal(f.calls.cli[0].indexOf("--all"), -1, "and the whole tree is not what was asked for");
});

// --- the shell pointer (change the-openspec-skills-call-the-tools-not-the-shell, row 1.2): the hook blocks
// the first shell attempt of a covered question and lets the same command through a second time.
test("the shell pointer blocks the first run of a covered question and passes the repeat", async () => {
	const handlers = {};
	const lines = [];
	const cli = [];
	activate({
		registerTool: () => undefined,
		on: (name, h) => { handlers[name] = h; },
	}, {
		runCli: async (argv) => { cli.push(argv); return { code: 0, stdout: "{}", stderr: "", killed: false, failedToStart: null }; },
		cwd: () => process.cwd(),
		stateFile: join(tmpdir(), "openspec-pointer-" + process.pid + ".json"),
		log: (line) => { lines.push(line); },
	});
	assert.ok(handlers["tool_call"], "the extension subscribes to tool_call");
	const handle = handlers["tool_call"];
	const attempt = { toolName: "bash", toolCallId: "t1", input: { command: "cd /repo && openspec validate some-change --type change --strict --json" } };

	const first = await handle(attempt);
	assert.equal(first && first.block, true, "the first attempt is blocked: " + JSON.stringify(first));
	assert.ok(String(first.reason).indexOf('openspec_query({ action: "validate", args: { item: "some-change" } })') >= 0, "the reason carries the exact call: " + first.reason);
	assert.equal(cli.length, 0, "the CLI is not reached on a blocked attempt");

	const second = await handle(attempt);
	assert.equal(second, undefined, "the repeat of the same command runs");

	// The whole line is refused, and the refusal has to say so. Measured 2026-11-18 at call 3167 of this
	// session: a shell line asked a covered question and chained a `git commit` behind it; the block stopped the
	// line, and the commit was lost without a word - the next command's log is what showed it missing.
	const chained = await handle({ toolName: "bash", input: { command: "cd /repo && openspec status another-change --json && git commit -q -F /tmp/msg.txt" } });
	assert.ok(chained && chained.block, "a covered question chained to other commands is blocked: " + JSON.stringify(chained));
	assert.ok(/did not run/.test(String(chained.reason)), "the refusal says what did not run: " + chained.reason);
	assert.ok(String(chained.reason).includes("git commit -q -F /tmp/msg.txt"), "and names the part of the line that was lost with it: " + chained.reason);
	assert.ok(!/«cd \/repo»/.test(String(chained.reason)), "a directory change is not a lost command: " + chained.reason);
	const passed = lines.filter((l) => l.indexOf("openspec-pointer: the shell ran") === 0);
	assert.equal(passed.length, 1, "the pass is logged once: " + lines.join(" | "));
	assert.ok(passed[0].indexOf("openspec_query({ action: \"validate\"") >= 0, "the pass names the action that was offered first: " + passed[0]);
	assert.equal(lines.filter((l) => l.indexOf("openspec-pointer: a shell run of openspec validate was blocked") === 0).length, 1, "the block is logged too: " + lines.join(" | "));

	// what the pointer has no opinion about (init, store list and templates were the tool's own
	// answers before the evening was out - see the covered assertions below)
	assert.equal(await handle({ toolName: "bash", input: { command: "openspec update" } }), undefined, "refreshing generated files is not the tool's question");
	assert.equal(await handle({ toolName: "bash", input: { command: "openspec view" } }), undefined, "the interactive dashboard is not a question");
	assert.equal(await handle({ toolName: "bash", input: { command: "openspec store setup my-store" } }), undefined, "registering a store is the machine's business");
	assert.equal(await handle({ toolName: "read", input: { path: "tools/agent-extensions/workbench.ts" } }), undefined, "another tool is not bash");
	assert.equal(await handle({ toolName: "bash", input: {} }), undefined, "a bash call with no command is nobody's business");

	// a different command is a different first attempt
	const other = await handle({ toolName: "bash", input: { command: "openspec archive done-change --json --yes" } });
	assert.equal(other && other.block, true, "another command blocks on its own first attempt");
	assert.ok(String(other.reason).indexOf('openspec_change({ action: "archive", change: "done-change", confirm: "done-change" })') >= 0, "the archive pointer carries the confirm the tool asks for: " + other.reason);

	// the three verbs that became answers this evening
	const nowOurs = [
		["openspec store list --json", 'openspec_project({ action: "stores" })'],
		["openspec templates --json", 'openspec_project({ action: "templates" })'],
		['openspec init /srv/project --tools pi', 'openspec_project({ action: "init", project: "/srv/project", confirm: "/srv/project" })'],
	];
	for (const pair of nowOurs) {
		const r = await handle({ toolName: "bash", input: { command: pair[0] } });
		assert.equal(r && r.block, true, "covered now, so blocked once: " + pair[0]);
		assert.ok(String(r.reason).indexOf(pair[1]) >= 0, "the pointer names the call for " + pair[0] + ": " + r.reason);
	}
	// and the CLI's own help stays somebody's reading matter
	assert.equal(await handle({ toolName: "bash", input: { command: "openspec validate --help" } }), undefined, "the CLI's own help is not a question");
	assert.equal(await handle({ toolName: "bash", input: { command: "grep -rn openspec.validate .pi/skills/" } }), undefined, "a mention inside a command is not a run");
});

// --- the three project questions that were steps in the shell (change one-openspec-skill-carries-the-pipeline, rows 1.2-1.5)
test("the project tool answers stores and templates, and refuses to make a root without the path repeated", async () => {
	const f = fakeDeps({ cliStdout: JSON.stringify({ stores: [], status: [] }) });
	const project = tool(f, "openspec_project");

	const stores = await project.execute("p1", { action: "stores" });
	assert.deepEqual(f.calls.cli[f.calls.cli.length - 1], ["store", "list", "--json"], "the CLI is asked the way it declares the question");
	assert.match(text(stores), /stores/, "the CLI's own words come through: " + text(stores).split("\n")[0]);

	// The answer itself is not what this row holds: the row is about the argv the CLI is asked with, and the
	// assertion below reads it from the recorded calls. The call is the point, so no name is given to its text.
	await project.execute("p2", { action: "templates" });
	assert.deepEqual(f.calls.cli[f.calls.cli.length - 1], ["templates", "--json"]);
	const withSchema = await project.execute("p3", { action: "templates", schema: "spec-driven" });
	assert.deepEqual(f.calls.cli[f.calls.cli.length - 1], ["templates", "--json", "--schema", "spec-driven"], "the schema is the CLI's own argument");
	assert.ok(!text(withSchema).startsWith("openspec_project:"), "a read answers, it does not refuse: " + text(withSchema).slice(0, 60));

	const before = f.calls.cli.length;
	const noPath = await project.execute("p4", { action: "init" });
	assert.match(text(noPath), /needs the project in project, given as its absolute path/, "a relative or missing project is refused by name: " + text(noPath).slice(0, 96));
	const noConfirm = await project.execute("p5", { action: "init", project: "/srv/project" });
	assert.match(text(noConfirm), /confirm repeats that path exactly/, "the write waits for the path repeated: " + text(noConfirm).slice(0, 90));
	assert.match(text(noConfirm), /--tools none/, "and says what it would configure: " + text(noConfirm).slice(0, 160));
	assert.equal(f.calls.cli.length, before, "no CLI ran for either refusal");

	const done = await project.execute("p6", { action: "init", project: "/srv/project", confirm: "/srv/project" });
	assert.deepEqual(f.calls.cli[before], ["init", "/srv/project", "--tools", "none"], "the one write runs once, with no agent instruction files");
	assert.equal(f.calls.cli.length, before + 1, "and exactly once");
	assert.equal(done.details.created, true, "the answer says a root was created");
	assert.equal(done.details.agentFiles, "none", "and names what it refused to configure");
});

test("the guidelines carry the pipeline and the store, so no skill has to restate them", async () => {
	const f = fakeDeps();
	const q = tool(f, "openspec_query");
	const joined = (q.promptGuidelines || []).join("\n");
	assert.match(joined, /propose .* apply .* archive/, "the order of the pipeline is in the guidance: " + joined.slice(0, 120));
	assert.match(joined, /Implementation belongs to the apply step/, "and the boundary is stated, not implied");
	assert.match(joined, /action=instructions with kind/, "the artifact guidance is named as a call, not a skill");
	assert.match(joined, /A store is an argument/, "the store rule is one line, not twelve recipes");
	const project = tool(f, "openspec_project");
	assert.match((project.promptGuidelines || []).join("\n"), /Never initialize on the side/, "the no-side-initialization rule is where the write lives");
	const change = tool(f, "openspec_change");
	assert.ok((change.parameters.properties.store || {}).type === "string", "the writes take the store as an argument");
	assert.ok((q.parameters.properties.args || {}).description.indexOf("store") >= 0, "and the query says so in its own argument description");
});

test("a store given to a call arrives on the CLI line, and a call whose CLI has no store refuses it", async () => {
	const f = fakeDeps();
	const root = scratchProject(["alpha-change"]);
	const q = tool(f, "openspec_query");
	await q.execute("s1", { action: "changes", project: root, args: { store: "team-store" } });
	const line = f.calls.cli[f.calls.cli.length - 1];
	assert.deepEqual(line.slice(line.length - 2), ["--store", "team-store"], "the flag arrives last, where the CLI wants it: " + line.join(" "));
	assert.deepEqual(line.slice(0, 2), ["list", "--json"], "and the question itself is unchanged: " + line.join(" "));
	const refused = await q.execute("s2", { action: "doctor", project: root, args: { storey: "misspelled" } });
	assert.match(text(refused), /does not take storey/, "an argument the action does not declare is refused, not dropped: " + text(refused).slice(0, 90));
});

// --- one call answers a batch, and the whole-change answer (change
// one-openspec-call-answers-a-batch-or-a-whole-change, rows 1.1-1.3, 2.1)

const STATUS_JSON = JSON.stringify({
	changeName: "one-change",
	schemaName: "spec-driven",
	planningHome: { kind: "repo", root: "THE-PROCESS-ROOT", changesDir: "openspec/changes", defaultSchema: "spec-driven" },
	changeRoot: "openspec/changes/one-change",
	isComplete: true,
	artifacts: [
		{ id: "proposal", outputPath: "proposal.md", status: "done", requires: [] },
		{ id: "specs", outputPath: "specs/**/*.md", status: "done", requires: ["proposal"] },
		{ id: "design", outputPath: "design.md", status: "done", requires: ["proposal"] },
		{ id: "tasks", outputPath: "tasks.md", status: "done", requires: ["specs", "design"] },
	],
	root: { path: "THE-PROCESS-ROOT", source: "nearest" },
});

const VALIDATE_OK = JSON.stringify({ items: [{ id: "one-change", type: "change", valid: true, issues: [] }], summary: { totals: { items: 1, passed: 1, failed: 0 } }, version: "1.0" });

function cliStdoutFor(argv) {
	if (argv[0] === "status") return STATUS_JSON;
	if (argv[0] === "validate") return VALIDATE_OK;
	return "{\"ok\":true}";
}

function listFiles(dir, base, out) {
	for (const entry of readdirSync(dir, { withFileTypes: true })) {
		const p = join(dir, entry.name);
		if (entry.isDirectory()) listFiles(p, base, out);
		else out.push(relative(base, p) + " " + shaOf(p));
	}
	return out.sort();
}

test("a batch of questions comes back under its own headings, in the order asked, from one call", async () => {
	const root = scratchProject(["one-change", "second-change"]);
	const f = fakeDeps({ cliAnswer: (argv) => ({ code: 0, stdout: cliStdoutFor(argv), stderr: "", killed: false, failedToStart: null }) });
	const res = await tool(f, "openspec_query").execute("b1", {
		calls: [{ action: "changes" }, { action: "rows", args: { change: "one-change" } }, { action: "context" }],
		project: root,
	});
	const body = text(res);
	assert.ok(body.startsWith("=== 1 of 3: changes ===\n"), "the first heading stands over the first answer: " + body.slice(0, 30));
	assert.ok(body.indexOf("=== 2 of 3: rows change=one-change ===") > body.indexOf("=== 1 of 3"), "the second question keeps the caller's order and names its change");
	assert.ok(body.indexOf("=== 3 of 3: context ===") > body.indexOf("=== 2 of 3"), "and the third keeps it too");
	assert.ok(body.indexOf("one-change: " + FIXTURE_OPEN + " open of") >= 0, "the counts ride inside the answer they came from: " + body.split("\n")[1]);
	assert.ok(body.indexOf("Verify: ") >= 0, "the rows answer carries the Verify lines it asked for");
	assert.equal(res.details.cliRuns, 3, "one CLI run per question, no more");
	assert.equal(res.details.questions, 3, "the call says how many questions it answered");
	assert.equal(f.calls.cli.length, 3, "and the CLI was asked exactly that");
	rmSync(root, { recursive: true, force: true });
	rmSync(f.dir, { recursive: true, force: true });
});

test("a batch over the cap is refused whole, naming its length, and 0 commands run", async () => {
	const root = scratchProject(["one-change"]);
	const f = fakeDeps({ cliAnswer: () => ({ code: 0, stdout: "{\"ok\":true}", stderr: "", killed: false, failedToStart: null }) });
	const asked = [];
	for (let i = 0; i < core.MAX_BATCH_CALLS + 1; i++) asked.push({ action: "changes" });
	const res = await tool(f, "openspec_query").execute("b2", { calls: asked, project: root });
	const body = text(res);
	assert.match(body, new RegExp("batch of " + asked.length + " questions"), "the refusal states the length it was given: " + body.slice(0, 90));
	assert.match(body, new RegExp("cap this call answers at once \\(" + core.MAX_BATCH_CALLS + "\\)"), "and names the cap it broke: " + body.slice(0, 140));
	assert.match(body, /0 commands ran/, "and says plainly that nothing ran");
	assert.equal(f.calls.cli.length, 0, "0 CLI runs for a refused batch");
	assert.equal(res.details.cliRuns, 0, "the details agree with the sentence the reader reads");
	rmSync(root, { recursive: true, force: true });
	rmSync(f.dir, { recursive: true, force: true });
});

test("one malformed element answers as it would alone, and the rest of the batch is answered", async () => {
	const root = scratchProject(["one-change"]);
	const f = fakeDeps({ cliAnswer: (argv) => ({ code: 0, stdout: cliStdoutFor(argv), stderr: "", killed: false, failedToStart: null }) });
	const res = await tool(f, "openspec_query").execute("b3", {
		calls: [{ action: "no-such-action" }, { action: "changes" }, { action: "rows", args: { change: "one-change" }, item: "stray" }],
		project: root,
	});
	const body = text(res);
	assert.match(body, /unknown action "no-such-action"/, "the bad question answers with the refusal it would get alone: " + body.slice(0, 120));
	assert.ok(body.indexOf("=== 2 of 3: changes ===") > 0 && body.indexOf("one-change: " + FIXTURE_OPEN + " open of") > 0, "the next question is still answered");
	assert.match(body, /"item" arrived at the top level of batch element 3/, "an argument outside args is refused for that element alone, in the words the single call uses: " + body.slice(-160));
	assert.equal(res.details.refused, 2, "two elements refused");
	assert.equal(res.details.answered, 1, "one answered");
	assert.equal(res.details.cliRuns, 1, "and only the answered one reached the CLI");
	rmSync(root, { recursive: true, force: true });
	rmSync(f.dir, { recursive: true, force: true });
});

test("a batch that asks every read action the tool has changes no byte of the project", async () => {
	const root = scratchProject(["one-change", "second-change"]);
	mkdirSync(join(root, "openspec", "changes", "one-change", "specs", "probe-capability"), { recursive: true });
	writeFileSync(join(root, "openspec", "changes", "one-change", "specs", "probe-capability", "spec.md"), "# Delta\n");
	writeFileSync(join(root, "openspec", "changes", "one-change", "proposal.md"), "# Proposal\n");
	const before = listFiles(root, root, []);
	const asks = Object.keys(core.ACTIONS).filter(core.isReadOnlyAction).map((action) => {
		const args = {};
		if (action === "rows" || action === "linked") args.change = "one-change";
		if (action === "show" || action === "spec" || action === "validate") args.item = "one-change";
		if (action === "instructions") args.kind = "proposal";
		return { action: action, args: args };
	});
	assert.ok(asks.length <= core.MAX_BATCH_CALLS, "every read action fits in one batch: " + asks.length + " against the cap " + core.MAX_BATCH_CALLS);
	const f = fakeDeps({ cliAnswer: (argv) => ({ code: 0, stdout: cliStdoutFor(argv), stderr: "", killed: false, failedToStart: null }) });
	const res = await tool(f, "openspec_query").execute("b4", { calls: asks, project: root });
	const body = text(res);
	for (const heading of asks.map((_a, i) => "=== " + (i + 1) + " of " + asks.length + ":")) {
		assert.ok(body.indexOf(heading) >= 0, "every question carries its own heading, saw " + heading);
	}
	assert.equal(f.calls.cli.length, asks.length, "one run per question: " + f.calls.cli.length);
	assert.deepEqual(listFiles(root, root, []), before, "the project is byte-for-byte what it was before the batch");
	rmSync(root, { recursive: true, force: true });
	rmSync(f.dir, { recursive: true, force: true });
});

// --- a call that carries both an action and a list answers both of them (change
// batch-answers-the-whole-question, rows 1.1-1.4). Measured 2026-11-13: a call asking `validate` at the top
// level and `rows` in the list answered the rows alone, and the agent paid two further calls for the question
// the tool had dropped - the second of them for an argument name that action does not read.

// The argument shape that cost two calls of one session's 200 (the transcript of 2026-11-15, #661): a list of
// questions was refused because the schema demanded an `action` the caller had already given inside the list.
test("the read door's schema stops demanding a repeated action (2.1)", () => {
	const q = tool(fakeDeps(), "openspec_query");
	const required = q.parameters.required || [];
	assert.ok(!required.includes("action"), "a list of questions is a whole call, so the schema does not require action on top of it: " + JSON.stringify(required));
	assert.ok(q.parameters.properties.calls, "and the list is still offered in the argument list: " + Object.keys(q.parameters.properties).join(", "));
});

test("a call that carries only the list is answered in full, in the order given (2.2)", async () => {
	const root = scratchProject(["one-change", "second-change"]);
	const f = fakeDeps({ cliAnswer: (argv) => ({ code: 0, stdout: cliStdoutFor(argv), stderr: "", killed: false, failedToStart: null }) });
	const res = await tool(f, "openspec_query").execute("b7", {
		calls: [{ action: "changes" }, { action: "rows", args: { change: "one-change" } }, { action: "context" }],
		project: root,
	});
	const body = text(res);
	assert.ok(!res.details.refused, "no refusal for want of a question outside the list: " + body.split("\n")[0]);
	assert.match(body, /1 of 3: changes/, "the first element keeps its heading: " + body.split("\n").slice(0, 2).join(" / "));
	assert.match(body, /2 of 3: rows/, "the second is answered under its own heading: " + body.split("\n").filter((l) => /^=== /.test(l)).join(" / "));
	assert.match(body, /3 of 3: context/, "and the third: " + body.split("\n").filter((l) => /^=== /.test(l)).join(" / "));
});

test("a call that asks nothing at all names the two arguments it could have carried (2.2)", async () => {
	const root = scratchProject(["one-change"]);
	const f = fakeDeps({ cliAnswer: (argv) => ({ code: 0, stdout: cliStdoutFor(argv), stderr: "", killed: false, failedToStart: null }) });
	const res = await tool(f, "openspec_query").execute("b8", { project: root });
	assert.ok(res.details.refused, "a call that carries neither an action nor a list is refused, not answered empty: " + text(res).split("\n")[0]);
	const body = text(res);
	assert.match(body, /action/, "and the refusal names the first argument it could have taken: " + body.split("\n")[0]);
	assert.match(body, /calls/, "and the second: " + body.split("\n")[0]);
	assert.equal(res.details.cliRuns, 0, "and nothing ran for it: " + JSON.stringify(res.details.argv || null));
});

test("the read door's description says a list without its own action is answered (2.3)", () => {
	const q = tool(fakeDeps(), "openspec_query");
	assert.match(q.description, /a list of questions[^.]*without[^.]*action[^.]*is answered|without its own action[^.]*answered|the list alone is a complete call/i, "the description carries the shape the caller can reach for: " + q.description.slice(0, 400));
	const callsText = q.parameters.properties.calls.description;
	assert.match(callsText, /without its own action|the list alone/, "and the list's own argument text says the same: " + callsText.slice(0, 300));
	assert.doesNotMatch(callsText, /which the schema requires/, "and no longer claims the schema requires the action it does not: " + callsText.slice(0, 300));
	console.log("DESCRIPTION LENGTH openspec_query now: " + q.description.length + " characters; calls argument text: " + callsText.length);
});

test("an action and a list come back as one answered batch", async () => {
	const root = scratchProject(["one-change", "second-change"]);
	const f = fakeDeps({ cliAnswer: (argv) => ({ code: 0, stdout: cliStdoutFor(argv), stderr: "", killed: false, failedToStart: null }) });
	const res = await tool(f, "openspec_query").execute("b5", {
		action: "changes",
		calls: [{ action: "rows", args: { change: "one-change" } }, { action: "context" }],
		project: root,
	});
	const body = text(res);
	assert.ok(body.startsWith("=== 1 of 3: changes ===\n"), "the call's own question leads the batch: " + body.slice(0, 40));
	assert.ok(body.includes("=== 2 of 3: rows change=one-change ==="), "the list keeps its order after it: " + body.slice(0, 200));
	assert.ok(body.includes("=== 3 of 3: context ==="), "and the last question of the list is answered too");
	assert.match(body, /the call's own action "changes" ran as question 1 of the batch/, "the answer says what it ran: " + body.slice(0, 200));
	assert.equal(res.details.questions, 3, "the call answered three questions");
	assert.equal(f.calls.cli.length, 3, "three CLI runs for three questions");
	rmSync(root, { recursive: true, force: true });
	rmSync(f.dir, { recursive: true, force: true });
});

test("a question carried by both the action and the list is answered once", async () => {
	const root = scratchProject(["one-change", "second-change"]);
	const f = fakeDeps({ cliAnswer: (argv) => ({ code: 0, stdout: cliStdoutFor(argv), stderr: "", killed: false, failedToStart: null }) });
	const res = await tool(f, "openspec_query").execute("b6", {
		action: "changes",
		calls: [{ action: "changes" }, { action: "context" }],
		project: root,
	});
	const body = text(res);
	assert.ok(body.startsWith("=== 1 of 2: changes ===\n"), "two questions, not three: " + body.slice(0, 40));
	assert.equal((body.match(/=== \d+ of 2:/g) || []).length, 2, "no heading for a question that was not run: " + body.slice(0, 200));
	assert.match(body, /already in the list/, "and the answer says the question was asked once: " + body.slice(0, 200));
	assert.equal(res.details.questions, 2);
	rmSync(root, { recursive: true, force: true });
	rmSync(f.dir, { recursive: true, force: true });
});

test("a batch at the cap plus the call's own action is refused whole, naming the count it reached", async () => {
	const root = scratchProject(["one-change"]);
	const f = fakeDeps({ cliAnswer: (argv) => ({ code: 0, stdout: cliStdoutFor(argv), stderr: "", killed: false, failedToStart: null }) });
	const asked = [];
	for (let i = 0; i < core.MAX_BATCH_CALLS; i++) asked.push({ action: "changes" });
	const res = await tool(f, "openspec_query").execute("b7", { action: "context", calls: asked, project: root });
	assert.match(text(res), new RegExp("batch of " + (core.MAX_BATCH_CALLS + 1) + " questions"), "the cap counts the call's own question too: " + text(res).slice(0, 120));
	assert.match(text(res), new RegExp("\\(" + core.MAX_BATCH_CALLS + "\\)"), "and names the cap");
	assert.equal(f.calls.cli.length, 0, "0 commands run for a refused batch");
	rmSync(root, { recursive: true, force: true });
	rmSync(f.dir, { recursive: true, force: true });
});

test("a batch one short of the cap plus the call's own action is answered whole", async () => {
	const root = scratchProject(["one-change"]);
	const f = fakeDeps({ cliAnswer: (argv) => ({ code: 0, stdout: cliStdoutFor(argv), stderr: "", killed: false, failedToStart: null }) });
	const asked = [];
	for (let i = 0; i < core.MAX_BATCH_CALLS - 1; i++) asked.push({ action: "changes" });
	const res = await tool(f, "openspec_query").execute("b8", { action: "context", calls: asked, project: root });
	const body = text(res);
	assert.ok(body.startsWith("=== 1 of " + core.MAX_BATCH_CALLS + ": context ===\n"), "the action's question is the first of " + core.MAX_BATCH_CALLS + ": " + body.slice(0, 40));
	assert.equal(res.details.questions, core.MAX_BATCH_CALLS, "the call answered the whole batch up to the cap");
	rmSync(root, { recursive: true, force: true });
	rmSync(f.dir, { recursive: true, force: true });
});

test("the tool states that a call carrying both an action and a list answers the action first", () => {
	const f = fakeDeps({});
	const t = tool(f, "openspec_query");
	const hit = (t.promptGuidelines || []).filter((g) => /answers the action first/i.test(g));
	assert.ok(hit.length >= 1, "a promptGuidelines entry must state the rule an agent will read: " + JSON.stringify(t.promptGuidelines));
	rmSync(f.dir, { recursive: true, force: true });
});

test("linked answers the whole change: five parts, each stamped with where it came from", async () => {
	const root = scratchProject(["one-change"]);
	mkdirSync(join(root, "openspec", "changes", "one-change", "specs", "probe-capability"), { recursive: true });
	writeFileSync(join(root, "openspec", "changes", "one-change", "specs", "probe-capability", "spec.md"), "# probe-capability Specification Delta\n");
	const f = fakeDeps({ cliAnswer: (argv) => ({ code: 0, stdout: cliStdoutFor(argv), stderr: "", killed: false, failedToStart: null }) });
	const res = await tool(f, "openspec_query").execute("l1", { action: "linked", args: { change: "one-change" }, project: root });
	const body = text(res);
	assert.match(body, /^Linked answer for one-change/, "the answer says what it is: " + body.slice(0, 40));
	assert.match(body, /identity \(from openspec status --change one-change --json\):\n  change: one-change; schema: spec-driven/, "identity in the CLI's own words");
	assert.match(body, /artifacts \(from openspec status --change one-change --json\):\n  proposal: done/, "artifact states in the CLI's own words");
	assert.ok(body.indexOf("open rows (from openspec/changes/one-change/tasks.md): " + FIXTURE_OPEN + " of") >= 0, "the open rows come from the file, stamped with its path: " + body.slice(0, 300));
	assert.ok(body.indexOf("Verify: ") > 0, "with the Verify lines they demand");
	assert.match(body, /delta capabilities \(under openspec\/changes\/one-change\/specs\/\):\n  probe-capability - specs\/probe-capability\/spec.md/, "the capabilities the delta touches, read from the change directory");
	assert.ok(body.indexOf("validation (from openspec validate one-change --type change --strict --json): passed (1 of 1 items)") >= 0, "validation in the same call: " + body.split("\n").filter((l) => l.indexOf("validation") === 0).join(" | "));
	assert.ok(body.indexOf("counts (from openspec/changes/one-change/tasks.md): " + FIXTURE_OPEN + " open, " + FIXTURE_DONE + " closed") >= 0, "and the counts the report quotes");
	assert.equal(res.details.cliRuns, 2, "status and validation: two runs, no more");
	assert.equal(res.details.capabilities, 1, "the capability count is in the details too");
	rmSync(root, { recursive: true, force: true });
	rmSync(f.dir, { recursive: true, force: true });
});

test("a change with no delta and a validation that refuses still answers its other parts", async () => {
	const root = scratchProject(["one-change"]);
	const f = fakeDeps({
		cliAnswer: (argv) => {
			if (argv[0] === "validate") {
				return { code: 1, stdout: JSON.stringify({ items: [{ id: "one-change", issues: [{ level: "ERROR", path: "specs/x/spec.md", message: "must include at least one scenario" }] }], summary: { totals: { items: 1, passed: 0, failed: 1 } } }), stderr: "", killed: false, failedToStart: null };
			}
			return { code: 0, stdout: cliStdoutFor(argv), stderr: "", killed: false, failedToStart: null };
		},
	});
	const res = await tool(f, "openspec_query").execute("l2", { action: "linked", args: { change: "one-change" }, project: root });
	const body = text(res);
	assert.match(body, /delta capabilities \(under openspec\/changes\/one-change\/specs\/\):\n  no specs\/ directory for this change: its delta touches no capability/, "the missing part says what it is, in words");
	assert.ok(body.indexOf("validation (from openspec validate one-change --type change --strict --json): refused - openspec exited 1: ERROR specs/x/spec.md: must include at least one scenario") >= 0, "a refused validation is the CLI own sentence, not silence: " + body.split("\n").filter((l) => l.indexOf("validation") === 0).join(" | "));
	assert.match(body, /identity \(from openspec status/, "and the other parts are still answered");
	assert.ok(body.indexOf("counts (from openspec/changes/one-change/tasks.md): " + FIXTURE_OPEN + " open") >= 0, "down to the counts");
	rmSync(root, { recursive: true, force: true });
	rmSync(f.dir, { recursive: true, force: true });
});

test("the CLI is run in the project the call names, not in the directory this process sits in", async () => {
	const here = scratchProject(["this-repo-change"]);
	const there = scratchProject(["elsewhere-change"]);
	const f = fakeDeps({
		cliAnswer: (_argv, cwd) => ({ code: 0, stdout: JSON.stringify({ answeredFrom: cwd || "the-process-directory" }, null, 0), stderr: "", killed: false, failedToStart: null }),
	});
	f.deps.cwd = () => here;
	const res = await tool(f, "openspec_query").execute("r1", { action: "status", project: there });
	const body = text(res);
	assert.ok(body.indexOf(there) >= 0, "the child was spawned in the root the call named: " + body.slice(0, 160));
	assert.ok(body.indexOf(here) < 0, "and this process's own directory never leaks into the answer: " + body.slice(0, 200));
	assert.equal(f.calls.cwd[f.calls.cwd.length - 1], there, "the working directory the child was given");
	rmSync(here, { recursive: true, force: true });
	rmSync(there, { recursive: true, force: true });
	rmSync(f.dir, { recursive: true, force: true });
});

test("openspec_query refuses a write action and runs nothing, whoever asks", async () => {
	const root = scratchProject(["one-change"]);
	const f = fakeDeps({ cliAnswer: () => ({ code: 0, stdout: "{\"archived\":true}", stderr: "", killed: false, failedToStart: null }) });
	const q = tool(f, "openspec_query");
	for (const pair of [["archive", { change: "one-change" }], ["new", { name: "a-new-change" }], ["init", { path: root }]]) {
		const res = await q.execute("w-" + pair[0], { action: pair[0], args: pair[1], project: root });
		assert.match(text(res), /openspec_query never writes/, pair[0] + " is refused in plain words: " + text(res).slice(0, 120));
		assert.match(text(res), new RegExp("openspec_" + (pair[0] === "init" ? "project" : "change")), pair[0] + " is sent to the tool that asks for the named word first");
	}
	assert.equal(f.calls.cli.length, 0, "and not one command ran: " + JSON.stringify(f.calls.cli));
	assert.ok(!q.parameters.properties.action.enum.includes("archive"), "the schema no longer offers a write as something this call can ask");
	assert.ok(q.parameters.properties.action.enum.includes("changes"), "while the reads stay in the schema");
	rmSync(root, { recursive: true, force: true });
	rmSync(f.dir, { recursive: true, force: true });
});

// --- the hand tick (change the-tool-surface-pays-for-itself, rows 7.1 and 7.2): a call that closes a row's box
// without carrying its evidence is met by the tool that writes the evidence. Measured 2026-11-12 over three
// transcripts: 16 rows ticked this way, 9 closed by the closer.
test("a row ticked by hand meets the closer first, and the repeat of the same call runs", async () => {
	const root = mkdtempSync(join(tmpdir(), "openspec-rowtick-"));
	const changeDir = join(root, "openspec", "changes", "one-change");
	mkdirSync(changeDir, { recursive: true });
	const file = join(changeDir, "tasks.md");
	const text = [
		"# Tasks",
		"",
		"## 1. The group",
		"",
		"- [ ] 1.1 Close a row by hand.",
		"      Verify: the refusal names the row and the call that closes it.",
		"- [x] 1.2 Already closed, with its note.",
		"",
	].join("\n");
	writeFileSync(file, text);
	const handlers = {};
	const lines = [];
	const cli = [];
	activate({ registerTool: () => undefined, on: (name, h) => { handlers[name] = h; } }, {
		runCli: async (argv) => { cli.push(argv); return { code: 0, stdout: "{}", stderr: "", killed: false, failedToStart: null }; },
		cwd: () => root,
		log: (line) => { lines.push(line); },
		stateFile: join(root, "state.json"),
	});
	const handle = handlers["tool_call"];
	const flip = {
		toolName: "edit",
		toolCallId: "t1",
		input: { path: file, edits: [{ oldText: "- [ ] 1.1 Close a row by hand.", newText: "- [x] 1.1 Close a row by hand." }] },
	};

	const first = await handle(flip);
	assert.equal(first && first.block, true, "the hand tick is blocked: " + JSON.stringify(first));
	assert.ok(/openspec_row_close/.test(first.reason), "the reason names the closer: " + first.reason.slice(0, 200));
	assert.ok(first.reason.indexOf('change: "one-change"') >= 0 && first.reason.indexOf('row: "1.1"') >= 0, "and the exact arguments: " + first.reason);
	assert.ok(first.reason.indexOf("the refusal names the row and the call that closes it") >= 0, "and quotes that row's Verify line: " + first.reason);
	assert.equal(cli.length, 0, "no command ran");

	const prose = { toolName: "edit", toolCallId: "t2", input: { path: file, edits: [{ oldText: "# Tasks", newText: "# Tasks and notes" }] } };
	assert.equal(await handle(prose), undefined, "an edit of prose in the same file is nobody's business");
	const proposal = { toolName: "write", toolCallId: "t3", input: { path: join(changeDir, "proposal.md"), content: "# Why\n" } };
	assert.equal(await handle(proposal), undefined, "an artifact body is written by hand: no verb of ours owns that");
	const other = { toolName: "edit", toolCallId: "t4", input: { path: join(root, "notes.md"), edits: [{ oldText: "- [ ] 9.9 Elsewhere.", newText: "- [x] 9.9 Elsewhere." }] } };
	assert.equal(await handle(other), undefined, "a checkbox outside openspec/changes is not a task row");

	const again = await handle(flip);
	assert.equal(again, undefined, "the same call a second time runs: the guard is a pointer with a memory, not a lock");
	assert.ok(lines.some((l) => l.indexOf("openspec-rowtick: allowed the second time") === 0), "and the pass says what it let through without evidence: " + lines.join(" | "));
	assert.equal(lines.filter((l) => l.indexOf("openspec-rowtick: a hand tick") === 0).length, 1, "the refusal is logged once: " + lines.join(" | "));

	// A whole-file write that reticks an open row is met the same way - on a row nobody has been refused about
	// yet, because the guard refuses a row once per session whatever tool it arrives in.
	const second = join(root, "openspec", "changes", "second-change");
	mkdirSync(second, { recursive: true });
	writeFileSync(join(second, "tasks.md"), text);
	const rewrite = { toolName: "write", toolCallId: "t5", input: { path: join(second, "tasks.md"), content: text.replace("- [ ] 1.1", "- [x] 1.1") } };
	const fifth = await handle(rewrite);
	assert.equal(fifth && fifth.block, true, "a write that reticks a row the file holds open is met the same way");
	assert.ok(fifth.reason.indexOf("1.1") >= 0, "and it names which row it came to tick: " + fifth.reason.slice(0, 200));

	const rewriteAgain = { toolName: "write", toolCallId: "t6", input: { path: join(second, "tasks.md"), content: text.replace("- [ ] 1.1", "- [x] 1.1") } };
	assert.equal(await handle(rewriteAgain), undefined, "a row is refused once, no matter which tool brings it the second time");

	rmSync(root, { recursive: true, force: true });
});


// Rows 2.1, 3.1 and 3.2 of descriptions-name-what-they-replace. A description is the whole interface
// before the first call: the wasted shell run is prevented in the text, or it is not prevented at all.
test("every tool description names the shell call it stands in for (2.1)", () => {
	const f = fakeDeps();
	const expects = [
		["openspec_query", /In the shell this is `openspec /],
		["openspec_row_close", /In the shell this is/],
		["openspec_change", /In the shell this is `openspec /],
		["openspec_project", /In the shell this is `openspec /],
		["openspec_install_state", /In the shell this is/],
		["openspec_install_update", /In the shell this is `openspec /],
	];
	for (const pair of expects) {
		const description = tool(f, pair[0]).description;
		assert.match(description, pair[1], pair[0] + ": the description must name the shell call it replaces");
	}
	rmSync(f.dir, { recursive: true, force: true });
});

test("the two tools about the install are named for the install (3.1)", () => {
	const f = fakeDeps();
	const names = f.tools.map((t) => t.name);
	assert.ok(names.indexOf("openspec_install_state") >= 0, "the state tool is named for the install: " + names.join(", "));
	assert.ok(names.indexOf("openspec_install_update") >= 0, "the update tool is named for the install: " + names.join(", "));
	const stale = names.filter((n) => /^openspec_tool_/.test(n));
	assert.deepEqual(stale, [], "the old names are gone: " + names.join(", "));
	rmSync(f.dir, { recursive: true, force: true });
});

test("the project argument is `project`, and no property of these tools is `path` (3.2)", async () => {
	const f = fakeDeps();
	const offenders = [];
	for (const t of f.tools) {
		const props = (t.parameters && t.parameters.properties) || {};
		if (Object.prototype.hasOwnProperty.call(props, "path")) offenders.push(t.name);
	}
	assert.deepEqual(offenders, [], "no tool of this extension offers a property named path: " + offenders.join(", "));
	const root = scratchProject(["alpha-change"]);
	const res = await tool(f, "openspec_query").execute("c1", { action: "changes", project: root });
	assert.ok(text(res).indexOf("alpha-change: ") >= 0, "the project argument answers for the named repository: " + text(res).split("\n")[0]);
	rmSync(root, { recursive: true, force: true });
	rmSync(f.dir, { recursive: true, force: true });
});

// --- the criterion reaches the agent whole: in the rows answer, in the whole-change answer, and in the
// refusal of a close without evidence (change rows-answer-carries-the-verify-line, rows 1.3-1.5). Measured
// 2026-11-13: 6 of 28 wasted calls were a shell read of a tasks.md, each one starting where a quoted Verify
// stopped mid-sentence.

const WRAP_TASKS = [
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

function wrapProject() {
	const root = scratchProject(["wrap-change"]);
	writeFileSync(join(root, "openspec", "changes", "wrap-change", "tasks.md"), WRAP_TASKS);
	return root;
}

function wrapDeps() {
	return fakeDeps({ cliAnswer: (argv) => ({ code: 0, stdout: cliStdoutFor(argv), stderr: "", killed: false, failedToStart: null }) });
}

test("the rows answer carries a wrapped criterion whole (1.3)", async () => {
	const root = wrapProject();
	const f = wrapDeps();
	const res = await tool(f, "openspec_query").execute("v1", { action: "rows", args: { change: "wrap-change" }, project: root });
	const body = text(res);
	assert.match(body, /1 open of 2 tasks \(1 closed\)/, "the counts stay the counts: " + body.split("\n")[0]);
	assert.match(body, /zephyr-line\./, "the word that lives only on the wrapped line reaches the agent: " + body.slice(0, 500));
	rmSync(root, { recursive: true, force: true });
	rmSync(f.dir, { recursive: true, force: true });
});

test("the whole-change answer carries the criterion whole too (1.4)", async () => {
	const root = wrapProject();
	const f = wrapDeps();
	const res = await tool(f, "openspec_query").execute("v2", { action: "linked", args: { change: "wrap-change" }, project: root });
	assert.match(text(res), /zephyr-line\./, "the open-rows part of the linked answer holds the whole sentence: " + text(res).slice(0, 500));
	rmSync(root, { recursive: true, force: true });
	rmSync(f.dir, { recursive: true, force: true });
});

test("the closer quotes the whole criterion when it refuses a tick without evidence (1.5)", async () => {
	const root = wrapProject();
	const f = wrapDeps();
	const res = await tool(f, "openspec_row_close").execute("v3", { change: "wrap-change", row: "1.1", evidence: "", project: root });
	const body = text(res);
	assert.match(body, /Verify line: the answer names the field it looked for/, "the refusal quotes the criterion from its own start: " + body.slice(0, 300));
	assert.match(body, /zephyr-line\./, "and quotes it whole: " + body.slice(-300));
	rmSync(root, { recursive: true, force: true });
	rmSync(f.dir, { recursive: true, force: true });
});

test("the query description names the shell read it replaces, and the read it does not (11)", () => {
	// Measured 2026-11-14 over the last 100 calls of a live session: five shell runs of openspec
	// files, three of them asking for a row count this tool answers. The description has named the
	// CLI verbs since change descriptions-name-what-they-replace; the file read was still unnamed,
	// so the sentence below is the one that had been missing.
	const f = fakeDeps();
	const d = String(tool(f, "openspec_query").description);
	assert.match(d, /tasks\.md/, "the description names the file an agent reaches for with a grep");
	assert.match(d, /counting lines|counts them/, "and says the count is this call's own question: " + d.slice(0, 200));
	assert.match(d, /full-text search of the archive/, "and draws the line where the shell is the right door");
	rmSync(f.dir, { recursive: true, force: true });
});

// ---------- openspec-tool-answers-narrowed-and-described ----------
// The bound (24,000 characters) stays; what changes is that a question too big for it is asked again in
// the CLI's own narrowed shape. Measured 2026-11-14 on this repository's biggest spec, telegram-bridge:
// 153,615 characters whole, 49,743 with --requirements, 1,148 for one requirement, and 88 of its 122
// requirement names in the clipped answer, the newest requirement among the ones cut.

// A CLI that answers like the installed one: the whole spec JSON, or the narrowed one, or one requirement
// in the spec's own markdown, according to the argv it was given.
function specCli(wholeChars, titles) {
	const whole = JSON.stringify({ id: "big", requirementCount: titles.length, overview: "o", requirements: titles.map((t) => ({ name: t, text: "x".repeat(wholeChars) })) });
	return async (argv) => {
		if (argv.indexOf("--requirements") >= 0) return { code: 0, stdout: JSON.stringify({ id: "big", requirementCount: titles.length, requirements: titles.map((t) => ({ name: t })) }), stderr: "", killed: false, failedToStart: null };
		const at = argv.indexOf("--requirement");
		if (at >= 0) {
			const n = Number(argv[at + 1]);
			if (n > titles.length || !titles[n - 1]) {
				// Measured 2026-11-14 on openspec 1.16.1: a number above the count exits 1 with this envelope,
				// pretty-printed like every other JSON answer of the CLI.
				return { code: 1, stdout: JSON.stringify({ status: [{ severity: "error", code: "show_error", message: "Requirement " + n + " not found" }] }, null, 2), stderr: "", killed: false, failedToStart: null };
			}
			// And a number the spec holds answers the same envelope with one requirement in it - name, text, and
			// its scenarios carried as rawText (3,107 characters for the largest requirement of telegram-bridge).
			return { code: 0, stdout: JSON.stringify({ id: "big", requirementCount: 1, requirements: [{ name: titles[n - 1], text: "The system SHALL do the thing.", scenarios: [{ name: "It works", rawText: "- **WHEN** a call is made\n- **THEN** it answers" }] }] }, null, 2), stderr: "", killed: false, failedToStart: null };
		}
		return { code: 0, stdout: whole, stderr: "", killed: false, failedToStart: null };
	};
}

test("a spec too big for the bound is asked again in the CLI's narrowed shape (2.1)", async () => {
	const titles = [];
	for (let i = 1; i <= 30; i++) titles.push("Requirement number " + i + " of the big spec");
	const f = fakeDeps({ cliAnswer: specCli(900, titles) });
	mkdirSync(join(f.dir, "openspec"), { recursive: true }); // a root the tool will accept, with no changes in it
	const res = await tool(f, "openspec_query").execute("n1", { action: "spec", args: { item: "big" }, project: f.dir });
	const body = text(res);
	assert.match(body, /^big: 30 requirements\. The whole answer is \d+ characters and this call keeps 24000/, "the answer says what it counted and why it narrowed: " + body.split("\n")[0]);
	assert.ok(body.indexOf("  1. Requirement number 1 of the big spec") >= 0, "the titles arrive numbered");
	assert.ok(body.indexOf("cut at") === -1, "and nothing is stopped mid-document: " + body.slice(-160));
	assert.match(body, /requirement: <n>/, "the answer names the call that reads one requirement whole");
	assert.deepEqual(f.calls.cli[0], ["show", "big", "--type", "spec", "--json"], "the whole question first, in the form the CLI declares");
	assert.deepEqual(f.calls.cli[1], ["show", "big", "--type", "spec", "--requirements", "--json"], "then the same item in the CLI's narrowed shape");
	assert.equal(res.details.cliRuns, 2, "two runs, and the answer says so");
	assert.equal(res.details.requirements, 30, "the count is in the details too");
	rmSync(f.dir, { recursive: true, force: true });
});

test("a bound small enough to cut the list says how many titles it left out (2.3)", async () => {
	const titles = [];
	for (let i = 1; i <= 30; i++) titles.push("Requirement number " + i + " of the big spec with a longer title to fill the bound up");
	const f = fakeDeps({ cliAnswer: specCli(900, titles) });
	mkdirSync(join(f.dir, "openspec"), { recursive: true }); // a root the tool will accept, with no changes in it
	f.deps.maxAnswerChars = 900;
	const res = await tool(f, "openspec_query").execute("n2", { action: "spec", args: { item: "big" }, project: f.dir });
	const body = text(res);
	assert.match(body, /this call keeps 900/, "the bound the answer was held to is named: " + body.split("\n")[0]);
	const shown = body.split("\n").filter((l) => /^\s+\d+\./.test(l)).length;
	assert.ok(shown > 0 && shown < 30, "some titles fit, some do not: " + shown);
	assert.match(body, new RegExp(30 - shown + " of 30 titles left out to keep the bound"), "and the answer says how many: " + body.split("\n").pop());
	assert.match(body, /openspec\/specs\/big\/spec\.md/, "and where the whole spec lives");
	rmSync(f.dir, { recursive: true, force: true });
});

test("one requirement by number comes back as the CLI's own answer of it, scenarios and all (1.3)", async () => {
	const titles = ["First requirement of the big spec", "Second requirement of the big spec"];
	const f = fakeDeps({ cliAnswer: specCli(900, titles) });
	mkdirSync(join(f.dir, "openspec"), { recursive: true }); // a root the tool will accept, with no changes in it
	const res = await tool(f, "openspec_query").execute("n3", { action: "spec", args: { item: "big", requirement: 2 }, project: f.dir });
	const body = text(res);
	assert.match(body, /^requirement 2 of big, in the CLI's own answer to openspec /, "the answer says which number it fetched and from what command: " + body.split("\n")[0]);
	assert.ok(body.indexOf('"name": "Second requirement of the big spec"') >= 0, "the requirement the number names: " + body.slice(0, 200));
	assert.ok(body.indexOf("scenarios") >= 0, "with its scenarios, which --requirements leaves out");
	assert.ok(body.indexOf("First requirement") === -1, "and nothing else of the spec");
	assert.deepEqual(f.calls.cli[0], ["show", "big", "--type", "spec", "--requirement", "2", "--json"], "one run, and --requirement is a JSON-only option");
	assert.equal(res.details.cliRuns, 1);
	rmSync(f.dir, { recursive: true, force: true });
});

test("a requirement number above the count is answered with the count (2.2)", async () => {
	const titles = ["First requirement of the big spec", "Second requirement of the big spec"];
	const f = fakeDeps({ cliAnswer: specCli(900, titles) });
	mkdirSync(join(f.dir, "openspec"), { recursive: true }); // a root the tool will accept, with no changes in it
	const res = await tool(f, "openspec_query").execute("n4", { action: "spec", args: { item: "big", requirement: 999 }, project: f.dir });
	const body = text(res);
	assert.match(body, /big holds 2 requirements, so the numbers that read one run 1 to 2/, "the count is named, not an error code: " + body);
	assert.match(body, /Requirement 999 not found/, "and the CLI's own sentence rides with it");
	assert.equal(f.calls.cli.length, 2, "the one run that asked, and the one that counted - no third: " + JSON.stringify(f.calls.cli));
	assert.deepEqual(f.calls.cli[1], ["show", "big", "--type", "spec", "--requirements", "--json"]);
	rmSync(f.dir, { recursive: true, force: true });
});

test("an item that names no requirements says so instead of pretending to be a spec", async () => {
	const f = fakeDeps({ cliStdout: JSON.stringify({ id: "a-change", deltas: [] }).padEnd(26000, "z") });
	mkdirSync(join(f.dir, "openspec"), { recursive: true }); // a root the tool will accept, with no changes in it
	const res = await tool(f, "openspec_query").execute("n5", { action: "show", args: { item: "a-change" }, project: f.dir });
	const body = text(res);
	assert.match(body, /names no requirements to list/, "the answer owns what the narrowed question found: " + body.slice(-200));
	assert.match(body, /the whole answer clipped at 24000 characters/, "and says the answer above is clipped, from which command");
	rmSync(f.dir, { recursive: true, force: true });
});

// The reading this change claims, taken live: the installed CLI and this repository's own specs, no fake
// between them. It is the question one session asked on 2026-11-14 by reading the file, because the answer
// it was given stopped short of the requirement it was looking for.
test("live: the biggest spec of this repository answers with its requirements, numbered (6.1)", async (t) => {
	const specId = "telegram-bridge";
	const file = join(REPO, "openspec", "specs", specId, "spec.md");
	if (!existsSync(file)) {
		t.skip("no live spec at " + file);
		return;
	}
	const counted = readFileSync(file, "utf8").split("\n").filter((l) => /^### Requirement:/.test(l)).length;
	const q = buildTools(makeDeps()).find((x) => x.name === "openspec_query");
	const res = await q.execute("live-1", { action: "spec", args: { item: specId }, project: REPO });
	const body = text(res);
	assert.equal(body.indexOf("cut at"), -1, "the answer does not stop short of what it was asked: " + body.slice(-120));
	assert.equal(body.indexOf("too many arguments"), -1, "and it is not the CLI refusing an argv the wrapper invented");
	const header = /^telegram-bridge: (\d+) requirements\./.exec(body);
	assert.ok(header, "the answer counts the requirements the spec holds: " + body.split("\n")[0]);
	assert.equal(Number(header[1]), counted, "and its count is the number in the file the tool did not send anyone to");
	const shown = body.split("\n").filter((l) => /^\s+\d+\. /.test(l)).length;
	assert.equal(shown, counted, "every requirement of the spec is listed, not the first 88 of them");
	const wanted = /^### Requirement: (.*redrawn.*)$/m.exec(readFileSync(file, "utf8"));
	assert.ok(wanted, "the live spec holds a requirement about a thing redrawn in its message");
	assert.ok(body.indexOf(wanted[1].trim()) >= 0, "and the requirement the clipped answer lost arrives in this one: " + wanted[1].trim());
	// The number the list printed reads that requirement whole - the mapping the change promises, taken
	// against the CLI rather than asserted about it.
	const line = body.split("\n").find((l) => l.indexOf(wanted[1].trim()) >= 0);
	const num = Number(/^\s*(\d+)\./.exec(line)[1]);
	const one = await q.execute("live-2", { action: "spec", args: { item: specId, requirement: num }, project: REPO });
	const oneBody = text(one);
	assert.match(oneBody, new RegExp('"name": "' + wanted[1].trim() + '"'), "the number names that requirement, not its neighbour");
	assert.ok(oneBody.indexOf("scenarios") >= 0, "whole, with its scenarios, which --requirements leaves out");
	assert.ok(oneBody.length < 6000, "and one requirement is small: " + oneBody.length + " characters against " + counted + " requirements in the spec");
	assert.equal(one.details.cliRuns, 1, "one command for one requirement");
	// And the number above the count comes back as the count, in one more call rather than in a code.
	const far = await q.execute("live-3", { action: "spec", args: { item: specId, requirement: 999 }, project: REPO });
	assert.match(text(far), new RegExp(specId + " holds " + counted + " requirements, so the numbers that read one run 1 to " + counted), "a number above the count is answered with the count: " + text(far).slice(0, 200));
	assert.ok(text(far).length < 700, "and that answer is short: " + text(far).length + " characters");
	// One requirement read by number is small: 1,148 characters is what the CLI itself answers for the
	// first requirement of telegram-bridge, and this tool adds one sentence to it.
	const first = await q.execute("live-4", { action: "spec", args: { item: specId, requirement: 1 }, project: REPO });
	assert.ok(text(first).length < 2000, "one requirement, asked by number, inside 2,000 characters: " + text(first).length);
	assert.match(text(first), /"name": "Relay agent responses to Telegram"/, "and it is the first requirement of the spec, which is number 1 in the list too");
});

// The same reading for the other question this change widens: the active changes of this repository, asked
// through the tool against the CLI and the files on this machine. It replaces the shell loop this session ran
// on 2026-11-14: one query call, then a `for` loop over three proposal.md files to find out what each change
// was about. Live because the point is the repository's own three changes, one of which keeps no note at all.
test("live: this repository's active changes answer what each is about in one call (7.4)", async () => {
	const changesDir = join(REPO, "openspec", "changes");
	const names = readdirSync(changesDir).filter((n) => n !== "archive" && !n.startsWith(".") && statSync(join(changesDir, n)).isDirectory());
	const q = buildTools(makeDeps()).find((x) => x.name === "openspec_query");
	const res = await q.execute("live-5", { action: "changes", project: REPO });
	const body = text(res);
	if (names.length === 0) {
		// A change is archived when it ends, and a live check may not assume the checkout is mid-work. With no
		// active change the question has a real answer, and this asserts it: the answer says there is nothing,
		// counts nothing, invents nothing, and still costs one CLI command for the list.
		assert.match(body, /\(no active changes\)/, "a checkout with no active change is answered as holding none: " + body.slice(0, 200));
		assert.doesNotMatch(body, /open of \d+ tasks/, "and no row count is invented for a change that is not there: " + body.slice(0, 300));
		assert.equal(res.details.changes, 0, "the details count no change");
		assert.equal(res.details.openRows, 0, "and no open row");
		assert.equal(res.details.aboutNote + res.details.aboutProposal + res.details.aboutNone, 0, "no change was read by any of the three doors");
		assert.equal(res.details.cliRuns, 1, "the empty answer still costs the one CLI command that lists changes: " + JSON.stringify(res.details.argv));
		console.log("CHANGES LIVE chars=" + body.length + " changes=0 (this checkout holds no active change: the archive answers instead)");
		return;
	}
	for (const n of names) assert.ok(body.indexOf(n + ":") >= 0, "every active change is named: " + n);
	const aboutLines = body.split("\n").filter((l) => /^\s+what it is about: /.test(l));
	assert.equal(aboutLines.length, names.length, "and each of them carries a line of words about itself, in " + names.length + " changes: " + aboutLines.length);
	assert.equal(res.details.changes, names.length, "the change count in the details is the number of directories read");
	assert.equal(res.details.aboutNote + res.details.aboutProposal + res.details.aboutNone, names.length, "every change is counted in exactly one of the three doors: " + JSON.stringify(res.details));
	assert.equal(res.details.cliRuns, 1, "names, counts and words in one CLI command: " + JSON.stringify(res.details.argv));
	assert.ok(body.length < 24000, "and the whole answer fits the bound this tool keeps: " + body.length + " characters for " + names.length + " changes");
	console.log("CHANGES LIVE chars=" + body.length + " changes=" + res.details.changes + " note=" + res.details.aboutNote + " proposal=" + res.details.aboutProposal + " none=" + res.details.aboutNone + " open=" + res.details.openRows);
	assert.ok(res.details.changes >= 1, "the answer counted the changes it listed");
	assert.ok(names.length >= 1, "reached only when the checkout holds at least one active change: " + names.join(", "));
});

// The description check this change took from two outside guides: a definition says what the tool answers, the
// call it stands in for, what each argument does to the answer, and what the tool does not answer and where
// that belongs - in at least three or four sentences, with a worked example where the arguments are not
// obvious, and parameter names that mean one thing. Measured before this change, in one session log: 4 of 14
// openspec_query calls refused over an argument name, 15 reads of live specs the tool could answer.
// The row listing keeps its bound without hiding the work: the counts in the answer stay the whole counts,
// and what was left out is named with the call that lists the rest (row 6.1).
function manyRowsTasks(total) {
	const lines = ["## 1. A group", ""];
	for (let i = 1; i <= total; i += 1) {
		lines.push("- [ ] 1." + i + " A row of work number " + i);
		lines.push("  - Verify: the fixture prints " + i + ", and prints nothing else.");
		lines.push("");
	}
	return lines.join("\n");
}

function manyRowsProject(name, total) {
	const root = mkdtempSync(join(tmpdir(), "rows-limit-"));
	mkdirSync(join(root, "openspec", "changes", name), { recursive: true });
	writeFileSync(join(root, "openspec", "changes", name, "tasks.md"), manyRowsTasks(total));
	return root;
}

test("a limited rows answer lists the rows it was asked for and keeps the whole counts (6.1)", async () => {
	const f = fakeDeps();
	const root = manyRowsProject("many-change", 23);
	const res = await tool(f, "openspec_query").execute("rl1", { action: "rows", args: { change: "many-change", limit: 5 }, project: root });
	const body = text(res);
	assert.equal((body.match(/^  \[ \] 1\./gm) || []).length, 5, "five rows are listed, no more: " + (body.match(/^  \[ \] 1\./gm) || []).length);
	assert.equal((body.match(/Verify: the fixture prints/g) || []).length, 5, "and each listed row carries its Verify line: " + body);
	assert.match(body, /23 open of 23 tasks/, "the counts stay the whole counts, never the number listed: " + body.split("\n")[0]);
	assert.equal(res.details.open, 23, "the open count in the details is 23: " + JSON.stringify(res.details));
	assert.equal(res.details.shown, 5, "and the answer says how many it showed: " + JSON.stringify(res.details));
	assert.match(body, /18 open rows are not listed here/, "the left-out count is named: " + body.split("\n").slice(-3).join(" / "));
	assert.match(body, /openspec_query \{ action: "rows", args: \{ change: "many-change", limit: 23 \} \}/, "with the call that lists the rest spelled out: " + body.split("\n").slice(-3).join(" / "));
	rmSync(root, { recursive: true, force: true });
});

test("a rows answer with no limit lists every open row, as it did before the limit existed (6.1)", async () => {
	const f = fakeDeps();
	const root = manyRowsProject("many-change", 23);
	const body = text(await tool(f, "openspec_query").execute("rl2", { action: "rows", args: { change: "many-change" }, project: root }));
	assert.equal((body.match(/^  \[ \] 1\./gm) || []).length, 23, "every open row is listed: " + (body.match(/^  \[ \] 1\./gm) || []).length);
	assert.ok(!/are not listed here/.test(body), "and nothing is named as left out");
	rmSync(root, { recursive: true, force: true });
});

test("a limit that is not a number is refused naming the argument, and the linked answer honours the same limit (6.1)", async () => {
	const f = fakeDeps();
	const root = manyRowsProject("many-change", 23);
	const bad = await tool(f, "openspec_query").execute("rl3", { action: "rows", args: { change: "many-change", limit: "plenty" }, project: root });
	assert.ok(bad.details.refused, "a limit that is not a count is refused: " + text(bad).split("\n")[0]);
	assert.match(text(bad), /limit/, "naming the argument it refuses: " + text(bad).split("\n")[0]);
	const cli = f.calls.cli.length;
	const linked = await tool(f, "openspec_query").execute("rl4", { action: "linked", args: { change: "many-change", limit: 5 }, project: root });
	const lbody = text(linked);
	assert.equal((lbody.match(/^  \[ \] 1\./gm) || []).length, 5, "the linked answer's row part lists five: " + (lbody.match(/^  \[ \] 1\./gm) || []).length);
	assert.match(lbody, /open rows \(from [^)]*\): 23 of 23/, "with the whole counts named: " + lbody.split("\n").filter((l) => /open rows \(from/.test(l)).join(" / "));
	assert.match(lbody, /18 open rows are not listed here/, "and the left-out count with the call that lists the rest");
	assert.equal(f.calls.cli.length, cli + 2, "one limit costs no extra CLI call: " + JSON.stringify(f.calls.cli.slice(cli)));
	rmSync(root, { recursive: true, force: true });
});

test("openspec_query names the argument each action reads, and says it never writes (4.1)", () => {
	const f = fakeDeps();
	const d = tool(f, "openspec_query").description;
	assert.match(d, /validate[^\n]{0,40}args\.item/, "validate is named with the argument it reads: " + d.slice(0, 400));
	assert.match(d, /validate[^\n]{0,120}args\.change/, "and with the other name that same value goes by");
	assert.match(d, /rows[^\n]{0,40}args\.change/, "rows is named with its own argument");
	assert.match(d, /show and spec[^\n]{0,160}args\.requirement/, "the narrowing argument is named with the actions that read it");
	assert.match(d, /never answers[^\n]{0,120}write|never writes/, "and the text says in words that this tool does not write: " + d.slice(-300));
	rmSync(f.dir, { recursive: true, force: true });
});

// The description carries the new half of the `changes` answer, because the description is what tells an
// agent the door exists before it reads the proposals in the shell. Measured 2026-11-14 in the session that
// needed it: one `changes` call, then a shell loop over three proposal.md files - the call was made, and the
// answer it returned did not say what any change was about.
test("the description says what `changes` carries and which shell reading it closes (7.3)", () => {
	const f = fakeDeps();
	const d = tool(f, "openspec_query").description;
	assert.match(d.split("\n")[0], /what changes are active, how many rows each has open and what each one is about/, "the first sentence names the question now: " + d.split("\n")[0].slice(0, 200));
	assert.match(d, /\{ action: 'changes' \}[^]{0,300}README\.md/, "changes is named with the note it carries: " + d.slice(d.indexOf("'changes'"), d.indexOf("'changes'") + 400));
	assert.match(d, /README\.md[^]{0,160}proposal\.md/, "and with the other door, where a change keeps no note");
	assert.match(d, /A shell loop over each change's proposal\.md[^]{0,160}same question/, "and it names the shell reading this answer closes: " + d.slice(-700));
	console.log("DESCRIPTION LENGTH openspec_query now=" + d.length + " (before this section: 2048)");
	rmSync(f.dir, { recursive: true, force: true });
});

test("the query tool's parameter descriptions say what each argument changes (4.3)", () => {
	const f = fakeDeps();
	const p = tool(f, "openspec_query").parameters.properties;
	const args = p.args.description;
	assert.match(args, /requirements[^\n]{0,220}scenarios/, "requirements says what it leaves out of the answer");
	assert.match(args, /requirement \(a whole number[^\n]{0,240}count/, "requirement says what a number above the count costs");
	assert.match(args, /change and item name the same thing[^\n]{0,260}either word/, "one value, two names, said where an agent looks after a refusal");
	for (const name of ["action", "args", "project", "calls"]) {
		assert.ok((p[name].description || "").length >= 120, name + ": the parameter carries its own sentence about what it does");
	}
	rmSync(f.dir, { recursive: true, force: true });
});

test("every tool this extension registers describes its parameters and its own limits (4.2)", () => {
	const f = fakeDeps();
	for (const t of f.tools) {
		const props = Object.keys((t.parameters && t.parameters.properties) || {});
		for (const name of props) {
			const own = String(((t.parameters.properties[name] || {}).description || "")).trim();
			assert.ok(t.description.indexOf(name) >= 0 || own.length >= 80, t.name + ": the parameter " + name + " is either named in the description or carries its own sentence, saw: " + own.slice(0, 70));
		}
		const sentences = t.description.split(/(?<=[.!?])\s+/).length;
		assert.ok(sentences >= 4, t.name + ": " + sentences + " sentences is not enough for an agent to act on without guessing");
		assert.match(t.description, /(does not|never|instead|rather than)/, t.name + ": the description says what it does not answer, or where that belongs instead");
	}
	rmSync(f.dir, { recursive: true, force: true });
});

test("the cost of the longer descriptions is printed, not assumed (4.4)", () => {
	const f = fakeDeps();
	const parts = [];
	let total = 0;
	for (const t of f.tools) {
		total += t.description.length;
		parts.push(t.name + "=" + t.description.length);
	}
	console.log("DESCRIPTION LENGTHS now: " + parts.join(" ") + " total=" + total + " | before this change: openspec_query=1191 openspec_row_close=432 openspec_change=532 openspec_install_state=378 openspec_install_update=464 openspec_project=597 total=3594 | the six, after the 2026-11-13 change: total=6490 | the seven, before the widened changes answer of 2026-11-14: openspec_query=2048 total=7979, held to an 8000 budget | the seven, after that widening: total=8390, held to an 8500 budget");
	// The budget moved 8,000 -> 8,500 on 2026-11-14, by the number the line above prints and not by habit: the
	// `changes` answer grew by 300-odd characters of description, and what it buys is measured in the session
	// that asked for it - one query call where that session made one query call plus a shell loop over three
	// change proposals, because the answer it was given named the changes and never said what any of them was.
	// The budget moved 8,500 -> 10,500 on 2026-11-15, on the number the line above prints: openspec_work adds
	// 1,521 characters, and what it buys is measured in the session this change was proposed from - 6 shell runs
	// of tasks.md reads and greps for the same next-task question, in a 130-call window. The headroom over the
	// measured total is the same shape as the last raise: 6%.
	// The budget moved 10,500 -> 12,500 on 2026-11-16, on the number the line above prints: service_journal adds
	// 1,654 characters and the eight it already had grew to 10,158 between them. What it buys is measured in the
	// session the change was proposed from: 23 hand-built `journalctl` shell calls answering the same four
	// questions about one run, one `grep -c` that answered 1 for an event that had never happened because the
	// phrase sat in a quoted payload, and one 4 KB log line entering the context twice - and a restart armed on
	// the belief that a unit with no ExecStartPre rebuilds the binary it starts, which cost the reader 31 minutes
	// of an empty screen. Headroom over the measured total, again 6%.
	// Headroom over the measured total, again 6%.
	// The budget moved 12,500 -> 13,900 on 2026-11-17, on the number the line above prints: the writing door
	// openspec_write adds 849 characters, and the nine it already had grew between them as their descriptions
	// learned to name the door that holds a question. What the new door buys, measured the same day in the session
	// that wrote two changes by hand: every artifact of both changes went to disk through hand `write` calls, and
	// the context those rows needed arrived afterwards - the record beside one of those changes carries eight
	// notes on a single row, attached after the row had already entered the checklist. The door makes the row and
	// its context one act, and refuses the row that carries neither.
	// The budget moved 13,900 -> 15,600 on 2026-11-17, again on the number the line above prints (14,736 measured):
	// the three OpenSpec doors now name each other's questions in the description an agent reads, which costs 1,862
	// characters between them - openspec_query 3,069, openspec_work 2,217, openspec_write 1,250 - because the text
	// is generated from one table of question-to-door in openspec-core.js and no question can be written at two
	// doors. What it buys is the requirement itself, and one fact about this repository measured in its own git
	// history: the writing door's core landed on 2026-11-16 (commit b674dd1) and nothing named it for a day - a
	// session that needed to create a row with its context had no word to search for, and found it only because a
	// task row said so. From this change on, the description of the door an agent is already reading points at it.
	assert.ok(total <= 15600, "the ten descriptions together stay inside the budget this repository raises by measurement (15600 characters): " + total + " measured, of which openspec_query costs 3069, openspec_work 2217 and openspec_write 1250");
	rmSync(f.dir, { recursive: true, force: true });
});

// ---- restart_own_host (change the-agent-restarts-its-own-host) ----

// The same fake, plus the two facts the restart needs: where the marker lives and how long the window is.
// The clock is the fake's own injectable one, so the window is crossed by moving it, never by sleeping.
function restartHarness(o) {
	const opts = Object.assign({ clock: { value: 1000 } }, o || {});
	const f = fakeDeps(opts);
	mkdirSync(dirname(f.deps.restartMarkerFile()), { recursive: true });
	const host = makeHostRestartState();
	f.tools = buildTools(f.deps, host);
	f.clock = opts.clock;
	f.host = host;
	f.marker = f.deps.restartMarkerFile();
	f.shuts = 0;
	f.lines = [];
	f.deps.log = (line) => { f.lines.push(line); };
	f.ctx = { shutdown: () => { f.shuts++; } };
	return f;
}

test("the restart tool is there by name, and its ask arms an act that ends nothing yet (2.1, 2.2)", async () => {
	const f = restartHarness();
	const ask = await tool(f, "restart_own_host").execute("c1", { note: "перезапусти свой процесс после того, как допишешь" }, undefined, undefined, f.ctx);
	assert.equal(f.shuts, 0, "the ask made no shutdown request: pi is asked at the settle boundary, not here");
	assert.equal(ask.details.armed, true, "the ask is armed: " + text(ask).slice(0, 80));
	assert.equal(ask.details.refused, false, "and it was accepted, on a harness that can shut down");
	const marker = JSON.parse(readFileSync(f.marker, "utf8"));
	assert.equal(marker.at, 1000, "the marker names the accepted ask's time: " + JSON.stringify(marker));
	console.log("RESTART ARMED shuts_after_ask=" + f.shuts + " marker=" + JSON.stringify(marker));
	assert.equal(marker.note, "перезапусти свой процесс после того, как допишешь", "and the reader's ask travels into it: a reason that outlives the process");
	assert.match(f.lines.join(" "), /the ask named: перезапусти/, "and into the journal line: " + f.lines.join(" | ").slice(0, 200));
	assert.equal(f.lines.filter((l) => l.startsWith("self-restart: armed")).length, 1, "the accepted ask writes exactly one journal line: " + f.lines.join(" | "));
	assert.match(f.lines.join(" "), /window 10m0s/, "and it names the window it wrote: " + f.lines.join(" | ").slice(0, 200));
	const settled = hostSettledGuard(f.deps, f.host);
	await settled({}, f.ctx);
	console.log("RESTART SETTLE shutdowns=" + f.shuts);
	assert.equal(f.shuts, 1, "the settle boundary made exactly one request");
	await settled({}, f.ctx);
	await settled({}, f.ctx);
	assert.equal(f.shuts, 1, "and never a second one for one armed ask, however many settles follow");
	rmSync(f.dir, { recursive: true, force: true });
});

test("the window is kept outside the process: a second ask inside it is refused, past it accepted (2.3)", async () => {
	const f = restartHarness({ windowMs: 600000 });
	const first = await tool(f, "restart_own_host").execute("c1", {}, undefined, undefined, f.ctx);
	assert.ok(text(first).startsWith("restart_own_host: armed"), "the first ask is taken: " + text(first).slice(0, 60));
	assert.equal(JSON.parse(readFileSync(f.marker, "utf8")).note, "", "and an ask with no note is still an ask: the note is not a gate");
	const bytesBefore = statSync(f.marker).size;
	const shaBefore = shaOf(f.marker);
	f.clock.value = 60000; // 59s after the accepted ask, inside the window
	const second = await tool(f, "restart_own_host").execute("c2", {}, undefined, undefined, f.ctx);
	const body = text(second);
	assert.equal(second.details.refused, true, "the second ask inside the window is refused: " + body.slice(0, 90));
	assert.match(body, /is 59s old/, "the refusal gives the age it measured: " + body.slice(0, 200));
	assert.match(body, /runs after (\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2})/, "and the moment the window clears: " + body.slice(0, 240));
	assert.match(body, /project directory/, "and that the window is the directory's, so a second chat shares it: " + body.slice(0, 300));
	assert.equal(f.lines.filter((l) => l.startsWith("self-restart: refused")).length, 1, "and the refusal writes exactly one journal line: " + f.lines.join(" | ").slice(0, 240));
	assert.equal(statSync(f.marker).size, bytesBefore, "the refusal left the marker byte for byte as it was: " + bytesBefore + " then " + statSync(f.marker).size);
	console.log("RESTART WINDOW marker bytes=" + bytesBefore + " then=" + statSync(f.marker).size + " sha_same=" + (shaBefore === shaOf(f.marker)) + " refusal=" + body.match(/is \d+[ms][^:]* old/)[0]);
	assert.equal(f.shuts, 0, "and no process was ended by the refusal");
	f.clock.value = 601001; // past the window, as a fresh process would find it
	const third = await tool(f, "restart_own_host").execute("c3", {}, undefined, undefined, f.ctx);
	assert.ok(text(third).startsWith("restart_own_host: armed"), "past the window the ask is taken again: " + text(third).slice(0, 60));
	rmSync(f.dir, { recursive: true, force: true });
});

test("a harness with no shutdown request is refused, and writes no marker (2.4)", async () => {
	const f = restartHarness();
	const ask = await tool(f, "restart_own_host").execute("c1", {}, undefined, undefined, {});
	assert.match(text(ask), /refused/, text(ask).slice(0, 80));
	assert.match(text(ask), /`ctx\.shutdown` is absent/, "the refusal names what is missing: " + text(ask).slice(0, 160));
	assert.equal(existsSync(f.marker), false, "no marker at " + f.marker + ": nothing was accepted, so no later process is disarmed by an act that never happened");
	assert.equal(f.host.armed, false, "nothing is armed");
	assert.equal(f.shuts, 0, "and nothing ended");
	rmSync(f.dir, { recursive: true, force: true });
});

test("an ask whose marker will not read back is refused rather than taken unguarded", async () => {
	const f = restartHarness();
	f.deps.writeJson = () => undefined; // the marker cannot land
	const ask = await tool(f, "restart_own_host").execute("c1", {}, undefined, undefined, f.ctx);
	assert.match(text(ask), /could not be written and read back/, text(ask).slice(0, 120));
	assert.equal(f.host.armed, false, "an unguarded restart is not armed");
	assert.equal(f.shuts, 0, "and nothing ended");
	rmSync(f.dir, { recursive: true, force: true });
});

test("the restart reaches no process by any other route (2.5)", async () => {
	const f = restartHarness();
	const t = tool(f, "restart_own_host");
	const src = t.execute.toString();
	const forbidden = src.match(/spawn|exec\(|child_process|systemctl|systemd-run|go build|\.kill\(|SIGKILL|SIGTERM/g) || [];
	assert.deepEqual(forbidden, [], "the tool's own code runs no build, no service manager and no signal: " + forbidden.join(", "));
	await t.execute("c1", {}, undefined, undefined, f.ctx);
	assert.equal(f.calls.cli.length, 0, "and the ask called no CLI while it ran");
	await hostSettledGuard(f.deps, f.host)({}, f.ctx);
	assert.equal(f.calls.cli.length, 0, "nor did the settle boundary");
	rmSync(f.dir, { recursive: true, force: true });
});

test("the restart description carries the window, the service, and what the tool cannot check (3.2)", () => {
	const f = restartHarness();
	const d = tool(f, "restart_own_host").description;
	assert.match(d, /ten minutes|PIBOT_SELF_RESTART_WINDOW_MS/, "the window is in the text the agent reads before calling");
	assert.match(d, /cannot check that/, "and the words that the reader's word is not verified by the tool");
	assert.match(d, /no build, no service manager/, "and what it never touches");
	assert.match(d, /(reader's restart command|Go code)/, "and where the other restart lives");
	const all = d + " " + tool(f, "restart_own_host").promptGuidelines.join(" ");
	assert.match(all, /question open when the host ends|leave a question open/, "and the rule about asking in the same turn");
	rmSync(f.dir, { recursive: true, force: true });
});

// ---------- the door that answers where the work stands (group 2) ----------

// A checklist of its own, so the wrapped criterion, the counts and the order are measured against known
// numbers: one row closed of four, one Verify line written over three physical lines.
const WORK_TASKS = [
	"# Tasks",
	"",
	"## 1. A group",
	"",
	"- [x] 1.1 A closed row",
	"  - Verify: the closed row's own measurement.",
	"  Measured 2026-11-15: 4 of 4.",
	"- [ ] 1.2 An open row with a wrapped criterion",
	"  - Verify: the fixture names the row and",
	"    the count it must print,",
	"    and prints nothing else.",
	"- [ ] 1.3 Another open row",
	"  - Verify: a test that cannot pass without the work.",
	"- [ ] 1.4 A third open row",
	"  - Verify: one more criterion for what follows.",
	"",
].join("\n");
const WORK_VERIFY = "the fixture names the row and the count it must print, and prints nothing else.";

function workProject(name, opts) {
	const o = opts || {};
	const root = mkdtempSync(join(tmpdir(), "work-project-"));
	const dir = join(root, "openspec", "changes", name);
	mkdirSync(dir, { recursive: true });
	writeFileSync(join(root, "openspec", "changes", name, "tasks.md"), o.tasks === undefined ? WORK_TASKS : o.tasks);
	if (o.work !== undefined) writeFileSync(join(root, "openspec", "changes", name, "work.json"), typeof o.work === "string" ? o.work : JSON.stringify(o.work));
	return root;
}

function workFile(root, name) {
	return join(root, "openspec", "changes", name, "work.json");
}

function readWork(root, name) {
	try {
		return JSON.parse(readFileSync(workFile(root, name), "utf8"));
	} catch {
		return null;
	}
}

test("the work door is registered, and its seven actions are the only questions it answers (2.1)", () => {
	const f = fakeDeps();
	const w = tool(f, "openspec_work");
	assert.deepEqual(w.parameters.properties.action.enum, ["next", "state", "ready", "note", "block", "unblock", "goal"], "the door answers the questions the record can be moved by, and no others: " + JSON.stringify(w.parameters.properties.action.enum));
	assert.ok(w.description.length > 300, "the description carries the four parts, not a stub: " + w.description.length);
	assert.match(w.description, /tasks\.md/, "and it names the hand read of the checklist it replaces: " + w.description.slice(0, 200));
	assert.match(w.description, /openspec_query/, "and it names the door that answers the project's own questions: " + w.description.slice(0, 200));
	assert.ok((w.promptGuidelines || []).length >= 3, "the rules section carries bullets for this door: " + JSON.stringify(w.promptGuidelines));
	for (const g of w.promptGuidelines) assert.match(g, /openspec_work/, "a guideline that says \"this tool\" teaches nothing: " + g);
});

test("each door names the other and spells out the call that asks the question there (2.5)", () => {
	const f = fakeDeps();
	const q = tool(f, "openspec_query");
	const w = tool(f, "openspec_work");
	const qActions = q.parameters.properties.action;
	const wActions = w.parameters.properties.action;
	assert.match(qActions.description, /openspec_work/, "the query door's argument list names the work door: " + qActions.description);
	assert.match(qActions.description, /"next"|"action": "next"|action: .next./, "and spells out the call that asks the next task: " + qActions.description);
	assert.match(wActions.description, /openspec_query/, "the work door names the query door: " + wActions.description);
	assert.match(wActions.description, /validate/, "and the call that asks strict validation: " + wActions.description);
	const shared = qActions.enum.filter((a) => wActions.enum.indexOf(a) >= 0);
	assert.deepEqual(shared, [], "no question is offered by both doors: " + JSON.stringify(shared));
});

test("next hands the first open row, its criterion whole, and the counts beside it (2.2)", async () => {
	const f = fakeDeps();
	const root = workProject("alpha-change");
	const w = tool(f, "openspec_work");
	const res = await w.execute("t1", { action: "next", project: root });
	const body = text(res);
	assert.match(body, /alpha-change/, "the answer names the change it is about, and one open change names itself: " + body.split("\n")[0]);
	assert.match(body, /1\.2/, "the first open row in the file's own order: " + body.split("\n").slice(0, 6).join(" / "));
	assert.ok(body.indexOf(WORK_VERIFY) >= 0, "a Verify line written over three lines arrives as one sentence: " + body);
	assert.match(body, /1\/4 \(25%\)/, "the counts of the checklist travel with the row: " + body);
	assert.match(body, /1\.3/, "and what follows is named by number: " + body);
	assert.match(body, /no attached context|nothing is attached/, "a row with no record entry says so: " + body);
});

test("next carries the files and the notes attached to the row (2.2)", async () => {
	const f = fakeDeps();
	const root = workProject("alpha-change", { work: { tasks: { "1.2": { files: ["internal/manager/chatstate.go"], notes: ["the element order is canonical"] } } } });
	const res = await tool(f, "openspec_work").execute("t2", { action: "next", change: "alpha-change", project: root });
	const body = text(res);
	assert.ok(body.includes("internal/manager/chatstate.go"), "the files the row touches arrive with the row: " + body);
	assert.ok(body.includes("the element order is canonical"), "and so do the pitfalls: " + body);
});

test("a blocked row is skipped and its reason and its hands travel with the answer (2.3)", async () => {
	const f = fakeDeps();
	const root = workProject("alpha-change", { work: { tasks: { "1.2": { block: { reason: "the transport is not merged", whose: "another change" } } } } });
	const body = text(await tool(f, "openspec_work").execute("t3", { action: "next", change: "alpha-change", project: root }));
	assert.match(body, /1\.3/, "the next task is the later open row: " + body.split("\n").slice(0, 6).join(" / "));
	assert.ok(body.includes("the transport is not merged"), "the blocked row's reason is quoted, not hidden: " + body);
	assert.ok(body.includes("another change"), "and so are the hands it names: " + body);
	const all = workProject("beta-change", { work: { tasks: { "1.2": { block: { reason: "a", whose: "the reader" } }, "1.3": { block: { reason: "b", whose: "another row" } }, "1.4": { block: { reason: "c", whose: "the reader" } } } } });
	const second = text(await tool(f, "openspec_work").execute("t4", { action: "next", change: "beta-change", project: all }));
	assert.match(second, /no row of the change is actionable|nothing is actionable/, "every open row blocked is an answer, not an empty row: " + second);
	assert.ok(second.includes("the reader") && second.includes("another row"), "and each row names whose hands it is in: " + second);
	// The block is not a wall: the door that declared it can lift it, and the row is offered again. This is the
	// half of the row that keeps a block from becoming a silent dead end.
	const lifted = text(await tool(f, "openspec_work").execute("t4b", { action: "unblock", change: "alpha-change", row: "1.2", project: root }));
	assert.ok(!/refused/.test(JSON.stringify((await tool(f, "openspec_work").execute("t4c", { action: "next", change: "alpha-change", project: root })).details || {})), lifted);
	const again = text(await tool(f, "openspec_work").execute("t4d", { action: "next", change: "alpha-change", project: root }));
	assert.match(again, /row 1\.2/, "with the block lifted, the row is offered again: " + again.split("\n").slice(0, 6).join(" / "));
});

test("note, block and goal write the record, and the door answers what it wrote (2.4)", async () => {
	const f = fakeDeps();
	const root = workProject("gamma-change");
	const w = tool(f, "openspec_work");
	const noted = await w.execute("t5", { action: "note", change: "gamma-change", row: "1.2", files: ["internal/manager/chatstate.go", "internal/ui/telegram/bot.go"], notes: ["the element order is canonical"], project: root });
	assert.ok(!/refused/.test(JSON.stringify(noted.details || {})), text(noted));
	const rec = readWork(root, "gamma-change");
	assert.deepEqual(rec.tasks["1.2"].files, ["internal/manager/chatstate.go", "internal/ui/telegram/bot.go"], "the record holds the files against the row's number: " + JSON.stringify(rec));
	const before = shaOf(join(root, "openspec", "changes", "gamma-change", "tasks.md"));
	await w.execute("t6", { action: "block", change: "gamma-change", row: "7.2", reason: "the transport is not merged", whose: "another change", project: root });
	const next = text(await w.execute("t7", { action: "next", change: "gamma-change", project: root }));
	assert.match(next, /1\.3/, "and the block is read back by the next answer: " + next.split("\n").slice(0, 6).join(" / "));
	await w.execute("t8", { action: "goal", change: "gamma-change", state: "active", project: root });
	const rec2 = readWork(root, "gamma-change");
	assert.equal(rec2.goal.state, "active", "the goal lands in the record: " + JSON.stringify(rec2.goal));
	assert.equal(rec2.goal.holder, "test-session", "and an active goal names the session that took the change: " + JSON.stringify(rec2.goal));
	assert.equal(shaOf(join(root, "openspec", "changes", "gamma-change", "tasks.md")), before, "no write of the record touched the checklist");
});

test("a second active goal in the same project is refused naming both changes (2.4)", async () => {
	const f = fakeDeps();
	const root = mkdtempSync(join(tmpdir(), "work-two-"));
	for (const name of ["alpha-change", "beta-change"]) {
		mkdirSync(join(root, "openspec", "changes", name), { recursive: true });
		writeFileSync(join(root, "openspec", "changes", name, "tasks.md"), WORK_TASKS);
	}
	const w = tool(f, "openspec_work");
	await w.execute("t9", { action: "goal", change: "alpha-change", state: "active", project: root });
	const second = await w.execute("t10", { action: "goal", change: "beta-change", state: "active", project: root });
	const body = text(second);
	assert.ok(second.details.refused, "the second active goal is refused: " + body);
	assert.ok(body.includes("alpha-change") && body.includes("beta-change"), "and the refusal names both changes: " + body);
	// A session that has taken neither change, in a project where no record names an active goal: the answer
	// names both rather than guessing. (On the root above, alpha-change IS the project's active goal, and the
	// pick is legitimate - the spec's refusal is for the case where nothing names the work.)
	const neither = mkdtempSync(join(tmpdir(), "work-neither-"));
	for (const name of ["alpha-change", "beta-change"]) {
		mkdirSync(join(neither, "openspec", "changes", name), { recursive: true });
		writeFileSync(join(neither, "openspec", "changes", name, "tasks.md"), WORK_TASKS);
	}
	const fresh = tool(fakeDeps(), "openspec_work");
	const next = text(await fresh.execute("t11", { action: "next", project: neither }));
	assert.match(next, /changes are open and none of them has been taken|two changes are open and neither has been taken/, "an unheld pair is named, not guessed between: " + next.split("\n").slice(0, 6).join(" / "));
	assert.ok(next.includes("alpha-change") && next.includes("beta-change"), "and both names are in the answer: " + next.split("\n")[0]);
	assert.ok(!/^row /m.test(next), "no row is offered from a change that was not chosen: " + next);
	// A session that did take one is answered about that one, and says the change is its own: this is the seam
	// the goal loop leans on, where the held change outranks the goal rule (design D3).
	const held = text(await w.execute("t11b", { action: "next", project: root }));
	assert.match(held, /beta-change/, "the session that took beta-change is answered about beta-change: " + held.split("\n")[0]);
	assert.match(held, /session took it|this session took/, "and the answer says why that change: " + held.split("\n")[0]);
});

// Row 2.1 of enforced-drafts-and-mechanical-tool-choice: the prose gate. A long answer in the reader's own
// language must not stand as the answer while no run of the prose instrument lies behind it. The stand-in below
// collects every handler registered at an event name, because pi runs several handlers at one boundary in load
// order, and the single-slot stand-in above would hide the gate behind whichever part registered last.
const RUSSIAN_ANSWER = "Ответ моста о файлах и о черновиках читателя. ".repeat(30);
const ENGLISH_ANSWER = "The bridge answers the reader about files and about his drafts. ".repeat(30);
const SHORT_ANSWER = "Готово, файлы на месте.";

function gatePi(f) {
	const handlers = {};
	const pi = {
		handlers: handlers,
		registerTool: () => {},
		on: (name, fn) => {
			if (!handlers[name]) handlers[name] = [];
			handlers[name].push(fn);
		},
	};
	activate(pi, f.deps);
	return pi;
}

async function turnEnd(pi, text) {
	const event = {
		type: "turn_end",
		turnIndex: 1,
		outcome: "completed",
		toolResults: [],
		messageEntryId: "message-entry-1",
		entries: [],
		message: { role: "assistant", content: [{ type: "text", text: text }] },
	};
	const answers = [];
	for (const handle of pi.handlers.turn_end || []) {
		const got = await handle(event, {});
		if (got) answers.push(got);
	}
	return answers;
}

function gateEntry(answers) {
	for (const answer of answers) {
		for (const entry of answer.entries || []) {
			if (entry && entry.customType === "prose-draft-required") return entry;
		}
	}
	return null;
}

test("the gate stands at the turn boundary and watches the tool call (2.1)", () => {
	const pi = gatePi(fakeDeps());
	assert.ok((pi.handlers.turn_end || []).length, "the extension subscribes to turn_end: " + Object.keys(pi.handlers).join(", "));
	assert.ok((pi.handlers.tool_call || []).length, "and it watches the tool call, where a draft run is visible: " + Object.keys(pi.handlers).join(", "));
});

test("a long non-English answer with no draft record is named missing and one further turn is asked (2.1)", async () => {
	const pi = gatePi(fakeDeps());
	const answers = await turnEnd(pi, RUSSIAN_ANSWER);
	const entry = gateEntry(answers);
	assert.ok(entry, "no entry naming the missing draft was proposed: " + JSON.stringify(answers));
	assert.match(entry.content, /was 240 words of prose/, entry.content);
	assert.match(entry.content, /min-words=120/, entry.content);
	assert.match(entry.content, /draft-needle=prose-shape/, entry.content);
	assert.ok(answers.some((answer) => answer.continue === true), "the run has to be asked for one further turn: " + JSON.stringify(answers));
});

test("the undrafted answer is taken out of the context the next turn reads (2.1)", async () => {
	const pi = gatePi(fakeDeps());
	const answers = await turnEnd(pi, RUSSIAN_ANSWER);
	const edits = [];
	for (const answer of answers) {
		for (const entry of answer.entries || []) {
			if (entry && entry.type === "context_edit") edits.push(entry);
		}
	}
	assert.equal(edits.length, 1, "one context_edit removing the undrafted message from the context the next turn reads: " + JSON.stringify(answers));
	assert.equal(edits[0].targetId, "message-entry-1", JSON.stringify(edits[0]));
	assert.equal(edits[0].replacement, null, JSON.stringify(edits[0]));
});

test("the same answer with a draft record behind it is delivered untouched (2.1)", async () => {
	const pi = gatePi(fakeDeps());
	for (const handle of pi.handlers.tool_call || []) {
		await handle({ type: "tool_call", toolName: "bash", args: { command: "node tools/agent-measure/prose-shape.mjs /tmp/draft.txt" } }, {});
	}
	const answers = await turnEnd(pi, RUSSIAN_ANSWER);
	assert.equal(gateEntry(answers), null, "the gate acted on an answer whose draft is on record: " + JSON.stringify(answers));
});

test("a short answer and an English answer are left alone (2.1)", async () => {
	const pi = gatePi(fakeDeps());
	const short = await turnEnd(pi, SHORT_ANSWER);
	assert.equal(gateEntry(short), null, JSON.stringify(short));
	const english = await turnEnd(pi, ENGLISH_ANSWER);
	assert.equal(gateEntry(english), null, JSON.stringify(english));
});

test("the gate asks once per run and writes down why it stopped asking (2.1)", async () => {
	const f = fakeDeps();
	const pi = gatePi(f);
	const first = await turnEnd(pi, RUSSIAN_ANSWER);
	assert.ok(gateEntry(first), "the first ask: " + JSON.stringify(first));
	const second = await turnEnd(pi, RUSSIAN_ANSWER);
	assert.equal(gateEntry(second), null, "a second ask in one run would loop the run: " + JSON.stringify(second));
	const lines = f.calls.log.filter((line) => line.startsWith("prose-gate"));
	assert.ok(lines.length >= 2, "the gate wrote " + lines.length + " journal lines: " + f.calls.log.join(" | "));
	assert.match(lines[lines.length - 1], /bound=1/, lines[lines.length - 1]);
});

// The wiring of the loop: the extension subscribes to pi's final actionable boundary and to the start of a
// run, and what those handlers return is the whole of what the loop can do.
function fakePi(f) {
	const handlers = {};
	const pi = {
		handlers: handlers,
		registerTool: () => {},
		on: (name, fn) => {
			handlers[name] = fn;
		},
	};
	activate(pi, f.deps);
	return pi;
}

test("the extension subscribes to the settle boundary and to the start of a run (4.2, 5.1)", () => {
	const pi = fakePi(fakeDeps());
	assert.ok(pi.handlers.agent_before_settle, "the loop registers at pi's final actionable boundary: " + Object.keys(pi.handlers).join(", "));
	assert.ok(pi.handlers.before_agent_start, "and at the start of a run, where the briefing belongs: " + Object.keys(pi.handlers).join(", "));
});

test("the settle handler appends its entry beside the ones already proposed and asks for one turn (4.2)", async () => {
	const f = fakeDeps();
	const pi = fakePi(f);
	const root = workProject("kappa-change");
	const event = { type: "agent_before_settle", entries: [{ type: "custom", customType: "someone-else" }], continue: false, outcome: {}, context: { contextMessages: [], canContinue: true } };
	const out = await pi.handlers.agent_before_settle(event, { cwd: root });
	assert.equal(out.continue, true, "the run that stopped short is asked for one further turn: " + JSON.stringify(out.continue));
	assert.equal(out.entries.length, 2, "the entry joins the ones already proposed, not replacing them: " + JSON.stringify(out.entries.map((e) => e.customType || e.type)));
	assert.equal(out.entries[0].customType, "someone-else", "a proposal another handler made keeps its place: " + JSON.stringify(out.entries[0].customType));
	assert.equal(out.entries[1].customType, "openspec-work-next-task", "and this handler's entry is appended beside it, not in place of it: " + JSON.stringify(out.entries[1].customType));
	rmSync(root, { recursive: true, force: true });
});

test("the settle handler answers nothing when the loop takes no turn, and leaves the other proposals alone (4.3)", async () => {
	const f = fakeDeps();
	const pi = fakePi(f);
	const root = mkdtempSync(join(tmpdir(), "no-change-"));
	mkdirSync(join(root, "openspec", "changes"), { recursive: true });
	const event = { type: "agent_before_settle", entries: [], continue: false, outcome: {}, context: { contextMessages: [], canContinue: true } };
	const out = await pi.handlers.agent_before_settle(event, { cwd: root });
	assert.equal(out, undefined, "a project with no open change gets no proposal from this handler at all: " + JSON.stringify(out));
	// A project with nothing open is not an end the loop announces - it is the ordinary state of most of this
	// machine's sessions, and naming it at every settle would be noise. An end the agent chose is different:
	// a change whose rows are all closed is stated in the journal, in the words the reader can quote back.
	const closed = workProject("mu-change", { tasks: WORK_TASKS.replace(/- \[ \] 1\.2/, "- [x] 1.2").replace(/- \[ \] 1\.3/, "- [x] 1.3").replace(/- \[ \] 1\.4/, "- [x] 1.4") });
	const closedOut = await pi.handlers.agent_before_settle({ type: "agent_before_settle", entries: [], continue: false, outcome: {}, context: { contextMessages: [], canContinue: true } }, { cwd: closed });
	assert.equal(closedOut, undefined, "a change with every row closed asks for no turn: " + JSON.stringify(closedOut));
	assert.match(f.calls.log.join("\n"), /openspec-work-loop: the pushing ends - every row of this change is closed/, "the end it took is named where the next reader looks: " + f.calls.log.join(" | "));
	rmSync(root, { recursive: true, force: true });
});

test("the first run of a session is briefed, the second is not, and neither touches the other's shape (5.1, 5.2)", async () => {
	const f = fakeDeps();
	const pi = fakePi(f);
	const root = workProject("lambda-change");
	const briefEvent = { type: "before_agent_start", prompt: "work on it", images: [] };
	const first = await pi.handlers.before_agent_start(briefEvent, { cwd: root });
	assert.ok(first && first.message, "the first run is handed the state of the work: " + JSON.stringify(first));
	assert.equal(first.message.customType, "openspec-work-briefing");
	assert.equal(first.message.display, false, "the briefing is not shown as a reader's message: " + JSON.stringify(first.message.display));
	assert.match(first.message.content, /lambda-change/, "it names the change: " + first.message.content);
	assert.equal(briefEvent.prompt, "work on it", "the briefing is an injected message, never a prompt rewrite: the run's own prompt text is untouched: " + JSON.stringify(briefEvent.prompt));
	assert.ok(!("systemPrompt" in first), "and the handler returns no system-prompt change at all: " + Object.keys(first).join(", "));
	// The journal is where a machine-injected message leaves a trace: an entry the reader never sees and never
	// asked for should at least be nameable after the fact.
	const logged = f.calls.log.join("\n");
	assert.match(logged, /openspec-work-briefing/, "the injected briefing is written to the journal: " + logged);
	assert.match(logged, /lambda-change/, "and names the change it speaks of: " + logged);

	const again = await pi.handlers.before_agent_start({ type: "before_agent_start", prompt: "go on", images: [] }, { cwd: root });
	assert.ok(!again || again.message === undefined, "the second run of the same session is not briefed again: " + JSON.stringify(again));
	const other = await pi.handlers.before_agent_start({ type: "before_agent_start", prompt: "elsewhere", images: [] }, { cwd: join(root, "openspec") });
	assert.ok(!other || other.message === undefined, "a run in a directory with no open change is not briefed: " + JSON.stringify(other));
	rmSync(root, { recursive: true, force: true });
});

// ---- the pushing at the settle boundary (change-work-continuity) ----

// The seam is the function pi's agent_before_settle handler calls. It is driven directly here, with the facts
// the boundary has: the project directory, the change this session took, whether the run was aborted, and
// whether a question the reader owes is still open in the conversation. pi's own docs put it plainly: an
// unconditional continue: true "can create an endless loop" - so the guard, not the ask, is what this change
// is responsible for.
async function boundary(f, work, facts) {
	const opts = Object.assign({ aborted: false, question: null }, facts || {});
	return await boundaryContinue(depsOf(f), work)(opts);
}

function depsOf(f) {
	return f.deps;
}

function askFixture(question, answered) {
	const call = { type: "toolCall", id: "q1", name: "ask_user_question", arguments: { questions: [{ question: question }] } };
	const resultText = answered ? "The reader chose: keep going." : "Question 1 of 1 [park]: " + question + ": the answer never came - the wait ran out.";
	const result = { role: "toolResult", toolCallId: "q1", toolName: "ask_user_question", content: [{ type: "text", text: resultText }] };
	const messages = [{ role: "assistant", content: [call] }];
	if (answered !== null) messages.push(result);
	return messages;
}

test("at the boundary an open change with an open row asks for one further turn, carrying the row whole (4.2)", async () => {
	const f = fakeDeps();
	const work = makeWorkState();
	const root = workProject("alpha-change");
	const got = await boundary(f, work, { project: root, now: { value: 1000 } });
	assert.equal(got.kind, "continue", "a change with open rows does not settle: " + got.kind + " - " + (got.say || ""));
	assert.equal(got.entry.customType, "openspec-work-next-task", "the entry is the machine's own, named for what it carries: " + got.entry.customType);
	assert.equal(got.entry.display, false, "the pushed entry is not shown as a chat message: " + JSON.stringify(got.entry.display));
	assert.match(got.entry.content, /^The agent harness of this repository added this entry, not the reader and not the model:/, "the entry says the machine made it: " + got.entry.content.slice(0, 120));
	assert.match(got.entry.content, /row 1\.2: 1\.2 An open row with a wrapped criterion/, "it carries the row's number and title: " + got.entry.content);
	assert.ok(got.entry.content.includes(WORK_VERIFY), "and its Verify line whole: " + got.entry.content);
	assert.match(got.entry.content, /1\/4 \(25%\) closed, 3 open/, "and the counts of the checklist: " + got.entry.content);
	assert.match(got.entry.content, /openspec_work \{ action: "goal".*state: "paused"/s, "it spells out the one call that ends the pushing: " + got.entry.content);
	rmSync(root, { recursive: true, force: true });
});

test("the ends of the pushing are the named ones, and each says which end it took (4.3)", async () => {
	// Every row closed.
	const closed = fakeDeps();
	const closedRoot = workProject("closed-change", { tasks: WORK_TASKS.replace(/- \[ \] 1\.2/, "- [x] 1.2").replace(/- \[ \] 1\.3/, "- [x] 1.3").replace(/- \[ \] 1\.4/, "- [x] 1.4") });
	const one = await boundary(closed, makeWorkState(), { project: closedRoot });
	assert.equal(one.kind, "end");
	assert.match(one.say, /every row of this change is closed/i, "closed rows are an end, and the end is named: " + one.say);
	// The goal of the change set to blocked with a reason.
	const blockedGoal = fakeDeps();
	const bg = workProject("bg-change", { work: { goal: { state: "blocked", reason: "the reader stopped it", at: "2026-11-15", holder: "s" } } });
	const two = await boundary(blockedGoal, makeWorkState(), { project: bg });
	assert.equal(two.kind, "end");
	assert.match(two.say, /its goal is blocked - the reader stopped it/, "a blocked goal is an end, with its reason quoted: " + two.say);
	// Every open row declared blocked.
	const blockedRows = fakeDeps();
	const br = workProject("br-change", { work: { tasks: { "1.2": { block: { reason: "the transport is not merged", whose: "another change" } }, "1.3": { block: { reason: "waiting on the reader", whose: "the reader" } }, "1.4": { block: { reason: "waiting on 1.2", whose: "another row" } } } } });
	const three = await boundary(blockedRows, makeWorkState(), { project: br });
	assert.equal(three.kind, "end");
	assert.match(three.say, /no open row of the change is actionable/, "nothing actionable is an end: " + three.say);
	assert.ok(three.say.includes("the transport is not merged"), "and the reasons travel to the reader's line: " + three.say);
	// A goal set to blocked in the middle of a run: the first pass continues, the next pass ends.
	const mid = fakeDeps();
	const midRoot = workProject("mid-change");
	const midWork = makeWorkState();
	const first = await boundary(mid, midWork, { project: midRoot });
	assert.equal(first.kind, "continue", "while the goal is unset the work goes on: " + first.kind);
	await tool(mid, "openspec_work").execute("mid-1", { action: "goal", change: "mid-change", state: "blocked", reason: "the shape of the seam is wrong", project: midRoot });
	const second = await boundary(mid, midWork, { project: midRoot });
	assert.equal(second.kind, "end", "a goal set mid-run ends the pushing at the next boundary: " + second.kind);
	assert.match(second.say, /the shape of the seam is wrong/, "with the reason the agent recorded: " + second.say);
	// An aborted run asks for nothing, and pi suppresses a requested continuation anyway.
	const aborted = await boundary(fakeDeps(), makeWorkState(), { project: workProject("alpha-change"), aborted: true });
	assert.equal(aborted.kind, "none");
	assert.equal(aborted.entry, null, "an aborted run appends nothing: " + JSON.stringify(aborted.entry));
	rmSync(closedRoot, { recursive: true, force: true });
	rmSync(bg, { recursive: true, force: true });
	rmSync(br, { recursive: true, force: true });
	rmSync(midRoot, { recursive: true, force: true });
});

test("the same row is handed again with the same counts, and no counter ends the pushing (4.4)", async () => {
	const f = fakeDeps();
	const root = workProject("epsilon-change");
	const work = makeWorkState();
	const first = await boundary(f, work, { project: root });
	const second = await boundary(f, work, { project: root });
	const third = await boundary(f, work, { project: root });
	assert.equal(first.kind, "continue");
	assert.equal(second.kind, "continue", "a turn that closed nothing is followed by another: " + second.say);
	assert.equal(third.kind, "continue", "and a third, and a fourth: the pushing ends at a named end, never at a count: " + third.say);
	assert.deepEqual(
		{ row: second.entry.content.match(/row ([0-9.]+)/)[1], counts: second.entry.content.match(/\d+\/\d+ \(\d+%\) closed, \d+ open/)[0] },
		{ row: first.entry.content.match(/row ([0-9.]+)/)[1], counts: first.entry.content.match(/\d+\/\d+ \(\d+%\) closed, \d+ open/)[0] },
		"the same row and the same counts travel again, which is what the delta's scenario asks for"
	);
	rmSync(root, { recursive: true, force: true });
});

test("a hand is not only a row: the row's own state and its attached context change what is handed (4.2)", async () => {
	const f = fakeDeps();
	const root = workProject("theta-change");
	const work = makeWorkState();
	const plain = await boundary(f, work, { project: root });
	assert.ok(!/in the middle - work attached:/.test(plain.entry.content), "with nothing attached the hand says nothing about attachments: " + plain.entry.content);
	// The agent records where it got to, and the next hand carries it.
	await tool(f, "openspec_work").execute("t1", { action: "note", change: "theta-change", row: "1.2", files: ["tools/agent-extensions/workbench.ts", "tools/agent-extensions/openspec-core.js"], notes: ["the parser reads the wrapped line", "the writer is next"], project: root });
	const attached = await boundary(f, work, { project: root });
	assert.match(attached.entry.content, /work attached: the parser reads the wrapped line; the writer is next/, "the note travels: " + attached.entry.content);
	assert.match(attached.entry.content, /files: tools\/agent-extensions\/workbench\.ts, tools\/agent-extensions\/openspec-core\.js/, "and so do the files: " + attached.entry.content);
	// A row declared blocked is not handed again, and the hand names whose hand it is in.
	const blocked = fakeDeps();
	const broot = workProject("iota-change");
	await tool(blocked, "openspec_work").execute("i1", { action: "block", change: "iota-change", row: "1.2", reason: "the transport is not merged", whose: "another change", project: broot });
	const handed = await boundary(blocked, makeWorkState(), { project: broot });
	assert.match(handed.entry.content, /row 1\.3/, "the blocked row is stepped over: " + handed.entry.content.split("\n")[1]);
	rmSync(root, { recursive: true, force: true });
	rmSync(broot, { recursive: true, force: true });
});

test("two open changes with nothing held are handed up to the session, not guessed by the loop (4.1)", async () => {
	const f = fakeDeps();
	const root = mkdtempSync(join(tmpdir(), "two-changes-"));
	mkdirSync(join(root, "openspec", "changes", "alpha-change"), { recursive: true });
	mkdirSync(join(root, "openspec", "changes", "beta-change"), { recursive: true });
	writeFileSync(join(root, "openspec", "changes", "alpha-change", "tasks.md"), WORK_TASKS);
	writeFileSync(join(root, "openspec", "changes", "beta-change", "tasks.md"), WORK_TASKS);
	const work = makeWorkState();
	const got = await boundary(f, work, { project: root });
	assert.equal(got.kind, "continue", "the boundary still asks for a turn, so the session can ask the reader: " + got.kind + " - " + (got.say || ""));
	assert.match(got.entry.content, /alpha-change.*beta-change|beta-change.*alpha-change/s, "and the entry names both changes rather than picking one: " + got.entry.content);
	assert.match(got.entry.content, /ask the reader which change this session works/, "and says plainly what to do about it: " + got.entry.content);
	assert.ok(!/row 1\.2/.test(got.entry.content), "it does not hand a row of a change it did not choose: " + got.entry.content);
	// The session takes one; from then on the loop knows which change the run concerns.
	work.heldChange = "beta-change";
	const chose = await boundary(f, work, { project: root });
	assert.match(chose.entry.content, /row 1\.2/, "with one change held the row is handed again: " + chose.entry.content.split("\n")[1]);
	rmSync(root, { recursive: true, force: true });
});

test("a question the reader has not answered holds the pushing back, and an answered one does not (4.5)", async () => {
	const f = fakeDeps();
	const root = workProject("zeta-change");
	const work = makeWorkState();
	// A question asked at the boundary whose answer never came: the reader owes nothing, and the machine waits.
	const parked = await boundary(f, work, { project: root, messages: askFixture("keep the sidecar or not?", null) });
	assert.equal(parked.kind, "none", "an unanswered question at the boundary stops the pushing: " + parked.kind + " - " + (parked.say || ""));
	assert.equal(parked.entry, null, "and nothing is appended while the reader has the floor: " + JSON.stringify(parked.entry));
	// The same state with the answer recorded: the pushing is back on.
	const answered = await boundary(f, work, { project: root, messages: askFixture("keep the sidecar or not?", true) });
	assert.equal(answered.kind, "continue", "with the answer in the conversation the work goes on: " + answered.kind + " - " + (answered.say || ""));
	assert.match(answered.entry.content, /row 1\.2/, "and the row is handed as before: " + answered.entry.content.split("\n").slice(0, 3).join(" / "));
	rmSync(root, { recursive: true, force: true });
});

test("the first run of a session in a project holding an open change is briefed once, and the briefing is small (5.1, 5.2)", async () => {
	const f = fakeDeps();
	const root = workProject("eta-change");
	const work = makeWorkState();
	const first = await workBriefing(depsOf(f), work)({ project: root, firstRunOfSession: true });
	assert.ok(first, "the first run of a session is handed the state of the work");
	assert.equal(first.customType, "openspec-work-briefing", "the injected message is named for what it is: " + first.customType);
	assert.match(first.content, /eta-change/, "it names the change: " + first.content);
	assert.match(first.content, /1\/4 \(25%\) closed, 3 open of 4/, "with closed, open, total and the share: " + first.content);
	assert.match(first.content, /goal: none recorded|goal: /, "and the goal state: " + first.content);
	assert.match(first.content, /next row 1\.2/, "and the row that is next: " + first.content);
	console.log("WORK BRIEFING LENGTH now: " + first.content.length + " characters for a change of 4 rows");
	assert.ok(first.content.length < 700, "the briefing is small enough to pay once: " + first.content.length + " characters");
	// A later run of the same session gets no second briefing.
	const later = await workBriefing(depsOf(f), work)({ project: root, firstRunOfSession: true });
	assert.equal(later, null, "one briefing per session, not one per run: " + JSON.stringify(later));
	// A project with a planning root and no open change is not a project with nothing to say: row 1.1 replaces
	// the silence this test used to assert, because the silence is what a session pays for with ls and cat.
	const empty = mkdtempSync(join(tmpdir(), "brief-empty-"));
	mkdirSync(join(empty, "openspec", "changes"), { recursive: true });
	const none = await workBriefing(depsOf(f), work)({ project: empty, firstRunOfSession: true });
	assert.ok(none, "a root with no open change is briefed with that state, not left silent: " + JSON.stringify(none));
	assert.equal(none.customType, "openspec-work-briefing", "the same kind of message as an open change gets: " + none.customType);
	assert.match(none.content, /no .*change is open|nothing is open/i, "and it says the work is not there: " + none.content);
	rmSync(root, { recursive: true, force: true });
	rmSync(empty, { recursive: true, force: true });
});

// The state on the other side of an archive. Every change ends by being archived, and the repository it leaves
// behind holds no open change: that is the state the transcript of 2026-11-15 measured a session paying for with
// ls and cat over the planning tree. Rows 1.1 and 1.2 write that state as something the first run is told.
function archivedProject(name, tasks) {
	const root = mkdtempSync(join(tmpdir(), "work-archived-"));
	const dir = join(root, "openspec", "changes", "archive", name);
	mkdirSync(dir, { recursive: true });
	writeFileSync(join(dir, "tasks.md"), tasks === undefined ? WORK_TASKS_CLOSED : tasks);
	return root;
}

const WORK_TASKS_CLOSED = [
	"# Tasks",
	"",
	"## 1. A group",
	"",
	"- [x] 1.1 A closed row",
	"  - Verify: the closed row's own measurement.",
	"  Measured 2026-11-15: 4 of 4.",
	"- [x] 1.2 Another closed row",
	"  - Verify: the count it prints.",
	"  Measured 2026-11-15: 3 of 3.",
	"",
].join("\n");

test("a project whose changes are all archived is briefed with the quiet state (1.1)", async () => {
	const f = fakeDeps();
	const root = archivedProject("2026-11-16-eta-change");
	const work = makeWorkState();
	const first = await workBriefing(depsOf(f), work)({ project: root, firstRunOfSession: true });
	assert.ok(first, "a session that opens on an archived change is told so, instead of finding out with ls: " + JSON.stringify(first));
	assert.equal(first.customType, "openspec-work-briefing", "the same kind of message the open state gets: " + first.customType);
	assert.match(first.content, /no (active |open )?change is open|nothing is open/i, "it says the work is finished here: " + first.content);
	assert.ok(first.content.indexOf("2026-11-16-eta-change") >= 0, "it names the most recent change the archive holds: " + first.content);
	assert.match(first.content, /4\/4 \(100%\) closed|2\/2 \(100%\) closed/, "with the counts its checklist holds: " + first.content);
	console.log("QUIET BRIEFING (archived) " + first.content.length + " characters: " + first.content.replace(/\n/g, " | "));
	rmSync(root, { recursive: true, force: true });
});

test("an active change with every row closed is briefed with that state, and no row is invented (1.2)", async () => {
	const f = fakeDeps();
	const root = workProject("theta-change", { tasks: WORK_TASKS_CLOSED });
	const work = makeWorkState();
	const first = await workBriefing(depsOf(f), work)({ project: root, firstRunOfSession: true });
	assert.ok(first, "a checklist with no open row is a state, not a reason to say nothing: " + JSON.stringify(first));
	assert.match(first.content, /theta-change/, "it names the change the session opened on: " + first.content);
	assert.match(first.content, /no open row|every row is closed|0 open of 2/, "it says which of its rows are open: " + first.content);
	assert.ok(!/next row /.test(first.content), "and it hands no row as next when none is open: " + first.content);
	console.log("QUIET BRIEFING (all closed) " + first.content.length + " characters: " + first.content.replace(/\n/g, " | "));
	rmSync(root, { recursive: true, force: true });
});

// The bound the open briefing keeps is the bound the quiet one keeps too, and the point of naming the doors is
// that the session stops reading the planning tree with ls and cat (row 1.3).
test("the quiet briefing stays under the bound and names the doors by their calls (1.3)", async () => {
	const f = fakeDeps();
	const archived = archivedProject("2026-11-16-zeta-change");
	const open = mkdtempSync(join(tmpdir(), "work-quiet-open-"));
	mkdirSync(join(open, "openspec", "changes", "kappa-change"), { recursive: true });
	writeFileSync(join(open, "openspec", "changes", "kappa-change", "tasks.md"), WORK_TASKS_CLOSED);
	const lengths = [];
	for (const [label, root] of [["archived", archived], ["all rows closed", open]]) {
		const work = makeWorkState();
		const brief = await workBriefing(depsOf(f), work)({ project: root, firstRunOfSession: true });
		assert.ok(brief, label + ": the quiet state is briefed");
		lengths.push(brief.content.length);
		assert.ok(brief.content.length < 700, label + ": the quiet briefing is small enough to pay once: " + brief.content.length + " characters");
		assert.match(brief.content, /openspec_query \{ action: "changes" \}/, label + ": it names the project door by the call the session makes at it: " + brief.content);
		assert.match(brief.content, /openspec_work \{ action: "next"/, label + ": and the work door by the call that asks a row: " + brief.content);
		assert.match(brief.content, /Do not read openspec\//, label + ": and says plainly what not to do instead: " + brief.content);
		console.log("QUIET BRIEFING LENGTH (" + label + "): " + brief.content.length + " characters");
	}
	rmSync(archived, { recursive: true, force: true });
	rmSync(open, { recursive: true, force: true });
});

// The one-per-session guard is the same guard the open state runs on; the quiet state must not become a message
// that arrives every run (row 1.4). And a directory with no planning at all gets no briefing of either kind.
test("one quiet briefing per session, and none where there is no planning (1.4)", async () => {
	const f = fakeDeps();
	const root = archivedProject("2026-11-16-iota-change");
	const work = makeWorkState();
	const first = await workBriefing(depsOf(f), work)({ project: root, firstRunOfSession: true });
	const second = await workBriefing(depsOf(f), work)({ project: root, firstRunOfSession: true });
	const third = await workBriefing(depsOf(f), work)({ project: root, firstRunOfSession: true });
	const handed = [first, second, third].filter((b) => b !== null).length;
	assert.equal(handed, 1, "one quiet briefing per session, whatever the state carries: " + handed);
	// A directory with no openspec at all: no briefing, and no invented root.
	const bare = mkdtempSync(join(tmpdir(), "work-no-planning-"));
	const bareWork = makeWorkState();
	const none = await workBriefing(depsOf(f), bareWork)({ project: bare, firstRunOfSession: true });
	assert.equal(none, null, "no OpenSpec root, no briefing of either kind: " + JSON.stringify(none));
	console.log("QUIET BRIEFINGS per session: " + handed + "; over a directory with no planning: " + (none === null ? 0 : 1));
	rmSync(root, { recursive: true, force: true });
	rmSync(bare, { recursive: true, force: true });
});

// The rule the pushing at the settle boundary leans on, asked before the loop exists: which change a run's
// stopping concerns. Four recorded rules, in this order, and no fifth way to decide (design D3).
async function twoChanges(extra) {
	const root = mkdtempSync(join(tmpdir(), "work-concerns-"));
	for (const name of ["alpha-change", "beta-change"]) {
		mkdirSync(join(root, "openspec", "changes", name), { recursive: true });
		writeFileSync(join(root, "openspec", "changes", name, "tasks.md"), WORK_TASKS);
	}
	if (extra) extra(root);
	return root;
}

test("which change a run's stopping concerns is one of four recorded answers, never a guess (4.1)", async () => {
	// One open change: it concerns that change, and the answer says which rule picked.
	const one = workProject("solo-change");
	const first = text(await tool(fakeDeps(), "openspec_work").execute("c1", { action: "next", project: one }));
	assert.match(first, /solo-change/, "exactly one open change concerns it: " + first.split("\n")[0]);
	assert.match(first, /holds exactly one open change/, "and the answer names the rule that chose it: " + first.split("\n")[0]);
	// Two open changes, no goal recorded, a session that took neither: both are named, and the call that picks
	// one is spelled out. Nothing is offered from a change nobody chose.
	const pair = await twoChanges();
	const second = await tool(fakeDeps(), "openspec_work").execute("c2", { action: "next", project: pair });
	assert.ok(second.details.refused, "two unheld changes are refused, not guessed between: " + text(second).split("\n")[0]);
	assert.ok(text(second).includes("alpha-change") && text(second).includes("beta-change"), "and both are named: " + text(second).split("\n")[0]);
	assert.match(text(second), /action: "next", change: "<change>"/, "with the call that picks one spelled out: " + text(second).split("\n")[0]);
	// A session that did take one is answered about that one: the held change outranks the goal rule, which is
	// the seam the loop reads at the boundary.
	const heldDoor = tool(fakeDeps(), "openspec_work");
	await heldDoor.execute("c3", { action: "state", change: "beta-change", project: pair });
	const third = text(await heldDoor.execute("c4", { action: "next", project: pair }));
	assert.match(third, /^next task in beta-change/, "the change this session took is the one answered about: " + third.split("\n")[0]);
	assert.match(third, /this session took it/, "and the answer says so: " + third.split("\n")[0]);
	// A project with nothing open concerns nothing: refused in words, with no row and no counts invented.
	const empty = mkdtempSync(join(tmpdir(), "work-empty-"));
	mkdirSync(join(empty, "openspec", "changes"), { recursive: true });
	const fourth = await tool(fakeDeps(), "openspec_work").execute("c5", { action: "next", project: empty });
	assert.ok(fourth.details.refused, "no open change is an answer, not an empty row: " + text(fourth).split("\n")[0]);
	assert.match(text(fourth), /no open change|Nothing is open/, "said in words the agent can act on: " + text(fourth).split("\n")[0]);
	assert.ok(!/^row /m.test(text(fourth)), "and no row is invented for a change that is not there: " + text(fourth).split("\n")[0]);
});

test("state answers the record as it stands, and names an entry that no row of the checklist holds (2.4)", async () => {
	const f = fakeDeps();
	const root = workProject("delta-change", { work: { goal: { state: "paused", reason: "the reader asked to stop", at: "2026-11-15", holder: "s" }, tasks: { "1.2": { notes: ["kept"] }, "9.9": { notes: ["orphan"] } } } });
	const body = text(await tool(f, "openspec_work").execute("t12", { action: "state", change: "delta-change", project: root }));
	assert.match(body, /paused/, "the goal state reads back: " + body.split("\n")[0]);
	assert.ok(body.includes("the reader asked to stop"), "with its reason: " + body);
	assert.match(body, /2026-11-15/, "and the moment it was set: " + body);
	assert.match(body, /9\.9/, "a record entry naming no row is named as stale: " + body);
});

// ---------- the preflight that says whether a change can be carried to its close (group 3) ----------

// A fixture with one row whose Verify line is missing, one whose number is named by a later row while it is
// still open, and one that is closed - so each part of the preflight has a row to name and a row to leave out.
const PREFLIGHT_TASKS = [
	"# Tasks",
	"",
	"## 1. A group",
	"",
	"- [ ] 1.1 A row with no criterion at all",
	"- [ ] 1.2 A row that names row 1.1 as its prerequisite",
	"  - Verify: a test that names the row it waits on.",
	"- [ ] 1.3 A row with its own criterion",
	"  - Verify: a test that cannot pass without the work.",
	"",
].join("\n");

function preflightProject(root, name, tasks) {
	mkdirSync(join(root, "openspec", "changes", name), { recursive: true });
	writeFileSync(join(root, "openspec", "changes", name, "tasks.md"), tasks);
	writeFileSync(join(root, "openspec", "changes", name, "proposal.md"), "# Proposal\n\n## Why\n\nscratch fixture for the preflight\n\n## What Changes\n\n- scratch\n\n## Capabilities\n\n### New Capabilities\n\nNone.\n\n### Modified Capabilities\n\nNone.\n\n## Impact\n\nscratch\n");
	return root;
}

function validCli(answer) {
	return { cliAnswer: (argv) => (argv[0] === "validate" ? { code: answer ? 0 : 1, stdout: JSON.stringify(answer || { items: [{ id: "x", type: "change", valid: true, issues: [] }], summary: { totals: { items: 1, passed: 1, failed: 0 } } }), stderr: "", killed: false, failedToStart: null } : { code: 0, stdout: "{}", stderr: "", killed: false, failedToStart: null }) };
}

test("ready answers each part of the preflight over a fixture change (3.1)", async () => {
	const f = fakeDeps(validCli(null));
	const root = preflightProject(mkdtempSync(join(tmpdir(), "preflight-")), "alpha-change", PREFLIGHT_TASKS);
	const res = await tool(f, "openspec_work").execute("p1", { action: "ready", change: "alpha-change", project: root });
	const body = text(res);
	assert.match(body, /1\.1/, "the row without a Verify line is named: " + body);
	assert.match(body, /cannot be closed by anybody/, "and the answer says what a row without a criterion means: " + body);
	assert.match(body, /no attached context|carries no context/, "the rows with nothing attached to them are listed: " + body);
	assert.match(body, /valid/i, "the change's own validation is part of the answer: " + body);
	assert.ok(f.calls.cli.some((a) => a[0] === "validate" && a.indexOf("--strict") >= 0), "and it asks the CLI strictly: " + JSON.stringify(f.calls.cli));
});

test("ready stops naming a row once its Verify line is there, and names the CLI's reason when it refuses (3.1)", async () => {
	const fixed = PREFLIGHT_TASKS.replace("- [ ] 1.1 A row with no criterion at all\n", "- [ ] 1.1 A row with its criterion\n  - Verify: a test that fails without the work.\n");
	const f = fakeDeps(validCli(null));
	const root = preflightProject(mkdtempSync(join(tmpdir(), "preflight-")), "beta-change", fixed);
	const body = text(await tool(f, "openspec_work").execute("p2", { action: "ready", change: "beta-change", project: root }));
	assert.ok(!/cannot be closed by anybody/.test(body), "the sentence is gone with the missing line: " + body);
	const broken = fakeDeps(validCli({ items: [{ id: "beta-change", type: "change", valid: false, issues: [{ level: "error", path: "specs/x/spec.md", message: "Requirement text is very long" }] }], summary: { totals: { items: 1, passed: 0, failed: 1 } } }));
	const brokenRoot = preflightProject(mkdtempSync(join(tmpdir(), "preflight-")), "beta-change", fixed);
	const second = text(await tool(broken, "openspec_work").execute("p3", { action: "ready", change: "beta-change", project: brokenRoot }));
	assert.match(second, /Requirement text is very long/, "a refusing CLI is quoted in its own words: " + second);
});

test("ready names a row that waits on a still-open row of its own change, and stops when it is closed (3.2)", async () => {
	const f = fakeDeps(validCli(null));
	const root = preflightProject(mkdtempSync(join(tmpdir(), "preflight-")), "gamma-change", PREFLIGHT_TASKS);
	const body = text(await tool(f, "openspec_work").execute("p4", { action: "ready", change: "gamma-change", project: root }));
	assert.match(body, /1\.2/, "the waiting row is named: " + body.split("\n").join(" / "));
	assert.match(body, /waits on 1\.1|waits on row 1\.1/, "and the row it waits on with it: " + body.split("\n").join(" / "));
	assert.match(body, /does not carry|should not carry/, "the answer calls it a dependency the checklist should not carry: " + body.split("\n").join(" / "));
	const closedFirst = PREFLIGHT_TASKS.replace("- [ ] 1.1 A row", "- [x] 1.1 A row");
	const secondRoot = preflightProject(mkdtempSync(join(tmpdir(), "preflight-")), "delta-change", closedFirst);
	const second = text(await tool(f, "openspec_work").execute("p5", { action: "ready", change: "delta-change", project: secondRoot }));
	assert.ok(!/waits on 1\.1/.test(second), "with 1.1 closed, no row waits on anything: " + second.split("\n").join(" / "));
});

// The strict check asked by word through the door, and the answer that says which command answered. Measured
// 2026-11-15 at call #657 of one session: the caller was told "action \"validate\" does not take strict", and the
// answer that did arrive carried the CLI's JSON with no word about the check behind it.
test("the validation answer says which command it ran, strict asked or not (3.2)", async () => {
	const root = scratchProject(["one-change"]);
	const ran = [];
	const f = fakeDeps({ cliAnswer: (argv) => { ran.push(argv.slice()); return { code: 0, stdout: cliStdoutFor(argv), stderr: "", killed: false, failedToStart: null }; } });
	const asked = await tool(f, "openspec_query").execute("v1", { action: "validate", args: { item: "one-change", strict: true }, project: root });
	assert.match(JSON.stringify(asked.details.argv), /--strict/, "the command carried the CLI's flag: " + JSON.stringify(asked.details.argv));
	assert.match(text(asked), /--strict/, "and the answer names the check that answered: " + text(asked).slice(0, 240));
	const plain = await tool(f, "openspec_query").execute("v2", { action: "validate", args: { item: "one-change", strict: false }, project: root });
	assert.ok(!JSON.stringify(plain.details.argv).includes("--strict"), "asked as false, no flag ran: " + JSON.stringify(plain.details.argv));
	assert.match(text(plain), /openspec validate one-change/, "and the answer still says which command ran: " + text(plain).slice(0, 240));
	assert.deepEqual(ran[0], ["validate", "one-change", "--type", "change", "--strict", "--json"], "the CLI saw the first command word for word: " + JSON.stringify(ran[0]));
	assert.deepEqual(ran[1], ["validate", "one-change", "--type", "change", "--json"], "and the second: " + JSON.stringify(ran[1]));
	const argsText = tool(f, "openspec_query").parameters.properties.args.description;
	assert.match(argsText, /strict/, "and the argument text names the word the caller can now use: " + argsText.slice(0, 200));
	rmSync(root, { recursive: true, force: true });
});

// the-goal-keeps-up-with-the-work, rows 1.2 and 2.4: the holder comes from the session the harness names, and
// the row close carries the change's goal and says so in its answer.
test("the holder of an active goal is the session the harness names, not the subprocess environment (1.2)", async () => {
	const root = scratchProject(["one-change"]);
	const f = fakeDeps();
	f.deps.sessionId = () => "";
	const record = join(root, "openspec", "changes", "one-change", core.WORK_FILE);
	// A process with no name at all: the goal is written, and the answer says the holder is unnamed.
	const unnamed = await tool(f, "openspec_work").execute("g1", { action: "goal", change: "one-change", state: "active", project: root });
	assert.match(text(unnamed), /the holder is unnamed/, "a process with no name to give is told the gap, not refused: " + text(unnamed));
	assert.equal(JSON.parse(readFileSync(record, "utf8")).goal.state, "active", "and the goal is active all the same: " + readFileSync(record, "utf8"));
	assert.equal(JSON.parse(readFileSync(record, "utf8")).goal.holder, "", "with nobody named yet");
	// The next call, which can ask the harness, writes the name into the live goal.
	const named = await tool(f, "openspec_work").execute("g2", { action: "goal", change: "one-change", state: "active", project: root }, undefined, undefined, { sessionManager: { getSessionId: () => "harness-sess-42" } });
	assert.match(text(named), /goal: active/, text(named));
	assert.equal(JSON.parse(readFileSync(record, "utf8")).goal.holder, "harness-sess-42", "the harness named the session, so the record says so");
	rmSync(root, { recursive: true, force: true });
	rmSync(f.dir, { recursive: true, force: true });
});

test("row close reports the goal it moved (2.4)", async () => {
	const root = scratchProject(["one-change"]);
	const f = fakeDeps();
	f.deps.sessionId = () => "";
	const closed = await tool(f, "openspec_row_close").execute("g3", { change: "one-change", row: "7.1", evidence: "node --test tools/agent-extensions/: 4 tests green", project: root }, undefined, undefined, { sessionManager: { getSessionId: () => "harness-sess-7" } });
	const body = text(closed);
	assert.match(body, /goal: active - the closing of row 7\.1/, "the answer says the goal came back to active: " + body);
	const recordFile = join(root, "openspec", "changes", "one-change", core.WORK_FILE);
	assert.ok(existsSync(recordFile), "the record exists beside the checklist");
	const doc = JSON.parse(readFileSync(recordFile, "utf8"));
	assert.equal(doc.goal.state, "active", "a change whose row was closed holds an active goal: " + readFileSync(recordFile, "utf8"));
	assert.equal(doc.goal.holder, "harness-sess-7", "held by the session the harness named");
	assert.equal(closed.details.goalMoved, true, "and the details carry it, for a caller that reads fields");
	assert.match(tool(f, "openspec_row_close").description, /work record/, "the tool's own description names the record among the files it writes");
	rmSync(root, { recursive: true, force: true });
	rmSync(f.dir, { recursive: true, force: true });
});

test("a row close on a change with a blocked row leaves the goal where it was (2.4)", async () => {
	const root = scratchProject(["one-change"]);
	const f = fakeDeps();
	const blocked = await tool(f, "openspec_work").execute("g4", { action: "block", change: "one-change", row: "7.2", reason: "the transport is not merged", whose: "another change", project: root });
	assert.match(text(blocked), /blocked/, text(blocked));
	const closed = await tool(f, "openspec_row_close").execute("g5", { change: "one-change", row: "7.1", evidence: "node --test: green", project: root });
	const body = text(closed);
	assert.match(body, /goal left where it was: row 7.2 is blocked, in the hands of another change/, "the answer names the row that holds the goal down: " + body);
	assert.equal(closed.details.goalMoved, false, "and nothing moved: " + JSON.stringify(closed.details));
	rmSync(root, { recursive: true, force: true });
	rmSync(f.dir, { recursive: true, force: true });
});

// Row 5.1 of work-resumes-on-the-readers-word: the boundary is the only place that knows why a run was left
// alone. Today the paths that decide "ask for nothing" return without a word, so after the fact a quiet hour
// and a boundary that never fired read the same in the journal - and this session's own diagnosis went wrong
// on exactly that ambiguity (measured 2026-11-17: three hours of a session holding a change with open rows and
// an active goal, two matches for the log string in the journal, both of them that session's own thinking).
test("the boundary writes the decision it took, including the decision that asks for nothing (5.1)", async () => {
	const nowhere = fakeDeps();
	const got1 = await boundary(nowhere, makeWorkState(), { project: "/tmp/definitely-not-an-openspec-root-" + process.pid });
	assert.equal(got1.kind, "none", "a directory with no OpenSpec root asks for nothing: " + JSON.stringify(got1));
	let logged = nowhere.calls.log.join("\n");
	assert.match(logged, /openspec-work-loop: none/, "and the asking-for-nothing is still written down: " + logged);
	assert.match(logged, /no OpenSpec root/, "the line names the reason the reader would ask about: " + logged);

	const askedFor = fakeDeps();
	const rootQ = workProject("delta-change");
	const got2 = await boundary(askedFor, makeWorkState(), {
		project: rootQ, change: "delta-change", messages: askFixture("which change first?", null),
	});
	assert.equal(got2.kind, "none", "a standing question to the reader stops the pushing from asking: " + JSON.stringify(got2));
	logged = askedFor.calls.log.join("\n");
	assert.match(logged, /openspec-work-loop: none/, "the wait for the reader is a decision, and it is written: " + logged);
	assert.match(logged, /question/, "naming what it waits on: " + logged);
	rmSync(rootQ, { recursive: true, force: true });

	const going = fakeDeps();
	const rootGo = workProject("epsilon-change");
	const got3 = await boundary(going, makeWorkState(), { project: rootGo, change: "epsilon-change" });
	assert.equal(got3.kind, "continue", "an open row with an active goal asks for one further turn: " + JSON.stringify(got3));
	logged = going.calls.log.join("\n");
	const asks = (logged.match(/one further turn asked for/g) || []).length;
	assert.equal(asks, 1, "the ask is written once, not once by the decider and again by the handler: " + logged);
	assert.match(logged, /epsilon-change/, "and that one line names the change it pushed for: " + logged);
	rmSync(rootGo, { recursive: true, force: true });
});

// ---- row 3.1 of the-machine-names-its-own-moves: text that still carries a substitution marker ----

// The marker shape, copied out of the diffs of the two archived commits that had to repair their evidence
// afterwards: ffde67f fixed two notes written with the marker in place of the numbers measured, 638ac26 one.
// It is the escape a template literal needs around a dollar sign, left standing inside a plain string.
const MARKER = "${'$'}HOME/.pi/agent/sessions/one.jsonl";

test("a write whose text still carries a substitution marker is refused before the file (3.1)", async () => {
	const TASKS = "# Tasks\n\n## 1. One group\n\n- [ ] 1.1 One row is open.\n  Verify: the door writes.\n";
	const f = fakeDeps();
	const root = workProject("marker-change", { tasks: TASKS });
	const dir = join(root, "openspec", "changes", "marker-change");
	const w = tool(f, "openspec_write");
	const leak = "Why\n\nThe instrument read " + MARKER + " and printed 3.\n";

	const first = await w.execute("w-leak", { change: "marker-change", action: "artifact", kind: "proposal", content: leak, project: root });
	assert.ok(first.details.refused && !first.details.created, "a text carrying the marker is refused, not written: " + first.content[0].text.slice(0, 240));
	assert.ok(!existsSync(join(dir, "proposal.md")), "the refusal wrote no byte and no directory: " + JSON.stringify(f.calls.log));
	assert.match(first.content[0].text, /substitution marker/, "the refusal says what it found: " + first.content[0].text);
	assert.ok(first.content[0].text.includes("${'$'}"), "and shows the marker itself: " + first.content[0].text);
	assert.match(first.content[0].text, /line 3, character \d+/, "and names where it stands: " + first.content[0].text);

	const clean = leak.replace(MARKER, "the transcript at /home/brom/.pi/agent/sessions/one.jsonl");
	const again = await w.execute("w-clean", { change: "marker-change", action: "artifact", kind: "proposal", content: clean, project: root });
	assert.ok(again.details.created, "the same call with the marker replaced by its value writes the file: " + again.content[0].text.slice(0, 240));
	assert.equal(readFileSync(join(dir, "proposal.md"), "utf8"), clean, "and the bytes on disk are the text without the marker");
	const writeLines = f.calls.log.filter((line) => /openspec-write: wrote/.test(line));
	assert.equal(writeLines.length, 1, "the refused call logged nothing about writing, the accepted one left one line: " + writeLines.join(" | ") + " | all: " + f.calls.log.join(" | ") + " (row 3.2 adds a separate openspec-marker line for the refusal)");

	// The row half of the same door: a note carrying the marker is refused, and the checklist keeps its shape.
	const rowLeak = await w.execute("w-row-leak", { change: "marker-change", action: "row", title: "A row about readings", verify: "the door writes", notes: ["read " + MARKER + " again"], project: root });
	assert.ok(rowLeak.details.refused && !rowLeak.details.created, "a row note carrying the marker is refused: " + rowLeak.content[0].text.slice(0, 240));
	assert.equal(readFileSync(join(dir, "tasks.md"), "utf8"), TASKS, "the checklist did not change: " + readFileSync(join(dir, "tasks.md"), "utf8").slice(0, 140));

	// The evidence path, which is where the three archived repairs came from in the first place.
	const c = tool(f, "openspec_row_close");
	const closeLeak = await c.execute("c-leak", { change: "marker-change", row: "1.1", evidence: "Measured: the reading of " + MARKER + " printed 3.", project: root });
	assert.ok(closeLeak.details.refused, "evidence carrying the marker is refused before the tick: " + closeLeak.content[0].text.slice(0, 240));
	assert.match(readFileSync(join(dir, "tasks.md"), "utf8"), /- \[ \] 1\.1/, "and the row is still unticked afterwards");

	// The shape inside backticks is documentation of the guard, not a leak: the archived session analysis quotes
	// it that way, and a rule that refused the quote would refuse its own documentation.
	const doc = await w.execute("w-doc", { change: "marker-change", action: "artifact", kind: "design", content: "Design\n\nThe marker (`" + MARKER + "`-style) lands in the artifact.\n", project: root });
	assert.ok(doc.details.created, "a marker quoted inside backticks is documentation of the shape: " + doc.content[0].text.slice(0, 240));
	rmSync(root, { recursive: true, force: true });
});

// ---- row 3.2 of the-machine-names-its-own-moves: the guard sits with the other guards ----

test("the marker guard is subscribed with the other two and writes one journal line per event (3.2)", async () => {
	const f = fakeDeps();
	const pi = fakePi(f);
	const handle = pi.handlers.tool_call;
	const ev = (toolName, input) => ({ type: "tool_call", toolName: toolName, input: input });

	const leak = "Why\n\nread " + MARKER + "\n";
	const first = await handle(ev("openspec_write", { change: "guard-change", action: "artifact", kind: "proposal", content: leak }));
	const show = (value) => String(value === undefined ? "(no guard answered)" : JSON.stringify(value)).slice(0, 200);
	assert.ok(first !== undefined, "the chain answers a write that carries the marker, before the door runs: " + show(first));
	assert.match(String(first && first.reason), /substitution marker/, "and the answer names the shape: " + show(first));
	assert.match(String(first && first.reason), /line 3, character 6/, "with the place it stands at: " + show(first));
	assert.equal(f.calls.log.filter((line) => /openspec-marker/.test(line)).length, 1, "one journal line for the event: " + f.calls.log.join(" | "));
	assert.match(f.calls.log.join("\n"), /openspec_write.*content|content.*openspec_write/, "and the line names the door and the argument it found it in: " + f.calls.log.join(" | "));

	const again = await handle(ev("openspec_write", { change: "guard-change", action: "artifact", kind: "proposal", content: leak }));
	assert.ok(again !== undefined, "an identical repeat is refused too, unlike the shell pointer: writing the same bytes would write the leak");
	assert.equal(f.calls.log.filter((line) => /openspec-marker/.test(line)).length, 2, "and that event leaves its own line: " + f.calls.log.join(" | "));

	// A clean call to the same door is the guards' business for other reasons only: the marker guard stays silent.
	const clean = await handle(ev("openspec_row_close", { change: "guard-change", row: "1.1", evidence: "node --test: 3 tests green" }));
	assert.equal(f.calls.log.filter((line) => /openspec-marker/.test(line)).length, 2, "the clean call added no marker line: " + f.calls.log.join(" | ") + " | answered: " + String(clean).slice(0, 120));

	// A shell line is left out on purpose: splitting one line into commands is what the archived change's row on
	// chained shell lines showed to be unreliable, and a shape inside a commit message wants a different fix.
	const shell = await handle(ev("bash", { command: "echo " + MARKER }));
	assert.ok(shell === undefined || !/substitution marker/.test(String((shell && shell.reason) || "")), "the marker guard does not read a shell line: " + String(shell === undefined ? "(nothing)" : JSON.stringify(shell)).slice(0, 160));
});

// ---- row 1.1 of artifacts-are-written-through-the-tool: the writing door, end to end ----

// The core rules are held in openspec-core.test.js; what is held here is that the registered door reaches the
// disk: the four artifacts land at the paths the layout names, a refusal leaves no file and no directory, and the
// answer carries the checklist's counts as they stand after the write.
test("the writing door writes the four artifacts where the layout names them and answers with the counts after the write (1.1)", async () => {
	const f = fakeDeps();
	const root = workProject("write-door-change", {
		tasks: "# Tasks\n\n## 1. The door exists\n\n- [ ] 1.1 One row is open.\n  Verify: the door writes.\n\n- [ ] 1.2 Another row is open.\n  Verify: the door writes.\n",
	});
	mkdirSync(join(root, "openspec", "specs", "alpha-capability"), { recursive: true });
	const w = tool(f, "openspec_write");
	const dir = join(root, "openspec", "changes", "write-door-change");

	for (const [kind, rel, body] of [
		["proposal", "proposal.md", "# Why\n\nThe writing door exists.\n"],
		["design", "design.md", "# Design\n\n## Decision 1. No shell-out.\n"],
		["specs", join("specs", "alpha-capability", "spec.md"), "# alpha-capability delta\n\n## ADDED Requirements\n"],
	]) {
		const res = await w.execute("w-" + kind, { change: "write-door-change", action: "artifact", kind: kind, capability: "alpha-capability", content: body, project: root });
		assert.ok(res.details.created, kind + " must be written, got: " + res.content[0].text.slice(0, 240));
		assert.equal(readFileSync(join(dir, rel), "utf8"), body, kind + ": the bytes on disk are the content the call carried");
		assert.match(res.content[0].text, /0\/2 closed, 2 open of 2/, kind + ": the answer carries the checklist's counts: " + res.content[0].text);
	}

	// The fourth artifact: a whole checklist rewritten, and the counts that come back are the new file's.
	const NEW_TASKS = "# Tasks\n\n## 1. The door exists\n\n- [x] 1.1 One row is closed.\n  Verify: the test named it.\n\n- [ ] 1.2 Another row is open.\n  Verify: the door writes.\n\n- [ ] 1.3 A third row is open.\n  Verify: the door writes.\n";
	const tasksRes = await w.execute("w-tasks", { change: "write-door-change", action: "artifact", kind: "tasks", content: NEW_TASKS, project: root });
	assert.ok(tasksRes.details.created, "a checklist is written whole: " + tasksRes.content[0].text.slice(0, 200));
	assert.equal(readFileSync(join(dir, "tasks.md"), "utf8"), NEW_TASKS, "the checklist on disk is the content the call carried");
	assert.match(tasksRes.content[0].text, /1\/3 closed, 2 open of 3/, "the counts are the file after the write, not before it: " + tasksRes.content[0].text);

	// A delta for a capability the project does not hold: refused, and no directory appears for it.
	const bad = await w.execute("w-bad", { change: "write-door-change", action: "artifact", kind: "specs", capability: "beta-capability", content: "# beta-capability delta\n\n## ADDED Requirements\n", project: root });
	assert.ok(bad.details.refused && !bad.details.created, "a delta for a capability the project has no directory for is refused: " + JSON.stringify(bad.details).slice(0, 200));
	assert.match(bad.content[0].text, /alpha-capability/, "the refusal names the capability the project does hold: " + bad.content[0].text);
	assert.ok(!existsSync(join(dir, "specs", "beta-capability")), "a refused delta created no directory and no file");

	// A row through the door: the checklist gains it and the record beside it gains its context, in one act.
	const row = await w.execute("w-row", { change: "write-door-change", action: "row", title: "A row created through the door.", verify: "the wiring test reads it back.", files: ["tools/agent-extensions/workbench.ts"], notes: ["The door writes both halves or neither."], project: root });
	assert.ok(row.details.created, "a row with its context is written: " + row.content[0].text.slice(0, 240));
	const tasksNow = readFileSync(join(dir, "tasks.md"), "utf8");
	assert.match(tasksNow, /^- \[ \] 1\.4 A row created through the door\.$/m, "the row joined its group with the group's number: " + tasksNow);
	const rec = readWork(root, "write-door-change");
	assert.ok(rec && JSON.stringify(rec).includes("1.4"), "the record beside the checklist holds the row's number: " + JSON.stringify(rec).slice(0, 240));
	assert.match(row.content[0].text, /1\/4 closed, 3 open of 4/, "the counts come after the write: " + row.content[0].text);

	// The same door refuses a row that carries no context, and the checklist keeps its bytes.
	const before = readFileSync(join(dir, "tasks.md"), "utf8");
	const bare = await w.execute("w-bare", { change: "write-door-change", action: "row", title: "A row with nothing attached.", verify: "nothing refuses it yet.", project: root });
	assert.ok(bare.details.refused, "a bare row is refused: " + JSON.stringify(bare.details).slice(0, 200));
	assert.equal(readFileSync(join(dir, "tasks.md"), "utf8"), before, "the refused row wrote nothing at all");

	// An action the door does not take sends the caller to the doors that hold the question.
	const none = await w.execute("w-none", { change: "write-door-change", action: "spike", project: root });
	assert.ok(none.details.refused, "an unknown action is refused: " + JSON.stringify(none.details).slice(0, 200));
	for (const name of ["openspec_query", "openspec_work", "openspec_row_close", "openspec_change"]) {
		assert.ok(none.content[0].text.includes(name), "the refusal names the door that holds the question (" + name + "): " + none.content[0].text);
	}
	rmSync(root, { recursive: true, force: true });
});

// Row 1.2, the half that belongs to the surface: the naming text must be inside the description an agent actually
// reads, not only inside the module that builds it. Today neither existing door carries any word about the
// writing door, which is what this test is red for.
test("the three doors carry the naming text in the description an agent reads (1.2)", () => {
	const f = fakeDeps();
	const doors = ["openspec_query", "openspec_work", "openspec_write"];
	for (const d of doors) {
		const t = tool(f, d);
		const note = core.doorNote(d);
		assert.ok(t.description.includes(note.trim()), d + ": its registered description carries the naming text: " + t.description.slice(-320));
		for (const other of doors) {
			if (other === d) continue;
			assert.ok(t.description.includes(other), d + ": the description an agent reads names " + other);
			// Naming the door is half of it: the description spells out the call to make instead, so a session
			// refused at the wrong door has the next call in front of it.
			assert.ok(t.description.includes(core.doorCall(other)), d + ": it spells out the call that asks " + other + ": " + core.doorCall(other));
		}
	}
	rmSync(f.dir, { recursive: true, force: true });
});

// Row 1.1 of work-resumes-on-the-readers-word: a goal state the tool sets says which hand set it and the moment it
// was set. The hand is not decoration: the reader's next message clears a state the agent set and leaves his own
// pause alone, and that judgment cannot be made from a record that cannot say who acted. The moment is not
// decoration either: a goal that has stood for hours is met differently from one set a minute ago, and an age is
// read from a stamp that carries the time.
test("a goal the tool sets names the hand and the moment, and the state it replaces stays as a trail (1.1)", async () => {
	const f = fakeDeps();
	const root = workProject("trail-change");
	const w = tool(f, "openspec_work");
	await w.execute("h1", { action: "goal", change: "trail-change", state: "blocked", reason: "the transport is not merged", project: root });
	const first = readWork(root, "trail-change");
	assert.equal(first.goal.state, "blocked", "the state lands: " + JSON.stringify(first.goal));
	assert.equal(first.goal.set_by, "agent", "the hand that set it is written by the tool, not guessed later: " + JSON.stringify(first.goal));
	assert.match(first.goal.set_at, /^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}Z$/, "the moment carries the time, not just the day: " + JSON.stringify(first.goal));

	await w.execute("h2", { action: "goal", change: "trail-change", state: "paused", reason: "the reader asked to stop", project: root });
	const second = readWork(root, "trail-change");
	assert.equal(second.goal.set_by, "agent", "the new state names its hand too: " + JSON.stringify(second.goal));
	assert.equal(second.goal.history.length, 1, "the state that was replaced leaves its trail in the record: " + JSON.stringify(second.goal));
	assert.equal(second.goal.history[0].state, "blocked", "the trail names the state that was cleared: " + JSON.stringify(second.goal.history));
	assert.equal(second.goal.history[0].set_by, "agent", "and the hand that set it: " + JSON.stringify(second.goal.history));
	assert.ok(second.goal.history[0].set_at, "and the moment it was set: " + JSON.stringify(second.goal.history));
});

// Row 1.2 of work-resumes-on-the-readers-word: the door's own answers speak the hand and the moment beside the goal
// state. A reader who is told a change is blocked and not told whose block it is cannot act on the sentence - his
// next message lifts a state the agent set and leaves a pause he chose alone, and which of the two it is sits in
// the record, not in his memory of the session.
test("the door's answers name the hand and the moment beside a goal that is not moving (1.2)", async () => {
	const f = fakeDeps();
	const root = workProject("speak-change");
	const w = tool(f, "openspec_work");
	await w.execute("g1", { action: "goal", change: "speak-change", state: "blocked", reason: "the transport is not merged", project: root });
	const head = (r) => String(r).split("\n").slice(0, 8).join("\n");

	const nxt = text(await w.execute("g2", { action: "next", change: "speak-change", project: root }));
	assert.match(nxt, /goal: blocked - the transport is not merged/, head(nxt));
	assert.match(nxt, /set by agent/, "the next answer names the hand that set the state: " + head(nxt));
	assert.match(nxt, /\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}Z/, "and the moment it was set, to the second: " + head(nxt));

	const st = text(await w.execute("g3", { action: "state", change: "speak-change", project: root }));
	assert.match(st, /goal: blocked - the transport is not merged/, head(st));
	assert.match(st, /set by agent/, "the state answer names the hand too: " + head(st));

	const rd = text(await w.execute("g4", { action: "ready", change: "speak-change", project: root }));
	assert.match(rd, /goal: blocked/, "the ready answer reports a goal that is not moving: " + head(rd));
	assert.match(rd, /set by agent|held by a hand|blocked by the agent/, "and says whose state it is: " + head(rd));
});

// Row 6.1 of work-resumes-on-the-readers-word: a run that begins in a project holding an active goal is met with
// that goal, its age and the row the work is on - even when it is not the session's first run. The guard today is
// `work.briefedFor === root`, which answers once per session, and a session that has been working for an hour
// forgets what it was working on between turns while the record remembers it perfectly well.
test("a run that begins with an active goal is met with the goal, its age and its row, and so is the next one (6.1)", async () => {
	const f = fakeDeps({ clock: { value: Date.parse("2026-11-17T12:00:00Z") } });
	const pi = fakePi(f);
	const root = workProject("omega-change", {
		work: {
			goal: { state: "active", reason: "the reader asked for the loop", at: "2026-11-17", set_at: "2026-11-17T09:00:00Z", set_by: "agent", holder: "test-session" },
			tasks: { "1.2": { files: ["internal/manager/manager.go"], notes: ["the trap: one carry per run"] } },
		},
	});

	const first = await pi.handlers.before_agent_start({ type: "before_agent_start", prompt: "start the work", images: [] }, { cwd: root });
	assert.ok(first && first.message, "the first run is handed the state of the work: " + JSON.stringify(first));

	// The second run of the same session. Nothing between the two runs read one of the OpenSpec doors, so the
	// state of the work is restated rather than assumed.
	const second = await pi.handlers.before_agent_start({ type: "before_agent_start", prompt: "go on", images: [] }, { cwd: root });
	const body = second && second.message && second.message.content;
	assert.ok(body, "the second run of the session is met with the goal too: " + JSON.stringify(second));
	assert.equal(second.message.display, false, "and it is not shown to the reader as a message of his own: " + JSON.stringify(second.message.display));
	assert.match(body, /omega-change/, "it names the change: " + body);
	assert.match(body, /row 1\.2/, "the row the work is on: " + body);
	assert.match(body, /25%/, "the closed share: " + body);
	assert.match(body, /3 hours/, "and the age of the goal in hours: " + body);
	assert.match(body, /the reader asked for the loop/, "the reason the goal carries: " + body);
	assert.match(body, /internal\/manager\/manager\.go/, "the files attached to the row: " + body);
	assert.match(body, /the trap: one carry per run/, "the notes attached to the row: " + body);

	// A run whose previous turn did read one of the doors is not reminded: the agent asked for the state a
	// moment ago, and repeating it would be a sentence the session already has.
	const toolCall = await pi.handlers.tool_call({ type: "tool_call", toolName: "openspec_work", args: { action: "next", change: "omega-change" } });
	const third = await pi.handlers.before_agent_start({ type: "before_agent_start", prompt: "and now?", images: [] }, { cwd: root });
	assert.ok(!third || third.message === undefined, "the run after a turn that read the doors is met with nothing: " + JSON.stringify(third) + " (the tool_call answered " + JSON.stringify(toolCall) + ")");

	// And the reminder comes back on the run after that one, because the turn that read the doors is now two
	// turns old.
	const fourth = await pi.handlers.before_agent_start({ type: "before_agent_start", prompt: "still going", images: [] }, { cwd: root });
	const again = fourth && fourth.message && fourth.message.content;
	assert.ok(again && /row 1\.2/.test(again), "the run after a door-reading turn is reminded again: " + JSON.stringify(fourth));
	rmSync(root, { recursive: true, force: true });
});

// Row 7.2 of work-resumes-on-the-readers-word: a door that refuses writes no byte. An agent who wants to rest his
// work without saying why finds the record exactly as he left it, active goal and all, so the only way to stop the
// pushing is the way that names a reason the reader can read.
test("a goal write refused for want of a reason leaves the record byte for byte as it was (7.2)", async () => {
	const f = fakeDeps();
	const root = workProject("reason-change");
	const w = tool(f, "openspec_work");
	await w.execute("r1", { action: "goal", change: "reason-change", state: "active", reason: "the reader asked for the loop", project: root });
	const file = join(root, "openspec", "changes", "reason-change", "work.json");
	const before = shaOf(file);
	for (const state of ["interrupted", "paused", "blocked"]) {
		const refused = await w.execute("r2-" + state, { action: "goal", change: "reason-change", state: state, project: root });
		const body = text(refused);
		assert.match(body, /owes the reason/, state + ": the refusal says what is owed: " + body);
		assert.match(body, /reason/, state + ": and names the argument: " + body);
		assert.equal(shaOf(file), before, state + ": the record is not one byte different: " + body);
	}
	const read = JSON.parse(readFileSync(file, "utf8"));
	assert.equal(read.goal.state, "active", "and the work keeps its active goal through all three refusals: " + JSON.stringify(read.goal));
	assert.equal(read.goal.set_by, "agent", "with the hand that set it still named: " + JSON.stringify(read.goal));
	rmSync(root, { recursive: true, force: true });
});

// Row 5.2 of work-resumes-on-the-readers-word: the change a session holds has to survive the death of the host that
// held it. The extension remembers "which change am I working on" in the process, and a process that died takes that
// memory with it; what is left is the record each change keeps in the project, and the boundary at the end of a run
// must read that rather than mourn the memory. The test starts from a fresh WorkState - exactly what a new host
// process has - in a project holding two open changes, so the answer cannot come from there being only one.
test("the change the record holds active survives the death of the host that held it (5.2)", async () => {
	const f = fakeDeps();
	const root = workProject("held-change", { work: { goal: { state: "active", reason: "the reader asked for the loop", at: "2026-11-17", set_at: "2026-11-17T09:00:00Z", set_by: "agent", holder: "a-session-whose-host-died" } } });
	// A second open change, holding no goal at all: the project is no longer one change deep, so the only thing
	// that can name which one the work stands on is the record.
	mkdirSync(join(root, "openspec", "changes", "other-change"), { recursive: true });
	writeFileSync(join(root, "openspec", "changes", "other-change", "tasks.md"), "# Tasks\n\n## 1. Another group\n\n- [ ] 1.1 A row of the change nobody is carrying\n  - Verify: " + WORK_VERIFY + "\n");

	const afterDeath = makeWorkState();
	assert.equal(afterDeath.heldChange, "", "a process that has just started holds no change in memory: " + JSON.stringify(afterDeath));
	const got = await boundary(f, afterDeath, { project: root });
	assert.equal(got.kind, "continue", "the pushing does not stop because the memory of a dead process is gone: " + got.kind + " - " + (got.say || ""));
	assert.match(got.say, /held-change/, "the boundary names the change the record holds active: " + got.say);
	assert.match(got.entry.content, /held-change/, "and the entry it hands names the same change: " + got.entry.content.slice(0, 200));
	assert.match(got.entry.content, /row 1\.2/, "with the row the work stands on: " + got.entry.content.slice(0, 240));
	assert.ok(!got.entry.content.includes("other-change"), "the change with no goal record is not the one carried on: " + got.entry.content.slice(0, 240));

	// And the dead holder does not make the change somebody else's: the loop's choice comes from the record's goal,
	// not from a holder string that names a session which no longer exists.
	// The same project, with a live memory of a different change: the session's own memory is read first, which is
	// what shows the answer above came out of the record rather than out of the order the directory lists things in.
	const remembering = makeWorkState();
	remembering.heldChange = "other-change";
	const remembered = await boundary(f, remembering, { project: root });
	assert.match(remembered.say, /other-change/, "a session that remembers carries the change it remembers: " + remembered.say);
	assert.match(got.say, /held-change/, "while a session that remembers nothing carries the change the record holds active: " + got.say);
	rmSync(root, { recursive: true, force: true });
});

// Row 5.4 of work-resumes-on-the-readers-word: the boundary a run ends on has to be named, not assumed. pi's docs
// draw two settle events after a run - agent_end, then the actionable agent_before_settle, then agent_settled - and
// they say an aborted run goes from agent_end straight to agent_settled, skipping the actionable one. Which of
// those reaches this extension for a run a bridge drove is not a claim to reason out but a line to read, so the
// extension writes one arrival line per settle event, at the entry of each handler, before its guards: a reading of
// the journal for one pid then says which arrived, and a missing line means the event never came.
test("the extension writes an arrival line for each settle event, at the entry and before its guards (5.4)", async () => {
	const f = fakeDeps();
	const handlers = {};
	activate({ registerTool: () => undefined, on: (name, h) => { handlers[name] = h; } }, f.deps);
	assert.ok(handlers.agent_end, "the extension subscribes to agent_end: " + Object.keys(handlers).join(", "));
	await handlers.agent_end({ type: "agent_end", messages: [] }, { cwd: "/tmp" });
	let logged = f.calls.log.join("\n");
	assert.match(logged, /openspec-settle: agent_end/, "agent_end writes that it arrived: " + logged);

	// The actionable boundary: the arrival line comes before the guards, so a boundary that reaches the handler and
	// then asks for nothing still shows that pi handed it over at all. That is the difference a journal cannot draw
	// today between a boundary never delivered and a boundary that decided to be quiet.
	const quiet = "/tmp/definitely-not-an-openspec-root-" + process.pid + "-5-4";
	await handlers.agent_before_settle({ type: "agent_before_settle", entries: [], continue: false, outcome: {}, context: { contextMessages: [], canContinue: true } }, { cwd: quiet });
	logged = f.calls.log.join("\n");
	const lines = f.calls.log.map((c) => String(c));
	const arrived = lines.findIndex((l) => /openspec-settle: agent_before_settle/.test(l));
	const decided = lines.findIndex((l) => /openspec-work-loop:/.test(l));
	assert.ok(arrived !== -1, "the actionable boundary writes that it arrived: " + logged);
	assert.ok(decided !== -1, "and writes the decision it took: " + logged);
	assert.ok(arrived < decided, "the arrival comes first, before the guards: " + JSON.stringify(lines.slice(arrived, decided + 1)));

	// A boundary pi closes from the harness side still writes its arrival line, and names whose decision it was.
	await handlers.agent_before_settle({ type: "agent_before_settle", entries: [], continue: false, outcome: {}, context: { contextMessages: [], canContinue: false } }, { cwd: quiet });
	logged = f.calls.log.join("\n");
	assert.match(logged, /openspec-settle: agent_before_settle/, "the arrival line stands even when pi says the conversation cannot continue: " + logged);

	// And the final, notification-only boundary writes its own arrival, which is the line that shows a run ended by
	// the abort path: agent_end reached, agent_before_settle not, agent_settled reached.
	await handlers.agent_settled({ type: "agent_settled" }, { cwd: quiet });
	logged = f.calls.log.join("\n");
	assert.match(logged, /openspec-settle: agent_settled/, "the final boundary writes that it arrived: " + logged);
});

// Row 5.3 of work-resumes-on-the-readers-word: the cause of "no further turn was ever asked for" is named by a
// reading, not assumed. Measured 2026-11-17 at 09:43:52 (pid 2112596, one bridge-driven turn): agent_end,
// agent_before_settle and agent_settled all reached, in the same second, and the boundary decision line said
// canContinue false. pi's own code computes that flag from the context before the boundary's drafts and re-checks
// it after they are committed (dist/core/agent-session.js:683 and 1641), and the entry this loop hands is a
// custom_message - the thing that makes the context runnable. So the handler treats pi's first flag as a fact to
// carry, not as a verdict that ends the loop before the work is even read.
test("a boundary where pi reports canContinue false is decided from the state of the work, and the line says both (5.3)", async () => {
	const f = fakeDeps();
	const handlers = {};
	const root = workProject("delta-change", { work: { goal: { state: "active", reason: "the reader asked for the loop", at: "2026-11-17", holder: "s" } } });
	activate({ registerTool: () => undefined, on: (name, h) => { handlers[name] = h; } }, f.deps);
	const out = await handlers.agent_before_settle({ type: "agent_before_settle", entries: [], continue: false, outcome: {}, context: { contextMessages: [], canContinue: false } }, { cwd: root });
	assert.ok(out && out.continue === true, "the further turn is asked for, because the entry appended here is the runnable context pi was missing: " + JSON.stringify(out));
	const handed = (out.entries || []).filter((e) => e.customType === "openspec-work-next-task");
	assert.equal(handed.length, 1, "exactly one entry is appended: " + JSON.stringify(out.entries));
	assert.match(handed[0].content, /row 1\.2/, "and it carries the row the work stands on: " + String(handed[0].content).slice(0, 220));
	const logged = f.calls.log.join("\n");
	assert.match(logged, /openspec-work-loop: continue - .*one further turn asked for/, "the decision line names the decision taken: " + logged);
	assert.match(logged, /canContinue false/, "and it says pi reported the flag false at this boundary: " + logged);

	// The flag is carried, not swallowed: a boundary that decides to end says so beside pi's flag too, so a reading
	// can tell the loop's own end from pi's closed option.
	const done = fakeDeps();
	const doneRoot = workProject("zeta-change", { tasks: WORK_TASKS.replace(/- \[ \] 1\.2/, "- [x] 1.2").replace(/- \[ \] 1\.3/, "- [x] 1.3").replace(/- \[ \] 1\.4/, "- [x] 1.4"), work: { goal: { state: "active", reason: "working", at: "2026-11-17" } } });
	const handlers2 = {};
	activate({ registerTool: () => undefined, on: (name, h) => { handlers2[name] = h; } }, done.deps);
	const closed = await handlers2.agent_before_settle({ type: "agent_before_settle", entries: [], continue: false, outcome: {}, context: { contextMessages: [], canContinue: false } }, { cwd: doneRoot });
	assert.ok(closed === undefined || !closed.continue, "a change with every row closed asks for nothing: " + JSON.stringify(closed));
	const logged2 = done.calls.log.join("\n");
	assert.match(logged2, /openspec-work-loop: the pushing ends - .*every row of this change is closed/, "and says which end it took: " + logged2);
	assert.match(logged2, /canContinue false/, "with pi's flag named beside that end: " + logged2);
	rmSync(root, { recursive: true, force: true });
	rmSync(doneRoot, { recursive: true, force: true });
});

// Row 5.2 of work-resumes-on-the-readers-word: the live reading can only say what the line says, so the line the
// boundary writes now names the rule that picked the change. Measured 2026-11-17 at 10:06:50 in the host started at
// 10:03:52: the boundary handed a row of work-resumes-on-the-readers-word although that run made no door call - a
// window over the run's own minutes answers 0 lines matching first="openspec_ ... call=open - so the name came from
// the project and its records, not from the session's memory. But the project holds exactly one open change, and
// that one is also the one whose record holds the active goal: the live line cannot tell those two rules apart.
// The two-change fixture below can, and the line now names whichever rule spoke, so the next boundary says it too.
test("the boundary line says which rule named the change it hands a row for (5.2)", async () => {
	const one = fakeDeps();
	const oneRoot = workProject("solo-change", { work: { goal: { state: "active", reason: "carried on", at: "2026-11-17" } } });
	const h1 = {};
	activate({ registerTool: () => undefined, on: (name, hh) => { h1[name] = hh; } }, one.deps);
	await h1.agent_before_settle({ type: "agent_before_settle", entries: [], continue: false, outcome: {}, context: { contextMessages: [], canContinue: true } }, { cwd: oneRoot });
	const line1 = one.calls.log.filter((l) => String(l).startsWith("openspec-work-loop:")).join("\n");
	assert.match(line1, /row 1\.2 of solo-change is still open \(named from the project holds exactly one open change\)/, "one open change names itself by its count: " + line1);

	const two = fakeDeps();
	const twoRoot = workProject("quiet-change", { tasks: WORK_TASKS });
	mkdirSync(join(twoRoot, "openspec", "changes", "carried-change"), { recursive: true });
	writeFileSync(join(twoRoot, "openspec", "changes", "carried-change", "tasks.md"), WORK_TASKS);
	writeFileSync(join(twoRoot, "openspec", "changes", "carried-change", "work.json"), JSON.stringify({ goal: { state: "active", reason: "the reader asked for the loop", at: "2026-11-17" } }));
	const h2 = {};
	activate({ registerTool: () => undefined, on: (name, hh) => { h2[name] = hh; } }, two.deps);
	await h2.agent_before_settle({ type: "agent_before_settle", entries: [], continue: false, outcome: {}, context: { contextMessages: [], canContinue: true } }, { cwd: twoRoot });
	const line2 = two.calls.log.filter((l) => String(l).startsWith("openspec-work-loop:")).join("\n");
	assert.match(line2, /named from its record is the one holding an active goal/, "with two changes open and neither taken, the record is what names one: " + line2);
	assert.match(line2, /row 1\.2 of carried-change/, "and the row handed belongs to that change: " + line2);
	rmSync(oneRoot, { recursive: true, force: true });
	rmSync(twoRoot, { recursive: true, force: true });
});

// Row 3.1 of work-resumes-on-the-readers-word: a rest the agent declared on his own judgement is the one the
// reader's word lifts, and the place his word arrives is the start of a run. The extension is the only writer of
// the work record, so the clearing lives there; the hand that set the state is the whole criterion, and the reason
// that hand wrote travels - the reader is shown what was overridden rather than a silent change of state.
test("the readers word clears a goal state the agent set (3.1)", async () => {
	const f = fakeDeps();
	const root = workProject("delta-change", {
		work: {
			goal: { state: "paused", reason: "the agent chose to rest while the fixtures settled", at: "2026-11-17", set_by: "agent", set_at: "2026-11-17T09:00:00Z", left_row: "1.2" },
			tasks: { "1.2": { files: ["tools/x.ts"], notes: ["the trap sits in the fixture"] } },
		},
	});
	const handlers = {};
	activate({ registerTool: () => undefined, on: (name, h) => { handlers[name] = h; } }, f.deps);
	const handed = await handlers.before_agent_start({ type: "before_agent_start", messageType: "user", prompt: "continue the work" }, { cwd: root });

	const rec = readWork(root, "delta-change");
	assert.equal(rec.goal.state, "active", "the reader's word returns a state the agent set to active: " + JSON.stringify(rec.goal));
	const trail = Array.isArray(rec.goal.history) ? rec.goal.history : [];
	const resting = trail.filter((h) => h.state === "paused")[0] || {};
	assert.equal(resting.reason, "the agent chose to rest while the fixtures settled", "the reason that hand wrote is kept in the trail: " + JSON.stringify(trail));
	assert.equal(resting.set_by, "agent", "and so is the hand that set it: " + JSON.stringify(trail));

	const text = String((handed && handed.message && handed.message.content) || "");
	assert.match(text, /paused/, "the run is met with what was overridden: " + text.slice(0, 500));
	assert.match(text, /the agent chose to rest while the fixtures settled/, "named in the words that hand wrote: " + text.slice(0, 500));
	assert.match(text, /row 1\.2/, "and the row the goal was left on is offered again: " + text.slice(0, 500));
	assert.match(text, /the trap sits in the fixture/, "with the context attached to that row: " + text.slice(0, 500));
	assert.match(f.calls.log.join("\n"), /openspec-work-cleared: delta-change/, "and the journal says which run lifted it: " + f.calls.log.join("\n"));
	rmSync(root, { recursive: true, force: true });
});

// Row 3.2 of work-resumes-on-the-readers-word: the same word that lifts a rest the agent chose leaves a rest the
// reader chose standing, and it leaves a row that waits on his hands waiting on his hands. The setter is the whole
// difference, and the hands must be readable in the answer rather than only in the record file.
test("a pause the reader chose survives his next message (3.2)", async () => {
	const f = fakeDeps();
	const root = workProject("beta-change", {
		work: {
			goal: { state: "paused", reason: "he asked for a pause to think about the archive", at: "2026-11-17", set_by: "reader", set_at: "2026-11-17T08:00:00Z", left_row: "1.2" },
			tasks: { "1.2": { block: { reason: "awaits his word on which change to archive first", whose: "the reader" }, notes: ["the archive is his word to give"] } },
		},
	});
	const handlers = {};
	activate({ registerTool: () => undefined, on: (name, h) => { handlers[name] = h; } }, f.deps);
	const handed = await handlers.before_agent_start({ type: "before_agent_start", messageType: "user", prompt: "carry on with what you can" }, { cwd: root });

	const rec = readWork(root, "beta-change");
	assert.equal(rec.goal.state, "paused", "his own pause stands across his own next message: " + JSON.stringify(rec.goal));
	assert.equal(rec.goal.reason, "he asked for a pause to think about the archive", "with the reason he gave: " + JSON.stringify(rec.goal));
	assert.equal(rec.goal.set_by, "reader", "and the hand that set it: " + JSON.stringify(rec.goal));
	const entry = (rec.tasks && rec.tasks["1.2"]) || {};
	assert.ok(entry.block, "the row blocked in his hands stays blocked in the record: " + JSON.stringify(rec.tasks));
	assert.equal(entry.block.whose, "the reader", "with those hands still named: " + JSON.stringify(entry.block));

	const text = String((handed && handed.message && handed.message.content) || "");
	assert.match(text, /set by reader/, "the answer says whose rest this is, so it is clear why nothing moved: " + text.slice(0, 600));
	assert.match(text, /1\.2 .*awaits his word on which change to archive first \(the reader\)/s, "and names the row nobody can work from this side, with the hands it is in: " + text.slice(0, 600));
	rmSync(root, { recursive: true, force: true });
});

// Row 3.3 of work-resumes-on-the-readers-word: the clearing at the start of a run answers to the hand the record
// names, and the door that writes a goal state had no way to name his. A rest the reader chose was stamped as the
// agent's own, so his next message would have lifted a state that was never his to lift.
test("the door records whose hand set the goal (3.3)", async () => {
	const f = fakeDeps();
	const root = workProject("delta-change");
	const w = tool(f, "openspec_work");
	const wrote = await w.execute("h1", { action: "goal", change: "delta-change", state: "paused", reason: "he asked for a pause to think about the archive", whose: "the reader", project: root });
	assert.ok(!/refused/.test(JSON.stringify(wrote.details || {})), "the door takes his hand: " + text(wrote));
	const rec = readWork(root, "delta-change");
	assert.equal(rec.goal.set_by, "the reader", "and the record says whose rest this is: " + JSON.stringify(rec.goal));

	const handlers = {};
	activate({ registerTool: () => undefined, on: (name, h) => { handlers[name] = h; } }, f.deps);
	await handlers.before_agent_start({ type: "before_agent_start", messageType: "user", prompt: "carry on with what you can" }, { cwd: root });
	const rec2 = readWork(root, "delta-change");
	assert.equal(rec2.goal.state, "paused", "his word does not speak over a pause his own hand set: " + JSON.stringify(rec2.goal));
	assert.equal(rec2.goal.set_by, "the reader", "and the hand is still his: " + JSON.stringify(rec2.goal));

	const refused = await w.execute("h2", { action: "goal", change: "delta-change", state: "blocked", reason: "a hand nobody recognises", whose: "the moon", project: root });
	assert.match(text(refused), /the reader/, "an unrecognised hand is refused naming the hands the record answers to: " + text(refused));
	const rec3 = readWork(root, "delta-change");
	assert.equal(rec3.goal.set_by, "the reader", "and a refused write changes nothing in the record: " + JSON.stringify(rec3.goal));
	rmSync(root, { recursive: true, force: true });
});

// Row 7.3 of work-resumes-on-the-readers-word: an answer to the reader is either a stop the session names, with a
// reason and the row it leaves open, or it is not a stop at all. The mark that says which it was belongs in the
// work record - one file, one writer - and the notice belongs where a run is met, which is the same notice group 6
// hands. Nothing here censors prose: the record only refuses to let an unannounced end look like the work came to rest.
test("a run that ends without an interruption leaves its mark, and the next run is met with the rows it left open (7.3)", async () => {
	const f = fakeDeps();
	const root = workProject("delta-change", { work: { goal: { state: "active", reason: "the reader asked for the loop", at: "2026-11-17", set_by: "agent", holder: "test-session" } } });
	const handlers = {};
	const tools = {};
	activate({ registerTool: (t) => { tools[t.name] = t; }, on: (name, h) => { handlers[name] = h; } }, f.deps);
	await handlers.before_agent_start({ type: "before_agent_start", messageType: "user", prompt: "carry on" }, { cwd: root });
	await handlers.agent_settled({ type: "agent_settled", outcome: {} }, { cwd: root });

	const rec = readWork(root, "delta-change");
	assert.equal(rec.goal.state, "active", "a run that ends without saying so does not rest the work: " + JSON.stringify(rec.goal));
	assert.match(String(rec.goal.unfinished_at || ""), /^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}Z$/, "the record marks the run that ended without a declared stop, with its stamp: " + JSON.stringify(rec.goal));
	assert.equal(rec.goal.unfinished_row, "1.2", "and names the row it was left on: " + JSON.stringify(rec.goal));
	assert.match(f.calls.log.join("\n"), /openspec-work-unfinished: delta-change/, "and the journal names it too: " + f.calls.log.join("\n"));

	const again = await handlers.before_agent_start({ type: "before_agent_start", messageType: "user", prompt: "carry on" }, { cwd: root });
	const met = String((again && again.message && again.message.content) || "");
	assert.match(met, /ended without saying it stopped/, "the next run is told why it is met again: " + met.slice(0, 700));
	for (const id of ["1.2", "1.3", "1.4"]) assert.match(met, new RegExp("row " + id.replace(".", "\\.")), "and the open row " + id + " is named: " + met.slice(0, 700));
	assert.ok((met.match(/Verify:/g) || []).length >= 3, "each of them with its Verify line whole: " + met.slice(0, 700));

	// A stop the session did name is a different fact and owes no mark.
	const g = fakeDeps();
	const declared = workProject("zeta-change", { work: { goal: { state: "active", reason: "carried on", at: "2026-11-17", set_by: "agent", holder: "test-session" } } });
	const h2 = {};
	const t2 = {};
	activate({ registerTool: (t) => { t2[t.name] = t; }, on: (name, hh) => { h2[name] = hh; } }, g.deps);
	await t2.openspec_work.execute("d1", { action: "goal", change: "zeta-change", state: "interrupted", reason: "stopped to answer him", project: declared });
	await h2.agent_settled({ type: "agent_settled", outcome: {} }, { cwd: declared });
	const rec2 = readWork(declared, "zeta-change");
	assert.equal(rec2.goal.state, "interrupted", "the declared stop stands as it was written: " + JSON.stringify(rec2.goal));
	assert.ok(!rec2.goal.unfinished_at, "and it needs no mark beside it: " + JSON.stringify(rec2.goal));
	assert.ok(!g.calls.log.some((l) => String(l).indexOf("openspec-work-unfinished") >= 0), "the journal says nothing about a stop that was named: " + g.calls.log.join("\n"));
	rmSync(root, { recursive: true, force: true });
	rmSync(declared, { recursive: true, force: true });
});

// Row 4.3 of work-resumes-on-the-readers-word: measured live on 2026-11-17 at 11:13, the reader's own message reached
// a record whose goal stood "interrupted", set by the agent on row 4.2, and the extension wrote no line at all about
// leaving it standing - the journal window from 11:11:40 held no "openspec-work-*" line (service_journal find, 0
// matched, anchor on). Five silent returns in the clearing and one run shape the handler does not recognise can each
// do that, so each one owes a line naming the state, the hand that set it, and the check that stopped the clearing.
test("a rest left standing names the check that left it (4.3)", async () => {
	const f = fakeDeps();
	const root = workProject("delta-change", {
		work: { goal: { state: "interrupted", reason: "the agent stopped to answer the reader", at: "2026-11-17", set_by: "agent", set_at: "2026-11-17T08:10:24Z", left_row: "4.2" } },
	});
	const handlers = {};
	activate({ registerTool: () => undefined, on: (name, h) => { handlers[name] = h; } }, f.deps);

	// A run that did not come from the reader - a wake-up entry, a custom message. The rest stands, and the line says
	// which run shape left it standing in the words the event itself used.
	await handlers.before_agent_start({ type: "before_agent_start", messageType: "custom", message: { customType: "wake" } }, { cwd: root });
	const logged = f.calls.log.join("\n");
	assert.match(logged, /openspec-work-rest: delta-change/, "a rest left standing leaves one line behind: " + logged);
	assert.match(logged, /interrupted/, "naming the state that stands: " + logged);
	assert.match(logged, /set by agent/, "and the hand that set it: " + logged);
	assert.match(logged, /not a reader message/, "and the check that stopped the clearing: " + logged);
	assert.match(logged, /messageType .custom/, "in the words the event itself carried: " + logged);

	// A run that did come from the reader, where the clearing could not reach the checklist at all.
	rmSync(join(root, "openspec", "changes", "delta-change", "tasks.md"), { force: true });
	await handlers.before_agent_start({ type: "before_agent_start", messageType: "user", prompt: "carry on" }, { cwd: root });
	const logged2 = f.calls.log.join("\n");
	assert.match(logged2, /the checklist could not be read/, "a reader run names the check that stopped it: " + logged2.split("\n").slice(-4).join(" | "));

	// A record that holds no rest owes no line: the silence there is the right answer, not the hole this row closes.
	const quiet = workProject("alpha-change", { work: { goal: { state: "active", reason: "working it", at: "2026-11-17", set_by: "agent", set_at: "2026-11-17T08:00:00Z" } } });
	const f2 = fakeDeps();
	const handlers2 = {};
	activate({ registerTool: () => undefined, on: (name, h) => { handlers2[name] = h; } }, f2.deps);
	await handlers2.before_agent_start({ type: "before_agent_start", messageType: "custom", message: { customType: "wake" } }, { cwd: quiet });
	assert.doesNotMatch(f2.calls.log.join("\n"), /openspec-work-rest:/, "no rest standing, no line: " + f2.calls.log.join("\n"));

	rmSync(root, { recursive: true, force: true });
	rmSync(quiet, { recursive: true, force: true });
});

// Row 7.5 of work-resumes-on-the-readers-word: the reader's words of 2026-11-17 - "Доклад состояния это не причина для
// прерывания. Прерывание возможно только в следствии неразрешимых вопросов или когда ты плохо отработал на этапе
// explore и теперь компенсируешь это в ходе работ." The sentence being replaced is the guidance this extension itself
// injects (workbench.ts:1641), and the misuse it licensed is measured: at 11:31 the session wrote an `interrupted`
// goal whose reason was a report, and the loop spent four minutes not pushing at three open rows.
test("the interruption state owes a question or an explore miss (7.5)", () => {
	const f = fakeDeps();
	const w = tool(f, "openspec_work");
	// The rule reaches the agent from three places at once: the description read before the first call, the argument
	// text read while the call is being composed, and the guideline injected into the system prompt. The union is
	// what the agent actually reads, so the union is what is asserted here.
	const d = [w.description, JSON.stringify(w.parameters), (w.promptGuidelines || []).join("\n")].join("\n");
	assert.match(d, /unresolvable question|question[^.]{0,80}(cannot|nobody)/i, "the description names the first reason the state is honest: " + d.slice(0, 500));
	assert.match(d, /explore/i, "and the second: a finding the explore stage missed, compensated while working: " + d.slice(0, 500));
	assert.match(d, /(report|status)[^.]{0,80}(is not|never)/i, "and says that telling him where the work stands is not one of them: " + d.slice(0, 500));
	assert.doesNotMatch(d, /An answer you write to the reader in prose is an interruption you declare/, "and no longer hands the state to every answer in prose: " + d.slice(0, 500));
	const stateText = (w.parameters.properties.state || {}).description || "";
	assert.match(stateText, /report/i, "the state's own argument text says it too: " + stateText.slice(0, 400));
	const actionText = (w.parameters.properties.action || {}).description || "";
	assert.match(actionText, /interrupted/, "and the action's own text names the state - before this row it listed only active, blocked and paused: " + actionText.slice(-320));
	rmSync(f.dir, { recursive: true, force: true });
});

// Row 5.6 of the same change: "Кроме того, ты волен перезапускать себя столько, сколько тебе нужно" - a standing word,
// not one tap per need. And today's reading shows why the proof belongs in the description: the ask of 11:11:06 armed
// the marker, pi was asked to shut down at 11:11:35, and the host started at 10:03:52 was still answering at 11:26
// (proc 2125572, etimes 4502) - so a session that restarted itself and did not check cannot know whether it did.
test("the standing word for restarting (5.6)", () => {
	const f = fakeDeps();
	const r = tool(f, "restart_own_host");
	const d = r.description;
	assert.match(d, /as often as (the work|the session|it|you) needs/i, "the standing permission is carried in the description: " + d.slice(0, 600));
	assert.match(d, /ten-minute window|window marker/i, "and the guard that still limits the rate: " + d.slice(0, 600));
	assert.match(d, /md5|which copy|installed copy/i, "and the reading that says whether the new process loaded the installed code: " + d.slice(0, 600));
	rmSync(f.dir, { recursive: true, force: true });
});

// Row 3.4 of work-resumes-on-the-readers-word: a prompt the harness wrote is not the reader's word. Measured live
// at 13:12:49, one second after a self-restart wake-up this session asked for: the bridge drove the wake-up, a fresh
// host began, and the extension cleared a block the agent had set on its own judgement fourteen minutes earlier -
// "openspec-work-cleared: work-resumes-on-the-readers-word - the goal was blocked (26 of 27 rows are closed and the
// one that remains cannot be carried from this side...)". No reader message sits between the two lines.
test("the harness notice is not the reader's word (3.4)", async () => {
	const f = fakeDeps();
	const root = workProject("delta-change", {
		work: {
			goal: { state: "blocked", reason: "the work cannot be carried on from this side until the reader names the row", at: "2026-11-17", set_by: "agent", set_at: "2026-11-17T09:00:00Z" },
			tasks: { "1.2": { files: ["tools/x.ts"], notes: ["the trap sits in the fixture"] } },
		},
	});
	const handlers = {};
	activate({ registerTool: () => undefined, on: (name, h) => { handlers[name] = h; } }, f.deps);

	// The bridge's own words for a self-restart wake-up, tag and all - the case the journal read at 13:12:49.
	const notice = "[pibot] You ended yourself: the reader's tap was accepted, this session's host shut down at its run's settle, and the bridge is waking you back up.";
	const handed = await handlers.before_agent_start({ type: "before_agent_start", messageType: "user", prompt: notice }, { cwd: root });

	const rec = readWork(root, "delta-change");
	assert.equal(rec.goal.state, "blocked", "a run the harness began leaves an agent-set rest exactly where it stands: " + JSON.stringify(rec.goal));
	assert.equal(rec.goal.reason, "the work cannot be carried on from this side until the reader names the row", "with the reason that hand wrote: " + JSON.stringify(rec.goal));
	assert.equal(rec.goal.set_by, "agent", "and the hand that set it: " + JSON.stringify(rec.goal));

	const logs = f.calls.log.join("\n");
	assert.doesNotMatch(logs, /openspec-work-cleared: delta-change/, "a driven wake-up must not answer for his word: " + logs);
	assert.match(logs, /openspec-work-rest: delta-change/, "the check that stopped the clearing names itself: " + logs);
	assert.match(logs, /\[pibot\]/, "and says the tag is the reason, in the tag's own bytes: " + logs);

	const text = String((handed && handed.message && handed.message.content) || "");
	assert.match(text, /blocked/, "and the run is met with the rest that stands: " + text.slice(0, 500));
	rmSync(root, { recursive: true, force: true });
});

// Row 3.2 of agent-tool-surface-rework: what a session is shown, said as two numbers rather than inferred.
//
// Measured 2026-11-18 in the process restarted for row 2.2: a session resumed under its own transcript restored all
// ten doors its earlier process had been declared, so the deferral changed nothing for it, and `tool_search` answered
// "No matching tools found." to four queries including the exact tool name - searchAndLoad
// (dist/extensions/tool-search/tool.js) keeps only candidates that are searchable AND not already active. A door that
// quietly disappeared is the failure mode of a deferral, so the surface has to be able to say, in one answer, how many
// doors it registered and how many this session was actually shown.
test("the surface names two counts of its own doors, and refuses when only half the inventory is knowable", async () => {
	const f = fakeDeps();
	const here = import.meta.dirname;
	const mine = (name, exposure) => ({ name: name, exposure: exposure, source: join(here, "workbench.ts") });
	f.deps.sessionToolInventory = () => ({
		registered: [mine("openspec_query", "direct"), mine("service_journal", "direct"), mine("agent_surface", "deferred"), { name: "read", exposure: "direct", source: "/somewhere/else/built-in.js" }],
		declared: ["openspec_query", "service_journal", "read"],
	});
	const body = text(await tool(f, "agent_surface").execute("s1", { action: "counts" }));
	assert.match(body, /this extension registered 3 doors/, `the count of doors this extension registered is missing:\n${body}`);
	assert.match(body, /declared to this session 2/, `the count this session was actually shown is missing:\n${body}`);
	assert.match(body, /not declared 1: agent_surface/, `the doors hidden from the model are not named:\n${body}`);
	// The same answer also says where the harness running the session is installed - here the fake's own marked
	// paths, so a reader cannot mistake them for this machine's (row 2.1).
	f.deps.harnessInstall = () => ({ version: "0.0.0-test", versionFile: "/fake/install/current-version", binPath: "/fake/install/releases/0.0.0-test/node_modules/.bin/pi", packageDir: "/fake/install/releases/0.0.0-test/node_modules/@someone/pi-coding-agent" });
	const withHarness = text(await tool(f, "agent_surface").execute("s1b", { action: "counts" }));
	assert.match(withHarness, /the harness that runs this session: pi 0\.0\.0-test/, `the counts answer does not say where the harness runs from:\n${withHarness}`);
	assert.ok(withHarness.includes("/fake/install/releases/0.0.0-test/node_modules/@someone/pi-coding-agent"), `the named package directory is missing:\n${withHarness}`);
	f.deps.harnessInstall = () => null;
	const blind = text(await tool(f, "agent_surface").execute("s1c", { action: "counts" }));
	assert.match(blind, /the harness that runs this session: not located/, `an unreadable machine must be answered honestly:\n${blind}`);

	// Half an inventory must not come back as one number: a single count reads like the whole surface.
	f.deps.sessionToolInventory = () => ({ registered: [mine("agent_surface", "deferred"), mine("openspec_query", "direct")], declared: null });
	const half = text(await tool(f, "agent_surface").execute("s2", { action: "counts" }));
	assert.match(half, /refused/, `half an inventory was printed as a number instead of refused:\n${half}`);
	assert.doesNotMatch(half, /registered 2/, `one count printed without the other:\n${half}`);

	f.deps.sessionToolInventory = () => null;
	const none = text(await tool(f, "agent_surface").execute("s3", { action: "counts" }));
	assert.match(none, /harness answers neither/, `a harness with no tool lists is not told so:\n${none}`);
});

// Row 1.1 of run-ending-policy-belongs-to-the-extension: the fact that a run ended, and what it ended as,
// is written by the side that watched the run, into the record that agent keeps about its own conversation -
// which outlives the process that wrote it. Until this row the only record of an ending was a field in the
// bridge's own memory (endingPublishedFor, git 2ff26f1), and that is what died at 13:26:06 on 2026-11-17,
// letting the bridge publish a second, wordless ending over a draft whose run had written «Этот процесс
// сейчас завершится по моей просьбе…» one second earlier. The line quoted below is that run's own text,
// read out of the commit note of 2ff26f1 rather than invented: the same note gives the pair
// `emit run_end ... text="Этот процесс сейчас завершится по моей просьбе…"` at 13:26:05 and
// `emit run_end ... draft="3" text="" stop="" kind=""` at 13:26:06.
test("a run states its own ending into the record the agent keeps, once per run (1.1)", async () => {
	const f = fakeDeps();
	const appended = [];
	const pi = {
		handlers: {},
		registerTool: () => undefined,
		on: (name, fn) => { pi.handlers[name] = fn; },
		appendEntry: (customType, data) => { appended.push({ customType: customType, data: data }); },
	};
	activate(pi, f.deps);
	assert.ok(pi.handlers.agent_end, "the extension still subscribes to agent_end: " + Object.keys(pi.handlers).join(", "));
	await pi.handlers.agent_end({
		type: "agent_end",
		messages: [{ role: "assistant", stopReason: "stop", content: [{ type: "text", text: "Этот процесс сейчас завершится по моей просьбе, а не потому, что работа кончилась." }] }],
	}, { cwd: "/tmp" });

	const stated = appended.filter((e) => e.customType === "pibot:run-ending");
	assert.equal(stated.length, 1, "one statement of this run's ending is appended to the agent's own record: " + JSON.stringify(appended.map((e) => e.customType)));
	const data = stated[0].data;
	// decision 2 of design.md names what the statement carries: which kind of ending, whether the run wrote
	// answer words, pi's own word for why it stopped, whether an accepted restart ask stands, the moment, and
	// how many runes the answer ran to - the last of these because the 13:26:06 pair is readable in runes.
	assert.equal(typeof data.wroteAnswer, "boolean", "the statement says whether the run wrote answer words: " + JSON.stringify(data));
	assert.equal(data.wroteAnswer, true, "a run that wrote the sentence above wrote answer words: " + JSON.stringify(data));
	assert.equal(typeof data.kind, "string", "the statement names the kind of ending it reached, or an empty string for a run that wrote its answer: " + JSON.stringify(data));
	assert.equal(data.stopReason, "stop", "pi's own word for why the run stopped travels unchanged: " + JSON.stringify(data));
	assert.equal(data.answerRunes, [..."Этот процесс сейчас завершится по моей просьбе, а не потому, что работа кончилась."].length, "the answer is counted in runes, the unit the 13:26:05 reading is quoted in: " + JSON.stringify(data));
	assert.equal(data.restartAsked, false, "no self-restart ask stands in this fixture, and the statement says so rather than guessing: " + JSON.stringify(data));
	assert.equal(typeof data.at, "number", "the statement carries the moment it was written: " + JSON.stringify(data));

	// The arrival line row 5.4 of work-resumes-on-the-readers-word put in this handler stays: the statement is
	// written next to it, not instead of it.
	assert.match(f.calls.log.join("\n"), /openspec-settle: agent_end reached/, "the arrival line of the settle probe is still written: " + f.calls.log.join(" | "));
});

// Row 1.2 of run-ending-policy-belongs-to-the-extension: the statement names which ending the run reached,
// and the four shapes are the ones this machine has already measured and dated in the shared vocabulary
// (internal/contract/run_ending.go: without_answer_words, call_not_executed, run_aborted, and a run that
// wrote its answer). The fixtures are copied from records, not written from memory: the tool-call markup is
// line 13 of internal/contract/call_as_text_tool_name_test.go, whose own comment says the tag shapes are the
// assistant texts recorded in this machine's session files on 2026-11-08; the aborted pair is pi's stopReason
// "aborted" with its errorMessage "This operation was aborted", measured at 16:08:36, 16:30:46 and 16:34:09 on
// 2026-11-09 (the same file names them). A statement that named the wrong kind would be worse than none: the
// bridge would carry that wrong name into the reader's line about his run.
test("the statement names the kind of ending the run reached, for each shape measured here (1.2)", async () => {
	const statementFor = (messages) => {
		const f = fakeDeps();
		const appended = [];
		const pi = {
			handlers: {},
			registerTool: () => undefined,
			on: (name, fn) => { pi.handlers[name] = fn; },
			appendEntry: (customType, data) => { appended.push({ customType: customType, data: data }); },
		};
		activate(pi, f.deps);
		pi.handlers.agent_end({ type: "agent_end", messages: messages }, { cwd: "/tmp" });
		assert.equal(appended.length, 1, "one statement per run: " + JSON.stringify(appended.map((e) => e.customType)));
		return appended[0].data;
	};

	// A run that wrote its answer is not one of the endings this names, and saying so is what stops the
	// bridge asking the agent for words the reader already has.
	const answered = statementFor([{ role: "assistant", stopReason: "stop", content: [{ type: "text", text: "Готово." }] }]);
	assert.equal(answered.kind, "", "a run that wrote its answer names no ending kind: " + JSON.stringify(answered));
	assert.equal(answered.wroteAnswer, true, "and says it wrote words: " + JSON.stringify(answered));

	// The ending whose whole text is tool-call markup: the harness never executed a call, so the reader was
	// never asked anything, and a line saying "the run wrote no answer" is a sentence about something that
	// never happened (contract/run_ending.go, RunEndingCallNotExecuted; the markup below is the shape a real
	// run wrote for a tool this session does not declare).
	const callMarkup = "<tool_call>\n<function=read>\n<parameter=path>\n/media/x/SKILL.md\n</parameter>\n</function>\n</tool_call>";
	const call = statementFor([{ role: "assistant", stopReason: "end_turn", content: [{ type: "text", text: callMarkup }] }]);
	assert.equal(call.kind, "call_not_executed", "text that is nothing but call markup is named as the call that never ran: " + JSON.stringify(call));
	assert.equal(call.wroteAnswer, false, "and it wrote no answer words: " + JSON.stringify(call));

	// A run pi stopped mid-work. The name is the one contract/run_ending.go dates to 2026-11-09: pi spells the
	// stop reason "aborted" and carries "This operation was aborted" as its error, seconds after a restart the
	// bridge itself asked for.
	const aborted = statementFor([{ role: "assistant", stopReason: "aborted", errorMessage: "This operation was aborted", content: [{ type: "text", text: "I was working on " }] }]);
	assert.equal(aborted.kind, "run_aborted", "a run pi aborted is named as aborted, not as a run that finished without words: " + JSON.stringify(aborted));

	// The ending the closing ask was written for: finished on its own, and no answer text left behind
	// (contract/run_ending.go, RunEndingWithoutAnswerWords).
	const wordless = statementFor([{ role: "assistant", stopReason: "stop", content: [] }]);
	assert.equal(wordless.kind, "without_answer_words", "a run that ended with no words at all names that ending: " + JSON.stringify(wordless));
	assert.equal(wordless.wroteAnswer, false, "and says so: " + JSON.stringify(wordless));

	// The 🏁 line the harness writes into a streamed answer is not the run's own prose; a run whose only text
	// is that marker reached the same ending as one that wrote nothing.
	const markerOnly = statementFor([{ role: "assistant", stopReason: "stop", content: [{ type: "text", text: "🏁 Generation stopped" }] }]);
	assert.equal(markerOnly.kind, "without_answer_words", "a run left with only the harness stop marker wrote no answer either: " + JSON.stringify(markerOnly));
});

// Row 1.3 of run-ending-policy-belongs-to-the-extension: a statement that cannot be written must not take the
// rest of the boundary down with it, and it must not fail in silence. The case is not hypothetical: the entry
// is written into the agent's own record, and a record that is read-only, or a pi build whose appendEntry is
// not there, is an ordinary Tuesday. Today the handler calls appendEntry guarded only by a typeof check, so a
// throw escapes the handler and everything after it in the same handler is lost without a word in the journal.
test("a statement that cannot be written is said out loud and costs nothing else (1.3)", async () => {
	// The write throws: the boundary must still do the work that comes after the statement.
	const f = fakeDeps();
	const handlers = {};
	activate({
		registerTool: () => undefined,
		on: (name, fn) => { handlers[name] = fn; },
		appendEntry: () => { throw new Error("the session record is read-only"); },
	}, f.deps);
	let threw = null;
	try {
		await handlers.agent_end({ type: "agent_end", messages: [{ role: "assistant", stopReason: "end_turn", content: [{ type: "text", text: "An answer the reader will get." }] }] }, { cwd: "/tmp" });
	} catch (e) {
		threw = e;
	}
	assert.equal(threw, null, "a failing entry write does not escape the run's boundary: " + (threw && threw.message));
	const logged = f.calls.log.join("\n");
	assert.match(logged, /openspec-settle: agent_end reached/, "the arrival line was written before the write was even tried: " + logged);
	assert.match(logged, /run-ending: .*not written/, "and the failure is named in the journal, not left to the bridge to discover: " + logged);
	assert.match(logged, /the session record is read-only/, "with the reason this harness gave: " + logged);

	// The same boundary still works afterwards: the final boundary marks an end the session did not name, which
	// is the work of row 7.3 of work-resumes-on-the-readers-word and stands in no way beside this statement.
	const root = workProject("theta-change", { work: { goal: { state: "active", reason: "the reader asked for the loop", at: "2026-11-17", set_by: "agent", holder: "test-session" } } });
	await handlers.agent_settled({ type: "agent_settled", outcome: {} }, { cwd: root });
	assert.match(f.calls.log.join("\n"), /openspec-settle: agent_settled reached/, "the final boundary still runs after the failed write: " + f.calls.log.join("\n"));
	assert.match(f.calls.log.join("\n"), /openspec-work-unfinished: theta-change/, "and still marks the end the session did not name: " + f.calls.log.join("\n"));
	rmSync(root, { recursive: true, force: true });

	// A harness that offers no way to append an entry says so once, in the journal, and nothing else changes:
	// the degradation rule of layer-boundaries is that a missing capability is recorded, not hidden.
	const g = fakeDeps();
	const handlersBlind = {};
	activate({ registerTool: () => undefined, on: (name, fn) => { handlersBlind[name] = fn; } }, g.deps);
	await handlersBlind.agent_end({ type: "agent_end", messages: [] }, { cwd: "/tmp" });
	const blindLogged = g.calls.log.join("\n");
	assert.match(blindLogged, /openspec-settle: agent_end reached/, "the arrival line stands for a harness that declares nothing: " + blindLogged);
	assert.match(blindLogged, /run-ending: .*no .*appendEntry/, "and the missing door is named, so a bridge that decides the ending alone can say why: " + blindLogged);
});
