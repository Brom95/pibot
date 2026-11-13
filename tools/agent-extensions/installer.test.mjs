// Holds pibot install.sh agent-extension wiring and tools/agent-extensions/install.sh behaviour.
// The daemon installer is never run here - it asks for a token and restarts the service. What runs is
// the extensions installer, into a scratch destination directory of the test.
//
// Run the suite with the files spelled out - `node --test tools/agent-extensions/*.test.js
// tools/agent-extensions/*.test.mjs`: a directory argument is taken as a module path by some node
// versions (measured 2026-11-08: v26.13.0 runs the directory, v24.22.0 answers MODULE_NOT_FOUND), and
// this machine has both on PATH - nvm's v24 first in the restarted bridge, /usr/local/bin's v26 elsewhere.
// Count with `--test-reporter=tap` for the same summary lines on both.
//
// One shape of the installed tree matters more than the rest: pi reads every .ts and .js file at the
// top of the extensions directory as an extension of its own, so a module installed there makes pi
// refuse to start ("Extension does not export a valid factory function" - what the reader hit on
// 2026-11-08 with the first flat install). The layout tests below are the regression for that.
//   node --test tools/agent-extensions/

import test from "node:test";
import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { mkdtempSync, mkdirSync, copyFileSync, readFileSync, writeFileSync, existsSync, statSync, readdirSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { fileURLToPath } from "node:url";
import { jitiEntryOfPi } from "../measure/pi-jiti.mjs";

const HERE = fileURLToPath(new URL(".", import.meta.url));
const REPO = join(HERE, "..", "..");
const EXT_INSTALL = join(HERE, "install.sh");
const SKILL_INSTALL = join(HERE, "..", "agent-skills", "install.sh");
const PIBOT_INSTALL = join(REPO, "install.sh");
const SOURCES = ["repo-index.ts", "repo-index-core.js", "openspec.ts", "openspec-core.js", "user-ask.ts", "user-ask-core.js", "run-guard.ts", "run-guard-core.js", "artifact-hints.ts", "artifact-hints-core.js", "route-guard.ts", "route-guard-core.js", "finish-guard.ts", "finish-guard-core.js", "skill-dispatch.ts", "skill-dispatch-core.js", "git-history.ts", "git-history-core.js"];
const LAYOUT = ["repo-index/index.ts", "repo-index/repo-index-core.js", "openspec/index.ts", "openspec/openspec-core.js", "user-ask/index.ts", "user-ask/user-ask-core.js", "run-guard/index.ts", "run-guard/run-guard-core.js", "artifact-hints/index.ts", "artifact-hints/artifact-hints-core.js", "route-guard/index.ts", "route-guard/route-guard-core.js", "finish-guard/index.ts", "finish-guard/finish-guard-core.js",
	// The dispatcher carries route-guard's core beside its own (one classifier for the guard, the census and the
	// dispatcher - design §5) and the repository's copy of the rules it reads. Both land inside its directory, so a
	// module never sits at the top of `extensions/`, where pi would read it as an extension of its own.
	"skill-dispatch/index.ts", "skill-dispatch/skill-dispatch-core.js", "skill-dispatch/route-guard-core.js", "skill-dispatch/skill-triggers.json",
	// The owner of the table's history row (change universal-triggers-and-rows-with-owners): the first extension of
	// this repository that ships a tool because the table names one for a row. Its two files travel together - the
	// argv and the window in the core, the registration and the child process in the entry point.
	"git-history/index.ts", "git-history/git-history-core.js"];
// The tree one named extension leaves behind, when the request names only that one.
const ONE_LAYOUT = ["repo-index/index.ts", "repo-index/repo-index-core.js"];

function runExt(args, opts) {
	return spawnSync("bash", [EXT_INSTALL].concat(args), Object.assign({ encoding: "utf8" }, opts || {}));
}

function scratch() {
	return mkdtempSync(join(tmpdir(), "pibot-ext-dest-"));
}

// Files under `dir`, relative, sorted. readdirSync({recursive: true}) names directories too on some
// node versions, so the file test is explicit rather than left to the version in use.
//
// Dot-prefixed entries are left out: the one the installer keeps is `.pibot-installed`, its own bookkeeping of
// the bytes it wrote, and pi's rule - the one this suite exists to hold - is about the `.ts` and `.js` a top
// level module looks like to it, which `topLevelCodeFiles` below asserts on its own, without the filter.
function tree(dir) {
	return readdirSync(dir, { recursive: true })
		.filter((rel) => !String(rel).split("/").some((part) => part.startsWith(".")))
		.filter((rel) => statSync(join(dir, rel)).isFile())
		.sort();
}

function topLevelCodeFiles(dir) {
	return readdirSync(dir, { withFileTypes: true })
		.filter((e) => e.isFile() && /\.(ts|js|mts|cjs)$/.test(e.name))
		.map((e) => e.name);
}

// pi loads extensions through the jiti it ships; the lookup lives in tools/measure/pi-jiti.mjs, which the
// measure script uses for the same purpose, so one file owns the fact that a release directory is not a
// fact to write down. A pi upgrade therefore cannot turn this test red for a reason that has nothing to do
// with the installer.

test("both installers are valid shell, and the daemon one advertises the two new switches", () => {
	for (const script of [EXT_INSTALL, PIBOT_INSTALL]) {
		const check = spawnSync("bash", ["-n", script], { encoding: "utf8" });
		assert.equal(check.status, 0, script + " does not parse: " + check.stderr);
	}
	const text = readFileSync(PIBOT_INSTALL, "utf8");
	assert.ok(text.includes("--no-agent-extensions"), "install.sh must offer the skip switch");
	assert.ok(text.includes("--extension="), "install.sh must offer the one-extension switch");
	assert.ok(text.includes("tools/agent-extensions/install.sh"), "install.sh must call the extensions installer");
	assert.ok(text.includes("PIBOT_AGENT_EXTENSIONS=0"), "the skip switch must reach the installer as an env decision");
	// Row 4.3: the rules travel through the same door as the tools, on the same switch, so a machine that
	// gets the tools cannot miss the rules and a machine told to skip gets neither.
	assert.ok(text.includes("tools/agent-skills/install.sh"), "install.sh must call the skills installer");
	assert.ok(text.includes("PIBOT_AGENT_SKILLS=0"), "the same skip must reach the skills installer too");
	const skillCheck = spawnSync("bash", ["-n", SKILL_INSTALL], { encoding: "utf8" });
	assert.equal(skillCheck.status, 0, SKILL_INSTALL + " does not parse: " + skillCheck.stderr);
	// Row 3.2: the activation fact belongs to the file that installs the files.
	assert.match(text, /new pi process/i);
	const help = spawnSync("bash", [PIBOT_INSTALL, "--help"], { encoding: "utf8" });
	assert.equal(help.status, 0, help.stderr);
	assert.ok(help.stdout.includes("--no-agent-extensions") && help.stdout.includes("--extension="), "install.sh --help must list both switches: " + help.stdout);
});

test("the installed tree is a subdirectory with index.ts, and no code file sits at the top of it", () => {
	const dest = join(scratch(), "extensions");
	const ran = runExt(["--dest", dest]);
	assert.equal(ran.status, 0, ran.stderr);
	for (const rel of LAYOUT) {
		assert.ok(ran.stdout.includes("installed " + join(dest, rel)), "the report must name " + rel + ": " + ran.stdout);
		assert.ok(existsSync(join(dest, rel)), rel + " was not installed");
	}
	assert.deepEqual(tree(dest), LAYOUT.slice().sort());
	// The whole point of the layout: pi would read a top-level module as a broken extension.
	assert.deepEqual(topLevelCodeFiles(dest), [], "pi takes every top-level .ts/.js for an extension");
	assert.match(ran.stdout, /subdirectory with index.ts/, "the report must say which layout it wrote");
});

test("run twice, the same installer reports unchanged and changes nothing", () => {
	const dest = join(scratch(), "extensions");
	assert.equal(runExt(["--dest", dest]).status, 0);
	const before = LAYOUT.map((rel) => readFileSync(join(dest, rel)));
	const again = runExt(["--dest", dest]);
	assert.equal(again.status, 0, again.stderr);
	assert.match(again.stdout, new RegExp(`0 installed, 0 updated, ${LAYOUT.length} unchanged`), again.stdout);
	assert.deepEqual(LAYOUT.map((rel) => readFileSync(join(dest, rel))), before);
});

// An update is an install. The installer keeps a record of the bytes it wrote precisely so that a machine which
// is behind its repository can be brought up to date with the same command it was installed with - no --force,
// no guessing which of the twelve files are its own. Measured before this existed: every re-run after any change
// to the sources answered "refusing to overwrite a file it did not install", which is the same sentence a
// hand-edited file deserves and the opposite of the one an installed machine deserves.
/** Rebuild a checkout of this repository's extension tools in a scratch directory, and return the mirror.
 *
 * The rules file the dispatcher installs lives one directory above the extension tools, so a mirror that wants to
 * pass for a checkout has to carry it: an installer whose source tree is a hand-built subset of the repository
 * answers "this installer is missing its source", and that answer is correct - the mirror was the incomplete thing. */
function mirrorSources(where) {
	const mirror = join(where, "tools", "agent-extensions");
	mkdirSync(mirror, { recursive: true });
	for (const one of SOURCES.concat(["install.sh"])) {
		copyFileSync(join(HERE, one), join(mirror, one));
	}
	mkdirSync(join(where, "tools", "agent-rules"), { recursive: true });
	copyFileSync(join(HERE, "..", "agent-rules", "skill-triggers.json"), join(where, "tools", "agent-rules", "skill-triggers.json"));
	return mirror;
}

test("a source that moved on is installed over the copy the installer wrote, with no --force", () => {
	const where = scratch();
	const mirror = mirrorSources(where);
	const dest = join(where, "extensions");
	assert.equal(spawnSync("bash", [join(mirror, "install.sh"), "--dest", dest], { encoding: "utf8" }).status, 0);

	// The repository moves on: one line added to one shipped file.
	const target = join(mirror, "repo-index-core.js");
	writeFileSync(target, readFileSync(target, "utf8") + "\n// a line the repository added later\n");
	const again = spawnSync("bash", [join(mirror, "install.sh"), "--dest", dest], { encoding: "utf8" });
	assert.equal(again.status, 0, `a re-run over an installed machine must succeed: ${again.stderr}`);
	assert.match(again.stdout, new RegExp(`0 installed, 1 updated, ${LAYOUT.length - 1} unchanged`), again.stdout);
	assert.match(again.stdout, /updated .*repo-index\/repo-index-core\.js - the bytes here were the ones this installer left/, again.stdout);
	assert.equal(readFileSync(join(dest, "repo-index/repo-index-core.js"), "utf8"), readFileSync(target, "utf8"));
});

test("bytes that are not the installer's are refused without --force, named by both hashes, and kept", () => {
	const where = scratch();
	const mirror = mirrorSources(where);
	const dest = join(where, "extensions");
	assert.equal(spawnSync("bash", [join(mirror, "install.sh"), "--dest", dest], { encoding: "utf8" }).status, 0);

	const installed = join(dest, "user-ask/user-ask-core.js");
	writeFileSync(installed, readFileSync(installed, "utf8") + "\n// somebody else wrote this\n");
	const refused = spawnSync("bash", [join(mirror, "install.sh"), "--dest", dest], { encoding: "utf8" });
	assert.notEqual(refused.status, 0, "a file whose bytes are not the record's must still stop the run");
	assert.match(refused.stderr, /its bytes are not the bytes this installer wrote/, refused.stderr);
	assert.match(refused.stderr, /the record says it left [0-9a-f]{12} here, and the file now reads [0-9a-f]{12}/, refused.stderr);
	assert.match(readFileSync(installed, "utf8"), /somebody else wrote this/, "refused means kept, in this repository");

	const forced = spawnSync("bash", [join(mirror, "install.sh"), "--dest", dest, "--force"], { encoding: "utf8" });
	assert.equal(forced.status, 0, forced.stderr);
	assert.match(readFileSync(installed, "utf8"), /^(?!.*somebody else wrote this)[\s\S]*$/s, "--force means replaced");
	// The record follows the new bytes, so the next re-run is an ordinary update and not a fresh refusal.
	const again = spawnSync("bash", [join(mirror, "install.sh"), "--dest", dest], { encoding: "utf8" });
	assert.match(again.stdout, new RegExp(`0 installed, 0 updated, ${LAYOUT.length} unchanged`), again.stdout);
});

test("the record names every file the installer wrote, and every line of it matches the bytes on disk", () => {
	const dest = join(scratch(), "extensions");
	assert.equal(runExt(["--dest", dest]).status, 0);
	const record = readFileSync(join(dest, ".pibot-installed"), "utf8").trim().split("\n");
	const rows = record.map((line) => line.split("\t"));
	assert.equal(rows.length, LAYOUT.length, `one line per installed file: ${rows.length}`);
	for (const [where, sha, src] of rows) {
		assert.ok(where.startsWith(dest + "/"), `the record names a destination under the one it was told about: ${where}`);
		assert.ok(/[0-9a-f]{64}/.test(sha), `the record's hash is a sha256: ${sha}`);
		assert.ok(src.includes("/tools/agent-extensions/"), `the record names the source it came from: ${src}`);
		const here = spawnSync("sha256sum", [where], { encoding: "utf8" }).stdout.split(" ")[0];
		assert.equal(here, sha, `the bytes at ${where} are not the bytes the record says were left there`);
	}
	assert.deepEqual(rows.map(([where]) => where.replace(dest + "/", "")).sort(), LAYOUT.slice().sort());
});

// The read-only check of row 6.4, and the columns it prints: "same", "differs", "missing", each padded so the
// paths of a run land under each other. The strings below are the padding of that report, not a guess at it.
test("the check names every file this repository ships, and the tool of a table row missing from the machine fails it", () => {
	// The hole: `install.sh --check` read the declared agent environment and nothing of this repository, so it
	// could print "checked: everything declared is installed or absent" on a machine that did not hold the tool
	// the routing table names for a row. Measured the day git-history arrived: the same installer had written
	// its two files an hour before, the check passed, and neither file was mentioned anywhere in its answer.
	const dest = join(scratch(), "extensions");
	const wrote = runExt(["--dest", dest]);
	assert.equal(wrote.status, 0, wrote.stderr);

	const clean = runExt(["--dest", dest, "--check"]);
	assert.equal(clean.status, 0, "a machine the installer has just written must pass its own check: " + clean.stdout + clean.stderr);
	for (const rel of LAYOUT) {
		assert.ok(clean.stdout.includes("same     " + join(dest, rel)), "the check must name " + rel + " as equal, not count it silently: " + clean.stdout);
	}
	assert.match(clean.stdout, /0 отличают\S*, 0 отсутств\S*/, "and the summary must say so in numbers: " + clean.stdout);

	// The case the row is about: one file of one shipped extension is not on the machine. Silence here is the
	// bug; the line naming the path is the fix.
	const tool = join(dest, "git-history", "git-history-core.js");
	rmSync(tool);
	const missing = runExt(["--dest", dest, "--check"]);
	assert.notEqual(missing.status, 0, "a missing file of a shipped extension is drift, and the exit code must carry it");
	assert.ok(missing.stdout.includes("missing  " + tool), "the line must name the file that is gone: " + missing.stdout);

	// The other half of the drift: bytes that are on the machine but are not this repository's.
	writeFileSync(tool, "// somebody else's bytes\n");
	const drifted = runExt(["--dest", dest, "--check"]);
	assert.notEqual(drifted.status, 0, "a file of ours holding other bytes is drift too");
	assert.ok(drifted.stdout.includes("differs  " + tool), "and is named: " + drifted.stdout);

	// Reading means reading: the same call over the same tree writes nothing, not a byte and not the record.
	const bytes = tree(dest).map((rel) => rel + "\u0000" + readFileSync(join(dest, rel), "utf8")).join("\n");
	const reread = runExt(["--dest", dest, "--check"]);
	assert.equal(reread.stdout, drifted.stdout, "a check asked twice over an unchanged tree answers the same both times");
	assert.equal(tree(dest).map((rel) => rel + "\u0000" + readFileSync(join(dest, rel), "utf8")).join("\n"), bytes, "the check wrote nothing");
});

test("one named extension alone installs that extension and nothing else in the directory", () => {
	const dest = join(scratch(), "extensions");
	const ran = runExt(["--dest", dest, "--extension=repo-index"]);
	assert.equal(ran.status, 0, ran.stderr);
	assert.deepEqual(tree(dest), ONE_LAYOUT.slice().sort(), "only the extension that was named lands in the directory");
	const bad = runExt(["--dest", dest, "--extension=such-extension"]);
	assert.notEqual(bad.status, 0, "an unknown extension name must not pass");
	assert.match(bad.stderr, /unknown extension: such-extension/);
	assert.ok(bad.stderr.includes("repo-index"), "the refusal must name what is known: " + bad.stderr);
});

test("a foreign file with the same name stops the installer with a diff and keeps its own bytes", () => {
	const dest = join(scratch(), "extensions");
	assert.equal(runExt(["--dest", dest]).status, 0);
	const rel = "repo-index/repo-index-core.js";
	const victim = join(dest, rel);
	const foreign = "written by someone else entirely\n";
	writeFileSync(victim, foreign);
	const ran = runExt(["--dest", dest]);
	assert.notEqual(ran.status, 0, "a file this installer did not write must stop it");
	assert.match(ran.stderr, /did not install/);
	assert.ok(ran.stderr.includes("written by someone else entirely"), "the refusal must show the diff: " + ran.stderr);
	assert.equal(readFileSync(victim, "utf8"), foreign, "a refused overwrite leaves the foreign bytes alone");
	const forced = runExt(["--dest", dest, "--force"]);
	assert.equal(forced.status, 0, forced.stderr);
	assert.match(forced.stdout, /replaced/);
	assert.equal(readFileSync(victim, "utf8"), readFileSync(join(HERE, "repo-index-core.js"), "utf8"));
});

test("a leftover file from the old flat layout is cleared away when it is the shipped copy", () => {
	// The reader's bug: the first installer wrote the module next to the tool at the top of the
	// directory, and pi refused to start. The same install must clean up after that layout.
	const dest = scratch();
	for (const file of SOURCES) writeFileSync(join(dest, file), readFileSync(join(HERE, file)));
	const ran = runExt(["--dest", dest]);
	assert.equal(ran.status, 0, ran.stderr);
	assert.match(ran.stdout, /removed stale flat install/);
	assert.deepEqual(topLevelCodeFiles(dest), [], "the flat leftovers must be gone");
	assert.deepEqual(tree(dest), LAYOUT.slice().sort());
});

test("a leftover flat file that is NOT the shipped copy stops the run and is not deleted", () => {
	const dest = scratch();
	const foreign = "someone edited this flat file\n";
	writeFileSync(join(dest, "repo-index.ts"), foreign);
	const ran = runExt(["--dest", dest]);
	assert.notEqual(ran.status, 0, "a file this installer did not write must not be removed silently");
	assert.match(ran.stderr, /older flat layout/);
	assert.ok(ran.stderr.includes("someone edited this flat file"), "the refusal must show what differs: " + ran.stderr);
	assert.equal(readFileSync(join(dest, "repo-index.ts"), "utf8"), foreign, "the file is the reader's until he says otherwise");
});

test("PIBOT_AGENT_EXTENSIONS=0 skips the step and touches nothing - the mtime says so", () => {
	const dest = join(scratch(), "extensions");
	assert.equal(runExt(["--dest", dest]).status, 0);
	const before = statSync(dest).mtimeMs;
	const files = tree(dest);
	const skipped = runExt(["--dest", dest], { env: Object.assign({}, process.env, { PIBOT_AGENT_EXTENSIONS: "0" }) });
	assert.equal(skipped.status, 0, skipped.stderr);
	assert.match(skipped.stdout, /skipped/);
	assert.ok(skipped.stdout.includes("untouched"), "the skip must name the directory it left alone: " + skipped.stdout);
	assert.equal(statSync(dest).mtimeMs, before, "a skipped step must not touch the directory mtime");
	assert.deepEqual(tree(dest), files);
	const fresh = join(scratch(), "never-created");
	const first = runExt(["--dest", fresh], { env: Object.assign({}, process.env, { PIBOT_AGENT_EXTENSIONS: "0" }) });
	assert.equal(first.status, 0, first.stderr);
	assert.equal(existsSync(fresh), false, "a skipped step must not create the destination directory");
});

test("what the installer writes is what pi loads: the installed entry point registers the tools it ships", async (t) => {
	// pi ships jiti and loads extensions through it; this is the same loader, pointed at the
	// installed path rather than at the repository source. A module left in the wrong place, or an
	// entry point pi cannot read, fails here before the daemon ever restarts.
	const dest = join(scratch(), "extensions");
	assert.equal(runExt(["--dest", dest]).status, 0);
	let createJiti;
	try {
		({ createJiti } = await import(jitiEntryOfPi()));
	} catch {
		t.skip("no installed pi release carries jiti, so the loader cannot be exercised here");
		return;
	}
	const jiti = createJiti(import.meta.url, { interopDefault: true });
	// Both extensions this repository ships are loaded the way pi loads them, from the installed path.
	const EXPECTED = {
		"repo-index": ["repo_edit", "repo_read", "ripwire_state", "ripwire_update"],
		openspec: ["openspec_change", "openspec_project", "openspec_query", "openspec_row_close", "openspec_tool_state", "openspec_tool_update"],
		"user-ask": ["ask_user_question"],
		// The guard registers no tool: it subscribes to pi events. The fake host therefore has to carry
		// on() as well as registerTool, and the expected tool list of the guard is empty by design.
		"run-guard": [],
		// The hints extension is the same shape for the same reason: it attaches a line to a tool result
		// through the event bus and registers no tool of its own.
		"artifact-hints": [],
		// The finish guard speaks at one boundary and registers nothing either - and a pi host without that
		// boundary has to load it without breaking, which is what its own wiring test holds.
		"finish-guard": [],
		// The dispatcher speaks at seven boundaries and registers no tool either. Loading it under pi's own loader is
		// the point: an extension that cannot be loaded takes the whole process down with it.
		"skill-dispatch": [],
		// The first extension of this repository that ships a tool because the machine's table names one for a row:
		// `history-questions` is answered by `git_history` (change universal-triggers-and-rows-with-owners). This
		// line is the reason the table is allowed to name it at all - a row whose owner cannot be loaded is a row
		// the guard refuses a caller into and the caller then cannot reach.
		"git-history": ["git_history"],
	};
	for (const name of Object.keys(EXPECTED)) {
		const entry = join(dest, name, "index.ts");
		const mod = await jiti.import(entry);
		const activate = typeof mod.default === "function" ? mod.default : mod;
		assert.equal(typeof activate, "function", name + ": the entry point must export a factory: " + Object.keys(mod));
		const names = [];
		await activate({ registerTool: (tool) => names.push(tool.name), on: () => {} }, {
			runCli: async () => ({ code: 0, stdout: "x", stderr: "", killed: false, failedToStart: null }),
		});
		assert.deepEqual(names.sort(), EXPECTED[name].slice().sort(), name + " registers the tools it ships");
	}
	rmSync(dest, { recursive: true, force: true });
});
