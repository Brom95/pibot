// The words behind pibot's run guard: which endings count as silent, and what to say about them.
// Run: node --test tools/agent-extensions/
//
// Why this exists. A run sometimes ends with its work done and no answer written, and what reaches the
// reader is pi's own harness sentence telling him to send his message again. The Master named that
// failure three times. The guard is ours: it reads the last assistant text at settle and sends the run
// back to work, so a silence costs the reader nothing. Pure arithmetic here - the dialogs, the events and
// the sending belong to run-guard.ts.

"use strict";

// The sentence pi writes when a run finished carrying no answer words. Our bridge matches the same
// ending by its flag-emoji prefix (internal/agent/pi/protocol.go:432); the guard is stricter by design,
// because it must never mistake an ordinary answer for an ending.
const HARNESS_PREFIX = "🏁 The run ended without writing an answer";

// A tool call that left as prose: the run is over, and nobody was called.
const CALL_FORMS = ["<invoke", "<parameter", "[tool_call"];

// At most this many injections per run, and the last one asks for prose instead of for a call.
const MAX_ATTEMPTS = 2;

const NUDGE_CORRECTIVE = "Your previous turn ended with no answer to the reader" +
  " - and if you meant to call a tool, write it as an actual tool call, never as text. " +
  "Either re-issue that call properly, or write the answer you owe now.";

const NUDGE_ANSWER_ONLY = "Last chance, and this one is simple: write your answer to the reader as " +
  "plain text right now - what you did, what is left, what is blocked. Call no tools in this turn.";

function clean(value) {
	return value === undefined || value === null ? "" : String(value);
}

function reasonOf(text) {
	const t = clean(text).trim();
	if (t === "") return "empty";
	if (t.indexOf(HARNESS_PREFIX) === 0) return "harness-line";
	for (const form of CALL_FORMS) {
		if (t.indexOf(form) !== -1) return "written-out-call";
	}
	return "not-silent";
}

// What the reader is told once the guard has spent both of its attempts: the last thing the run did, and
// no sentence that could be read as "send your message again".
function readerLine(toolNames) {
	const list = Array.isArray(toolNames) ? toolNames.map(clean).filter((x) => x !== "") : [];
	const did = list.length === 0 ? "it reached for no tool" : "the last things it did were: " + list.slice(-3).join(", ");
	return "The agent stopped twice without writing an answer; " + did + ". The guard spent both its attempts and left the run alone.";
}

/** What to do at settle: attempts is how many times the guard already spoke in this run. */
function settle(attempts, lastText, toolNames) {
	const reason = reasonOf(lastText);
	if (reason === "not-silent") return { silent: false, reason: reason, inject: null, forReader: null };
	const used = Number(attempts) || 0;
	if (used < 1) return { silent: true, reason: reason, inject: NUDGE_CORRECTIVE, forReader: null };
	if (used < MAX_ATTEMPTS) return { silent: true, reason: reason, inject: NUDGE_ANSWER_ONLY, forReader: null };
	return { silent: true, reason: reason, inject: null, forReader: readerLine(toolNames) };
}

module.exports = {
	HARNESS_PREFIX,
	CALL_FORMS,
	MAX_ATTEMPTS,
	NUDGE_CORRECTIVE,
	NUDGE_ANSWER_ONLY,
	reasonOf,
	readerLine,
	settle,
};
