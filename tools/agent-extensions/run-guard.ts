// run-guard.ts - the fourth extension of this repository: it sends a silent run back to work.
//
// A run sometimes ends with its work done and no answer written. What the reader gets then is pi's own
// sentence about the ending, which tells him to send his message again. The Master named that failure
// three times, so here is the guard: at settle it reads the run's last assistant text (the reason rules
// and the wording live in run-guard-core.js) and puts one corrective message back into the session.
//
// The seam is pi's own event vocabulary, in the places the docs say to use it: message_end for the text
// the run last wrote, agent_settled for the moment the run is really over (docs/extensions.md:336, 663 -
// agent_end is NOT a final-idle signal), and pi.sendUserMessage to speak into the session again
// (docs/extensions.md:1649). No terminal is mounted, no dialog is opened, no Go code is involved.
//
// Installed as run-guard/index.ts by tools/agent-extensions/install.sh; a new pi process loads it.

import core from "./run-guard-core.js";

export type GuardDeps = {
	sendUserMessage: (text: string) => Promise<unknown> | unknown;
	log: (line: string) => void;
};

function textOf(message: any): string {
	const content = message && message.content;
	if (typeof content === "string") return content;
	if (!Array.isArray(content)) return "";
	let out = "";
	for (const block of content) {
		if (block && block.type === "text" && typeof block.text === "string") out += (out === "" ? "" : "\n") + block.text;
	}
	return out;
}

export function makeDeps(injected?: Partial<GuardDeps>): GuardDeps {
	const deps: Partial<GuardDeps> = injected || {};
	return {
		sendUserMessage: deps.sendUserMessage || (async () => undefined),
		log: deps.log || ((line: string) => { console.error(line); }),
	};
}

/** The guard's state for one run: the text it last wrote, the tools it reached for, and how often we spoke. */
export function observe(deps: GuardDeps) {
	let lastText = "";
	const toolNames: string[] = [];
	let attempts = 0;
	return {
		reset() {
			lastText = "";
			toolNames.length = 0;
			attempts = 0;
		},
		noteMessage(message: any) {
			if (message && message.role === "assistant") lastText = textOf(message);
		},
		noteTool(name: string) {
			if (name) toolNames.push(String(name));
		},
		/** Decide what settle means. Returns whether a message was sent, for the tests and the log. */
		settled(aborted?: boolean) {
			if (aborted) return { sent: false, reason: "aborted", attempts: attempts };
			const decision = core.settle(attempts, lastText, toolNames);
			if (decision.inject) {
				attempts += 1;
				deps.sendUserMessage(decision.inject);
				return { sent: true, reason: decision.reason, attempts: attempts };
			}
			if (decision.forReader) deps.log("run-guard: " + decision.forReader + " (reason: " + decision.reason + ")");
			return { sent: false, reason: decision.reason, attempts: attempts };
		},
	};
}

export default function activate(pi: any, injected?: Partial<GuardDeps>) {
	const deps = makeDeps(injected);
	const state = observe(deps);
	if (typeof pi.on !== "function") {
		deps.log("run-guard: this host cannot subscribe events, so no run is guarded here");
		return;
	}
	pi.on("agent_start", async () => { state.reset(); });
	pi.on("message_end", async (event: any) => { state.noteMessage(event && event.message); });
	pi.on("tool_execution_end", async (event: any) => { state.noteTool(event && event.toolName); });
	pi.on("agent_settled", async (event: any) => { state.settled(event && event.aborted); });
}
