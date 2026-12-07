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
import { createHash } from "node:crypto";
import { spawnSync } from "node:child_process";
import { mkdtempSync, mkdirSync, copyFileSync, cpSync, readFileSync, writeFileSync, appendFileSync, existsSync, statSync, readdirSync, rmSync, chmodSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { fileURLToPath } from "node:url";
import { agentDir, jitiEntryOfPi } from "./pi-jiti.mjs";

const HERE = fileURLToPath(new URL(".", import.meta.url));
const REPO = join(HERE, "..", "..");
const EXT_INSTALL = join(HERE, "install.sh");
const PIBOT_INSTALL = join(REPO, "install.sh");
const SOURCES = ["pibot-integration.ts", "unit-support-core.js", "journal-core.js", "user-ask-core.js", "send-file-core.js"];
// The sources of the units the installer currently declares: the flat-layout sweep below can only answer for
// those, because a leftover of a retired unit is a file this run declares nothing about (row 1.2 is its row).
// Row 2.1 of bridge-tools-and-session-handoff moved the tools whose act is the bridge's into the bridge unit, so
// the two units ship different bytes now: the workbench keeps the OpenSpec core, the bridge unit keeps the
// question core and the journal core. unit-support-core.js is the one source both units need, and the installer
// writes it twice - once per directory - so the record holds two lines for it and the check reads each on its own.
// What this installer ships now: one unit, the bridge's. The workbench unit - the OpenSpec tools, the guards,
// the prompt composition - travels from its own repository (pi-workbench) with its own installer, because a
// directory that carries the package marker and no loadable entry point makes pi name no extension at all
// (the reader's word of 2026-11-26, and the state row 2.1 of extensions-arrive-as-declared-pi-packages ends).
const LAYOUT = ["package.json", "units/pibot-integration/index.ts", "units/pibot-integration/user-ask-core.js",
	"units/pibot-integration/journal-core.js", "units/pibot-integration/send-file-core.js", "units/pibot-integration/unit-support-core.js",
	// Row 2.3 of each-extension-stands-in-its-own-repository: the bridge's question skill travels inside the package,
	// in the directory the generated manifest declares under pi.skills, instead of being copied loose into the
	// machine's skills directory by an installer of its own.
	"skills/ask-the-master/SKILL.md"];
// The tree one named extension leaves behind, when the request names only that one.
const ONE_LAYOUT = LAYOUT;
// Row 1.1 of agent-surface-travels-as-one-declared-package: the units travel as ONE package the machine's own
// package commands can name. --dest names the directory pi keeps its agent-side state in; the units live in
// <dest>/packages/pibot-agent/units/<unit>/, and the directory pi discovers extensions in holds nothing this
// installer wrote.
const PACKAGE_NAME = "pibot-agent";
const PACKAGE_DIR_OF = (agentDir) => join(agentDir, "packages", PACKAGE_NAME);
const PACKAGE_LAYOUT = LAYOUT;
// Every test below that installs takes the package directory as its destination, because that is where the
// installer writes now; the tests that care about the directory pi discovers extensions in name it directly.

function runExt(args, opts) {
	return spawnSync("bash", [EXT_INSTALL].concat(args), Object.assign({ encoding: "utf8" }, opts || {}));
}

function scratch() {
	return mkdtempSync(join(tmpdir(), "pibot-ext-dest-"));
}

// Files under `dir`, relative, sorted. readdirSync({recursive: true}) names directories too on some
// node versions, so the file test is explicit rather than left to the version in use.
//
// Dot-prefixed entries are left out: the one the installer keeps is `.installed-record`, its own bookkeeping of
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

// pi loads extensions through the jiti it ships; the lookup lives in pi-jiti.mjs beside this test, because the
// fact that a release directory is not a fact to write down belongs to whoever asks it. A pi upgrade therefore
// cannot turn this test red for a reason that has nothing to do with the installer.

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
	// Row 3.2: the activation fact belongs to the file that installs the files.
	assert.match(text, /new pi process/i);
	const help = spawnSync("bash", [PIBOT_INSTALL, "--help"], { encoding: "utf8" });
	assert.equal(help.status, 0, help.stderr);
	assert.ok(help.stdout.includes("--no-agent-extensions") && help.stdout.includes("--extension="), "install.sh --help must list both switches: " + help.stdout);
});

test("both units are installed inside one package directory, not loose under the extensions directory", () => {
	const agentDir = scratch();
	const pkg = PACKAGE_DIR_OF(agentDir);
	const ran = runExt(["--dest", pkg]);
	assert.equal(ran.status, 0, ran.stderr);
	assert.ok(existsSync(pkg), "the installer wrote no package directory at " + pkg + ": " + ran.stdout);
	assert.deepEqual(tree(pkg), PACKAGE_LAYOUT.slice().sort(), "the package must hold each unit in its own directory: " + ran.stdout);
	for (const rel of PACKAGE_LAYOUT) {
		assert.ok(ran.stdout.includes("installed " + join(pkg, rel)), "the report must name " + rel + ": " + ran.stdout);
	}
	// Where pi looks for extensions by directory must stay empty of this installer's bytes, or one unit loads twice.
	// The installer creates no directory there: an upgrade leaves the old one standing and empties it.
	const discoveryDir = join(agentDir, "extensions");
	assert.ok(!existsSync(discoveryDir) || topLevelCodeFiles(discoveryDir).length === 0, "a unit of this installer still stands where pi discovers extensions by directory");
	assert.ok(!existsSync(join(agentDir, "pibot-integration")), "the loose unit directory this change retires is still installed");
});

