// How the model reaches the index tools. pi's discovery search reads the metadata of the tools whose
// exposure it is willing to load - `dist/extensions/tool-search/tool.js` keeps `isSearchable` as the
// gate and builds its candidates from it - so a tool declared `direct` is never a candidate at all,
// however well its description is written. This file holds the two halves together: what this
// repository declares, and the rule of the pi actually installed here. If pi changes that rule, the
// second case goes red and says so, instead of the declaration quietly ceasing to mean anything.
//   node --test tools/agent-extensions/

import test from "node:test";
import assert from "node:assert/strict";
import { existsSync, readFileSync, readdirSync, mkdtempSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import activate, { buildTools, defaultDeps } from "./repo-index.ts";

const RELEASES = "/home/brom/.pi/agent/install/releases";
const RANKER_PARTS = ["node_modules", "@earendil-works", "pi-coding-agent", "dist", "extensions", "tool-search", "tool.js"];

/** The newest installed pi release that ships the discovery search, or "" when none does. */
function piSearchPath() {
	if (!existsSync(RELEASES)) return "";
	const versions = readdirSync(RELEASES)
		.filter((d) => /^\d+\.\d+\.\d+$/.test(d))
		.sort((a, b) => Number(a.split(".")[0]) - Number(b.split(".")[0]) || Number(a.split(".")[1]) - Number(b.split(".")[1]) || Number(a.split(".")[2]) - Number(b.split(".")[2]));
	for (let i = versions.length - 1; i >= 0; i--) {
		const p = join(RELEASES, versions[i], ...RANKER_PARTS);
		if (existsSync(p)) return p;
	}
	return "";
}

function scratchDeps(tag) {
	return Object.assign(defaultDeps(), { cacheDir: join(mkdtempSync(join(tmpdir(), "repo-index-exposure-" + tag + "-")), "c") });
}

test("the index tools are exposed to the discovery search, not to the first prompt", () => {
	const tools = buildTools(scratchDeps("declared"));
	assert.ok(tools.length >= 2, "the extension registers its tools, got " + tools.length);
	for (const tool of tools) {
		assert.equal(tool.exposure, "deferred", tool.name + ' must carry exposure "deferred", the exposure the discovery search loads; it carries ' + JSON.stringify(tool.exposure));
		assert.notEqual(tool.defaultActive, true, tool.name + " must not ask to be activated on registration, which is how a deferred tool would get back into every prompt");
	}
});

test("the discovery search of the installed pi still admits that exposure", () => {
	const searchPath = piSearchPath();
	if (searchPath === "") return; // no installed pi to be honest about; the declaration case above still runs
	const source = readFileSync(searchPath, "utf8");
	assert.match(source, /function isSearchable\(exposure\) \{\s*\n\s*return exposure === "codemode" \|\| exposure === "deferred";/, searchPath + ' no longer admits "deferred" to the search, so the declaration in repo-index.ts means nothing and the move has to be re-chosen, not re-tuned');
	assert.match(source, /tools\.getAllTools\(\)\.filter\(\(tool\) => isSearchable\(tool\.exposure\)/, searchPath + " no longer builds its candidates through isSearchable, so this guard asks about a route that does not exist");
});

test("registering the tools does not activate them", () => {
	const registered = [];
	const activated = [];
	const host = {
		registerTool: (tool) => registered.push(tool),
		setActiveTools: (names) => activated.push(names),
	};
	activate(host, Object.assign(scratchDeps("activate"), { repoRoot: async () => "" }));
	assert.ok(registered.length >= 2, "the extension registered " + registered.length + " tools, expected at least 2");
	assert.deepEqual(activated, [], "activating the tools on registration puts them back into every first prompt: " + JSON.stringify(activated));
	assert.ok(
		registered.every((tool) => tool.exposure === "deferred"),
		"every tool handed to pi carries the exposure the search reads",
	);
});
