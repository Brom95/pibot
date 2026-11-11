// Holds tools/agent-environment/lens-config.sh: the settings a machine's own binaries imply for a third-party
// extension pibot does not own, and the boundaries of what that generator may touch. Scratch HOME, scratch PATH,
// scratch config - nothing here reads or writes this machine's real ~/.pi-lens.
//
//   node --test tools/agent-environment/lens-config.test.mjs

import test from "node:test";
import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { mkdtempSync, readFileSync, writeFileSync, existsSync, rmSync, mkdirSync, chmodSync } from "node:fs";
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

function fixture() {
	const home = mkdtempSync(join(tmpdir(), "pibot-lens-config-"));
	const bin = join(home, "bin");
	mkdirSync(bin, { recursive: true });
	const config = join(home, ".pi-lens", "config.json");
	return { home, bin, config };
}

function run(where, args = []) {
	return spawnSync("bash", [GEN, ...args, "--config", where.config], {
		encoding: "utf8",
		env: { ...process.env, HOME: where.home, PATH: `${where.bin}:/usr/bin:/bin` },
	});
}

const read = (where) => JSON.parse(readFileSync(where.config, "utf8"));

function fake(where, name) {
	const file = join(where.bin, name);
	writeFileSync(file, "#!/bin/sh\nexit 0\n");
	chmodSync(file, 0o755);
	return file;
}

test("the runners this machine has no binary for are off, and the ones it has are not touched", () => {
	const where = fixture();
	try {
		fake(where, "oxlint");
		const first = run(where, ["install"]);
		assert.equal(first.status, 0, first.stderr + first.stdout);
		assert.match(first.stdout, /^installed /, `the first run writes the file: ${first.stdout}`);

		const doc = read(where);
		assert.ok(doc.dispatch.disabledRunners.includes("eslint"), "eslint has no binary here, so it belongs off");
		assert.ok(!doc.dispatch.disabledRunners.includes("oxlint"), "a binary in the machine's path is not disabled");
		assert.ok(doc.lsp.disabledServers.includes("bash"), "bash-language-server is absent here");
		assert.ok(doc["$schema"], "the file keeps the schema key a reader's editor looks for");
		for (const id of doc.dispatch.disabledRunners) {
			assert.ok(KNOWN_RUNNERS.has(id), `${id} is not an id the installed pi-lens accepts - it would be dropped`);
		}
	} finally {
		rmSync(where.home, { recursive: true, force: true });
	}
});

test("a second run writes the same bytes, and a check of the same machine exits 0", () => {
	const where = fixture();
	try {
		run(where, ["install"]);
		const bytes = readFileSync(where.config, "utf8");
		const again = run(where, ["install"]);
		assert.match(again.stdout, /^installed /, again.stdout);
		assert.equal(readFileSync(where.config, "utf8"), bytes, "a machine that already agrees is not rewritten");

		const checked = run(where, ["check"]);
		assert.equal(checked.status, 0, checked.stdout + checked.stderr);
		assert.match(checked.stdout, /^installed /, checked.stdout);
	} finally {
		rmSync(where.home, { recursive: true, force: true });
	}
});

test("a binary that appears on the machine takes its runner back off the list", () => {
	const where = fixture();
	try {
		run(where, ["install"]);
		assert.ok(read(where).dispatch.disabledRunners.includes("hadolint"), "no binary, so off");

		fake(where, "hadolint");
		const checked = run(where, ["check"]);
		assert.notEqual(checked.status, 0, "a machine that changed underneath the file is a drift");
		assert.match(checked.stdout, /^differs /, checked.stdout);

		const installed = run(where, ["install"]);
		assert.equal(installed.status, 0, installed.stdout + installed.stderr);
		assert.ok(!read(where).dispatch.disabledRunners.includes("hadolint"), "the reader installed a linter; it runs again");
	} finally {
		rmSync(where.home, { recursive: true, force: true });
	}
});

test("a key of the reader's own survives, because the generator owns two keys and no more", () => {
	const where = fixture();
	try {
		run(where, ["install"]);
		const doc = read(where);
		doc.ui = { compactToolLine: true };
		doc.dispatch.disabledRunners.push("a-runner-the-reader-turned-off-by-hand");
		doc.dispatch.someFutureKey = { enabled: false };
		writeFileSync(where.config, JSON.stringify(doc, null, 2) + "\n");

		const rerun = run(where, ["install"]);
		assert.equal(rerun.status, 0, rerun.stdout + rerun.stderr);
		const after = read(where);
		assert.deepEqual(after.ui, { compactToolLine: true }, "a top-level key of the reader's is written back");
		assert.deepEqual(after.dispatch.someFutureKey, { enabled: false }, "a subkey of a key the generator owns is too");
		assert.ok(!after.dispatch.disabledRunners.includes("a-runner-the-reader-turned-off-by-hand"),
			"the list itself is the machine's answer, written back whole: a runner the machine has is left on, and the way to turn one off is the project's own .pi-lens.json");
	} finally {
		rmSync(where.home, { recursive: true, force: true });
	}
});

test("a settings file this generator did not write is named, not rewritten", () => {
	const where = fixture();
	try {
		mkdirSync(join(where.home, ".pi-lens"), { recursive: true });
		writeFileSync(where.config, JSON.stringify({ ui: { compactWidget: true } }, null, 2) + "\n");

		const refused = run(where, ["install"]);
		assert.notEqual(refused.status, 0, "the generator does not quietly win an argument with the reader's file");
		assert.match(refused.stdout, /^unowned /, refused.stdout);
		assert.deepEqual(read(where), { ui: { compactWidget: true } }, "the reader's file is exactly as it was");

		const forced = run(where, ["install", "--force"]);
		assert.equal(forced.status, 0, forced.stdout + forced.stderr);
		assert.ok(read(where).dispatch, "--force is the word that says the file was his to give");
		assert.ok(!("ui" in read(where)) || read(where).ui === undefined, "replacing is not merging: the file is generated now");
	} finally {
		rmSync(where.home, { recursive: true, force: true });
	}
});

test("a file that does not parse is unreadable, and nothing overwrites it either", () => {
	const where = fixture();
	try {
		mkdirSync(join(where.home, ".pi-lens"), { recursive: true });
		writeFileSync(where.config, "{ not json at all\n");
		const answer = run(where, ["install"]);
		assert.notEqual(answer.status, 0, answer.stdout + answer.stderr);
		assert.match(answer.stdout, /^unreadable /, answer.stdout);
		assert.equal(readFileSync(where.config, "utf8"), "{ not json at all\n", "a file pi-lens cannot read is still the reader's to fix");
		assert.ok(!existsSync(join(where.home, ".pi-lens", "config.json.bak")), "the generator keeps no copy of what it did not write");
	} finally {
		rmSync(where.home, { recursive: true, force: true });
	}
});
