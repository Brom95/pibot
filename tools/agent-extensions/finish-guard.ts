// finish-guard.ts - the extension that asks a run, once, whether it is finished.
//
// Six extensions of this repository stood on the edges of pi's loop; none of them decided whether a run goes
// on. pi offers one boundary where that can still be decided - `agent_before_settle`, "Fired before final
// settlement. May append entries and ensure one next provider request" (installed pi 1.5.2,
// dist/core/extensions/types.d.ts:799-825, 1106, 1252) - and warns what it costs: an unconditional
// `continue: true` "is evaluated again after the next response and can create an endless loop". So this file is
// thin on purpose: it watches what the run does, and at the boundary it hands the decision to
// finish-guard-core.js, which is arithmetic: the open rows of the change this run worked in, a write made after
// the run's own last test run, one ask per run, two per reason, nothing on a run the reader stopped.
//
// What the guard never does: it runs nothing (a build at this boundary would hang every settle behind itself),
// it writes nothing into the repository, and it does not speak for a run that said nothing - that defect belongs
// to run-guard with its own two attempts. Every decision, asked or declined, appends one line to
// ~/.pibot/journal/settles.jsonl, because a reading that sees only the asks cannot tell a useful ask from a
// noisy one.
//
// Installed as finish-guard/index.ts by tools/agent-extensions/install.sh; a new pi process loads it.

import core from "./finish-guard-core.js";
import { homedir } from "node:os";
import { join } from "node:path";

export type GuardDeps = {
	cwd: () => string;
	readText: (path: string) => string;
	appendLine: (path: string, line: string) => void;
	journalPath: () => string;
	now: () => string;
	log: (line: string) => void;
};

// At most this many `tasks.md` files are read at one boundary: the run's own calls name the changes, and a run
// that worked in six changes at once is not going to be helped by a seventh read.
const MAX_CHANGES_TO_READ = 6;

export function makeDeps(injected?: Partial<GuardDeps>): GuardDeps {
	const deps: Partial<GuardDeps> = injected || {};
	return {
		cwd: deps.cwd || (() => process.cwd()),
		readText: deps.readText || ((path: string) => require("node:fs").readFileSync(path, "utf8")),
		appendLine: deps.appendLine || ((path: string, line: string) => {
			require("node:fs").appendFileSync(path, line + "\n", "utf8");
		}),
		journalPath: deps.journalPath || (() => join(homedir(), ".pibot/journal/settles.jsonl")),
		now: deps.now || (() => new Date().toISOString()),
		log: deps.log || ((line: string) => { console.error(line); }),
	};
}

/** The project the settle belongs to, and never a throw: an unreadable cwd must not cost the reader his run. */
function safeCwd(deps: GuardDeps): string {
	try {
		return deps.cwd();
	} catch {
		return "";
	}
}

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

/** The last assistant text the run wrote, from the projection pi hands the boundary. Empty when there is none -
 *  which the core reads as silence, the same three endings run-guard answers for. */
function lastAssistantText(event: any): string {
	const messages = (event && event.context && event.context.contextMessages) || (event && event.messages) || [];
	for (let i = messages.length - 1; i >= 0; i--) {
		if (messages[i] && messages[i].role === "assistant") return textOf(messages[i]);
	}
	return "";
}

/** What one run did: which changes it named, whether it ran a suite, and whether anything was written after. */
export function observeRun(deps: GuardDeps) {
	const state = {
		changes: new Set<string>(),
		testCommand: null as string | null,
		sequence: 0,
		lastTestAt: -1,
		lastWriteAt: -1,
		writesAfterTest: 0,
		spentThisRun: 0,
	};
	return {
		state,
		reset() {
			state.changes.clear();
			state.testCommand = null;
			state.sequence = 0;
			state.lastTestAt = -1;
			state.lastWriteAt = -1;
			state.writesAfterTest = 0;
			state.spentThisRun = 0;
		},
		noteCall(toolName: string, input: any) {
			state.sequence += 1;
			const name = String(toolName || "").toLowerCase();
			for (const change of core.changesNamedBy(input || {})) state.changes.add(change);
			if (name === "bash") {
				const command = core.testCommandOf((input && (input.command || input.cmd)) || "");
				if (command !== null) {
					state.testCommand = command;
					state.lastTestAt = state.sequence;
					state.writesAfterTest = 0;
				}
				return;
			}
			if (core.WRITE_TOOLS.has(name)) {
				state.lastWriteAt = state.sequence;
				if (state.lastTestAt >= 0 && state.sequence > state.lastTestAt) state.writesAfterTest += 1;
			}
		},
		/** The evidence the core decides on, read at the boundary. `unread` names a change whose file could not
		 *  be read, so the journal never reports a clean run on a change nobody could count. */
		evidence(outcome: string | undefined, askedForReason: number) {
			const rows: { change: string; count: number; rows: string[] }[] = [];
			const unread: string[] = [];
			for (const change of [...state.changes].slice(0, MAX_CHANGES_TO_READ)) {
				try {
					const text = deps.readText(join(deps.cwd(), "openspec", "changes", change, "tasks.md"));
					const seen = core.openRowsOf(text);
					rows.push({ change: change, count: seen.count, rows: seen.rows });
				} catch {
					unread.push(change);
				}
			}
			return {
				outcome: outcome || "completed",
				rows: rows,
				unread: unread,
				staleAfterWrite: state.lastWriteAt > state.lastTestAt,
				writesAfterTest: state.writesAfterTest,
				testCommand: state.testCommand,
				spentThisRun: state.spentThisRun,
				askedForReason: askedForReason,
			};
		},
	};
}

