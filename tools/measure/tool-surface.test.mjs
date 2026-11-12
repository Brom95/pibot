/**
 * Holds `tool-surface.mjs`: the three origins, the prefix rule, and the claim that the lists describe the tools
 * this machine actually runs with rather than the tools somebody remembered when the file was written.
 *
 * The test worth having is the one that cannot be satisfied by editing this file. So the list of pibot's own tools
 * is not compared with a list written here - it is read out of the extension sources in
 * `../agent-extensions/`, the way a session meets them: an extension that registers a tool nobody declared shows up
 * as a failure naming the tool and the file, which is the moment the share a report quotes would otherwise have
 * started meaning something else. Two names arrived exactly that way on 2026-11-12, the morning the tally was first
 * run over a live window: `ripcwire_state` and `ripcwire_update` were answered by a bucket called `unclaimed`.
 *   node --test tools/measure/tool-surface.test.mjs
 */

import test from "node:test";
import assert from "node:assert/strict";
import { readdirSync, readFileSync, existsSync } from "node:fs";
import { join } from "node:path";
import { fileURLToPath } from "node:url";

import { PIBOT_OWN, INSTALLER, PI_OWN, classifyTool, ORIGINS } from "./tool-surface.mjs";

const HERE = fileURLToPath(new URL(".", import.meta.url));
const EXTENSIONS = join(HERE, "..", "agent-extensions");

test("an offered name is placed by where it comes from, and an unknown one is named rather than absorbed", () => {
	// pibot's own: written in this repository, so their absence is this repository's fault and a number here can be
	// laid on a commit.
	assert.equal(classifyTool("repo_read"), "pibot's own");
	assert.equal(classifyTool("openspec_query"), "pibot's own");
	assert.equal(classifyTool("ask_user_question"), "pibot's own");
	// what the installer brings: ours to install and to keep working, not ours to write.
	assert.equal(classifyTool("symbol_search"), "what the installer brings");
	assert.equal(classifyTool("vcc_recall"), "what the installer brings");
	assert.equal(classifyTool("web_fetch"), "what the installer brings");
	// the harness's own.
	assert.equal(classifyTool("bash"), "pi's own");
	assert.equal(classifyTool("read"), "pi's own");
	assert.equal(classifyTool("edit"), "pi's own");
	// and the remainder a report must be able to point at.
	assert.equal(classifyTool("some_tool_a_fortnight_from_now"), "unclaimed");
	assert.equal(classifyTool(""), "unclaimed", "an empty name is not a tool, and a silent fallback would hide it");
	assert.ok(ORIGINS.includes("unclaimed"), "the remainder is a bucket of its own, not a rounding error");
});

test("a tool that reaches a session by a server's prefix is placed by the prefix", () => {
	// ripwire arrives as an MCP server, so its tools share a prefix instead of each being named. Naming every one
	// by hand would be a list that drifts the day ripwire adds a verb, which is the drift this whole file exists
	// to make visible.
	assert.equal(classifyTool("mcp__ripwire__batch"), "what the installer brings");
	assert.equal(classifyTool("mcp__ripwire__quality_delta"), "what the installer brings");
	assert.notEqual(classifyTool("mcp__other__thing"), "what the installer brings", "the prefix is ripwire's, not any server's");
});

test("the three lists do not overlap, because a tool cannot come from two places", () => {
	const lists = [["pi's own", PI_OWN], ["pibot's own", PIBOT_OWN], ["what the installer brings", INSTALLER]];
	for (let a = 0; a < lists.length; a++) {
		for (let b = a + 1; b < lists.length; b++) {
			const [, first] = lists[a];
			const [, second] = lists[b];
			const shared = [...first].filter((name) => second.has(name));
			assert.deepEqual(shared, [], `${lists[a][0]} and ${lists[b][0]} both claim ${shared.join(", ")} - one tool, two origins, and every share in the report becomes a matter of opinion`);
		}
	}
});

test("every tool the extensions in this repository register is declared as pibot's own", () => {
	// Read from the sources a session actually loads, not from a list maintained beside this test: the day an
	// extension registers a tool and nobody says where it came from, the installed surface's share in the report
	// is a share of something else, and the only way to see that is to ask the sources.
	assert.ok(existsSync(EXTENSIONS), `no extension directory at ${EXTENSIONS} - and a test that quietly passes on an absent tree is worse than one that fails`);
	const registered = new Map();
	for (const file of readdirSync(EXTENSIONS)) {
		if (!file.endsWith(".ts") || file.includes("test")) continue;
		const source = readFileSync(join(EXTENSIONS, file), "utf8");
		for (const found of source.matchAll(/\n\s*name:\s*"([a-zA-Z_][a-zA-Z0-9_]*)"/g)) {
			if (!registered.has(found[1])) registered.set(found[1], file);
		}
	}
	assert.ok(registered.size >= 5, `only ${registered.size} tool name(s) read out of ${EXTENSIONS} - the pattern stopped matching the sources, and a vacuous pass here would be a lie`);
	const undeclared = [...registered.entries()].filter(([name]) => !PIBOT_OWN.has(name));
	assert.deepEqual(
		undeclared.map(([name, file]) => `${name} (${file})`),
		[],
		"pibot registers a tool nobody declared: add it to PIBOT_OWN in tool-surface.mjs, or the share the report quotes is not the share of pibot's work",
	);
});
