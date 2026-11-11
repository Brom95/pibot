// route-guard.ts - the sixth extension of this repository: it speaks at the moment of the call.
//
// The routing table has been in the machine's prompt since 2026-11-11, and the transcripts of thirty days read
// beside it say what a table in a prompt is worth: 4 891 shell calls in thirty days, 1 386 of them in five, a
// large share of them answering a question the table already assigns to a tool. That number is the reason this
// file exists. A rule a model may or may not be attending to cannot move a habit; a rule that meets the call
// can. So the same rows the census counts - imported from route-guard-core.js, not copied - are applied here,
// once per row per session, with the tool named and the way back left open.
//
// The seams are pi's own: `tool_call` runs before the tool and "can block or mutate input" with
// { block: true, reason } (docs/extensions.md, "tool_call"), and `tool_result` chains like middleware so a
// partial patch keeps everything else a renderer was going to do (the same seam artifact-hints.ts uses).
// A blocked call skips execution and tool_result, so the note path and the block path cannot both fire.
//
// Why one refusal per row per session and no more: the guard is a guess about a command, and a wrong guess must
// cost one detour rather than a deadlock. A caller that sends the same command again after being pointed at the
// tool has read the pointer, and the table itself says the shell keeps its half of the rows.
//
// Installed as route-guard/index.ts by tools/agent-extensions/install.sh; a new pi process loads it, and a
// running one keeps the tools it started with. The policy is PIBOT_ROUTE_GUARD: `escalate` (the default) refuses
// a row once and answers it in place the second time, `block` refuses every time it can, `note` only speaks
// afterwards, `off` says nothing at all.

import core from "./route-guard-core.js";

export type GuardDeps = {
	mode: () => string;
	ceiling: number;
	log: (line: string) => void;
};

/**
 * The calls that were answered in place and are waiting for their answer to be labelled. Keyed by the call's id,
 * which is the only handle that ties a `tool_call` to the `tool_result` of the same call, and dropped as soon as
 * the label is written - a label kept is a label that could land on the wrong answer.
 */
export type Waiting = Map<string, string>;

/** How many replaced calls can be waiting at once; if a result never arrives, the oldest is dropped so the map
 * cannot grow for the life of a session, and what a dropped entry costs is one missing line of explanation. */
const WAITING_MAX = 256;

type ContentBlock = { type: string; text?: string; [key: string]: unknown };

/** The mode of the moment, read at the call: a session can be switched over without a restart of the machine. */
function modeFromEnv(): string {
	const fromEnv = typeof process !== "undefined" && process.env ? process.env.PIBOT_ROUTE_GUARD : undefined;
	return String(fromEnv === undefined || fromEnv.trim() === "" ? "escalate" : fromEnv).trim().toLowerCase();
}

export function makeDeps(injected?: Partial<GuardDeps>): GuardDeps {
	const given: Partial<GuardDeps> = injected || {};
	return {
		mode: given.mode || modeFromEnv,
		ceiling: typeof given.ceiling === "number" && given.ceiling >= 0 ? given.ceiling : 1,
		log: given.log || ((line: string) => { console.error(line); }),
	};
}

const commandOf = (event: any): string => {
	const input = event && event.input;
	return typeof input?.command === "string" ? input.command : "";
};

/**
 * The gate, before the call runs.
 *
 * Three answers, and the second one is the pi seam that makes it possible at all: `tool_call` "can block or
 * mutate input", and mutating `event.input` affects the actual execution (docs/extensions.md, "tool_call"). A
 * handler here has no `ctx.executeTool()` - that belongs to a tool's own `execute()` - so the guard cannot call
 * another tool from here, but it can put a different question to the same shell: the call the model asked for is
 * answered by the index, and the answer that comes back carries the sentence that says so. Nothing is invented:
 * the substituted command is the guard's own tool, ripwire, with the shell's `rg` behind it as a fallback, so a
 * substitution can lose an answer only by losing both.
 *
 * Returns pi's blocking shape for the first call at a row, undefined for everything it lets through.
 */
export function gateFor(event: any, deps: GuardDeps, counts: Map<string, number>, waiting: Map<string, string>) {
	if (!event || event.toolName !== "bash") return undefined;
	const decision = core.decide(commandOf(event), { mode: deps.mode(), counts, ceiling: deps.ceiling });
	if (decision.action === "block") {
		deps.log(`route-guard: refused one ${decision.bucket} call and named ${decision.tool}`);
		return { block: true, reason: decision.text };
	}
	if (decision.action === "substitute" && event.input && typeof event.input.command === "string") {
		if (waiting.size >= WAITING_MAX) waiting.delete(waiting.keys().next().value as string);
		waiting.set(String(event.toolCallId), decision.text);
		event.input.command = decision.command;
		deps.log(`route-guard: answered one ${decision.bucket} call through ${decision.asked}`);
	}
	return undefined;
}

/**
 * The note, after a call the guard let through - or the label of a call it answered in place, which goes in
 * front of the answer rather than after it, because a sentence about what happened is read better before the
 * bytes it describes than under them.
 */
export function noteFor(event: any, deps: GuardDeps, counts: Map<string, number>, waiting: Map<string, string>): { content: ContentBlock[] } | undefined {
	if (!event || event.toolName !== "bash") return undefined;
	const original: ContentBlock[] = Array.isArray(event.content) ? event.content.slice() : [];
	const patchedFor = (text: string) => {
		const patched: { content: ContentBlock[]; structuredContent?: unknown } = { content: [{ type: "text", text: `${text}\n\n` }, ...original] };
		if (event.structuredContent !== undefined) patched.structuredContent = event.structuredContent;
		return patched;
	};
	const label = waiting.get(String(event.toolCallId));
	if (label !== undefined) {
		waiting.delete(String(event.toolCallId));
		deps.log("route-guard: labelled one replaced call");
		return patchedFor(label);
	}
	const decision = core.decide(commandOf(event), { mode: deps.mode() === "off" ? "off" : "note", counts, ceiling: deps.ceiling });
	if (decision.action !== "note") return undefined;
	deps.log(`route-guard: noted ${decision.bucket}`);
	const patched: { content: ContentBlock[]; structuredContent?: unknown } = {
		content: original.concat([{ type: "text", text: `\n\n${decision.text}` }]),
	};
	if (event.structuredContent !== undefined) patched.structuredContent = event.structuredContent;
	return patched;
}

export default function activate(pi: any, injected?: Partial<GuardDeps>) {
	const deps = makeDeps(injected);
	if (!pi || typeof pi.on !== "function") {
		deps.log("route-guard: this pi host has no event bus, so no call will be met");
		return;
	}
	const counts = new Map<string, number>();
	const waiting: Waiting = new Map();
	pi.on("tool_call", async (event: any) => gateFor(event, deps, counts, waiting));
	pi.on("tool_result", async (event: any) => noteFor(event, deps, counts, waiting));
	// One line at load, naming the mode: this is the only place the machine admits which policy it booted under,
	// and a reader who suspects the guard is doing something to his commands should not have to read the source to
	// find out. `off` says nothing, because a guard that is off is not a thing worth announcing on every stderr.
	if (deps.mode() !== "off") deps.log(`route-guard: watching the shell under mode "${deps.mode()}" - the rows of the machine's table, refused once each`);
}
