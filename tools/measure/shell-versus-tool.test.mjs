// Row 1.4 of make-a-run-choose-the-ready-tool-by-wording-or-by-declaring. One file covers one session, and a session
// whose host process was restarted keeps writing into it: this machine's longest session was restarted at 11:38Z and
// its file began at 2026-11-18T23:06:29Z. Counted as one blob, the runs of the process carrying the new mode message
// are mixed in with the runs of every earlier process, and that is what made the post-install figure unreadable on
// 2026-11-19. The boundary is in the file already: each process that starts for a script-only session leaves a record
// { type: "custom_message", customType: "codemode-mode-notice" }, so the reading can cut the file there and count each
// process on its own side of it.
import test from "node:test";
import assert from "node:assert/strict";
import { countSlices, formatSlice } from "./shell-versus-tool.mjs";

function rec(type, extra) { return JSON.stringify({ type, timestamp: "2026-11-19T11:30:00.000Z", ...extra }); }
function call(code) { return rec("message", { message: { role: "assistant", content: [{ type: "toolCall", name: "codemode", arguments: { code } }] } }); }
function notice(at) { return JSON.stringify({ type: "custom_message", customType: "codemode-mode-notice", timestamp: at, message: { role: "user", content: null } }); }

const FILE = [
	rec("session", {}),
	call("const a = await tools.bash({ command: \"grep -rn x .\" }); return a;"),
	notice("2026-11-19T11:38:32.000Z"),
	call("const a = await tools.bash({ command: \"grep -rn y .\" }); return a;"),
	call("const a = await tools.symbol_search({ query: \"x\" }); return a;"),
	notice("2026-11-19T12:00:00.000Z"),
	call("const a = await tools.symbol_search({ query: \"z\" }); return a;"),
].join("\n");

test("one session file written by two processes is counted as two slices, cut at the mode-notice record", () => {
	const slices = countSlices(FILE);
	assert.equal(slices.length, 3, "the reading is expected to cut the file at each mode-notice record; it answered " + slices.length + " slice(s), so runs of different processes are counted together");
	assert.equal(slices[0].runs, 1);
	assert.equal(slices[0].grep, 1);
	assert.equal(slices[0].tagged.get("symbol_search"), undefined);
	assert.equal(slices[1].runs, 2);
	assert.equal(slices[1].grep, 1);
	assert.equal(slices[1].tagged.get("symbol_search"), 1);
	assert.equal(slices[1].noticeAt, "2026-11-19T11:38:32.000Z", "the slice must name the boundary it starts at, or a later reader cannot tell which side of an install it is on");
	assert.equal(slices[2].runs, 1);
	assert.equal(slices[2].shell, 0);
});


// The same reading, tightened by what it measured about itself. The stretch of the process restarted at
// 2026-11-19T11:38:35.911Z showed one tagged call, to symbol_search, and looking at the script that carried it
// found the call form quoted twice: inside the fixture strings of tools/measure/shell-versus-tool.test.mjs as it
// was being written, and inside a python here-doc that searched for the very substring. A script that writes or
// hunts for a call form did not make that call. So the call form is matched with string and template literals and
// comments taken out, while the shell work (grep, sed, git inside a command string) is still matched in the raw
// text - a command string is exactly where that work lives.
function stretchOf(code) { return countSlices(call(code))[0]; }

test("a call form quoted inside a string, a template literal or a comment is not a call to that tool", () => {
	const quoted = 'const s = "await tools.symbol_search({ query: 1 })"; const t = `await tools.symbol_search({ query: 2 })`; // await tools.symbol_search({ query: 3 })';
	const got = stretchOf(quoted);
	assert.equal(got.runs, 1);
	assert.equal(got.tagged.get("symbol_search"), undefined, "a quoted or commented call form was counted as a call: " + JSON.stringify([...got.tagged.entries()]));
	assert.equal(got.shell, 0);
});

test("a call made for real is counted, and the shell work inside a command string is counted too", () => {
	const real = 'const a = await tools.symbol_search({ query: "bound" }); const b = await tools.bash({ command: "grep -rn bound ." }); return [a, b];';
	const got = stretchOf(real);
	assert.equal(got.tagged.get("symbol_search"), 1, "a real call to a tagged tool went uncounted");
	assert.equal(got.shell, 1);
	assert.equal(got.grep, 1, "the grep inside the command string must still count: that is where the shell work lives");
});
test("a slice that begins at a mode notice says so in its line, with the boundary's timestamp", () => {
	const line = formatSlice(countSlices(FILE)[1]);
	assert.match(line, /after the mode notice at 2026-11-19T11:38:32/, "the line does not name the boundary it was cut at: " + line);
});