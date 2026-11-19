// Row 4.1 of enforced-drafts-and-mechanical-tool-choice, and the requirement "A compaction leaves the way back in the
// session's own record". A compaction takes text out of what the next run reads; the door back is vcc_recall, whose own
// description says to use it before saying the context is gone. This test asks that one entry per compaction names the
// door, the arguments that make it travel, the session it reads, the work tree it reads from, and the instruments this
// repository ships for measuring its own sessions - so the next run does not have to rediscover any of it.
import test from "node:test";
import assert from "node:assert/strict";
import { mkdirSync, writeFileSync, mkdtempSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { makeDeps, default as activate } from "./workbench.ts";

function tree() {
	const root = mkdtempSync(join(tmpdir(), "work-tree-"));
	mkdirSync(join(root, "tools", "agent-measure"), { recursive: true });
	writeFileSync(join(root, "tools", "agent-measure", "prose-shape.mjs"), "// instrument\n");
	writeFileSync(join(root, "tools", "agent-measure", "session-scan.test.mjs"), "// instrument\n");
	return root;
}

function host(root) {
	const handlers = {};
	const entries = [];
	const logs = [];
	const pi = {
		registerTool: () => undefined,
		on: (name, handler) => { (handlers[name] = handlers[name] || []).push(handler); },
		getSettings: () => ({ codemode: { mode: "only" } }),
		getAllTools: () => [],
		getActiveTools: () => ["codemode"],
		appendEntry: (customType, data) => entries.push({ customType, data }),
	};
	activate(pi, makeDeps({ log: (m) => logs.push(String(m)), cwd: () => root }));
	return { pi, handlers, entries, logs, ctx: { cwd: root, sessionManager: { getSessionId: () => "01a1f3df-9e42-70ed-ade4-f326a3183785", getSessionFile: () => join(root, "session.jsonl") } } };
}

test("a compaction appends one entry naming the recall door, its arguments, the session, the work tree and the instruments", async () => {
	const root = tree();
	const f = host(root);
	assert(typeof f.ctx.cwd === "string", "the fixture lost its work tree");
	assert((f.handlers.session_compact || []).length > 0, "no subscription to session_compact: the events this process carries are " + Object.keys(f.handlers).join(", "));
	for (const handler of f.handlers.session_compact || []) await handler({ reason: "threshold", compactionEntry: { id: "cmp-1" }, fromExtension: false, willRetry: false }, f.ctx);
	assert(f.entries.length === 1, "a compaction left " + f.entries.length + " entries in the agent's own record; exactly one was asked for. Journal lines: " + f.logs.join(" | "));
	const entry = f.entries[0];
	const text = JSON.stringify(entry.data);
	for (const wanted of ["vcc_recall", "01a1f3df-9e42-70ed-ade4-f326a3183785", root, "tools/agent-measure", "prose-shape.mjs", "session-scan.test.mjs", "query", "range", "expand"]) {
		assert(text.includes(wanted), "the entry does not name " + wanted + "; it reads: " + text);
	}
	assert(/recall/.test(entry.customType), "the entry type does not say what it is for: " + entry.customType);
});

test("a second compaction appends its own entry and does not duplicate the first", async () => {
	const root = tree();
	const f = host(root);
	const first = { reason: "threshold", compactionEntry: { id: "cmp-1" }, fromExtension: false, willRetry: false };
	for (const handler of f.handlers.session_compact || []) await handler(first, f.ctx);
	const saved = JSON.stringify(f.entries[0]);
	for (const handler of f.handlers.session_compact || []) await handler({ reason: "manual", compactionEntry: { id: "cmp-2" }, fromExtension: false, willRetry: false }, f.ctx);
	assert(f.entries.length === 2, "the second compaction left " + f.entries.length + " entries; two were asked for");
	assert(JSON.stringify(f.entries[0]) === saved, "the first entry changed under the second compaction: " + saved + " became " + JSON.stringify(f.entries[0]));
	assert(JSON.stringify(f.entries[1]).includes("cmp-2") && JSON.stringify(f.entries[1]).includes("manual"), "the second entry does not name the compaction it answers: " + JSON.stringify(f.entries[1]));
	assert(!JSON.stringify(f.entries[0]).includes("cmp-2"), "the first entry names the second compaction: " + JSON.stringify(f.entries[0]));
});
