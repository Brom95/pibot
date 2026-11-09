// Holds the route an agent takes when it has not been given the index tools: pi's own discovery search.
// The ranker is imported from the installed pi bundle, not imitated - a guard that reimplements BM25
// would drift from pi and then defend a fiction. The competing documents come from the fixture file
// next to this test, captured from the live tool list, so every assertion is about relative order.
//   node --test tools/agent-extensions/

import test from "node:test";
import assert from "node:assert/strict";
import { existsSync, readFileSync, readdirSync, mkdtempSync } from "node:fs";
import { tmpdir } from "node:os";
import { dirname, join } from "node:path";
import { pathToFileURL } from "node:url";
import { buildTools, defaultDeps } from "./repo-index.ts";

const HERE = dirname(new URL(import.meta.url).pathname);
const RELEASES = "/home/brom/.pi/agent/install/releases";
const RANKER_PARTS = ["node_modules", "@earendil-works", "pi-coding-agent", "dist", "extensions", "tool-search", "tool.js"];

/** The newest installed pi release that ships the discovery ranker, or "" when none does. */
function piRankerPath() {
	if (!existsSync(RELEASES)) return "";
	const versions = readdirSync(RELEASES).filter((d) => /^\d+\.\d+\.\d+$/.test(d)).sort((a, b) => Number(a.split(".")[0]) - Number(b.split(".")[0]) || Number(a.split(".")[1]) - Number(b.split(".")[1]) || Number(a.split(".")[2]) - Number(b.split(".")[2]));
	for (let i = versions.length - 1; i >= 0; i--) {
		const p = join(RELEASES, versions[i], ...RANKER_PARTS);
		if (existsSync(p)) return p;
	}
	return "";
}

function indexToolDocuments() {
	const deps = Object.assign(defaultDeps(), { cacheDir: join(mkdtempSync(join(tmpdir(), "repo-index-discovery-")), "c") });
	const docs = [];
	for (const tool of buildTools(deps)) {
		if (tool.name !== "repo_read" && tool.name !== "repo_edit") continue;
		docs.push({ name: tool.name, description: tool.description, parameters: tool.parameters });
	}
	assert.equal(docs.length, 2, "the extension registers both index tools");
	return docs;
}

/** The fixture's plain tools, with the property names pi indexes beside the description. */
function plainToolDocuments() {
	const fixture = JSON.parse(readFileSync(join(HERE, "fixtures", "plain-file-tools.json"), "utf8"));
	const properties = {};
	for (const [name, tool] of Object.entries(fixture.tools)) {
		const props = {};
		for (const p of tool.property_names) props[p] = { description: "" };
		properties[name] = { name: name, description: tool.description, parameters: { type: "object", properties: props } };
	}
	return Object.values(properties);
}

// The six queries this repository measured on 2026-11-10 where an index tool lost or was missing, and
// two that were already right. The point of carrying the good ones is that the fix does not break them.
const QUERIES = [
	{ q: "rename a function and update every call site", must_win: true },
	{ q: "understand a large codebase orientation", must_win: true },
	{ q: "which file defines this type", must_win: true },
	{ q: "blast radius of a change", must_win: true },
	{ q: "cheaper than grep for code", must_win: true },
	{ q: "grep", must_win: true },
	{ q: "who calls this function", must_win: false },
	{ q: "edit one function body safely", must_win: false },
];
const PLAIN = ["read", "edit", "write", "bash"];

test("the discovery route finds the index tools for the words of a code task", async (t) => {
	const rankerPath = piRankerPath();
	if (rankerPath === "") return t.skip("no installed pi release ships the discovery ranker, so the real algorithm cannot be asked");
	const { Bm25Ranker, createToolSearchDocument } = await import(pathToFileURL(rankerPath).href);
	const documents = [...indexToolDocuments(), ...plainToolDocuments()].map((tool) => createToolSearchDocument(tool, undefined));
	const ranker = new Bm25Ranker();
	const rows = [];
	for (const entry of QUERIES) {
		const ranked = ranker.rank(entry.q, documents, 8).map((m) => m.name);
		const indexRank = ranked.findIndex((n) => n === "repo_read" || n === "repo_edit");
		const plainRanks = ranked.map((n, i) => (PLAIN.includes(n) ? i : -1)).filter((i) => i >= 0);
		const bestPlain = plainRanks.length ? Math.min(...plainRanks) : Number.POSITIVE_INFINITY;
		rows.push({ query: entry.q, order: ranked.join(" > ") || "(nothing)", index: indexRank < 0 ? "absent" : " #" + indexRank, plain: bestPlain === Number.POSITIVE_INFINITY ? "none" : "#" + bestPlain, ok: indexRank >= 0 && indexRank < bestPlain });
		if (entry.must_win) assert.ok(indexRank >= 0 && indexRank < bestPlain, "for " + JSON.stringify(entry.q) + " an index tool must rank ahead of the plain file tools, and the order was: " + ranked.join(" > "));
		else assert.equal(indexRank, 0, "a query the route already wins must stay won: " + ranked.join(" > "));
	}
	console.log("discovery order under test:\n" + rows.map((r) => (r.ok ? "ok   " : "LOSE ") + r.query + " -> " + r.order).join("\n"));
});
