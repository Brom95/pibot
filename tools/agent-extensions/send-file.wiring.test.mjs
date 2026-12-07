// Holds tools/agent-extensions/pibot-integration.ts send_file against a recording host: what the tool writes into
// the session's record, what it answers, and what it refuses before writing anything.
//   node --test tools/agent-extensions/

import test from "node:test";
import assert from "node:assert/strict";
import { existsSync, mkdtempSync, readFileSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import sendFileCore from "./send-file-core.js";
import { makeDeps, makeHostRestartState, buildTools } from "./pibot-integration.ts";

const REPO = join(import.meta.dirname, "..", "..");

function fixture() {
	const dir = mkdtempSync(join(tmpdir(), "send-file-wiring-"));
	const file = join(dir, "alpha.txt");
	writeFileSync(file, "4321");
	return { dir, file };
}

function sendFileTool(mode, pi, logs) {
	const tools = buildTools(makeDeps({ log: (line) => logs.push(line) }), makeHostRestartState(), mode, undefined, pi);
	const found = tools.find((t) => t.name === "send_file");
	assert.ok(found, "the tool is built: send_file");
	return found;
}

function text(result) {
	return result.content.map((c) => c.text).join("");
}

test("the ask stands written as one pibot:send-file entry, and the result names no delivery outcome", async () => {
	const { file } = fixture();
	const written = [];
	const tool = sendFileTool("plain-tools", { appendEntry: (type, data) => written.push([type, data]) }, []);
	const result = await tool.execute("id1", { path: file, caption: "the report" }, undefined, undefined, { mode: "rpc" });
	assert.equal(written.length, 1, "one entry was appended: " + JSON.stringify(written));
	assert.equal(written[0][0], "pibot:send-file", "the entry carries the shared type spelling");
	assert.equal(written[0][1].path, file);
	assert.equal(written[0][1].caption, "the report");
	assert.equal(typeof written[0][1].at, "number", "the moment travels as a number");
	const words = text(result);
	assert.notEqual(result.isError, true, "the written ask answers no error mark");
	assert.match(words, /stands written/, "the result says what the tool knows");
	assert.doesNotMatch(words, /arrived|delivered to the reader/, "the result promises no outcome it cannot see");
});

test("every refusal of the call comes back marked as a tool error", async () => {
const { file } = fixture();
// The path refusal: a path that names nothing stands for the shape the reader asked for.
const tool = sendFileTool("plain-tools", { appendEntry: () => undefined }, []);
const gone = await tool.execute("id10", { path: join(tmpdir(), "no-such-send-file.txt") }, undefined, undefined, { mode: "rpc" });
assert.equal(gone.isError, true, "a path that names nothing is refused as a tool error: " + JSON.stringify(gone));
assert.match(text(gone), /send_file refused/);
// The session refusal: a mode no bridge carries.
const noChat = await tool.execute("id11", { path: file }, undefined, undefined, { mode: "tui" });
assert.equal(noChat.isError, true, "a session no bridge carries is refused as a tool error: " + JSON.stringify(noChat));
// The write refusal: a harness whose appendEntry throws.
const broken = sendFileTool("plain-tools", { appendEntry: () => { throw new Error("record closed"); } }, []);
const bad = await broken.execute("id12", { path: file }, undefined, undefined, { mode: "rpc" });
assert.equal(bad.isError, true, "a refused write is answered as a tool error: " + JSON.stringify(bad));
assert.match(text(bad), /record closed/);
});

test("a session no bridge carries is refused and nothing is written", async () => {
	const { file } = fixture();
	const written = [];
	const tool = sendFileTool("plain-tools", { appendEntry: (type, data) => written.push([type, data]) }, []);
	const result = await tool.execute("id2", { path: file }, undefined, undefined, { mode: "tui" });
	assert.equal(written.length, 0, "nothing was written for a session with no chat");
	assert.match(text(result), /no chat listens/);
});

test("a harness that offers no appendEntry is refused by name and the journal says it", async () => {
	const { file } = fixture();
	const logs = [];
	const tool = sendFileTool("plain-tools", {}, logs);
	const result = await tool.execute("id3", { path: file }, undefined, undefined, { mode: "rpc" });
	assert.match(text(result), /appendEntry/);
	assert.ok(logs.some((line) => line.includes("appendEntry")), "the journal names the harness that offered no appendEntry: " + JSON.stringify(logs));
});

// Row 2.2 of agent-sends-a-file-to-the-chat: one spelling of the ask's custom type, two languages. The case
// keeps the shape of the hand-off guard in pibot-integration.wiring.test.mjs: it opens the Go file that reads
// the entry and compares the bytes, so renaming either side turns a test red in this repository instead of
// putting an unreadable entry in front of a bridge that never learns a file was asked for.
test("the send-file entry type is one spelling in the writer and in the adapter that reads it (2.2)", () => {
	const goFile = join(REPO, "internal", "agent", "pi", "send_file_entry.go");
	assert.ok(existsSync(goFile), "the Go side names no file for the send-file ask (" + goFile + "), so nothing on that side reads what this unit writes");
	const source = readFileSync(goFile, "utf8");
	const found = /\bSendFileEntryType\s*=\s*"([^"]*)"/.exec(source);
	assert.ok(found, "no SendFileEntryType string constant stands in " + goFile + " - the type this unit writes is not spelled on the side that reads it");
	assert.equal(found[1], sendFileCore.SEND_FILE_ENTRY_TYPE, "the Go constant and the constant this unit writes are not the same bytes: Go says \"" + found[1] + "\", this unit says \"" + sendFileCore.SEND_FILE_ENTRY_TYPE + "\"");
	console.log("SEND-FILE TYPE PINNED both sides=" + found[1] + " (read out of internal/agent/pi/send_file_entry.go)");
});

