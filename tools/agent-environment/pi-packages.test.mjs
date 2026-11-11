// Holds tools/agent-environment/pi-packages.sh: the pi packages a session of this repository is built on, and
// the words the step uses for each way a machine can fail to have them. A fake `pi` and a fake agent directory
// do the measuring - no network, no real settings, no real npm directory.
//
//   node --test tools/agent-environment/pi-packages.test.mjs

import test from "node:test";
import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { mkdtempSync, readFileSync, writeFileSync, existsSync, rmSync, mkdirSync, chmodSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";

const HERE = import.meta.dirname;
const STEP = join(HERE, "pi-packages.sh");
const ALL = ["pi-lens", "@sting8k/pi-vcc", "pi-unsloth-webtools"];

function machine({ declared = [], fetched = [], parseable = true, withPi = true } = {}) {
	const home = mkdtempSync(join(tmpdir(), "pibot-pi-packages-"));
	const agent = join(home, ".pi/agent");
	const bin = join(home, "bin");
	const npm = join(agent, "npm/node_modules");
	mkdirSync(bin, { recursive: true });
	mkdirSync(npm, { recursive: true });

	const settings = join(agent, "settings.json");
	writeFileSync(settings, parseable
		? JSON.stringify({ model: "x", packages: declared }, null, 2) + "\n"
		: "{ not json\n");

	for (const name of fetched) {
		mkdirSync(join(npm, name), { recursive: true });
		writeFileSync(join(npm, name, "package.json"), JSON.stringify({ name, version: "1.2.3" }) + "\n");
	}

	const calls = join(home, "pi-calls.log");
	if (withPi) {
		// A pi that does the two things this step needs of it: read the declaration list, and add one.
		writeFileSync(join(bin, "pi"), `#!/usr/bin/env bash
echo "$@" >> "${calls}"
if [[ "$1" == "install" ]]; then
  python3 - "${settings}" "$2" <<'PY'
import json, os, sys
path, source = sys.argv[1], sys.argv[2]
with open(path, encoding="utf-8") as handle:
    doc = json.load(handle)
pkgs = doc.setdefault("packages", [])
if source not in pkgs:
    pkgs.append(source)
with open(path, "w", encoding="utf-8") as handle:
    handle.write(json.dumps(doc, indent=2) + "\\n")
name = source.split("npm:", 1)[1]
os.makedirs(os.path.join(os.path.dirname(path), "npm/node_modules", name), exist_ok=True)
with open(os.path.join(os.path.dirname(path), "npm/node_modules", name, "package.json"), "w", encoding="utf-8") as handle:
    handle.write('{"name": "' + name + '", "version": "9.9.9"}\\n')
PY
fi
exit 0
`);
		chmodSync(join(bin, "pi"), 0o755);
	}

	return { home, agent, bin, settings, npm, calls };
}

function run(where, args = []) {
	return spawnSync("bash", [STEP, ...args, "--agent-dir", where.agent], {
		encoding: "utf8",
		env: { ...process.env, HOME: where.home, PATH: `${where.bin}:/usr/bin:/bin` },
	});
}

const packagesOf = (where) => JSON.parse(readFileSync(where.settings, "utf8")).packages;

test("a machine that has everything is told so, with the settings file the answer was read from", () => {
	const where = machine({ declared: ALL.map((n) => `npm:${n}`), fetched: ALL });
	try {
		const answer = run(where, ["check"]);
		assert.equal(answer.status, 0, answer.stdout + answer.stderr);
		assert.match(answer.stdout, /^installed npm:pi-lens 1\.2\.3 .*/m, answer.stdout);
		assert.match(answer.stdout, new RegExp(`declared in ${where.settings.replace(/[.*+?^${}()|[\]\\]/g, "\\$&")}`), "the answer names the file it read");
		assert.match(answer.stdout, /every package a session of this repository assumes/, answer.stdout);
		assert.equal(existsSync(where.calls), false, "a check runs no installer");
	} finally {
		rmSync(where.home, { recursive: true, force: true });
	}
});

test("a package that is simply not there is named with what stops working, and a check does not call that a failure", () => {
	const where = machine({ declared: ALL.slice(1).map((n) => `npm:${n}`), fetched: ALL.slice(1) });
	try {
		const answer = run(where, ["check"]);
		assert.equal(answer.status, 0, `missing is what install is for: ${answer.stdout}${answer.stderr}`);
		assert.match(answer.stdout, /^missing\s+npm:pi-lens/m, answer.stdout);
		assert.match(answer.stdout, /code-intelligence tools/, "the consequence is named, not a bare name");
		assert.match(answer.stdout, /pi install npm:pi-lens/, "the command the reader would run himself is in the line");
		assert.deepEqual(packagesOf(where), ALL.slice(1).map((n) => `npm:${n}`), "a check declares nothing");
	} finally {
		rmSync(where.home, { recursive: true, force: true });
	}
});

test("a copy in the npm directory with no declaration is undeclared, and that is a drift worth a non-zero exit", () => {
	const where = machine({ declared: ALL.slice(1).map((n) => `npm:${n}`), fetched: ALL });
	try {
		const answer = run(where, ["check"]);
		assert.notEqual(answer.status, 0, "loaded by luck is not the state a session should rely on");
		assert.match(answer.stdout, /^undeclared\s+npm:pi-lens 1\.2\.3/m, answer.stdout);
		assert.match(answer.stdout, /no declaration/, answer.stdout);
		assert.match(answer.stdout, /code-intelligence tools/, "the capability at risk is named");
	} finally {
		rmSync(where.home, { recursive: true, force: true });
	}
});

test("install brings a missing package up through pi, once, and then has nothing left to do", () => {
	const where = machine({ declared: ALL.slice(1).map((n) => `npm:${n}`), fetched: ALL.slice(1) });
	try {
		const answer = run(where, ["install"]);
		assert.equal(answer.status, 0, answer.stdout + answer.stderr);
		assert.match(answer.stdout, /^installed npm:pi-lens 9\.9\.9 .*/m, answer.stdout);
		assert.match(readFileSync(where.calls, "utf8"), /^install npm:pi-lens$/m, "the step asked pi to declare it, nothing more");

		const again = run(where, ["install"]);
		assert.equal(again.status, 0, again.stdout + again.stderr);
		assert.match(again.stdout, /^installed npm:pi-lens 9\.9\.9/m, again.stdout);
		assert.equal(readFileSync(where.calls, "utf8").split("\n").filter(Boolean).length, 1, "a second install runs pi once in total, not twice");
		assert.equal(packagesOf(where).filter((p) => p === "npm:pi-lens").length, 1, "and does not double-declare it");

		assert.equal(run(where, ["check"]).status, 0, "the drift report goes quiet after the install");
	} finally {
		rmSync(where.home, { recursive: true, force: true });
	}
});

test("a package this repository does not assume is named as an extra and costs nothing, unless it is not a pi extension at all", () => {
	const where = machine({ declared: ALL.map((n) => `npm:${n}`), fetched: ALL });
	try {
		// A pi extension somebody put in the npm directory by hand: pi loads what it declares, so this one is
		// loaded by nothing and reconciled by nothing.
		mkdirSync(join(where.npm, "@someone"), { recursive: true });
		mkdirSync(join(where.npm, "@someone/else"), { recursive: true });
		writeFileSync(join(where.npm, "@someone/else/package.json"), JSON.stringify({ name: "@someone/else", version: "1.0.0", pi: { extensions: ["./i.js"] } }) + "\n");
		// Not a pi extension: another program's runtime. The step has no opinion about it.
		mkdirSync(join(where.npm, "some-runtime"), { recursive: true });
		writeFileSync(join(where.npm, "some-runtime/package.json"), JSON.stringify({ name: "some-runtime", version: "2.0.0" }) + "\n");

		const answer = run(where, ["check"]);
		assert.equal(answer.status, 0, `an extra is not this repository's drift: ${answer.stdout}${answer.stderr}`);
		assert.match(answer.stdout, /^extra\s+npm:@someone\/else 1\.0\.0/m, answer.stdout);
		assert.match(answer.stdout, /nothing declares, loads, or updates/, answer.stdout);
		assert.match(answer.stdout, /pi install npm:@someone\/else/, "the way to declare it is in the line");
		assert.ok(!answer.stdout.includes("some-runtime"), "a runtime that is not a pi extension is not named at all");
	} finally {
		rmSync(where.home, { recursive: true, force: true });
	}
});

test("a machine with no pi CLI is told what cannot be brought up, and nothing is touched", () => {
	const where = machine({ declared: ALL.slice(1).map((n) => `npm:${n}`), fetched: ALL.slice(1), withPi: false });
	try {
		const before = readFileSync(where.settings, "utf8");
		const answer = run(where, ["install"]);
		assert.notEqual(answer.status, 0, "without the CLI this step cannot do its job and says so");
		assert.match(answer.stdout, /^missing\s+the pi CLI itself/m, answer.stdout);
		assert.equal(readFileSync(where.settings, "utf8"), before, "no settings were edited behind a missing CLI");
	} finally {
		rmSync(where.home, { recursive: true, force: true });
	}
});

test("a settings file that does not parse stops the step rather than guessing", () => {
	const where = machine({ parseable: false });
	try {
		const answer = run(where, ["check"]);
		assert.notEqual(answer.status, 0, answer.stdout + answer.stderr);
		assert.match(answer.stdout, /^unreadable /m, answer.stdout);
		assert.equal(readFileSync(where.settings, "utf8"), "{ not json\n", "a file pi itself cannot read is the reader's to fix");
	} finally {
		rmSync(where.home, { recursive: true, force: true });
	}
});
