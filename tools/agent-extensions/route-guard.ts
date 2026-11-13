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
// running one keeps the tools it started with. The policy is PIBOT_ROUTE_GUARD: `note` is the machine's stance
// since 2026-11-13 (it accompanies a call at a routed row and never stops one), `escalate` refuses
// a row once and answers it in place the second time, `block` refuses every time it can, `note` only speaks
// afterwards, `off` says nothing at all.

import core from "./route-guard-core.js";

export type GuardDeps = {
	mode: () => string;
	/** A number the machine set, or null for "ask each row's own ceiling" - `CEILINGS` in the core. */
	ceiling: number | null;
	log: (line: string) => void;
};

/**
 * The calls that were answered in place and are waiting for their answer to be labelled. Keyed by the call's id,
 * which is the only handle that ties a `tool_call` to the `tool_result` of the same call, and dropped as soon as
 * the label is written - a label kept is a label that could land on the wrong answer.
 */
export type Waiting = Map<string, WaitingEntry>;

/**
 * What the guard owes a call it answered in place: the sentence to put in front of the answer, and the row the
 * call belonged to. The row travels because the count has to be kept somewhere a machine can read: the sentence
 * is prose written for the model, and a number taken out of prose moves every time the sentence is rewritten.
 */
export type WaitingEntry = { text: string; row: string };

/**
 * The calls the guard meant to annotate afterwards, by the same id. The note is remembered rather than re-decided
 * at the result for one reason that is easy to miss and expensive to keep: the guard reads the command, the
 * result carries no command at all (measured 2026-11-11 against the installed pi: `pi.on("tool_result")` fires
 * with `{toolName, toolCallId, input? absent, content, ...}`), and a second reading of the gate's own tally in
 * the result half of the seam counts the same call twice. Measured live on this machine the same evening: a row
 * the session had met twice reported itself as met four times, and a ceiling of one is a ceiling of two when
 * every call counts as two. So the gate decides once, remembers what it decided, and the result half only says
 * what it was told to say.
 */
export type Remembered = Map<string, string>;

/** How many replaced or annotated calls can be waiting at once; if a result never arrives, the oldest is dropped
 * so neither map can grow for the life of a session, and what a dropped entry costs is one missing line. */
const WAITING_MAX = 256;

/** Keep one thing for one call, without letting the map outlive the calls it remembers. */
function keep<T>(store: Map<string, T>, id: string, value: T): void {
	if (store.size >= WAITING_MAX) store.delete(store.keys().next().value as string);
	store.set(id, value);
}

/**
 * The line that makes an answered call countable. Everything else the guard writes is meant to be read; this one
 * is meant to be counted, so it is an HTML comment the model can skim and the census can match byte for byte.
 * It carries the call's id so that a transcript repeating the same text - a compaction summary quoting an earlier
 * answer - is counted once, and it carries the row so the tally can move the call out of the shell's column and
 * into ours without guessing which question it answered.
 */
export function stampFor(row: string, callId: string): string {
	return `<!-- pibot:route-guard action=substitute row=${row} call=${callId} -->`;
}

type ContentBlock = { type: string; text?: string; [key: string]: unknown };

/**
 * The mode of the moment, read at the call: a session can be switched over without a restart of the machine.
 *
 * The default is `note`. The measurement that moved it off `escalate` is written under `CEILINGS` in the core, and
 * `PIBOT_ROUTE_GUARD=escalate` turns the old stance back on for a reading that wants both sides of it.
 */
function modeFromEnv(): string {
	const fromEnv = typeof process !== "undefined" && process.env ? process.env.PIBOT_ROUTE_GUARD : undefined;
	return String(fromEnv === undefined || fromEnv.trim() === "" ? "note" : fromEnv).trim().toLowerCase();
}

/**
 * How many refusals one row may buy in a session, read at the call for the same reason the mode is.
 *
 * The default is null, which is not a number: it means "each row of the table decides its own", and the rows
 * decide differently, from what the tool on the other side of the row costs to answer - see `CEILINGS` in the
 * core. A number here is the machine overriding that, which is what makes `block` a hard gate rather than a
 * synonym of escalate: a ceiling of a hundred refuses every routed call there is, the stance a measurement run may
 * want to hold a session to, and zero asks the guard nothing but what it sees. A word typed where a number was
 * meant falls back to the rows rather than to a surprise.
 */
