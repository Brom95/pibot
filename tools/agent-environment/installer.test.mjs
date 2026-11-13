// Holds tools/agent-environment/agent-env.sh: what it brings up in a machine, what it refuses to touch, and
// what the two verbs answer for the same machine. Every run here is a fixture machine - a HOME of its own with
// a program it built and an agent directory of its own - so nothing in this file reads or writes this machine's
// real ~/.pi/agent or ~/.pi-lens.
//
//   node --test tools/agent-environment/installer.test.mjs

import test from "node:test";
import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { mkdtempSync, readFileSync, writeFileSync, existsSync, statSync, rmSync, mkdirSync, chmodSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";

const HERE = import.meta.dirname;
const ENV_SH = join(HERE, "agent-env.sh");
const CHECK_SH = join(HERE, "check.sh");
const REPO = join(HERE, "..", "..");
const SOURCE = join(REPO, "tools/agent-rules/AGENTS.md");

function machine() {
	const home = mkdtempSync(join(tmpdir(), "pibot-agent-env-"));
	const dir = join(home, "agent");
	mkdirSync(dir, { recursive: true });
	// A program this fixture machine built by hand, off every path - the state a fresh clone's reader is in.
	const built = join(home, "go/bin");
	mkdirSync(built, { recursive: true });
	const program = join(built, "gopls");
	writeFileSync(program, "#!/bin/sh\necho 'gopls version: fixture machine'\n");
	chmodSync(program, 0o755);

	// The rest of the fixture machine is the one install.sh leaves behind: pi on the path, and a pi that has
	// already declared the packages a session of this repository is built on. Without them the environment
	// layer's own pi-package step would report a machine that is not the one under test.
	const bin = join(home, "bin");
	mkdirSync(bin, { recursive: true });
	writeFileSync(join(bin, "pi"), "#!/bin/sh\nexit 0\n");
	chmodSync(join(bin, "pi"), 0o755);
	// A Go toolchain that does the build part's contract and nothing more. Without it, a fixture that removes the
	// hand-built language server makes the layer reach for the real one on this machine and download 377 MB of
	// modules to answer a question about one line of a report - which is what this suite did on 2026-11-12 morning,
	// at 40 seconds a test, before the stub was here. `FIXTURE_GO_FAILS` is the machine that cannot build.
	writeFileSync(
		join(bin, "go"),
		[
			"#!/bin/sh",
			"if [ \"$1\" = \"env\" ]; then echo \"$HOME/go\"; exit 0; fi",
			"if [ \"$1\" = \"install\" ]; then",
			"  if [ -n \"$FIXTURE_GO_FAILS\" ]; then echo \"go: $2: module lookup disabled (fixture)\" >&2; exit 1; fi",
			"  name=$(printf '%s' \"${2%%@*}\" | sed 's|.*/||')",
			"  dir=\"${GOBIN:-$HOME/go/bin}\"; mkdir -p \"$dir\"",
			"  printf '#!/bin/sh\\necho \"%s (fixture toolchain)\"\\n' \"$2\" > \"$dir/$name\"; chmod 755 \"$dir/$name\"",
			"  exit 0",
			"fi",
			"exit 0",
			"",
		].join("\n"),
	);
	chmodSync(join(bin, "go"), 0o755);
	writeFileSync(join(dir, "settings.json"), JSON.stringify({ packages: ASSUMED.map((n) => `npm:${n}`) }, null, 2) + "\n");
	for (const name of ASSUMED) {
		const at = join(dir, "npm/node_modules", name);
		mkdirSync(at, { recursive: true });
		writeFileSync(join(at, "package.json"), JSON.stringify({ name, version: "1.0.0", pi: { extensions: ["./i.js"] } }) + "\n");
	}
	return { home, dir };
}

const ASSUMED = ["pi-lens", "@sting8k/pi-vcc", "pi-unsloth-webtools"];

function run(script, where, args, extraEnv = {}) {
	return spawnSync("bash", [script, ...args, "--agent-dir", where.dir, "--repo-dir", REPO], {
		encoding: "utf8",
		env: {
			...process.env,
			HOME: where.home,
			PI_CODING_AGENT_DIR: where.dir,
			// Everything Go would otherwise inherit from the machine this test runs on: a fixture that reports what
			// it built must not be told by the host's cache where its modules live.
			GOPATH: undefined,
			GOCACHE: undefined,
			GOMODCACHE: undefined,
			GOBIN: undefined,
			GOFLAGS: undefined,
			PATH: `${where.home}/bin:/usr/bin:/bin`,
			...extraEnv,
		},
	});
}

const install = (where, extra = [], extraEnv = {}) => run(ENV_SH, where, ["install", ...extra], extraEnv);
const check = (where, extra = []) => run(ENV_SH, where, ["check", ...extra]);
const rulesAt = (where) => join(where.dir, "AGENTS.md");
const goplsAt = (where) => join(where.home, ".local/bin/gopls");
const SOURCE_BYTES = readFileSync(SOURCE, "utf8");

test("install writes what the repository declares, and a second run writes nothing", () => {
	const where = machine();
	try {
		const first = install(where);
		assert.equal(first.status, 0, first.stderr + first.stdout);
		assert.match(first.stdout, /missing .*AGENTS\.md\s+<- tools\/agent-rules\/AGENTS\.md/, `the first run says what it brought up: ${first.stdout}`);
		assert.match(first.stdout, /^installed .*\.local\/bin\/gopls\s+<- /m, `the program off the path is put where a session resolves it: ${first.stdout}`);
		assert.equal(readFileSync(rulesAt(where), "utf8"), SOURCE_BYTES, "the installed copy is the repository's byte for byte");
		assert.equal(readFileSync(goplsAt(where), "utf8"), readFileSync(join(where.home, "go/bin/gopls"), "utf8"), "the same program, resolvable");

		const before = statSync(rulesAt(where)).mtimeMs;
		const second = install(where);
		assert.equal(second.status, 0, second.stderr + second.stdout);
		assert.match(second.stdout, /^installed .*AGENTS\.md/m, `a machine that already has it is told so: ${second.stdout}`);
		assert.equal(statSync(rulesAt(where)).mtimeMs, before, "nothing was rewritten for a file that already matches");
		assert.equal(check(where).status, 0);
		assert.match(check(where).stdout, /installed/);
	} finally {
		rmSync(where.home, { recursive: true, force: true });
	}
});

test("a hand-edited copy is differs, and install brings the declared bytes back", () => {
	const where = machine();
	try {
		install(where);
		writeFileSync(rulesAt(where), `${readFileSync(rulesAt(where), "utf8")}\n## A rule somebody wrote on this machine\n`);

		const report = check(where);
		assert.match(report.stdout, /differs .*AGENTS\.md/, `the drift is named: ${report.stdout}`);
		assert.notEqual(report.status, 0, `a check that sees drift does not exit 0: ${report.stdout}${report.stderr}`);

		const fixed = install(where);
		assert.equal(fixed.status, 0, fixed.stderr + fixed.stdout);
		assert.match(fixed.stdout, /^differs /m, `install says what it replaced: ${fixed.stdout}`);
		assert.equal(readFileSync(rulesAt(where), "utf8"), SOURCE_BYTES);
		assert.equal(check(where).status, 0, "after the install the drift report goes quiet");
	} finally {
		rmSync(where.home, { recursive: true, force: true });
	}
});

test("a file the repository never wrote is unowned, and nothing overwrites it without the word", () => {
	const where = machine();
	try {
		writeFileSync(rulesAt(where), "# Somebody else's rules\n\nThis file was written here by hand, on one machine.\n");

		const report = check(where);
		assert.match(report.stdout, /unowned .*AGENTS\.md/, `a stranger is named as one: ${report.stdout}`);
		assert.notEqual(report.status, 0);

		const refused = install(where);
		assert.notEqual(refused.status, 0, "install does not quietly win an argument with a file it did not write");
		assert.match(refused.stdout, /unowned/, refused.stdout);
		assert.match(readFileSync(rulesAt(where), "utf8"), /Somebody else's rules/, "the stranger is still there");

		const forced = install(where, ["--force"]);
		assert.equal(forced.status, 0, forced.stderr + forced.stdout);
		assert.match(readFileSync(rulesAt(where), "utf8"), /pibot:tools\/agent-environment/, "--force is the word that says the file was his to give");
	} finally {
		rmSync(where.home, { recursive: true, force: true });
	}
});

// The two answers a machine without a locally built language server can get, and the row of
// `the-tool-surface-pays-for-itself` (9.1) that made them exist: the part used to be a `link`, so a machine that
// had never built gopls by hand could never satisfy it, and the rehearsal of 2026-11-11 stopped at
// `missing .local/bin/gopls ... nothing was built by this machine to link`. A part that names a version is now
// produced from that version, and the machine that cannot produce it is told which capability stops working.
test("a machine with nothing to link is built the version the repository pins", () => {
	const where = machine();
	rmSync(join(where.home, "go/bin/gopls"));
	try {
		const first = install(where);
		assert.equal(first.status, 0, first.stderr + first.stdout);
		assert.match(
			first.stdout,
			/^installed .*\.local\/bin\/gopls\s+<- golang\.org\/x\/tools\/gopls@v0\.24\.0/m,
			`the pin is what was built: ${first.stdout}`,
		);
		assert.match(readFileSync(goplsAt(where), "utf8"), /fixture toolchain/, "the program a session resolves is the one the installer produced");
		assert.equal(check(where).status, 0, "and the machine now matches what the repository declares");
	} finally {
		rmSync(where.home, { recursive: true, force: true });
	}
});

test("a machine that can neither link nor build is told which capability stops working, and exits non-zero", () => {
	const where = machine();
	rmSync(join(where.home, "go/bin/gopls"));
	try {
		const first = install(where, [], { FIXTURE_GO_FAILS: "1" });
		assert.notEqual(first.status, 0, "a part that cannot be produced is not reported as a success");
		assert.match(first.stdout, /unreachable .*gopls/, `the program it could not produce is named: ${first.stdout}`);
		assert.match(first.stdout, /language server/, "the consequence is named in the same line, not left to a reader who has to guess");
		assert.match(first.stdout, /go install golang\.org\/x\/tools\/gopls@v0\.24\.0/, "and so is the one command a person could run by hand");
		assert.ok(!existsSync(goplsAt(where)), "nothing is written where nothing could be built");

		const report = check(where);
		assert.notEqual(report.status, 0, "a check of the same machine agrees that something is missing, not merely absent");
	} finally {
		rmSync(where.home, { recursive: true, force: true });
	}
});

test("check.sh is the same code with the check verb written down", () => {
	const where = machine();
	try {
		install(where);
		writeFileSync(rulesAt(where), "not ours\n");
		const viaWrapper = run(CHECK_SH, where, []);
		assert.match(viaWrapper.stdout, /unowned/, `the wrapper answered: ${viaWrapper.stdout}${viaWrapper.stderr}`);
		assert.notEqual(viaWrapper.status, 0);
		assert.equal(viaWrapper.stdout, check(where).stdout, "the two doors answer identically, because they are one code path");
	} finally {
		rmSync(where.home, { recursive: true, force: true });
	}
});

// The agent directory is not ours alone: `pibot.json` in it is the file `internal/config/config.go` reads the
// Telegram token and the reader's user id out of. This is not a hypothetical - one step of this layer was first
// written to exactly that path, and the ownership rule ("unowned, somebody else wrote this file") is the only
// reason the token survived the evening of 2026-11-12. A safety rule that held once because of a check is not yet
// a rule: this test holds the check in place, so a future declared part cannot put a secret's path in its reach.
test("installing the declared parts never touches the path the daemon reads its own configuration from", () => {
	const where = machine();
	const configPath = join(where.dir, "pibot.json");
	const secrets = '{\n  "telegramBotToken": "a token that is not this test to touch",\n  "telegramAllowedUserId": 1\n}\n';
	writeFileSync(configPath, secrets);
	try {
		const ran = install(where);
		assert.equal(ran.status, 0, ran.stderr + ran.stdout);
		assert.equal(readFileSync(configPath, "utf8"), secrets, "the daemon's own configuration is not this step's to write, whatever the step is named");
		assert.doesNotMatch(ran.stdout, /pibot\.json/, "and the report does not speak of that path at all: " + ran.stdout);
		for (const part of [rulesAt(where), goplsAt(where)]) {
			assert.notEqual(part, configPath, `a declared part may not be aimed at the configuration file: ${part}`);
		}
	} finally {
		rmSync(where.home, { recursive: true, force: true });
	}
});
