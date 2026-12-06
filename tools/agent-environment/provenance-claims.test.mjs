// Row 2.1 of the-machine-rules-come-from-the-extension, held where the installer lives: agent-env.sh installs no copy
// of the machine's rules, so it claims no provenance for one. The surface map - a tool of the workbench unit - reads
// the records; this test reads the installer that writes them, so it stands beside the installer it guards.
//
//   bun test tools/agent-environment/provenance-claims.test.mjs

import test from "node:test";
import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync, chmodSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";

const HERE = import.meta.dirname;
const REPO = join(HERE, "..", "..");
const ENV_SH = join(HERE, "agent-env.sh");

test("agent-env.sh claims no provenance for a file it no longer installs", () => {
	const home = mkdtempSync(join(tmpdir(), "provenance-env-"));
	const dir = join(home, "agent");
	mkdirSync(dir, { recursive: true });
	writeFileSync(join(dir, "settings.json"), "{}\n");
	// The same stubs installer.test.mjs keeps: a pi that declares nothing, a Go toolchain that builds nothing, and a
	// language server this fixture machine already built off every path. Without them the run reaches the real pi and
	// the real module cache to answer a question about one line of a record.
	const bin = join(home, "bin");
	mkdirSync(bin, { recursive: true });
	for (const name of ["pi", "go"]) {
		writeFileSync(join(bin, name), "#!/bin/sh\nexit 0\n");
		mkdirSync(join(home, "go/bin"), { recursive: true });
		writeFileSync(join(home, "go/bin/gopls"), "#!/bin/sh\necho 'gopls version: fixture machine'\n");
		chmodSync(join(home, "go/bin/gopls"), 0o755);
		chmodSync(join(bin, name), 0o755);
	}
	const res = spawnSync("bash", [ENV_SH, "install", "--agent-dir", dir, "--repo-dir", REPO], {
		encoding: "utf8",
		env: { ...process.env, HOME: home, PI_CODING_AGENT_DIR: dir, PATH: `${bin}:/usr/bin:/bin` },
	});
	try {
		assert.doesNotMatch(res.stdout + res.stderr, /AGENTS\.md/, `a run of this layer named a rules copy: ${res.stdout}${res.stderr}`);
		let record = "";
		try { record = readFileSync(join(dir, ".installed-record"), "utf8"); } catch { record = ""; }
		const aimed = record.split("\n").filter((l) => l.split("\t")[0].endsWith("/AGENTS.md"));
		assert.equal(aimed.length, 0, `the record names a rules copy this layer does not write:\n${record}`);
		assert.equal(res.status, 0, `a fixture machine that cannot build gopls is reported, not a crash: ${res.stderr}`);
	} finally {
		rmSync(home, { recursive: true, force: true });
	}
});