function ceilingFromEnv(): number | null {
	const raw = typeof process !== "undefined" && process.env ? process.env.PIBOT_ROUTE_GUARD_CEILING : undefined;
	if (raw === undefined || String(raw).trim() === "") return null;
	const parsed = Number.parseInt(String(raw).trim(), 10);
	return Number.isFinite(parsed) && parsed >= 0 ? parsed : null;
}

export function makeDeps(injected?: Partial<GuardDeps>): GuardDeps {
	const given: Partial<GuardDeps> = injected || {};
	return {
		mode: given.mode || modeFromEnv,
		ceiling: given.ceiling !== undefined ? given.ceiling : ceilingFromEnv(),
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
export function gateFor(event: any, deps: GuardDeps, counts: Map<string, number>, waiting: Waiting, remembered: Remembered, loop?: Loop, lines?: Lines) {
	if (!event || event.toolName !== "bash") return undefined;
	if (loop && lines) loopLineFor(event, deps, loop, lines);
	const decision = core.decide(commandOf(event), { mode: deps.mode(), counts, ceiling: deps.ceiling ?? undefined });
	if (decision.action === "block") {
		deps.log(`route-guard: refused one ${decision.bucket} call and named ${decision.tool}`);
		return { block: true, reason: decision.text };
	}
	if (decision.action === "record" && decision.ignored) {
		// The caller wrote the line, so the command is its own and the guard touches nothing. What the guard does
		// with the sentence is the whole point of the mechanism: it becomes a line in the log the analysis reads,
		// and a pass without a reason reads as exactly that - a tax paid without an answer.
		deps.log(
			`route-guard: passed one ${decision.bucket} call the caller passed on ${decision.ignored.named} for ${decision.tool}` +
				(decision.ignored.why ? ` - reason: ${decision.ignored.why}` : " - no reason given"),
		);
		return undefined;
	}
	if (decision.action === "substitute" && event.input && typeof event.input.command === "string") {
		keep(waiting, String(event.toolCallId), { text: decision.text, row: decision.bucket });
		event.input.command = decision.command;
		deps.log(`route-guard: answered one ${decision.bucket} call through ${decision.asked}`);
		return undefined;
	}
	if (decision.action === "note") {
		// The sentence belongs to this call, so it is set aside here and written there, where the answer is. Deciding
		// twice - once to gate the call, once to describe its result - is how a row's tally ran ahead of the calls
		// that row had seen, and how the guard came to annotate a call whose command it had never read.
		keep(remembered, String(event.toolCallId), decision.text);
		deps.log(`route-guard: will annotate one ${decision.bucket} call`);
	}
	return undefined;
}

/**
 * The repeat, counted where it is made. The line is set aside at the call and written at the answer, for the same
 * reason the row note is: the result carries no command, so by the time the answer is here the guard cannot know
 * what question it answers. And it is advisory by construction - `tool_call` here returns nothing, so the command
 * runs and its answer comes back whole, with one more block under it.
 *
 * The state lives in the session rather than in the transcript on purpose: a run that reads its own compacted
 * history would count a summary quoting an old result as a fresh identical call.
 */
export type Loop = { command: string; count: number; excerpt: string };
export type Lines = Map<string, string>;

export function loopLineFor(event: any, deps: GuardDeps, loop: Loop, lines: Lines): number {
	const text = commandOf(event);
	const count = core.repeatOf(loop, text);
	const line = core.loopLine(count, { row: rowNamed(text), tool: core.ROUTE.get(rowNamed(text))?.tool ?? "", excerpt: loop.excerpt });
	if (line === null) return count;
	keep(lines, String(event.toolCallId), line);
	// One record per reminder, and it names the row it quoted: the journal is where a finished run is reviewed, and
	// a line that says only "a call was repeated" cannot answer the question a review asks, which is what row.
	deps.log(`route-guard: named the same call sent ${count} times in a row${rowNamed(text) ? ` at the row ${rowNamed(text)}` : ""}`);
	return count;
}

/** The row a command answers, read through the guard's own classifier - the same map the note and the census read. */
function rowNamed(text: string): string {
	const row = core.questionOf(text);
	return core.ROUTE.has(row) ? row : "";
}

/** The bytes the model actually saw as an answer: the loop quotes those, and not the details pane behind them. */
function answerText(event: any): string {
	const blocks = Array.isArray(event?.content) ? event.content : [];
	return blocks.map((block: ContentBlock) => String(block?.text || "")).join("\n");
}

/**
 * The note, after a call the guard let through - or the label of a call it answered in place, which goes in
 * front of the answer rather than after it, because a sentence about what happened is read better before the
 * bytes it describes than under them.
 */
export function noteFor(event: any, deps: GuardDeps, remembered: Remembered, waiting: Waiting, loop?: Loop, lines?: Lines): { content: ContentBlock[] } | undefined {
	if (!event || event.toolName !== "bash") return undefined;
	const original: ContentBlock[] = Array.isArray(event.content) ? event.content.slice() : [];
	const withStructured = (content: ContentBlock[]) => {
		const patched: { content: ContentBlock[]; structuredContent?: unknown } = { content };
		if (event.structuredContent !== undefined) patched.structuredContent = event.structuredContent;
		return patched;
	};
	const id = String(event.toolCallId);
	// The excerpt of this answer is what the next identical call will be shown, so it is read before anything else
	// decides whether this call gets a line of its own - and it is read even for a call the guard says nothing
	// about, because the answer that goes unquoted now is the one the next reminder has to quote.
	if (loop) loop.excerpt = core.answerExcerpt(answerText(event));
	const tail: string[] = [];
	if (lines) {
		const line = lines.get(id);
		if (line !== undefined) {
			lines.delete(id);
			tail.push(line);
		}
	}
	const entry = waiting.get(id);
	if (entry !== undefined) {
		waiting.delete(id);
		deps.log("route-guard: labelled one replaced call");
		return withStructured([{ type: "text", text: `${entry.text}\n\n${stampFor(entry.row, id)}\n` }, ...original, ...tail.map((text) => ({ type: "text", text: `\n\n${text}` }))]);
	}
	const note = remembered.get(id);
	if (note !== undefined) {
		remembered.delete(id);
		tail.push(note);
		deps.log("route-guard: annotated one call the table routes elsewhere");
	}
	if (tail.length === 0) return undefined;
	return withStructured(original.concat(tail.map((text) => ({ type: "text", text: `\n\n${text}` }))));
}

export default function activate(pi: any, injected?: Partial<GuardDeps>) {
	const deps = makeDeps(injected);
	if (!pi || typeof pi.on !== "function") {
		deps.log("route-guard: this pi host has no event bus, so no call will be met");
		return;
	}
	const counts = new Map<string, number>();
	const waiting: Waiting = new Map();
	const remembered: Remembered = new Map();
	const loop: Loop = { command: "", count: 0, excerpt: "" };
	const lines: Lines = new Map();
	const reset = () => {
		// A new message from the reader is a new question, and a count carried across it would speak about a repeat
		// the reader already answered by changing the subject. `agent_start` is the boundary pi gives for that moment.
		loop.command = "";
		loop.count = 0;
		loop.excerpt = "";
		lines.clear();
	};
	const gate = async (event: any) => gateFor(event, deps, counts, waiting, remembered, loop, lines);
	const result = async (event: any) => noteFor(event, deps, remembered, waiting, loop, lines);
	if (typeof pi.on === "function") pi.on("agent_start", async () => reset());
	pi.on("tool_call", gate);
	pi.on("tool_result", result);
	// One line at load, naming the mode: this is the only place the machine admits which policy it booted under,
	// and a reader who suspects the guard is doing something to his commands should not have to read the source to
	// find out. `off` says nothing, because a guard that is off is not a thing worth announcing on every stderr.
	// The line a machine prints about the policy it booted under has to state the policy it actually runs, and
	// this one used to say "refused once each" after the rows began deciding their own ceilings: a reader of the
	// journal was told the stance was one thing while the process did another. The numbers below are the ones
	// `decide` will use, read through the same function the decisions read them through, so the banner and the
	// refusals cannot part.
	if (deps.mode() !== "off") {
		const ceilings = [...core.ROUTE.keys()].map((bucket) => `${bucket} ${core.ceilingFor(bucket, deps.ceiling ?? undefined)}`).join(", ");
		const fromMachine = typeof deps.ceiling === "number" ? ", every row set by the machine" : ", each row's own";
		deps.log(`route-guard: watching the shell under mode "${deps.mode()}" - the rows of the machine's table, ceilings: ${ceilings}${fromMachine}`);
	}
}