test("the package manifest names exactly the units this run installs, and no module file", () => {
	// pi reads the manifest of a package to learn which of its files are extensions. A core module named there
	// is the reader's bug of 2026-11-08 back again ("Extension does not export a valid factory function"), and a
	// manifest naming a unit the run did not install is a package pi cannot load.
	const agentDir = scratch();
	const pkg = PACKAGE_DIR_OF(agentDir);
	const ran = runExt(["--dest", pkg]);
	assert.equal(ran.status, 0, ran.stderr);
	const manifestPath = join(pkg, "package.json");
	assert.ok(existsSync(manifestPath), "the installer wrote no manifest at " + manifestPath);
	const manifest = JSON.parse(readFileSync(manifestPath, "utf8"));
	assert.equal(manifest.type, "module", "the units import their cores as ES modules, so the package says so: " + manifestPath);
	const named = ((manifest.pi || {}).extensions) || [];
	assert.deepEqual(named.slice().sort(), ["./units/pibot-integration/index.ts"], "one entry point per unit this repository ships, and nothing else: " + JSON.stringify(manifest));
	const declaredSkills = ((manifest.pi || {}).skills) || [];
	assert.deepEqual(declaredSkills, ["./skills"], "the skill of the bridge is a declared resource directory of the package, not a loose copy of the machine: " + JSON.stringify(manifest));
	assert.ok(!named.some((p) => !/\/index\.ts$/.test(p)), "a module file named as an extension is what pi refuses to load: " + named.join(", "));
	assert.equal(manifest.dependencies, undefined, "the package bundles no dependency; the harness supplies the ones an extension runs against: " + manifestPath);

	// The subset case: one named unit is one named entry point, not a manifest pointing at a file that is not there.
	const onlyPkg = PACKAGE_DIR_OF(scratch());
	const only = runExt(["--dest", onlyPkg, "--extension=pibot-integration"]);
	assert.equal(only.status, 0, only.stderr);
	const onlyManifest = JSON.parse(readFileSync(join(onlyPkg, "package.json"), "utf8"));
	assert.deepEqual(onlyManifest.pi.extensions, ["./units/pibot-integration/index.ts"], "a manifest must name what the run installed: " + JSON.stringify(onlyManifest));

	// A re-run is an ordinary unchanged install, manifest included.
	const again = runExt(["--dest", pkg]);
	assert.equal(again.status, 0, again.stderr);
	assert.match(again.stdout, new RegExp(`0 installed, 0 updated, ${LAYOUT.length} unchanged`), again.stdout);
});

test("the installed tree is a subdirectory with index.ts, and no code file sits at the top of it", () => {
	const dest = PACKAGE_DIR_OF(scratch());
	const ran = runExt(["--dest", dest]);
	assert.equal(ran.status, 0, ran.stderr);
	for (const rel of LAYOUT) {
		assert.ok(ran.stdout.includes("installed " + join(dest, rel)), "the report must name " + rel + ": " + ran.stdout);
		assert.ok(existsSync(join(dest, rel)), rel + " was not installed");
	}
	assert.deepEqual(tree(dest), LAYOUT.slice().sort());
	// The whole point of the layout: pi would read a top-level module as a broken extension.
	assert.deepEqual(topLevelCodeFiles(dest), [], "no code file stands at the top of the package; pi loads the entry points the manifest names");
	assert.match(ran.stdout, /subdirectory with index.ts/, "the report must say which layout it wrote");
});

// Row 2.1 of agent-surface-travels-as-one-declared-package: files on disk are not a surface until the harness
// that runs sessions knows about them. The installer asks pi to install the package, and the binary it calls is
// named by PIBOT_PI_BIN so this case can watch the asking instead of writing the machine's settings.json.
function fakeHarness(where) {
	const fake = join(where, "fake-pi");
	const calls = join(where, "pi-calls.log");
	const answer = join(where, "pi-list-answer.txt");
	writeFileSync(fake, "#!/usr/bin/env bash\nprintf '%s\\n' \"$*\" >> \"$PI_CALLS\"\nif [ \"$1\" = list ]; then cat \"$PI_ANSWER\" 2>/dev/null; fi\nexit \"${PI_EXIT:-0}\"\n");
	chmodSync(fake, 0o755);
	writeFileSync(answer, "");
	return { fake, calls, answer, env: Object.assign({}, process.env, { PIBOT_PI_BIN: fake, PI_CALLS: calls, PI_ANSWER: answer }) };
}

test("the installer asks the harness to declare the package, and asks once", () => {
	const where = scratch();
	const pkg = PACKAGE_DIR_OF(where);
	const harness = fakeHarness(where);

	const first = runExt(["--dest", pkg], { env: harness.env });
	assert.equal(first.status, 0, first.stderr);
	const afterFirst = readFileSync(harness.calls, "utf8").trim().split("\n");
	assert.ok(afterFirst.some((line) => line === "list"), "the installer asks what the machine declares before it declares anything: " + afterFirst.join(" | "));
	const installs = afterFirst.filter((line) => line.startsWith("install "));
	assert.deepEqual(installs, ["install " + pkg], "one install call naming the package directory: " + afterFirst.join(" | "));
	assert.match(first.stdout, /declared .*pibot-agent/, "the answer says the declaration happened: " + first.stdout);

	// The machine already declares it: a re-run reads the listing and does not ask twice.
	writeFileSync(harness.answer, "  pibot-agent\n    " + pkg + "\n");
	const second = runExt(["--dest", pkg], { env: harness.env });
	assert.equal(second.status, 0, second.stderr);
	const afterSecond = readFileSync(harness.calls, "utf8").trim().split("\n").slice(afterFirst.length);
	assert.ok(afterSecond.some((line) => line === "list"), "the second run still reads the listing: " + afterSecond.join(" | "));
	assert.deepEqual(afterSecond.filter((line) => line.startsWith("install ")), [], "an already declared package is not declared again: " + afterSecond.join(" | "));
	assert.match(second.stdout, /already declared/, second.stdout);

	// A harness that refuses is said, not swallowed: the files stand, the machine does not know them.
	writeFileSync(harness.answer, "");
	const refused = runExt(["--dest", PACKAGE_DIR_OF(scratch())], { env: Object.assign({}, harness.env, { PI_EXIT: "1" }) });
	assert.notEqual(refused.status, 0, "a failed declaration is not a finished install");
	assert.match(refused.stderr, /not declared/, refused.stderr);
});

