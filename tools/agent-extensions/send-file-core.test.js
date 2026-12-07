// Holds the guards and the ask's shape of the send_file tool in tools/agent-extensions/pibot-integration.ts.
// Run: node --test tools/agent-extensions/
//
// The core is pure: the path guard is given a stat function, the session guard is given the mode and the host, and
// nothing here waits on a clock or reaches a chat. The walk over the real tool - what it writes and what it answers -
// is held by send-file.wiring.test.mjs.

"use strict";

const test = require("node:test");
const assert = require("node:assert/strict");
const { mkdtempSync, mkdirSync, writeFileSync, statSync } = require("node:fs");
const { tmpdir } = require("node:os");
const { join } = require("node:path");
const core = require("./send-file-core.js");

test("a path that names nothing sendable is refused by name, and a file that stands is not", () => {
	const dir = mkdtempSync(join(tmpdir(), "send-file-core-"));
	const file = join(dir, "alpha.txt");
	writeFileSync(file, "4321");
	const sub = join(dir, "sub");
	mkdirSync(sub);

	assert.match(core.pathProblem({ path: join(dir, "gone.txt") }, statSync), /gone\.txt.*nothing stands there/);
	assert.match(core.pathProblem({ path: sub }, statSync), /is a directory, not a file/);
	assert.match(core.pathProblem({}, statSync), /non-empty string/);
	assert.equal(core.pathProblem({ path: file }, statSync), "");
});

test("a session no bridge carries is refused, and so is a harness with no appendEntry", () => {
	const host = { appendEntry: () => undefined };
	assert.equal(core.sessionProblem("rpc", host), "");
	assert.equal(core.sessionProblem("json", host), "");
	assert.match(core.sessionProblem("tui", host), /no chat listens/);
	assert.match(core.sessionProblem("print", host), /no chat listens/);
	assert.match(core.sessionProblem("rpc", {}), /appendEntry/);
	assert.match(core.sessionProblem("rpc", undefined), /appendEntry/);
});

test("the ask is one entry data carrying the path, the caption and the moment", () => {
	assert.equal(core.SEND_FILE_ENTRY_TYPE, "pibot:send-file");
	assert.deepEqual(core.askEntry({ path: "/p/alpha.txt", caption: "the report" }, 1234), { path: "/p/alpha.txt", caption: "the report", at: 1234 });
	assert.deepEqual(core.askEntry({ path: "/p/alpha.txt" }, 1234), { path: "/p/alpha.txt", caption: "", at: 1234 });
});
