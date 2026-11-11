// The copy the next pi session actually loads, checked in place: the same gate asserted against the source is
// asserted here against the installed entry point, activated through jiti exactly the way pi's own extension
// loader activates it (the trick tools/measure/agent-tool-cost.mjs already uses, reused rather than rewritten).
//
// Why this file exists: on 2026-11-11 a running session was given a repo_read whose language gate was already
// in the installed copy, and it did not refuse - a running pi holds the tools it started with, so the tools in
// a live session and the tools on disk are two facts, and only this file reads the second one.
//
//   node --test tools/agent-extensions/repo-index.installed.test.mjs

import test from "node:test";
import assert from "node:assert/strict";
import { mkdtempSync, mkdirSync, writeFileSync, rmSync, existsSync } from "node:fs";
import { tmpdir } from "node:os";
import { dirname, join } from "node:path";

import { declaredToolsOf } from "../measure/agent-tool-cost.mjs";
const AGENT_DIR = process.env.PI_CODING_AGENT_DIR || (process.env.HOME ? process.env.HOME + "/.pi/agent" : "");
const INSTALLED = AGENT_DIR ? join(AGENT_DIR, "extensions", "repo-index", "index.ts") : "";
const text = (ran) => ran.content.map((part) => part.text).join("");

/**
 * The installed copy, activated with a ripwire binary that cannot start: with the binary unreachable, the only
 * way a refusal can carry the gate's words is the gate, and the only way a root of readable files answers is a
 * spawn attempt that says so. That separates "the gate refused this root" from "the index is broken here",
 * which is the pair of facts a live answer would otherwise be read on a guess about.
 */
async function installedTools() {
	const home = mkdtempSync(join(tmpdir(), "repo-index-installed-"));
	// Read after the activation, and the activation of each test sees its own environment - the loader reads
	// the defaults when it builds the tool, so the assignment has to come first.
	process.env.PIBOT_RIPWIRE_BIN = join(home, "ripwire-does-not-exist");
	process.env.PIBOT_RIPWIRE_WARM = "0";
	const declared = await declaredToolsOf(INSTALLED);
	const tools = {};
	for (const one of declared) tools[one.name] = one;
	return { home, tools, cleanup: () => rmSync(home, { recursive: true, force: true }) };
}

function rootWith(home, name, files) {
	const dir = join(home, name);
	for (const one of files) {
		const at = join(dir, one);
		mkdirSync(dirname(at), { recursive: true });
		writeFileSync(at, "// fixture content\n");
	}
	return dir;
}

// Skipped on a machine where the extension is not installed; the installer test (tools/agent-extensions/
// installer.test.mjs) is the one that proves the copy arrives, so this file stays silent rather than failing
// a checkout that has not run install.sh yet.
const skip = existsSync(INSTALLED) ? false : `no installed copy at ${INSTALLED || "the agent directory"} - run install.sh first`;

test("the copy that is installed refuses a root of nothing ripwire parses, and says so as the gate words it", { skip }, async () => {
	const pair = await installedTools();
	try {
		const root = rootWith(pair.home, "haskell-installed", ["Main.hs", "Ast.hs"]);
		const body = text(await pair.tools.repo_read.execute("inst-1", { path: root, verb: "orientation", args: { task: "what is here" } }));
		assert.match(body, /^repo_read: REFUSED: this root holds no file ripwire parses/, body);
		assert.match(body, /\.hs x2/, body);
		assert.equal(body.includes("did not start"), false, `a refusal of the gate, not of a broken binary: ${body}`);
	} finally {
		pair.cleanup();
	}
});

test("the same installed copy lets a readable root through to the spawn it would make", { skip }, async () => {
	const pair = await installedTools();
	try {
		const root = rootWith(pair.home, "go-installed", ["main.go", "server_test.go"]);
		const body = text(await pair.tools.repo_read.execute("inst-2", { path: root, verb: "orientation", args: { task: "what is here" } }));
		assert.equal(body.includes("REFUSED: this root holds no file ripwire parses"), false, `a Go root is not gated: ${body}`);
		assert.match(body, /did not start|REFUSED|FAILED/, `the call reached the binary it was given: ${body}`);
	} finally {
		pair.cleanup();
	}
});