test("run twice, the same installer reports unchanged and changes nothing", () => {
	const dest = PACKAGE_DIR_OF(scratch());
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
 * A mirror that wants to pass for a checkout has to carry every file the installer reads: an installer whose
 * source tree is a hand-built subset of the repository answers "this installer is missing its source", and
 * that answer is correct - the mirror was the incomplete thing. */
function mirrorSources(where) {
	const mirror = join(where, "tools", "agent-extensions");
	mkdirSync(mirror, { recursive: true });
	for (const one of SOURCES.concat(["install.sh", "pi-jiti.mjs"])) {
		copyFileSync(join(HERE, one), join(mirror, one));
	}
	// The skill the package declares is part of the checkout a mirror wants to pass for (row 2.3): an
	// installer that finds no skills directory declares none, and the counts the mirror is measured against
	// would describe a checkout this repository does not have.
	cpSync(join(HERE, "skills"), join(mirror, "skills"), { recursive: true });
	return mirror;
}

test("a source that moved on is installed over the copy the installer wrote, with no --force", () => {
	const where = scratch();
	const mirror = mirrorSources(where);
	const dest = PACKAGE_DIR_OF(where);
	assert.equal(spawnSync("bash", [join(mirror, "install.sh"), "--dest", dest], { encoding: "utf8" }).status, 0);

	// The repository moves on: one line added to one shipped file. The file picked is the one source
	// both units need (unit-support-core.js, decision 2 of bridge-tools-and-session-handoff), so the edit is one
	// source and two installed updates - which is the claim a byte-identical copy has to keep true.
	const target = join(mirror, "unit-support-core.js");
	writeFileSync(target, readFileSync(target, "utf8") + "\n// a line the repository added later\n");
	const again = spawnSync("bash", [join(mirror, "install.sh"), "--dest", dest], { encoding: "utf8" });
	assert.equal(again.status, 0, `a re-run over an installed machine must succeed: ${again.stderr}`);
	// One source, two destinations: the bridge unit carries the same bytes as its own copy (design decision 2),
	// so one repository edit is two installed updates.
	assert.match(again.stdout, new RegExp(`0 installed, 1 updated, ${LAYOUT.length - 1} unchanged`), again.stdout);
	assert.match(again.stdout, /updated .*pibot-integration\/unit-support-core\.js - the bytes here were the ones this installer left/, again.stdout);
	for (const rel of ["units/pibot-integration/unit-support-core.js"]) {
		assert.equal(readFileSync(join(dest, rel), "utf8"), readFileSync(target, "utf8"), rel + " is not the bytes of the one source");
	}
});

test("bytes that are not the installer's are refused without --force, named by both hashes, and kept", () => {
	const where = scratch();
	const mirror = mirrorSources(where);
	const dest = PACKAGE_DIR_OF(where);
	assert.equal(spawnSync("bash", [join(mirror, "install.sh"), "--dest", dest], { encoding: "utf8" }).status, 0);

	const installed = join(dest, "units/pibot-integration/journal-core.js");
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
	const dest = PACKAGE_DIR_OF(scratch());
	assert.equal(runExt(["--dest", dest]).status, 0);
	const record = readFileSync(join(dest, ".installed-record"), "utf8").trim().split("\n");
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
	// the rules name for a row. Measured the day the check was written: the same installer had written its two
	// files an hour before, the check passed, and neither file was mentioned anywhere in its answer.
	const dest = PACKAGE_DIR_OF(scratch());
	const wrote = runExt(["--dest", dest]);
	assert.equal(wrote.status, 0, wrote.stderr);

	const clean = runExt(["--dest", dest, "--check"]);
	assert.equal(clean.status, 0, "a machine the installer has just written must pass its own check: " + clean.stdout + clean.stderr);
	for (const rel of LAYOUT) {
		assert.ok(clean.stdout.includes("same     " + join(dest, rel)), "the check must name " + rel + " as equal, not count it silently: " + clean.stdout);
	}
	assert.match(clean.stdout, /agent extensions check: \d+ same, 0 differ, 0 missing/, "and the summary must say so in numbers: " + clean.stdout);

	// The case the row is about: one file of one shipped extension is not on the machine. Silence here is the
	// bug; the line naming the path is the fix.
	const tool = join(dest, "units", "pibot-integration", "journal-core.js");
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

// Row 2.2 of agent-surface-travels-as-one-declared-package: the machine being upgraded still carries the
// layout this installer wrote before the package - a unit directory in the directory pi discovers extensions
// in. Left there, one unit loads twice; a directory the installer never wrote is not its to touch.
test("the loose unit directories this installer wrote earlier are retired, and a directory it never wrote is named", () => {
	const agentDir = scratch();
	const extDir = join(agentDir, "extensions");
	mkdirSync(join(extDir, "pibot-integration"), { recursive: true });
	// The bytes an earlier install of this very installer left there.
	copyFileSync(join(HERE, "pibot-integration.ts"), join(extDir, "pibot-integration", "index.ts"));
	copyFileSync(join(HERE, "journal-core.js"), join(extDir, "pibot-integration", "journal-core.js"));
	copyFileSync(join(HERE, "unit-support-core.js"), join(extDir, "pibot-integration", "unit-support-core.js"));
	mkdirSync(join(extDir, "somebody-else"), { recursive: true });
	writeFileSync(join(extDir, "somebody-else", "index.ts"), "not this installer\'s\n");

	const ran = runExt(["--dest", PACKAGE_DIR_OF(agentDir)]);
	assert.equal(ran.status, 0, ran.stderr);
	assert.ok(!existsSync(join(extDir, "pibot-integration")), "the loose unit directory this installer wrote must be gone: " + ran.stdout);
	assert.match(ran.stdout, /retired .*extensions\/pibot-integration\/index\.ts/, "the retirement is said with the path: " + ran.stdout);
	assert.equal(readFileSync(join(extDir, "somebody-else", "index.ts"), "utf8"), "not this installer\'s\n", "left where it stands");
	assert.ok(ran.stdout.includes("somebody-else/index.ts"), "and named, so nobody reads it as installed by this run: " + ran.stdout);

	// A loose copy somebody edited is not this installer\'s to delete, exactly as a live file is not.
	const agent2 = scratch();
	const ext2 = join(agent2, "extensions");
	mkdirSync(join(ext2, "pibot-integration"), { recursive: true });
	writeFileSync(join(ext2, "pibot-integration", "index.ts"), "edited on the machine\n");
	const refused = runExt(["--dest", PACKAGE_DIR_OF(agent2)]);
	assert.notEqual(refused.status, 0, "bytes that are not the shipped ones stop the retirement: " + refused.stdout);
	assert.ok(existsSync(join(ext2, "pibot-integration", "index.ts")), "and the file is kept");
	const forced = runExt(["--dest", PACKAGE_DIR_OF(agent2), "--force"]);
	assert.equal(forced.status, 0, forced.stderr);
	assert.ok(!existsSync(join(ext2, "pibot-integration")), "--force retires it");
});

// Row 3.1 of agent-surface-travels-as-one-declared-package: the machine's own check is what says whether this
// repository's surface is in place. A package sitting on disk and unknown to the harness is not in place.
test("the check answers the declaration beside the files it checks", () => {
	const where = scratch();
	const pkg = PACKAGE_DIR_OF(where);
	const harness = fakeHarness(where);
	writeFileSync(harness.answer, "  pibot-agent\n    " + pkg + "\n");
	assert.equal(runExt(["--dest", pkg], { env: harness.env }).status, 0);

	const clean = runExt(["--dest", pkg, "--check"], { env: harness.env });
	assert.equal(clean.status, 0, "a machine that carries the package and declares it must pass its own check: " + clean.stdout + clean.stderr);
	assert.ok(clean.stdout.includes("declaration: declared  " + pkg), "the check names the declaration as its own line: " + clean.stdout);
	assert.match(clean.stdout, /agent extensions check: \d+ same, 0 differ, 0 missing/, "the per-file answer is unchanged: " + clean.stdout);

	// The package stands on the machine and the harness does not know it: that is drift, and the exit carries it.
	writeFileSync(harness.answer, "");
	const undeclared = runExt(["--dest", pkg, "--check"], { env: harness.env });
	assert.notEqual(undeclared.status, 0, "an undeclared package is not an installed surface");
	assert.ok(undeclared.stdout.includes("not declared  " + pkg), "and the line says which package is missing from the listing: " + undeclared.stdout);
});

test("one named extension alone installs that extension and nothing else in the directory", () => {
	const dest = PACKAGE_DIR_OF(scratch());
	const ran = runExt(["--dest", dest, "--extension=pibot-integration"]);
	assert.equal(ran.status, 0, ran.stderr);
	assert.deepEqual(tree(dest), ONE_LAYOUT.slice().sort(), "only the extension that was named lands in the directory");
	// The name that used to be known is unknown now: the unit it named ships from another repository, and a run
	// asked for it is refused rather than installing something the checkout does not hold.
	const bad = runExt(["--dest", dest, "--extension=workbench"]);
	assert.notEqual(bad.status, 0, "a unit this checkout no longer ships must not pass");
	assert.match(bad.stderr, /unknown extension: workbench/);
	assert.ok(bad.stderr.includes("pibot-integration"), "the refusal must name what is known: " + bad.stderr);
});

test("a foreign file with the same name stops the installer with a diff and keeps its own bytes", () => {
	const dest = PACKAGE_DIR_OF(scratch());
	assert.equal(runExt(["--dest", dest]).status, 0);
	const rel = "units/pibot-integration/journal-core.js";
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
	assert.equal(readFileSync(victim, "utf8"), readFileSync(join(HERE, "journal-core.js"), "utf8"));
});

test("a leftover file from the old flat layout is cleared away when it is the shipped copy", () => {
	// The reader's bug: the first installer wrote the module next to the tool at the top of the
	// directory, and pi refused to start. The same install must clean up after that layout.
	const agentDir = scratch();
	const flat = join(agentDir, "extensions");
	mkdirSync(flat, { recursive: true });
	for (const file of ["pibot-integration.ts", "journal-core.js", "unit-support-core.js"]) writeFileSync(join(flat, file), readFileSync(join(HERE, file)));
	const ran = runExt(["--dest", PACKAGE_DIR_OF(agentDir)]);
	assert.equal(ran.status, 0, ran.stderr);
	assert.match(ran.stdout, /removed stale flat install/);
	assert.deepEqual(topLevelCodeFiles(flat), [], "the flat leftovers must be gone from where pi discovers extensions");
	assert.deepEqual(tree(PACKAGE_DIR_OF(agentDir)), LAYOUT.slice().sort());
});

test("a leftover flat file that is NOT the shipped copy stops the run and is not deleted", () => {
	const dest = scratch();
	mkdirSync(join(dest, "extensions"), { recursive: true });
	const foreign = "someone edited this flat file\n";
	writeFileSync(join(dest, "extensions", "pibot-integration.ts"), foreign);
	const ran = runExt(["--dest", PACKAGE_DIR_OF(dest)]);
	assert.notEqual(ran.status, 0, "a file this installer did not write must not be removed silently");
	assert.match(ran.stderr, /older flat layout/);
	assert.ok(ran.stderr.includes("someone edited this flat file"), "the refusal must show what differs: " + ran.stderr);
	assert.equal(readFileSync(join(dest, "extensions", "pibot-integration.ts"), "utf8"), foreign, "the file is the reader's until he says otherwise");
});

test("PIBOT_AGENT_EXTENSIONS=0 skips the step and touches nothing - the mtime says so", () => {
	const dest = PACKAGE_DIR_OF(scratch());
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

test("what the installer writes is what pi loads: the installed entry point registers the tools it ships", async () => {
	// pi ships jiti and loads extensions through it; this is the same loader, pointed at the
	// installed path rather than at the repository source. A module left in the wrong place, or an
	// entry point pi cannot read, fails here before the daemon ever restarts.
	const dest = PACKAGE_DIR_OF(scratch());
	assert.equal(runExt(["--dest", dest]).status, 0);
	// Row 1.3 of the-agent-home-rules-file-has-no-source-in-any-repository: this test skipped on every run
	// of this machine, because the lookup searched only the pi-managed releases directory and pi here is a
	// bun-global package. A guard that skips on every run guards nothing, so the loader is asked for and its
	// absence fails the run naming where the lookup looked.
	const { createJiti } = await import(jitiEntryOfPi());
	const jiti = createJiti(import.meta.url, { interopDefault: true });
	// Both extensions this repository ships are loaded the way pi loads them, from the installed path.
	const EXPECTED = {
		// The workbench is the extension this repository adds tools to: it carries the OpenSpec verbs and the one
		// restart a run is allowed to reach (restart_host, change the-agent-restarts-its-own-host). A later run
		// that measures a habit of the shell may add a tool here or rewrite the description of one the host already
		// declares. The names below are the contract the loader test holds to. The list carries deferred tools too,
		// because registration is what the loader test checks: `agent_files` (row 3.1 of agent-tool-surface-rework)
		// is registered with exposure "deferred", so an old session's recorded loadout will not name it while a new
		// session and any codemode script will - measured 2026-11-18, one script call reached the deferred stores
		// tool with no search at all.
		// Row 2.1 of each-extension-stands-in-its-own-repository: the workbench unit's tools - the OpenSpec verbs and
		// the surface tool - are loaded and held by that unit's own suite in its own repository. This test loads only
		// what this checkout installs.
		// Row 2.1 of bridge-tools-and-session-handoff: the bridge unit holds the tools whose act is the bridge's - the
		// reader's question tool, the one host restart a run may reach, the journal reader. One claimant each, which is
		// what the retired `user-ask` unit is held against (row 1.2's guarantee, read here as well as in bash).
		"pibot-integration": ["ask_user_question", "restart_host", "journal", "next_session", "send_file"],
		// The two lists are held against each other below: one tool name claimed by both units is the state this
		// split exists to end.
	};
	for (const name of Object.keys(EXPECTED)) {
		const entry = join(dest, "units", name, "index.ts");
		const mod = await jiti.import(entry);
		const activate = typeof mod.default === "function" ? mod.default : mod;
		assert.equal(typeof activate, "function", name + ": the entry point must export a factory: " + Object.keys(mod));
		const names = [];
		await activate({ registerTool: (tool) => names.push(tool.name), on: () => {} }, {
			runCli: async () => ({ code: 0, stdout: "x", stderr: "", killed: false, failedToStart: null }),
		});
		assert.deepEqual(names.sort(), EXPECTED[name].slice().sort(), name + " registers the tools it ships");
	}
	// One claimant per tool name, read from the two entry points loaded above rather than from a remembered list:
	// two extensions registering `ask_user_question` is what row 1.2's retirement of `user-ask` exists to keep
	// impossible, and a loader that registers the same name twice is a pi that refuses to start.
	const claimed = {};
	for (const name of Object.keys(EXPECTED)) {
		for (const tool of EXPECTED[name]) {
			assert.equal(claimed[tool], undefined, tool + " is claimed by " + (claimed[tool] || "") + " and by " + name);
			claimed[tool] = name;
		}
	}
	rmSync(dest, { recursive: true, force: true });
});
// Row 1.1 of bridge-tools-and-session-handoff: the reader's word of 2026-11-20 is that every extension of this
// machine stands on its own. Two units are declared, each with its own directory and its own entry point, and the
// retired name is refused rather than quietly installed from the old mapping.
test("the installer knows the one unit this checkout ships (1.1, 2.1)", () => {
	const listed = runExt(["--list"]);
	assert.equal(listed.status, 0, listed.stderr);
	assert.deepEqual(listed.stdout.trim().split("\n").sort(), ["pibot-integration"], "--list names the units this repository ships: " + listed.stdout);

	// The bridge unit installs as its own extension: a directory with index.ts, exactly the layout pi loads.
	const dest = PACKAGE_DIR_OF(scratch());
	const bridge = runExt(["--dest", dest, "--extension=pibot-integration"]);
	assert.equal(bridge.status, 0, bridge.stderr);
	assert.deepEqual(tree(dest), PACKAGE_LAYOUT.slice().sort(), "the bridge unit lands under its own directory, the manifest names it, and the skill of the bridge lands in the declared skills directory: " + bridge.stdout);

	// The retired unit: named on the command line, it is refused by name, with the known units named back.
	const retired = runExt(["--dest", PACKAGE_DIR_OF(scratch()), "--extension=user-ask"]);
	assert.notEqual(retired.status, 0, "user-ask is no longer a unit this repository ships");
	assert.match(retired.stderr, /unknown extension: user-ask/, retired.stderr);
	assert.ok(retired.stderr.includes("pibot-integration"), "the refusal names the units it does know: " + retired.stderr);
});

// Row 1.2 of bridge-tools-and-session-handoff: a unit this repository stopped shipping does not stay on an
// installed machine as a phantom extension. The record of what the installer wrote is what makes it the
// installer's to remove, and a directory the record never named is not its to touch.
function recordLine(dest, rel, sourceRel) {
	const where = join(dest, rel);
	const sha = spawnSync("sha256sum", [where], { encoding: "utf8" }).stdout.split(" ")[0];
	return where + "\t" + sha + "\t" + join(HERE, sourceRel);
}

// The same line, hashing the shipped source instead of the bytes on disk: the record of a machine whose file
// was edited under it.
function recordSourceLine(dest, rel, bytes, sourceRel) {
	return join(dest, rel) + "\t" + createHash("sha256").update(bytes).digest("hex") + "\t" + join(HERE, sourceRel);
}

test("a unit this installer wrote and no longer declares is retired; one it never wrote is named and kept (1.2)", () => {
	// The machine of the earlier release: an install that carried the `user-ask` unit, with its two record lines.
	const dest = PACKAGE_DIR_OF(scratch());
	assert.equal(runExt(["--dest", dest]).status, 0);
	const recPath = join(dest, ".installed-record");
	mkdirSync(join(dest, "user-ask"), { recursive: true });
	// The retired unit has no source left in this checkout to copy: the bytes are named here, because what the
	// case asks is whether the record owns the bytes on the machine, not whether a source still stands.
	writeFileSync(join(dest, "user-ask", "index.ts"), "the bytes an older release installed\n");
	copyFileSync(join(HERE, "user-ask-core.js"), join(dest, "user-ask", "user-ask-core.js"));
	const extra = recordLine(dest, "user-ask/index.ts", "user-ask.ts") + "\n" + recordLine(dest, "user-ask/user-ask-core.js", "user-ask-core.js");
	writeFileSync(recPath, readFileSync(recPath, "utf8") + extra + "\n");

	const ran = runExt(["--dest", dest]);
	assert.equal(ran.status, 0, ran.stderr);
	assert.match(ran.stdout, /retired .*user-ask\/index\.ts/, "the retirement is said, with the path: " + ran.stdout);
	assert.equal(existsSync(join(dest, "user-ask")), false, "the retired unit leaves no directory behind");
	assert.deepEqual(tree(dest), LAYOUT.slice().sort(), ran.stdout);
	const rows = readFileSync(recPath, "utf8").trim().split("\n");
	assert.equal(rows.length, LAYOUT.length, "the record loses the retired lines and keeps the rest: " + rows.join(" | "));
	const clean = runExt(["--dest", dest, "--check"]);
	assert.equal(clean.status, 0, clean.stdout + clean.stderr);
	assert.match(clean.stdout, /agent extensions check: \d+ same, 0 differ, 0 missing/, clean.stdout);

	// A directory no line of the record names belongs to somebody else: named in the answer, untouched.
	const agent2 = scratch();
	const dest2 = PACKAGE_DIR_OF(agent2);
	assert.equal(runExt(["--dest", dest2]).status, 0);
	mkdirSync(join(agent2, "extensions", "somebody-else"), { recursive: true });
	writeFileSync(join(agent2, "extensions", "somebody-else", "index.ts"), "not this installer's\n");
	const kept = runExt(["--dest", dest2]);
	assert.equal(kept.status, 0, kept.stderr);
	assert.equal(readFileSync(join(agent2, "extensions", "somebody-else", "index.ts"), "utf8"), "not this installer's\n", "left where it stands");
	assert.ok(kept.stdout.includes("somebody-else/index.ts"), "and named, so nobody reads it as installed by this run: " + kept.stdout);

	// Bytes the record never left are refused, not removed; --force says the reader means it.
	const dest3 = PACKAGE_DIR_OF(scratch());
	assert.equal(runExt(["--dest", dest3]).status, 0);
	mkdirSync(join(dest3, "user-ask"), { recursive: true });
	const victim = join(dest3, "user-ask", "index.ts");
	// The record says the shipped bytes stand there; the machine holds other bytes. That is the case the
	// refusal is for, so the line hashes the source, not what the test just wrote.
	writeFileSync(join(dest3, ".installed-record"), readFileSync(join(dest3, ".installed-record"), "utf8") + recordSourceLine(dest3, "user-ask/index.ts", "the bytes an older release installed\n", "user-ask.ts") + "\n");
	writeFileSync(victim, "edited on the machine\n");
	const refused = runExt(["--dest", dest3]);
	assert.notEqual(refused.status, 0, "bytes that are not the record's must stop the run: " + refused.stdout);
	assert.ok(existsSync(victim), "and keep the file");
	const forced = runExt(["--dest", dest3, "--force"]);
	assert.equal(forced.status, 0, forced.stderr);
	assert.equal(existsSync(victim), false, "--force retires it");
});

// Row 4.1 of drop-the-speaking-guidance: the reader''s word of 2026-11-20 takes the Russian out of the installers,
// and the rule of this repository is that code and documentation are written in English. The guard reads the whole
// answer - help, the per-declaration state lines, the summary and a refusal - because the mixed text sat in all
// four places, and a summary line that mixes languages is the one a reader least easily reads out of a count.
test("the extension installer answers in English, help and summary alike (4.1)", () => {
	const help = runExt(["--help"]);
	const helpText = String(help.stdout) + String(help.stderr);
	assert(!/[Ѐ-ӿ]/.test(helpText), "the help text carries: " + (helpText.match(/.{0,80}[Ѐ-ӿ].{0,80}/g) || []).slice(0, 2).join(" | "));
	const dest = join(scratch(), "english-check");
	const wrote = runExt(["--dest", dest]);
	assert.equal(wrote.status, 0, wrote.stderr);
	const clean = runExt(["--dest", dest, "--check"]);
	const answer = String(clean.stdout) + String(clean.stderr);
	assert(!/[Ѐ-ӿ]/.test(answer), "the check answer carries: " + (answer.match(/.{0,80}[Ѐ-ӿ].{0,80}/g) || []).slice(0, 2).join(" | "));
	assert.match(clean.stdout, /agent extensions check: \d+ same, \d+ differ, \d+ missing/, "the summary must carry its three counts in words a count can be read out of: " + clean.stdout);
	const bogus = runExt(["--no-such-flag"]);
	assert.notEqual(bogus.status, 0, "an unknown argument still has to be refused");


	const refused = String(bogus.stdout) + String(bogus.stderr);
	assert(!/[Ѐ-ӿ]/.test(refused), "the refusal carries: " + (refused.match(/.{0,80}[Ѐ-ӿ].{0,80}/g) || []).slice(0, 2).join(" | "));
});

// Row 1.1 of a-generated-file-is-not-a-difference: the record is where the installer's own knowledge has to
// reach the tool that reads it. The manifest is generated by this installer (@generated=package.json stands
// in install.sh:225), yet the line the installer leaves names its own shell script as that file's source -
// which is how the surface map comes to compare a JSON manifest against a shell script and call the gap a
// difference. Red first the record line carries three fields and no marker.
test("the record names the manifest this installer generates as generated", () => {
	const agentDir = scratch();
	const pkg = PACKAGE_DIR_OF(agentDir);
	const ran = runExt(["--dest", pkg]);
	assert.equal(ran.status, 0, ran.stderr);
	const lines = readFileSync(join(pkg, ".installed-record"), "utf8").split("\n").filter((l) => l.trim()).map((l) => l.split("\t"));
	const generated = lines.filter((c) => String(c[0]).endsWith("/package.json"));
	assert.equal(generated.length, 1, "the record carries no line for the manifest this installer wrote: " + JSON.stringify(lines));
	assert.equal(generated[0][3], "generated", "the record line of the file this installer generates carries no marker, so the map reads field three as its source and compares a JSON manifest against a shell script: " + JSON.stringify(generated[0]));
	const copied = lines.filter((c) => String(c[0]).endsWith("/units/pibot-integration/index.ts"));
	assert.equal(copied.length, 1, "the record lost the line of a copied unit file: " + JSON.stringify(lines));
	assert.equal(copied[0].length, 3, "a copied file's record line gained a fourth field it does not need: " + JSON.stringify(copied[0]));
});

// Row 2.1 of each-extension-stands-in-its-own-repository, written red first (2026-11-26): the workbench unit moved
// out of this checkout into its own repository, but the machine's installed package still held
// packages/pibot-agent/units/workbench/. Left standing beside the package that now ships that unit, one unit loads
// twice and pi refuses a tool name claimed twice. The installer knows which unit dirs it declares, so the unit it no
// longer declares is retired by the same rule it already keeps for the loose layout: only files it wrote itself -
// bytes equal to a source it ships, or bytes its own record names - are taken away.
test("a unit the package holds and this run no longer declares is retired; a foreign one is named and kept (2.1)", () => {
	const agentDir = scratch();
	const pkg = PACKAGE_DIR_OF(agentDir);
	assert.equal(runExt(["--dest", pkg]).status, 0);
	// A unit an earlier run of this installer put inside the package: its bytes and its record line are the installer's own.
	const staleDir = join(pkg, "units", "workbench");
	mkdirSync(staleDir, { recursive: true });
	const staleFile = join(staleDir, "index.ts");
	writeFileSync(staleFile, "the bytes an earlier install of this installer left\n");
	const staleSha = createHash("sha256").update(readFileSync(staleFile)).digest("hex");
	appendFileSync(join(pkg, ".installed-record"), `${staleFile}\t${staleSha}\t${join(HERE, "install.sh")}\n`);
	const ran = runExt(["--dest", pkg]);
	assert.equal(ran.status, 0, ran.stderr);
	assert.ok(!existsSync(staleDir), "the unit this run no longer declares is still inside the package: " + ran.stdout);
	assert.match(ran.stdout, /retired .*units\/workbench\/index\.ts/, "the retirement names the path: " + ran.stdout);
	// A unit directory this installer never wrote is not its to touch.
	const foreignDir = join(pkg, "units", "somebody-else");
	mkdirSync(foreignDir, { recursive: true });
	writeFileSync(join(foreignDir, "index.ts"), "not this installer's\n");
	const kept = runExt(["--dest", pkg]);
	assert.notEqual(kept.status, 0, "a foreign unit inside the package must stop the run, not be deleted: " + kept.stdout);
	assert.ok(existsSync(join(foreignDir, "index.ts")), "the reader's file stays where it stands");
	assert.ok(String(kept.stderr).includes("somebody-else"), "and the refusal names it: " + kept.stderr);
	rmSync(agentDir, { recursive: true, force: true });
});

// Row 2.3 of each-extension-stands-in-its-own-repository: the last resource this repository wrote by copy is
// the bridge's own question skill. It now travels inside the declared package - the manifest names its skills
// directory the way it names the unit entry points - and the copy-installer of skills goes away with the test
// cases that held it. A loose copy the retired installer wrote is taken back under the rule this installer
// already keeps for units: only bytes the installer wrote itself are its to remove.
test("the bridge skill travels inside the declared package, and the skills copy-installer is gone (2.3)", () => {
	const agentDir = scratch();
	const pkg = PACKAGE_DIR_OF(agentDir);
	const ran = runExt(["--dest", pkg]);
	assert.equal(ran.status, 0, ran.stderr);
	const source = join(HERE, "skills", "ask-the-master", "SKILL.md");
	const inPackage = join(pkg, "skills", "ask-the-master", "SKILL.md");
	assert.ok(existsSync(source), "the skill stands beside the unit of the bridge it belongs to: " + source);
	assert.ok(existsSync(inPackage), "the installed package holds the skill its manifest declares: " + ran.stdout);
	assert.equal(readFileSync(inPackage, "utf8"), readFileSync(source, "utf8"), "the installed skill is the bytes of this checkout: " + inPackage);

	assert.ok(!existsSync(join(REPO, "tools", "agent-skills", "install.sh")), "tools/agent-skills/install.sh still stands: a copy-installer of a resource the declared package now carries");
	assert.ok(!existsSync(join(REPO, "tools", "agent-skills", "installer.test.mjs")), "and its installer test is gone with it");
	const repoInstall = readFileSync(PIBOT_INSTALL, "utf8");
	assert.ok(repoInstall.indexOf("agent-skills/install.sh") < 0, "the repository installer still names the skills installer: the lines that name it belong to this row");

	const loose = join(agentDir, "skills", "ask-the-master");
	mkdirSync(loose, { recursive: true });
	const looseFile = join(loose, "SKILL.md");
	writeFileSync(looseFile, readFileSync(source, "utf8"));
	// The record the retired skills installer left beside what it wrote. A record of copies that no longer stand
	// answers the provenance question with a machine that does not run them.
	const skillsRecord = join(agentDir, "skills", ".installed-record");
	writeFileSync(skillsRecord, looseFile + "\t0000000000000000000000000000000000000000000000000000000000000000\t" + join(REPO, "tools", "agent-skills", "install.sh") + "\n");
	const second = runExt(["--dest", pkg]);
	assert.equal(second.status, 0, second.stderr);
	assert.match(second.stdout, /retired .*skills\/ask-the-master\/SKILL\.md/, "the copy the retired installer wrote is named as retired: " + second.stdout);
	assert.ok(!existsSync(looseFile), "and taken away, because the package declares the same skill now: " + second.stdout);
	assert.ok(!existsSync(skillsRecord), "and the record of the installer this repository no longer has goes with the copies it named: " + second.stdout);
	assert.match(second.stdout, /retired .*skills\/\.installed-record/, "named as retired like any other leftover: " + second.stdout);

	mkdirSync(loose, { recursive: true });
	writeFileSync(looseFile, "the reader wrote these words himself\n");
	const third = runExt(["--dest", pkg]);
	assert.equal(third.status, 0, third.stderr);
	assert.ok(existsSync(looseFile), "an edited copy is the reader's, not this installer's to take: " + third.stdout);
	assert.ok(String(third.stdout).indexOf("retired " + looseFile) < 0, "and it is not named as retired: " + third.stdout);
	rmSync(agentDir, { recursive: true, force: true });
});

test("the pi loader this repository asks for is a file the pi this machine runs carries (1.3)", async () => {
	// The claim row 1.3 is about: the lookup answers a loader on THIS machine, not on the machine the
	// lookup was written against. Measured 2026-11-27 before the row: jitiEntryOfPi() threw "no installed
	// pi release under /home/brom/.pi/agent/install/releases carries node_modules/jiti/lib/jiti.mjs; the
	// newest one found was none", while command -v pi answers /home/brom/.bun/bin/pi and
	// /home/brom/.bun/install/global/node_modules/jiti/lib/jiti.mjs exists.
	const entry = jitiEntryOfPi();
	assert.match(entry, /node_modules\/jiti\/lib\/jiti\.mjs$/, "the lookup answered a path that is not a jiti entry: " + entry);
	assert(existsSync(entry), "the lookup named a jiti entry that is not on this machine: " + entry);
	const { createJiti } = await import(entry);
	assert(typeof createJiti === "function", "the entry the lookup named does not export a loader: " + entry);
});

test("the installed-surface reading reads a record with no gone source and names no agent-home rules file (1.2)", async () => {
	// Row 1.2 of the-agent-home-rules-file-has-no-source-in-any-repository: the reading that answers where this
	// machine's installed surface came from reads the install records, and while a record line for a rules file with
	// a gone source stood in it the same reading repeated the fact on every run's question.
	// The workbench unit is TypeScript in its own checkout, and this measure of the installed surface reads it
	// the same way tools/agent-measure/tool-surface.mjs does: import the entry point the harness would load.
	const entry = process.env.PI_WORKBENCH_CHECKOUT || join(REPO, "..", "pi-workbench", "units", "workbench", "index.ts");
	const mod = await import(entry);
	const deps = mod.makeDeps();
	const tool = mod.buildTools(deps, mod.makeWorkState()).filter((x) => x.name === "agent_files")[0];
	assert.ok(tool, "the workbench unit answers no agent_files reading at " + entry);
	const answer = await tool.execute("surface-1", { action: "installed" });
	const text = String(answer.content[0].text);
	assert.doesNotMatch(text, /rules file:[^\n]*source gone [1-9]/, "the surface reading still counts a rules file whose source is gone: " + text.slice(0, 400));
	assert.doesNotMatch(text, /\.pi\/agent\/AGENTS\.md/, "the surface reading names a rules file this machine no longer installs: " + text.slice(0, 400));
	const record = readFileSync(join(agentDir(), ".installed-record"), "utf8").split("\n").filter((l) => l.trim() !== "");
	const gone = record.filter((l) => { const src = String(l.split("\t")[2] || ""); return src !== "" && !existsSync(src); });
	assert.deepEqual(gone, [], "the record the reading reads keeps a line whose source checkout is gone: " + gone.join(" | "));
});


