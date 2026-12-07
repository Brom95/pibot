// send-file-core.js - the pure half of the send_file tool: the guards an ask travels through and the shape of
// the ask itself. Run beside it under node --test: ./send-file-core.test.js holds these rules.
//
// Nothing here reaches a chat, a clock or a file of its own: the path guard is given a stat function, the session
// guard is given the mode and the host, and the entry builder is given the moment. The walk over the real tool -
// what it writes with pi.appendEntry and what it answers - stands in pibot-integration.ts.

"use strict";

// The customType of the entry the ask travels as. One spelling between this file and the Go reading in
// internal/agent/pi (send_file_entry.go): the name crosses the pipe, and a test row names both files so a drift
// between the two is caught where it happens.
const SEND_FILE_ENTRY_TYPE = "pibot:send-file";

// The modes in which a bridge reads this process's stream - the same predicate isRpcHost in
// pibot-integration.ts holds, so the tool and the journal agree on where a machine listens.
const BRIDGE_MODES = ["rpc", "json"];

// pathProblem answers the refusal a call carries, or the empty string when the path names a file that stands.
// The refusal names the path and what it is: an ask for a file nothing backs would be an ask the chat cannot
// carry, and the tool refuses it before anything is written.
function pathProblem(params, stat) {
	const path = params && typeof params.path === "string" ? params.path.trim() : "";
	if (path === "") return "path must be a non-empty string naming the file to deliver";
	let st = null;
	try {
		st = stat(path);
	} catch {
		st = null;
	}
	if (!st) return 'path "' + path + '" is not a file: nothing stands there';
	// The stat function answers what fs.statSync answers: isDirectory is a method on a Stats, and a
	// stand-in may state it as a plain field - both are read.
	const isDir = typeof st.isDirectory === "function" ? st.isDirectory() : st.isDirectory;
	if (isDir) return 'path "' + path + '" is a directory, not a file';
	return "";
}

// sessionProblem answers the refusal a session carries, or the empty string when this session is one a bridge
// carries and the harness gives the extension a way to write. A session in a terminal mode has no chat behind
// it, and a harness with no appendEntry leaves the ask in no record anyone can read: both are named, and
// neither is written for.
function sessionProblem(mode, host) {
	const m = String(mode || "");
	if (!BRIDGE_MODES.includes(m)) {
		return 'no chat listens: this session runs in mode "' + (m || "") + '", and no bridge reads its asks';
	}
	if (!host || typeof host.appendEntry !== "function") {
		return "this harness gives the extension no appendEntry, so the ask stands in no record the bridge can read";
	}
	return "";
}

// askEntry is the data the entry carries: the path as it stands, the caption trimmed to what was given, and the
// moment on the clock this machine's writers use - a number, the shape the live record holds.
function askEntry(params, at) {
	const path = params && typeof params.path === "string" ? params.path.trim() : "";
	const caption = params && typeof params.caption === "string" ? params.caption : "";
	return { path: path, caption: caption, at: at };
}

module.exports = { SEND_FILE_ENTRY_TYPE, BRIDGE_MODES, pathProblem, sessionProblem, askEntry };
