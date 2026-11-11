// Holds tools/agent-environment/agent-env.sh: what it brings up in an agent directory, what it refuses to
// touch, and what the two verbs answer for the same machine. The scratch agent directory is the test's own;
// nothing here reads or writes this machine's ~/.pi/agent.
//
//   node --test tools/agent-environment/installer.test.mjs

import test from "node:test";
import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { mkdtempSync, readFileSync, writeFileSync, existsSync, statSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";

const HERE = import.meta.dirname;
const ENV_SH = join(HERE, "agent-env.sh");
const CHECK_SH = join(HERE, "check.sh");
const REPO = join(HERE, "..", "..");
const SOURCE = join(REPO, "tools/agent-rules/AGENTS.md");
const DEST = "AGENTS.md";

function run(script, args) {
	return spawnSync("bash", [script].concat(args), { encoding: "utf8" });
}

const install = (dir, extra = []) => run(ENV_SH, ["install", "--agent-dir", dir, "--repo-dir", REPO].concat(extra));
const check = (dir, extra = []) => run(ENV_SH, ["check", "--agent-dir", dir, "--repo-dir", REPO].concat(extra));
const at = (dir) => join(dir, DEST);

function scratch() {
	return mkdtempSync(join(tmpdir(), "pibot-agent-env-"));
}

test("install writes what the repository declares, and a second run writes nothing", () => {
	const dir = scratch();
	try {
		const first = install(dir);
		assert.equal(first.status, 0, first.stderr + first.stdout);
		assert.match(first.stdout, /missing .*AGENTS\.md\s+<- tools\/agent-rules\/AGENTS\.md/, `the first run says what it brought up: ${first.stdout}`);
		assert.equal(readFileSync(at(dir), "utf8"), readFileSync(SOURCE, "utf8"), "the installed copy is the repository's byte for byte");

		const before = statSync(at(dir)).mtimeMs;
		const second = install(dir);
		assert.equal(second.status, 0, second.stderr + second.stdout);
		assert.match(second.stdout, /^installed /m, `a machine that already has it is told so: ${second.stdout}`);
		assert.equal(statSync(at(dir)).mtimeMs, before, "nothing was rewritten for a file that already matches");
		assert.equal(check(dir).status, 0);
		assert.match(check(dir).stdout, /installed/);
	} finally {
		rmSync(dir, { recursive: true, force: true });
	}
});

test("a hand-edited copy is differs, and install brings the declared bytes back", () => {
	const dir = scratch();
	try {
		install(dir);
		writeFileSync(at(dir), `${readFileSync(at(dir), "utf8")}\n## A rule somebody wrote on this machine\n`);

		const report = check(dir);
		assert.match(report.stdout, /differs .*AGENTS\.md/, `the drift is named: ${report.stdout}`);
		assert.notEqual(report.status, 0, "a check that sees drift does not exit 0");

		const fixed = install(dir);
		assert.equal(fixed.status, 0, fixed.stderr + fixed.stdout);
		assert.match(fixed.stdout, /^differs /m, `install says what it replaced: ${fixed.stdout}`);
		assert.equal(readFileSync(at(dir), "utf8"), readFileSync(SOURCE, "utf8"));
		assert.equal(check(dir).status, 0, "after the install the drift report goes quiet");
	} finally {
		rmSync(dir, { recursive: true, force: true });
	}
});

test("a file the repository never wrote is unowned, and nothing overwrites it without the word", () => {
	const dir = scratch();
	try {
		writeFileSync(at(dir), "# Somebody else's rules\n\nThis file was written here by hand, on one machine.\n");

		const report = check(dir);
		assert.match(report.stdout, /unowned .*AGENTS\.md/, `a stranger is named as one: ${report.stdout}`);
		assert.notEqual(report.status, 0);

		const refused = install(dir);
		assert.notEqual(refused.status, 0, "install does not quietly win an argument with a file it did not write");
		assert.match(refused.stdout, /unowned/, refused.stdout);
		assert.match(readFileSync(at(dir), "utf8"), /Somebody else's rules/, "the stranger is still there");

		const forced = install(dir, ["--force"]);
		assert.equal(forced.status, 0, forced.stderr + forced.stdout);
		assert.match(readFileSync(at(dir), "utf8"), /Before the shell/, "--force is the word that says the file was his to give");
	} finally {
		rmSync(dir, { recursive: true, force: true });
	}
});

test("a declared part the machine does not have is missing, and a check does not call that a failure", () => {
	const dir = scratch();
	try {
		const report = check(dir);
		assert.match(report.stdout, /^missing /m, `an empty machine is described, not accused: ${report.stdout}`);
		assert.equal(report.status, 0, "missing is what install is for");
		assert.ok(!existsSync(at(dir)), "a check writes nothing");
	} finally {
		rmSync(dir, { recursive: true, force: true });
	}
});

test("check.sh is the same code with the check verb written down", () => {
	const dir = scratch();
	try {
		install(dir);
		writeFileSync(at(dir), "not ours\n");
		const viaWrapper = run(CHECK_SH, ["--agent-dir", dir, "--repo-dir", REPO]);
		assert.match(viaWrapper.stdout, /unowned/);
		assert.notEqual(viaWrapper.status, 0);
		assert.equal(viaWrapper.stdout, check(dir).stdout, "the two doors answer identically, because they are one code path");
	} finally {
		rmSync(dir, { recursive: true, force: true });
	}
});