export function makeGuard(deps: GuardDeps) {
	const run = observeRun(deps);
	const askedForSignature = new Map<string, number>();
	return {
		run,
		askedForSignature,
		/** Decide one settle boundary. Returns what to give pi, and journals the decision either way. */
		settle(event: any) {
			const outcome = (event && event.outcome) || "completed";
			const silence = core.isSilence(lastAssistantText(event));
			let decision;
			let evidence = null as any;
			if (silence !== null) {
				// The run said nothing: run-guard's defect, with its own two attempts. Two guards at one ending
				// is one ask too many, so this one declines before it reads a single file.
				decision = { ask: false, reasons: ["silent:" + silence], note: null, signature: null };
			} else {
				// One read of the files, then the same string the core builds names the reason - so the bound of
				// two per reason is arithmetic: what counts the asks and what refuses them read one signature.
				evidence = run.evidence(outcome, 0);
				const signature = core.signatureOf(evidence);
				evidence.askedForReason = signature === null ? 0 : askedForSignature.get(signature) || 0;
				evidence.signature = signature;
				decision = core.decide(evidence);
			}
			const line = {
				at: deps.now(),
				pid: process.pid,
				cwd: safeCwd(deps),
				asked: decision.ask,
				reasons: decision.reasons,
				signature: decision.signature || (evidence && evidence.signature) || null,
				changes: (evidence && evidence.rows.map((r: any) => r.change)) || [],
				open_rows: (evidence && evidence.rows.reduce((a: number, r: any) => a + r.count, 0)) || 0,
				unread: (evidence && evidence.unread) || [],
				test_command: (evidence && evidence.testCommand) || null,
				stale_after_write: Boolean(evidence && evidence.staleAfterWrite),
				outcome: outcome,
				asked_this_run: run.state.spentThisRun,
				asked_for_reason: (evidence && evidence.askedForReason) || 0,
			};
			try {
				deps.appendLine(deps.journalPath(), JSON.stringify(line));
			} catch (err: any) {
				deps.log("finish-guard: the journal could not be written (" + (err && err.message ? err.message : String(err)) + ")");
			}
			if (!decision.ask) {
				if (decision.reasons[0] !== "nothing-open" && decision.reasons[0].indexOf("silent:") !== 0) {
					deps.log("finish-guard: not asked (" + decision.reasons.join(", ") + ")");
				}
				return undefined;
			}

			run.state.spentThisRun += 1;
			const key = decision.signature || "unlabelled";
			askedForSignature.set(key, (askedForSignature.get(key) || 0) + 1);
			const entries = Array.isArray(event && event.entries) ? event.entries : [];
			deps.log("finish-guard: asked one continuation (" + decision.reasons.join(", ") + "; " + line.open_rows + " open row(s))");
			return {
				entries: entries.concat([{
					type: "custom_message",
					customType: core.CUSTOM_TYPE,
					content: decision.note,
					display: false,
				}]),
				continue: true,
			};
		},
	};
}

export default function activate(pi: any, injected?: Partial<GuardDeps>) {
	const deps = makeDeps(injected);
	const guard = makeGuard(deps);
	if (typeof pi.on !== "function") {
		deps.log("finish-guard: this host cannot subscribe events, so no settle is checked here");
		return;
	}
	pi.on("agent_start", async () => { guard.run.reset(); });
	pi.on("tool_call", async (event: any) => { guard.run.noteCall(event && event.toolName, event && event.input); });
	try {
		pi.on("agent_before_settle", async (event: any) => guard.settle(event));
	} catch (err: any) {
		// A pi older than the settle boundary: the guard has nothing to say to a host that has no such moment,
		// and it says so instead of breaking the extensions that load after it.
		deps.log("finish-guard: this pi host has no settle boundary, so the guard stays silent (" + (err && err.message ? err.message : String(err)) + ")");
	}
}
