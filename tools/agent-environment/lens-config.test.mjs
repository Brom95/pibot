// Holds tools/agent-environment/lens-config.sh: the settings a machine's own failures imply for a third-party
// extension pibot does not own, and the boundaries of what that generator may touch. Scratch HOME, a scratch
// log of the tool's own words, scratch config - nothing here reads or writes this machine's real ~/.pi-lens.
//
//   node --test tools/agent-environment/lens-config.test.mjs

import test from "node:test";
import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { mkdtempSync, readFileSync, writeFileSync, rmSync, mkdirSync, chmodSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";

const HERE = import.meta.dirname;
const GEN = join(HERE, "lens-config.sh");

// The ids the installed pi-lens accepted, measured on pi-lens 4.4.11 on 2026-11-11: each survived a probe of
// `dispatch.disabledRunners` without being itemised `config-ignored` (PILENS_CFG_0005) in the tool's ledger, or
// answered `disabled-by-config` through effective_config. A generator that emits an id outside this set writes a
// line pi-lens drops, and the cost of that line is paid on every project the machine opens.
//
// Measured NOT accepted, and so never to be added here: ruff, ruff-lint, deno, prettier, shellcheck, fallow,
// pyright - each was itemised as dropped.
const KNOWN_RUNNERS = new Set([
	"eslint", "oxlint", "biome", "biome-check-json", "basedpyright", "mypy",
	"markdownlint", "yamllint", "hadolint", "golangci-lint", "rust-clippy", "rubocop",
	"zizmor", "gitleaks", "govulncheck", "trivy-config", "jscpd", "knip", "madge",
]);

const now = () => new Date().toISOString();
const daysAgo = (n) => new Date(Date.now() - n * 86400000).toISOString();

// A line in the tool's own words, shaped as pi-lens writes it: that is the only witness this generator trusts.
const failure = (runner, at = now()) =>
	`${JSON.stringify({ ts: at, level: "error", subsystem: "dispatch", message: `Runner ${runner} failed: Error: Runner ${runner} timed out after 30000ms`, metadata: { filePath: "/somewhere/file.md" } })}\n`;

function machine({ log, withDeno = false } = {}) {
	const home = mkdtempSync(join(tmpdir(), "pibot-lens-config-"));
	const bin = join(home, "bin");
	const lensHome = join(home, ".pi-lens");
	const logs = join(lensHome, "logs");
	mkdirSync(logs, { recursive: true });
	const config = join(lensHome, "config.json");
	if (log !== null) writeFileSync(join(lensHome, "extension.log"), log ?? "");
	if (withDeno) {
		mkdirSync(bin, { recursive: true });
		const file = join(bin, "deno");
		writeFileSync(file, "#!/bin/sh\nexit 0\n");
		chmodSync(file, 0o755);
	}
	return { home, bin, lensHome, config };
}

function run(where, args = [], env = {}) {
	return spawnSync("bash", [GEN, ...args, "--config", where.config], {
		encoding: "utf8",
		env: { ...process.env, ...env, HOME: where.home, PI_LENS_HOME: where.lensHome, PATH: `${where.bin}:/usr/bin:/bin` },
	});
}

const read = (where) => JSON.parse(readFileSync(where.config, "utf8"));

test("a runner the tool itself said it could not use is off, and one it did not name is left alone", () => {
	const where = machine({ log: failure("markdownlint") });
	try {
		const first = run(where, ["install"]);
		assert.equal(first.status, 0, first.stderr + first.stdout);
		assert.match(first.stdout, /^installed /, `the first run writes the file: ${first.stdout}`);
		assert.match(first.stdout, /off, because pi-lens itself said so: markdownlint/, `the reason is in the line: ${first.stdout}`);

		const doc = read(where);
		assert.deepEqual(doc.dispatch.disabledRunners, ["markdownlint"], "only the runner the log named");
		assert.ok(doc.lsp.disabledServers.includes("bash"), "bash-language-server is absent here, and a server only spawns");
		assert.ok(doc.lsp.disabledServers.includes("deno"), "neither language server exists on this fixture machine, and a server only spawns");
	} finally {
		rmSync(where.home, { recursive: true, force: true });
	}
});

test("a checker with no binary on the path but working another way is not turned off, because the tool never complained about it", () => {
	// The measurement behind this row: an earlier version asked the shell whether `biome` existed, answered no,
	// and a write of `const frozen = 1; frozen = 2;` passed without a word. With the checker left on, the same
	// write raised three blockers. The log names nothing about biome, so nothing here names biome either.
	const where = machine({ log: failure("markdownlint") });
	try {
		run(where, ["install"]);
		const doc = read(where);
		assert.ok(!doc.dispatch.disabledRunners.includes("biome"), "biome: no binary on the path, and the tool says it works");
		assert.ok(!doc.dispatch.disabledRunners.includes("biome-check-json"), "the same for the JSON check of that tool");
		for (const id of doc.dispatch.disabledRunners) {
			assert.ok(KNOWN_RUNNERS.has(id), `${id} is not an id the installed pi-lens accepts - it would be dropped`);
		}
	} finally {
		rmSync(where.home, { recursive: true, force: true });
	}
});

test("the setting lifts itself: a failure older than the window is not a reason any more", () => {
	const where = machine({ log: failure("eslint", daysAgo(30)) });
	try {
		const answer = run(where, ["install"]);
		assert.equal(answer.status, 0, answer.stdout + answer.stderr);
		assert.deepEqual(read(where).dispatch.disabledRunners, [], "thirty days ago the tool could not use eslint; today that says nothing");

		const fresh = run(where, ["install"]);
		assert.equal(fresh.status, 0, fresh.stdout + fresh.stderr);
		assert.match(fresh.stdout, /0 runner\(s\) the tool itself named as failed/, fresh.stdout);
	} finally {
		rmSync(where.home, { recursive: true, force: true });
	}
});

test("a runner the tool does not know is never emitted, even when the log names it as failing", () => {
	const where = machine({ log: failure("markdownlint") + failure("prettier") });
	try {
		const answer = run(where, ["install"]);
		assert.equal(answer.status, 0, answer.stdout + answer.stderr);
		assert.deepEqual(read(where).dispatch.disabledRunners, ["markdownlint"], `prettier was itemised config-ignored by the installed tool: ${JSON.stringify(read(where).dispatch)}`);
	} finally {
		rmSync(where.home, { recursive: true, force: true });
	}
});

test("no log at all turns nothing off, and a machine that agrees is not rewritten", () => {
	const where = machine({ log: null });
	try {
		const first = run(where, ["install"]);
		assert.equal(first.status, 0, first.stdout + first.stderr);
		assert.deepEqual(read(where).dispatch.disabledRunners, [], "a machine with no witness is a machine that keeps its checkers");

		const bytes = readFileSync(where.config, "utf8");
		const again = run(where, ["install"]);
		assert.match(again.stdout, /^installed /, again.stdout);
		assert.equal(readFileSync(where.config, "utf8"), bytes, "a machine that already agrees is not rewritten");

		assert.equal(run(where, ["check"]).status, 0, "and a check of it is quiet");
	} finally {
		rmSync(where.home, { recursive: true, force: true });
	}
});

test("the day the tool complains about something new, the check says differs and the install follows", () => {
	const where = machine({ log: "" });
	try {
		run(where, ["install"]);
		assert.deepEqual(read(where).dispatch.disabledRunners, []);

		writeFileSync(join(where.lensHome, "extension.log"), failure("hadolint"));
		const checked = run(where, ["check"]);
		assert.notEqual(checked.status, 0, "the machine changed underneath the file");
		assert.match(checked.stdout, /^differs /, checked.stdout);

		const fixed = run(where, ["install"]);
		assert.equal(fixed.status, 0, fixed.stdout + fixed.stderr);
		assert.deepEqual(read(where).dispatch.disabledRunners, ["hadolint"], "the reader installed no binary; the tool said it could not use it");
	} finally {
		rmSync(where.home, { recursive: true, force: true });
	}
});

test("a binary present on the machine keeps its language server on", () => {
	const where = machine({ log: "", withDeno: true });
	try {
		run(where, ["install"]);
		const doc = read(where);
		assert.ok(!doc.lsp.disabledServers.includes("deno"), "the process is here, so the server is left alone");
		assert.ok(doc.lsp.disabledServers.includes("bash"), "and the one whose process is absent is named");
	} finally {
		rmSync(where.home, { recursive: true, force: true });
	}
});

test("a key of the reader's own survives, because the generator owns two keys and no more", () => {
	const where = machine({ log: failure("markdownlint") });
	try {
		run(where, ["install"]);
		const doc = read(where);
		doc.ui = { compactToolLine: true };
		doc.dispatch.someFutureKey = { enabled: false };
		writeFileSync(where.config, `${JSON.stringify(doc, null, 2)}\n`);

		const rerun = run(where, ["install"]);
		assert.equal(rerun.status, 0, rerun.stdout + rerun.stderr);
		const after = read(where);
		assert.deepEqual(after.ui, { compactToolLine: true }, "a top-level key of the reader's is written back");
		assert.deepEqual(after.dispatch.someFutureKey, { enabled: false }, "a subkey of a key the generator owns is too");
	} finally {
		rmSync(where.home, { recursive: true, force: true });
	}
});

test("a settings file this generator did not write is named, not rewritten", () => {
	const where = machine({ log: null });
	try {
		writeFileSync(where.config, `${JSON.stringify({ ui: { compactWidget: true } }, null, 2)}\n`);

		const refused = run(where, ["install"]);
		assert.notEqual(refused.status, 0, "the generator does not quietly win an argument with the reader's file");
		assert.match(refused.stdout, /^unowned /, refused.stdout);
		assert.deepEqual(read(where), { ui: { compactWidget: true } }, "the reader's file is exactly as it was");

		const forced = run(where, ["install", "--force"]);
		assert.equal(forced.status, 0, forced.stdout + forced.stderr);
		assert.ok(read(where).dispatch, "--force is the word that says the file was his to give");
	} finally {
		rmSync(where.home, { recursive: true, force: true });
	}
});

test("a file that does not parse is unreadable, and nothing overwrites it either", () => {
	const where = machine({ log: null });
	try {
		writeFileSync(where.config, "{ not json at all\n");
		const answer = run(where, ["install"]);
		assert.notEqual(answer.status, 0, answer.stdout + answer.stderr);
		assert.match(answer.stdout, /^unreadable /, answer.stdout);
		assert.equal(readFileSync(where.config, "utf8"), "{ not json at all\n", "a file pi-lens cannot read is still the reader's to fix");
	} finally {
		rmSync(where.home, { recursive: true, force: true });
	}
});
