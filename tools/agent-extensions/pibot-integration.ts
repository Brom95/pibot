// pibot-integration.ts - the tools whose act is the bridge's, or whose subject is the process and the service
// that carry this conversation (decision 1 of bridge-tools-and-session-handoff): the question tool for the reader,
// the one host restart a run may reach, and the journal reader. What a run asks about its own planning - the
// OpenSpec tools, the guards, the prompt composition - stays with the workbench unit.
//
// Nothing here imports the other unit: pi reads every top-level .ts or .js in the directory it discovers
// extensions in as an extension of its own, so a unit directory is closed at run time (decision 2). Code both
// units need is one source file that tools/agent-extensions/install.sh copies into each unit directory and records
// per destination in .installed-record - here, ./unit-support-core.js.
//
// The pure half of each tool travels beside it as plain JavaScript under node --test: ./user-ask-core.js for the
// questionnaire and its answers, ./journal-core.js for the journal and unit readings.
//
// tools/agent-extensions/install.sh installs this file as
// <agent dir>/packages/pibot-agent/units/pibot-integration/index.ts, inside the package the harness is asked to
// declare; a new pi process is
// what picks it up.

import { mkdirSync, readFileSync, statSync, writeFileSync } from "node:fs";
import { dirname } from "node:path";
import core from "./user-ask-core.js";
import sendFileCore from "./send-file-core.js";
import { journalAnswer, JOURNAL_ACTIONS } from "./journal-core.js";
// One source, installed as a byte-identical copy into each extension unit (decision 2 of
// bridge-tools-and-session-handoff).
import {
	DEFAULT_SELF_RESTART_WINDOW_MS,
	SCRIPT_ONLY_MODE,
	agentSurfaceInfo,
	envInt,
	modeFromHarness,
	restartMarkerFileOf,
	runProgram,
	textResult,
} from "./unit-support-core.js";

// What the accepted ask leaves in the journal, and what the reader can point an agent at afterwards.
const SELF_RESTART_LOG = "self-restart:";

/**
 * What pi's own context for a session says that this unit reads: the run mode pi states on every context it hands
 * (ExtensionContext.mode at dist/core/extensions/types.d.ts:242, ExtensionMode = tui | rpc | json | print at :237),
 * and the one shutdown request the armed host restart makes at the settle boundary.
 */
export type SessionContext = { mode?: string; shutdown?: () => void };

/**
 * The two sessions pi draws on the reader's terminal (docs/extensions.md:1171). There this process's error stream
 * is the terminal pi is drawing on - pi rebinds standard output onto the raw stderr writer (dist/core/output-guard.js,
 * takeOverStdout) - so a journal line written there arrives inside the area the reader is typing into. An rpc or json
 * session hands the same stream to the daemon that logs every line of it (internal/agent/pi/client.go:184-240).
 */
const READER_TERMINAL_MODES = ["tui", "print"];

/**
 * The journal writer of one session: a line reaches the process error stream only where a reader of that stream logs
 * it. Where the session is the reader's own terminal, the record entry and the answer of the tool call carry the same
 * facts, and nothing is written over his drawing (row 2.2 of the-agent-extensions-stop-writing-into-the-readers-terminal).
 * A mode this unit is not given is no reason to silence a journal a machine reads (design decision 4).
 */
export function journalForSession(deps: Deps, ctx?: SessionContext): (line: string) => void {
	const mode = ctx && typeof ctx.mode === "string" ? ctx.mode : "";
	const reachesAReader = !READER_TERMINAL_MODES.includes(mode);
	return (line: string) => { if (reachesAReader) deps.log(line); };
}

type Dialogs = {
	select: (title: string, options: string[], opts?: Record<string, unknown>) => Promise<string | undefined | null>;
	confirm: (title: string, detail?: string) => Promise<boolean | undefined | null>;
	input: (title: string, placeholder?: string) => Promise<string | undefined | null>;
};

type AskOutcome = { kind: string; value: string | null; note?: string };

type AskDeps = {
	/** The host's dialogs, or null when there is no one to ask (a pipe, a --print run). */
	dialogs: (ctx: any) => Dialogs | null;
	/** True when the host is an RPC client - the bridge - where custom() answers null. */
	isRpcHost: (ctx: any) => boolean;
	/** One dialog, given up on when the caller's signal fires or the bound runs out. */
	withTimeout: <T>(what: () => Promise<T>, signal: AbortSignal | undefined, boundMs: number) => Promise<AskOutcome>;
	boundMs: () => number;
	chars: (s: unknown) => number;
};

function askDefaults(injected?: Partial<AskDeps>): AskDeps {
	const deps: Partial<AskDeps> = injected || {};
	return {
		dialogs:
			deps.dialogs ||
			((ctx: any) => {
				const d = typeof ctx?.ui?.select === "function" ? ctx.ui : null;
				if (!d) return null;
				return {
					select: (title, options, opts) => (d.ui ? d.ui.select(title, options, opts) : d.select(title, options, opts)),
					confirm: (title, detail) => d.confirm(title, detail),
					input: (title, placeholder) => d.input(title, placeholder),
				};
			}),
		isRpcHost: deps.isRpcHost || ((ctx: any) => !!ctx && (ctx.mode === "rpc" || ctx.mode === "json")),
		withTimeout:
			deps.withTimeout ||
			(async <T,>(what: () => Promise<T>, signal: AbortSignal | undefined, boundMs: number): Promise<AskOutcome> => {
				let timer: ReturnType<typeof setTimeout> | null = null;
				let onAbort: (() => void) | null = null;
				try {
					const raced: Promise<AskOutcome>[] = [
						what().then((value: any) => {
							if (value === undefined || value === null) return { kind: "no-answer", value: null };
							return { kind: "answered", value: String(value) };
						}),
						new Promise<AskOutcome>((done) => {
							// A question he has not answered yet is not a question to give up on. The wait is armed only
							// when a bound was named (core.armsWait), and the default names none: the reader answers when
							// he comes back, and the question is still open for him then. A timer armed for a number the
							// reader never named is what left a question alive with nobody waiting behind it (row 2.7).
							if (core.armsWait(boundMs)) {
								timer = setTimeout(() => done({ kind: "timed-out", value: null }), boundMs);
							}
							onAbort = () => done({ kind: "no-answer", value: null });
							if (signal) {
								if (signal.aborted) onAbort();
								else signal.addEventListener("abort", onAbort, { once: true });
							}
						}),
					];
					return await Promise.race(raced);
				} catch (error: any) {
					if (error?.message) {
						return { kind: "errored", value: null, note: String(error.message).slice(0, 200) };
					}
					return { kind: "errored", value: null };
				} finally {
					if (timer) clearTimeout(timer);
					if (signal && onAbort) signal.removeEventListener("abort", onAbort);
				}
			}),
		boundMs: deps.boundMs || (() => Infinity),
		chars: deps.chars || ((s: unknown) => Array.from(String(s || "")).length),
	};
}

// JSON Schema words, in their own case. A capital "Object" here made pi refuse a well-formed call with
// `root: expected Object, got object` - measured live, on the first question this tool was asked with.
// The lowercase shape is the one the working tools in this directory declare (openspec.ts, the parameter
// blocks), and Type.Object in the third-party package compiles to the same words.
function describeParameters() {
	const preview = { type: "string", description: "Optional markdown shown under the options, at most 1200 characters; single-select only." };
	return {
		type: "object",
		properties: {
			questions: {
				type: "array",
				minItems: 1,
				maxItems: 4,
				description: "The questions to ask (1-4): each with the complete question, a short header, and 2-4 options with a label and a description.",
				items: {
					type: "object",
					properties: {
						question: { type: "string", description: "The whole question, in the words you would say out loud. It carries no bound of the tool's own: what the reader is shown - this text, its header and the numbered options - is drawn as one chat message, and a card over that message's budget comes back refused with its length named, nobody asked halfway." },
						header: { type: "string", description: "A short heading for the question, at most 16 characters." },
						options: {
							type: "array",
							minItems: 2,
							maxItems: 4,
							items: {
								type: "object",
								properties: {
									label: { type: "string", description: "The short thing he taps, at most 60 characters." },
									description: { type: "string", description: "What choosing it means, at most 200 characters." },
									preview: preview,
								},
								required: ["label", "description"],
							},
						},
						multiSelect: { type: "boolean", description: "True when several answers are valid: the reader marks the options he wants and taps the done control once, and the marks come back as one answer." },
						preview: preview,
					},
					required: ["question", "options"],
				},
			},
		},
		required: ["questions"],
	};
}

/** The text box that follows a tap on the typed row: the same question, asked of his own words. */
function inputTitle(question: string, position: number, total: number) {
	return core.askedAbout(position, total, question) + " - answer in your own words";
}

/**
 * Ask the one question that allows several answers, and keep his marks between the steps.
 *
 * A tap on an option moves its mark and the same question comes back; the bridge draws it on the message it was
 * already on, so the reader walks through one question rather than a queue of them. Only the done control, his
 * own words, or the interface closing end it. A done tap with nothing kept is not an answer: he tapped early, so
 * the question stays open and the chat says why (change one-question-several-answers, rows 2.1-2.5).
 */
async function askSeveralAnswers(opts: { deps: AskDeps; dialogs: Dialogs; question: any; position: number; total: number; signal?: AbortSignal }) {
	const { deps, dialogs, question, position, total, signal } = opts;
	const bound = deps.boundMs();
	let chosen: string[] = [];
	let note = "";
	for (;;) {
		const outcome = await deps.withTimeout(() => dialogs.select(core.multiTitle(question, chosen, note), core.toggleOptions(question, chosen)), signal, bound);
		note = "";
		if (outcome.kind !== "answered") return { ended: "stopped", line: "", stopped: outcome.kind };
		const tapped = outcome.value || "";
		if (core.isOther(tapped)) {
			const typed = await deps.withTimeout(() => dialogs.input(inputTitle(question, position, total), "your answer"), signal, bound);
			if (typed.kind !== "answered") return { ended: "stopped", line: "", stopped: typed.kind };
			const words = (typed.value || "").trim();
			if (words === "") return { ended: "answered", line: core.refusedLine(position, total, question), stopped: "" };
			return { ended: "answered", line: core.typedLine(position, total, question, words), stopped: "" };
		}
		if (core.isDone(tapped)) {
			if (chosen.length === 0) {
				note = core.NOTHING_CHOSEN_NOTE;
				continue;
			}
			return { ended: "answered", line: core.multiAnswerLine(position, total, question, chosen, []), stopped: "" };
		}
		// Words that name none of the controls are his own, not a mis-tap. The requirement says a question
		// that allows several answers ends when he types an answer, and the marks he left behind are not
		// added to it. Measured live 2026-11-14 05:58-05:59: four of his messages were taken as answers to
		// this question and the walk swallowed every one of them, because a value that named no control
		// moved no mark and ended nothing - the reader watched a question that would not close.
		const bare = core.stripMark(tapped);
		const named = (Array.isArray(question.options) ? question.options : []).some((option: any) => core.clean(option.label) === bare);
		if (!named) {
			return { ended: "answered", line: core.typedLine(position, total, question, tapped), stopped: "" };
		}
		chosen = core.tappedChosen(question, chosen, tapped);
	}
}

/** Ask the reader, one control at a time, and write down what he chose - or why nothing came. */
export async function ask(deps: AskDeps, ctx: any, questions: any, signal?: AbortSignal) {
	const problems = core.questionsProblem(questions);
	if (problems.length > 0) {
		return { ok: false, reason: "refused", detail: "ask_user_question refused the questionnaire, nobody was asked:\n" + problems.map((p: string) => "- " + p).join("\n"), lines: [] as string[] };
	}

	const dialogs = deps.dialogs(ctx);
	const asked = Array.isArray(questions) ? questions : [];
	if (!dialogs) {
		return { ok: false, reason: "no-host", detail: "ask_user_question: this run has no interface attached, so nobody was asked - 0 of " + asked.length + " questions reached the reader.", lines: [] as string[] };
	}

	const bound = deps.boundMs();
	const total = asked.length;
	const lines: string[] = [];
	let stopped: string | null = null;

	for (let i = 0; i < total; i++) {
		const question = asked[i];
		const position = i + 1;

		if (!question.multiSelect) {
			const outcome = await deps.withTimeout(() => dialogs.select(core.questionTitle(question), core.selectOptions(question)), signal, bound);
			if (outcome.kind === "answered" && !core.isOther(outcome.value)) {
				lines.push(core.answerLine(position, total, question, outcome.value));
				continue;
			}
			if (outcome.kind === "answered" && core.isOther(outcome.value)) {
				const typed = await deps.withTimeout(() => dialogs.input(inputTitle(question, position, total), "your answer"), signal, bound);
				if (typed.kind !== "answered") {
					stopped = typed.kind;
					break;
				}
				if ((typed.value || "").trim() === "") {
					lines.push(core.refusedLine(position, total, question));
					continue;
				}
				lines.push(core.typedLine(position, total, question, typed.value));
				continue;
			}
			stopped = outcome.kind;
			break;
		}

		// Several answers allowed: one question he toggles, never a yes/no per option - that queue is the shape
		// the reader answered with "I cannot answer the questions" on 2026-11-13, several questions where one was
		// asked (change one-question-several-answers).
		if (question.multiSelect) {
			const one = await askSeveralAnswers({ deps, dialogs, question, position, total, signal });
			if (one.line !== "") lines.push(one.line);
			if (one.ended === "stopped") {
				stopped = one.stopped;
				break;
			}
			continue;
		}
	}

	if (stopped) {
		const index = lines.length;
		if (index < total) lines.push(core.stoppedLine(index + 1, total, asked[index], stopped));
		for (const line of core.notAskedRest(asked, index + 1)) lines.push(line);
		return { ok: false, reason: stopped, detail: lines.join("\n"), lines };
	}
	return { ok: true, reason: "answered", detail: lines.join("\n"), lines };
}

function askDoorTool(deps: AskDeps) {
	return {
		name: "ask_user_question",
		label: "Ask the reader",
		description:
			"Ask the reader one or more structured questions during execution and get his choice back as a tap: it is the tool for a decision that is his to make - a preference, a confirmation, a choice between options - and not for a fact this project can answer, because a fact in the code, the journal or a search is one read away and asking him costs an interruption. Each question becomes a control he answers by tapping, with a typed row last. Never write the question into prose instead of calling this tool, and never write a tool call out as text: prose has no buttons where the reader is reading, and a run that ends on a written-out call reaches him with no answer at all. Use multiSelect when several answers are valid - the reader taps the options he wants, which mark themselves, and taps \"Done - send these\" once; the choices come back as one answer. Every question needs 2-4 options, each an object with both fields written as typed - `options: [{ label: \"Archive it\", description: \"the change is filed and stops being worked\" }]` - never a bare string, and `label` never spelled `text`. options[].preview markdown is for an option that weighs better side by side; previews are single-select only. In a run whose harness gives no direct tool calls this is a call made from inside the script as `tools.ask_user_question({...})`, and it behaves the same there. A question written as answer text instead calls nothing. The questionnaire is measured before anyone is asked: a field over the bound its own parameter names refuses the whole call, and the refusal names the field and the length that went over. The question text carries no bound of the tool's own - the card the reader is shown is measured at the chat as one message, and a card over that budget comes back refused with its length named.",
		promptSnippet: "Ask the reader a question and get his choice back as a tap.",
		promptGuidelines: [
			"Ask once, with everything grouped into 1-4 questions, before the work that would go the wrong way without the answer.",
			"A question waits without a time limit: it stays open until he answers, so a run that stands waiting on one is waiting, not stuck, and an unanswered question is not a reason to ask him the same thing twice.",
			"Never write the question as prose and never write a tool call out as text - only this call reaches the reader, and a run that ends on a written-out call ends with nothing in his hands.",
			"Put the consequence in the description and keep the label short: the label is what he taps, and it lives inside a button.",
			"His answer arrives as text, not as fields: one line per question, in the order asked, and the line ends in the label he tapped or in the words he typed; a question that got nothing names why. Read that text - the call hands no answer field to reach for.",
		],
		parameters: describeParameters(),
		async execute(_id: string, params: Record<string, unknown>, signal: AbortSignal | undefined, _onUpdate: unknown, ctx: any) {
			// `questions` crosses the pi boundary untyped; ask() is where it is decoded, and it answers with words
			// when the shape is wrong rather than throwing.
			const outcome = await ask(deps, ctx, params.questions, signal);
			const askedCount = Array.isArray(params.questions) ? params.questions.length : 0;
			const details = {
				ok: outcome.ok,
				reason: outcome.reason,
				questions: askedCount,
				answered: outcome.lines.length,
				custom_row: "every question gets a typed row; over a pipe it is one more text box, never a terminal call",
				previews: deps.isRpcHost(ctx) ? "folded into the question text - the host has no side pane" : "shown beside the options",
			};
			return { content: [{ type: "text", text: outcome.detail }], details };
		},
	};
}

/** What a child process started by a tool answers with: the exit, the two streams, whether a bound ended it, and
 * the words of the error when it never started. The same shape the workbench unit reads, because both units
 * install the same runner. */
export type RunResult = {
	code: number | null;
	stdout: string;
	stderr: string;
	killed: boolean;
	failedToStart: string | null;
};

/** The seam of this unit: the machine readings, the marker that outlives the process, the clock, and the words the
 * answers are written with. Everything arrives as an argument, so a test crosses a ten-minute window by moving a
 * number and never by waiting. */
export type Deps = AskDeps & {
	/** One journal of this process, for what a guard refused and for what it measured. */
	log: (line: string) => void;
	now: () => number;
	/** The directory the calling process works in: the key of the restart window. */
	cwd: () => string;
	/** A journal window belongs to journalctl and a unit's stamps to systemctl; handing either to another
	 * program's argument line is the bug that made every reading on this machine answer "unknown command". */
	runProgram: (argv: string[], timeoutMs: number, signal?: AbortSignal, cwd?: string) => Promise<RunResult>;
	/** One JSON file read back, or null when it is not there or does not parse. The shape of the marker
	 * is checked where it is read, never assumed. */
	readJson: (p: string) => ({ [key: string]: unknown } | null);
	writeJson: (p: string, value: unknown) => void;
	/** Where the accepted ask of a host restart is remembered, outside this process (D4). */
	restartMarkerFile: () => string;
	selfRestartWindowMs: number;
	/** What this process reports about its own tools - registered and declared - or null when it answers neither. */
	sessionToolInventory: () => { registered: { name: string; exposure: string; source: string }[]; declared: string[] } | null;
	/** pi's own word for the mode this session runs in, read when a tool's reach is decided. */
	sessionMode: () => string;
};

export function defaultDeps(): Deps {
	return {
		...askDefaults({}),
		log: (line: string) => { console.error(line); },
		now: () => Date.now(),
		cwd: () => process.cwd(),
		runProgram: (argv: string[], timeoutMs: number, signal?: AbortSignal, cwd?: string) => runProgram(argv, timeoutMs, signal, cwd),
		readJson: (p: string) => {
			try {
				const parsed = JSON.parse(readFileSync(p, "utf8"));
				return parsed && typeof parsed === "object" ? (parsed as { [key: string]: unknown }) : null;
			} catch {
				return null;
			}
		},
		writeJson: (p: string, value: unknown) => {
			try {
				mkdirSync(dirname(p), { recursive: true });
				writeFileSync(p, JSON.stringify(value));
			} catch {
				/* the next ask reads the marker back and refuses, naming the path that did not take it */
			}
		},
		// One derivation of this path for both units, and the same two ingredients the bridge's Go side derives
		// its key from; a marker one side writes and the other looks for is a guard that never fires.
		restartMarkerFile: () => restartMarkerFileOf(process.env, process.cwd()),
		selfRestartWindowMs: envInt("PIBOT_SELF_RESTART_WINDOW_MS", DEFAULT_SELF_RESTART_WINDOW_MS),
		sessionToolInventory: () => null,
		sessionMode: () => "",
	};
}

// A caller that wants the machine's own answers (a live pi process, a driver script) passes what it wants to
// override and nothing else.
export function makeDeps(overrides?: Partial<Deps>): Deps {
	return { ...defaultDeps(), ...(overrides || {}) };
}

/**
 * The one restart a run is allowed to reach (change the-agent-restarts-its-own-host).
 *
 * Two restarts exist in this project and the tool names the difference: the reader's command rebuilds the
 * binary and restarts `pibot.service`, which takes the bridge and every agent host in its control group
 * (`KillMode=mixed`, pinned at internal/app/unit_window_test.go:157); this one ends the host process that is
 * answering one chat, which is the reload a session needs when it changed its own extension code. Measured
 * 2026-11-14, the day this was written: six service restarts in one day (`journalctl --user -u pibot.service
 * --since today`) to get new extension text read by one session, while three chats were being served, and the
 * process answering this session began at 10:59:03 carrying the extension text of 10:59 while the installed
 * copy was rewritten at 16:36:20.
 *
 * The mechanism is pi's own `ctx.shutdown()` (docs/extensions.md), not a signal: in RPC mode - how the bridge
 * runs the host, `--mode rpc` at internal/agent/pi/client.go:272 - the request waits for the command being
 * handled or for the active run to settle. A kill from a shell would do the opposite: the bridge stops a host
 * by signalling its process group (internal/agent/pi/client.go:298), so a kill from inside a run would cut the
 * answer and reach the reader as `Agent process exited unexpectedly` (internal/pi/manager.go:986). So the ask
 * arms the act here, and `agent_settled` - pi's final, notification-only boundary - makes the one request.
 */
export type HostRestartState = { armed: boolean; requested: boolean };

export function makeHostRestartState(): HostRestartState {
	return { armed: false, requested: false };
}

function clockWords(ms: number): string {
	const s = Math.max(0, Math.round(ms / 1000));
	return s < 60 ? s + "s" : Math.floor(s / 60) + "m" + (s % 60) + "s";
}


/** The next session of this conversation, asked for by the run that ends before it exists (row 3.1). */
export type HandoffState = {
	armed: boolean;
	command: string;
	reason: string;
	at: number | null;
};

export function makeHandoffState(): HandoffState {
	return { armed: false, command: "", reason: "", at: null };
}

// The bounds of the ask, measured the way this machine measures the bounds it was burned by: the command is the
// whole of what travels to the next session, so it is carried as written or the call is refused naming the bound.
export const HANDOFF_ENTRY_TYPE = "pibot:session-handoff";
const HANDOFF_COMMAND_BOUND = 4000;
const HANDOFF_REASON_BOUND = 200;
const HANDOFF_LOG = "hand-off:";

function startNextSessionTool(deps: Deps, handoff: HandoffState) {
	return {
		name: "next_session",
		label: "Ask the bridge to open this conversation's next session with a command",
		description:
			"Hand a piece of work to the session that comes after this one. The act is" +
			" the bridge's, never this process's: at this run's ending the bridge ends" +
			" the host of this conversation and raises a fresh session of the same" +
			" conversation whose first prompt is your command, tagged in its own words as" +
			" the bridge's. The moment is after this run ends - never during it: this" +
			" process keeps answering until its run settles, and nothing you are asked to" +
			" do here is done by the session you name. Use it to separate a session that" +
			" changes code from a session that checks it, or to carry on work this run" +
			" cannot finish inside itself. What this tool never does: it starts no session," +
			" ends no process, reaches no other chat and no service, waits for nothing, and" +
			" never reads the answer of the session it asks for. The command is required," +
			" carried whole, and bounded at " + HANDOFF_COMMAND_BOUND + " runes; a blank" +
			" one is refused because there is then nothing to hand over.",
		promptSnippet: "Ask the bridge to open this conversation's next session with your command as its first prompt; the act is the bridge's, after this run ends.",
		promptGuidelines: [
			"Say out loud in your answer that the next session, not this one, will do the work, and what you expect it to report. This run keeps going after the ask: arming it changes nothing about what you do now.",
		],
		parameters: {
			type: "object",
			properties: {
				command: { type: "string", description: "Required. What the next session is to begin with, in your own words - it arrives as that session's first prompt, whole. Up to " + HANDOFF_COMMAND_BOUND + " runes; blank or absent is refused." },
				reason: { type: "string", description: "Optional. Why this belongs to a session that does not exist yet (up to " + HANDOFF_REASON_BOUND + " characters). It travels with the ask for whoever reads the record; nothing branches on it." },
			},
		},
		async execute(_id: string, params: Record<string, unknown>, _signal?: AbortSignal, _onUpdate?: unknown, ctx?: SessionContext) {
			const journal = journalForSession(deps, ctx);
			const raw = params && typeof params.command === "string" ? params.command : "";
			const command = raw.replace(/\s+/g, " ").trim();
			const reason = String(params?.reason || "").replace(/\s+/g, " ").trim().slice(0, HANDOFF_REASON_BOUND);
			if (handoff.armed) {
				journal(HANDOFF_LOG + " refused: this session already armed an order, so a second command was not taken");
				return textResult(
					"next_session: refused, and nothing new was armed. This session already armed one order, and the command standing for it is: \u00ab" + handoff.command + "\u00bb An armed order is one next session of this conversation, written once at this run's ending - a second ask would replace that command in silence, and a run that changed its mind deserves to read what it would have replaced. This tool neither overwrites nor queues: finish this run, and the order stands as it was armed. What a spent order means for the session that already carried one is the bridge's reading, not something this process can undo.",
					{ refused: true, armed: false, alreadyArmed: true, standingCommand: handoff.command },
				);
			}
			if (command === "") {
				journal(HANDOFF_LOG + " refused: no command was given, so there is nothing to hand to a later session");
				return textResult(
					"next_session: refused, and nothing was armed. The ask exists to hand a piece of work to a session that does not exist yet, and `command` was " + (raw === "" ? "absent" : "blank") + " - with no command there is nothing for that session to begin with. Send the instruction in your own words, up to " + HANDOFF_COMMAND_BOUND + " runes. `reason` stays optional.",
					{ refused: true, armed: false },
				);
			}
			if ([...command].length > HANDOFF_COMMAND_BOUND) {
				const runes = [...command].length;
				journal(HANDOFF_LOG + " refused: the command is " + runes + " runes, over the bound of " + HANDOFF_COMMAND_BOUND);
				return textResult(
					"next_session: refused, and nothing was armed. The command is " + runes + " runes, over the bound this tool holds (" + HANDOFF_COMMAND_BOUND + "), and it is carried whole rather than cut: a command trimmed by a tool is not the command its author wrote. Write it shorter, or name the file and the change you mean.",
					{ refused: true, armed: false, commandRunes: runes, bound: HANDOFF_COMMAND_BOUND },
				);
			}
			handoff.armed = true;
			handoff.command = command;
			handoff.reason = reason;
			handoff.at = deps.now();
			journal(HANDOFF_LOG + " armed: the next session of this conversation is asked for, the command is " + [...command].length + " runes" + (reason === "" ? "" : ", the reason given: " + reason) + "; the act is the bridge's, at this run's ending");
			return textResult(
				"next_session: armed. Nothing is opened by this call and nothing ends: the ask is this session's, and the act that carries it out is the bridge's - at this run's ending it ends the host of this conversation and raises a fresh session of it, whose first prompt is the command below, tagged as the bridge's own words. That moment is after this run ends, never during it, and this run keeps going: you are not being asked to stop, and the work you name will not be done by you now.\n" +
					"The command, carried whole: \u00ab" + command + "\u00bb" + (reason === "" ? "" : "\nWhy it belongs to a later session: " + reason) + "\n" +
					"What this never does: no session is started here, no process is ended here, no other chat or any service is reached, nothing is waited for, and the answer of that next session is not read back into this one.",
				{ refused: false, armed: true, commandRunes: [...command].length, reason: reason, at: new Date(handoff.at).toISOString() },
			);
		},
	};
}

function selfRestartTool(deps: Deps, host: HostRestartState) {
	return {
		name: "restart_host",
		label: "End the host answering this session",
		description:
			"End the host process that is answering this session, so the reader's next" +
			" message is read by a fresh process on the code the machine has already" +
			" installed. The operator's restart command rebuilds the binary and restarts" +
			" the service, taking the bridge, every other chat and every run in flight" +
			" with it; this tool rebuilds nothing and reaches nothing outside the" +
			" calling process: no build, no service manager, no signal to the bridge," +
			" the daemon, or another chat's host. What this never reloads is the Go code" +
			" of the bridge itself: that is the reader's restart command, and the" +
			" description says so because the tool cannot. The reader's standing word of" +
			" 2026-11-17 is that the session may restart itself as often as the work" +
			" needs, so the ask is not one to beg for each time; the tool cannot check" +
			" that the work needed it, so the guard it holds is a window - one accepted" +
			" ask per project directory per ten-minute window, overridable by" +
			" PIBOT_SELF_RESTART_WINDOW_MS - written to a marker outside this process," +
			" because the process that restarted must not restart again in a loop. The" +
			" host is not ended at the ask: the ask arms it, and pi's own settle" +
			" boundary makes the single request, so the answer in flight reaches the" +
			" reader first. That is not proof a process ended: pi waits for a moment" +
			" when no command is in flight and the session is idle, so which copy the" +
			" next process loaded is a reading, not an assumption - name the installed" +
			" copy's md5 against the start time of the process now answering, and read" +
			" back after the restart that it happened. Do not leave a question open in" +
			" the chat when the host ends: the bridge closes it as a refusal the moment" +
			" the process that asked it is gone.",
		promptSnippet: "End the agent host answering this session so the next message runs on the code already installed; never the service, never another chat.",
		promptGuidelines: [
			"After any restart, read back that it happened: the installed copy's md5 against the start time of the process now answering, and say that pair in the report. Measured 2026-11-17: an ask armed at 11:11:06 asked pi to shut down at 11:11:35, and the host started at 10:03:52 was still answering the same chat at 11:26.",
		],
		parameters: {
			type: "object",
			properties: {
				note: { type: "string", description: "Optional: the reader's ask in his own words, in one sentence. It is written into the marker and into the journal line so the restart has a reason attached that outlives this process; nothing branches on it, and leaving it out changes nothing about what the call does." },
			},
		},
		async execute(_id: string, params: Record<string, unknown>, _signal?: AbortSignal, _onUpdate?: unknown, ctx?: SessionContext) {
			const journal = journalForSession(deps, ctx);
			const where = deps.restartMarkerFile();
			const windowMs = deps.selfRestartWindowMs;
			const now = deps.now();
			const note = String(params?.note || "").replace(/\s+/g, " ").trim().slice(0, 200);
			// A marker that cannot be read back is no guard, and an ask that cannot be guarded is not taken:
			// the window is the whole of the machine-side bound, so a marker that failed to land refuses the ask
			// instead of letting the next host restart again an instant later.
			const marker = deps.readJson(where);
			if (marker && typeof marker.at === "number" && now - marker.at < windowMs) {
				const since = now - marker.at;
				const clearsAt = marker.at + windowMs;
				journal(SELF_RESTART_LOG + " refused: the accepted ask of this project directory is " + clockWords(since) + " old and the window is " + clockWords(windowMs) + "; the next ask runs after " + new Date(clearsAt).toISOString());
				return textResult(
					"restart_host: refused, and no process ended. The last accepted ask for this project directory is " + clockWords(since) + " old, and the window this machine holds is " + clockWords(windowMs) + ": the next ask runs after " + new Date(clearsAt).toISOString() + ". The marker is " + where + "; it lives outside this process because the process that restarted is the one that must not restart again, and it is keyed to the project directory, so a second session working in the same directory shares the same window.\n" +
						"What you may do: finish the turn and tell the reader the reload is waiting on the window; or ask again once it clears. What this tool never does is reach the service - a change to the bridge's own Go code is the reader's restart command, because that restart takes the bridge and every other chat with it.",
					{ refused: true, ended: false, marker: where, sinceMs: since, windowMs: windowMs },
				);
			}
			if (!ctx || typeof ctx.shutdown !== "function") {
				journal(SELF_RESTART_LOG + " refused: this harness hands the extension no shutdown request, so no process could be ended and no marker was written");
				return textResult(
					"restart_host: refused, and nothing was written or ended. This harness gives the extension no shutdown request to make (`ctx.shutdown` is absent), so there is no way for this process to end itself politely - which is the only way this tool ends a host. In a terminal session of pi the same act is Ctrl+C or the reader's /quit; under the bridge, ask again from a session pi runs for the chat.",
					{ refused: true, ended: false, markerWritten: false },
				);
			}
			deps.writeJson(where, { at: now, windowMs: windowMs, note: note });
			const written = deps.readJson(where);
			if (!written || written.at !== now) {
				journal(SELF_RESTART_LOG + " refused: the window marker at " + where + " did not read back, so the guard would not hold and no process ended");
				return textResult(
					"restart_host: refused, and no process ended. The window marker for this project directory could not be written and read back at " + where + ", and the window is the only machine-side guard this act has: an unguarded restart is one a run could repeat until the machine stops. Nothing armed, nothing ended.",
					{ refused: true, ended: false, markerWritten: false, marker: where },
				);
			}
			host.armed = true;
			journal(SELF_RESTART_LOG + " armed: the host ends at this run's settle, the marker is " + where + " at " + new Date(now).toISOString() + ", window " + clockWords(windowMs) + (note === "" ? "" : ", the ask named: " + note) + ", so the next ask for this project directory runs after " + new Date(now + windowMs).toISOString());
			return textResult(
				"restart_host: armed, nothing has ended yet. At this run's settle boundary pi will be asked to shut down - one request, made by the extension that armed it - so the answer you are writing reaches the reader before the process goes, and the session is not left marked running. The marker is at " + where + ", and the next ask for this project directory runs after " + new Date(now + windowMs).toISOString() + ".\n" +
					"Before this turn ends, in English: say that this session's host is ending and why, and that a change to the bridge's Go code is still his restart command; ask nothing of him, because a question open when the host ends is closed as a refusal; end what matters now - commits, closed task rows - because the fresh process reads the code that is installed now, and the session record with it.",
				{ refused: false, armed: true, ended: false, marker: where, at: new Date(now).toISOString(), windowMs: windowMs },
			);
		},
	};
}

/**
 * The settle boundary: one shutdown request, and only for an ask this process armed (D3).
 *
 * `agent_settled` is pi's final, notification-only event: "use it for status integrations that need to know Pi
 * will not continue running automatically" (docs/extensions.md). Asking there rather than in the tool handler is
 * what keeps the reader's answer: a shutdown requested inside a tool call is deferred only until that call's
 * response, and the answer is the message that comes after it.
 */
export function hostSettledGuard(deps: Deps, host: HostRestartState) {
	return async function onSettled(_event: unknown, ctx: SessionContext): Promise<unknown> {
		const journal = journalForSession(deps, ctx);
		if (!host.armed || host.requested) return undefined;
		if (!ctx || typeof ctx.shutdown !== "function") {
			journal(SELF_RESTART_LOG + " the run settled with the ask armed, but this harness hands the extension no shutdown request: nothing ends");
			return undefined;
		}
		host.requested = true;
		journal(SELF_RESTART_LOG + " the run settled with the ask armed: pi is asked to shut down now, and the reader's answer went out before it");
		ctx.shutdown();
		return undefined;
	};
}

/**
 * send_file: ask the bridge to deliver one file to the reader's chat (change agent-sends-a-file-to-the-chat).
 *
 * The ask travels as this extension's own entry, the way pibot:run-ending and the session handoff order travel:
 * pi.appendEntry persists it AND emits entry_appended on the stream the bridge reads, so one write is durable and
 * in reach of the living bridge at the same time. The tool answers what it knows - the ask stands written - and
 * no delivery outcome: appendEntry has no answer path, and the outcome of the send belongs to the chat and the
 * bridge's journal. The guards an ask travels through under stand in send-file-core.js; the chat re-checks the
 * file against its own project and the transport's budgets at delivery time, where those facts live.
 */
function sendFileTool(deps: Deps, pi?: Pick<PiHost, "appendEntry">) {
	return {
		name: "send_file",
		label: "Send a file to the reader",
		description:
			"Ask the bridge to deliver one file to the reader's chat as a document carrying the file's own" +
			" name on disk, with an optional caption shown under it. Use it to hand the reader a finished" +
			" artifact - a report, an image, a generated file - and never for text the reader can read in the" +
			" answer itself. The ask is fire-and-forget: the tool writes it into the session's record and the" +
			" bridge carries it from there, so the call answers that the ask stands written and nothing about" +
			" whether the file arrived - the outcome belongs to the chat and the bridge's journal, and a run" +
			" that needs the reader's answer to it asks with ask_user_question. The call refuses before writing" +
			" anything when the path names no file that stands, and every refusal arrives as a tool error, so" +
			" the refused call reads as failed rather than completed. At the chat the guards the file listing already" +
			" holds apply to this ask too: a file over the transport's send budget, a file outside the chat's" +
			" project directory, or a caption over Telegram's 1024-character bound is refused there, by name," +
			" in the journal. Only a session the bridge carries can be asked through: a terminal session of the" +
			" agent program is refused, naming that no chat listens.",
		promptSnippet: "Deliver one file to the reader's chat as a document under its own name.",
		parameters: {
			type: "object",
			properties: {
				path: { type: "string", description: "The file to deliver, as it stands on disk: a path the machine can stat. A missing path or a directory is refused by name, and nothing is written." },
				caption: { type: "string", description: "Short text shown under the document, at most 1024 characters - Telegram's own bound for one document caption; one over it is refused at the chat, by name, not cut." },
			},
			required: ["path"],
		},
		async execute(_id: string, params: Record<string, unknown>, _signal?: AbortSignal, _onUpdate?: unknown, ctx?: any) {
			const pathProblem = sendFileCore.pathProblem(params || {}, (p: string) => statSync(p));
			if (pathProblem !== "") return { ...textResult("send_file refused: " + pathProblem, { ok: false, reason: "path" }), isError: true };
			const session = sendFileCore.sessionProblem(ctx?.mode, pi);
			if (session !== "") {
				// The harness that offers no appendEntry is named in the journal too: the reader's next question
				// about this ask is answered by exactly that line, as it is for the handoff order's refusal.
				if (session.includes("appendEntry")) journalForSession(deps, ctx)("send-file: not written: " + session);
				return { ...textResult("send_file refused: " + session, { ok: false, reason: "session" }), isError: true };
			}
			const entry = sendFileCore.askEntry(params || {}, deps.now());
			try {
				(pi as Pick<PiHost, "appendEntry">).appendEntry?.(sendFileCore.SEND_FILE_ENTRY_TYPE, entry);
			} catch (e: unknown) {
				return { ...textResult("send_file refused: the entry could not be appended to the agent's record - " + (e instanceof Error ? e.message : String(e)), { ok: false, reason: "write" }), isError: true };
			}
			journalForSession(deps, ctx)("send-file: written: one " + sendFileCore.SEND_FILE_ENTRY_TYPE + " entry carrying " + entry.path + " at " + new Date(entry.at).toISOString() + ", where the bridge reads it");
			return textResult("The ask to deliver " + entry.path + " to the reader's chat stands written into the session's record; the bridge carries it from there. The outcome of the send is not visible from this session: it belongs to the chat and the bridge's journal.", { ok: true, reason: "written", path: entry.path });
		},
	};
}

export function buildTools(deps: Deps, host: HostRestartState = makeHostRestartState(), mode: string = SCRIPT_ONLY_MODE, handoff: HandoffState = makeHandoffState(), pi?: Pick<PiHost, "appendEntry">) {
	// The journal reader. Everything in it is a question asked of the machine's own journal and unit files: it
	// starts nothing, stops nothing, restarts nothing - the reading of a control is the operator's or the
	// reader's named word, and this tool holds no such word. Its reason for existing is measured: 23 hand-built
	// journalctl calls in one session (2026-11-16), one false positive where a phrase the agent had written into
	// a log payload was counted as an event, and one restart armed on the belief that the unit rebuilt the binary
	// it starts when it did not.
	const serviceJournalTool = {
		name: "journal",
		label: "Read a unit's journal and its running artifact",
		description:
			"Ask one systemd unit what its journal says and what artifact its process" +
			" actually runs. `state`: the unit's stamps - the artifact ExecStart names" +
			" and when it was written, whether ExecStartPre or ExecStartPost builds" +
			" anything as the unit starts, when the process became active, and the" +
			" verdict on whether the artifact on disk is newer than the process started" +
			" from it: the question a deploy must answer before anyone calls a fix live." +
			" It also names the revision stamped into the artifact (read by `go version" +
			" -m`), and the same pair on the agent side, which says which copy of this" +
			" tool's own surface the answering process loaded. `units`: which units" +
			" match a name or are not active. `find`: the lines matching a pattern in a" +
			" window, and with `around=N` the lines either side of the match it found," +
			" with the window named. `count`: how many matched, measured over the window" +
			" read. `tail`: the window's last lines. `fold`: repetition collapsed - one" +
			" group per distinct line shape, with its count and first and last time." +
			" Every answer names the window it read and the number it measured. With" +
			" `marker` the state reading counts that string in the bytes of the artifact" +
			" on disk, never the running process, and says so when the artifact cannot" +
			" be read. The reading anchors on the line's own text by default: a match" +
			" inside quoted payload material is dropped, and the answer names how many" +
			" it dropped - without that guard a grep once answered 1 for a closing that" +
			" had never happened. Where the machine's own installed agent files - the" +
			" extension, the skills, the rules file - come from is `agent_files`, not" +
			" this tool: that tool names the source checkout and the installed-to-source" +
			" map.",
		promptSnippet: "Read a systemd unit's journal and running artifact: measured counts, bounded lines, folded repetition, and whether the restart would carry what is on disk.",
		promptGuidelines: [
			"Before reporting that a fix is live, ask state: the answer carries the artifact's build time, the unit's own start stamps, and whether the unit builds anything at start - a supervisor that runs a plain binary will keep running the old one across a restart.",
			"Ask count before find, and read the answer's numbers rather than a list: a shown list is capped and its length is not the number of matches, and an answer that says \"at least\" means the ceiling was reached.",
			"The anchored reading is the default, so read the answer's dropped count before doubting its matched count; ask with `unanchored` only when the payload quoted inside the line is itself the question.",
		],
		parameters: {
			type: "object",
			properties: {
				action: { type: "string", enum: [...JOURNAL_ACTIONS], description: "What to ask: state (the unit and its artifact), units (which units match or are not active), find (matching lines, or the lines either side of a match when asked with around), count (how many matched), tail (the window's last lines), fold (repetition collapsed into counted groups)." },
				unit: { type: "string", description: "The unit to ask about, for example pibot.service or nginx. For units it is an optional name filter." },
				scope: { type: "string", enum: ["user", "system"], description: "Which journal to read: the user manager's (`--user`, the default here) or the system one, for a unit that runs under the system manager rather than this user's." },
				since: { type: "string", description: "Window start, in journalctl's own words: '1h', '30min', '2026-11-16 11:40'. Default 1h; the answer names the window it read." },
				until: { type: "string", description: "Window end, in the same journalctl words ('now' by leaving it out, or '2026-11-16 12:30'). The answer names the window it actually read." },
				pattern: { type: "string", description: "What to look for, as a regular expression (journalctl --grep) unless fixedString is set. Required for find and count." },
				fixedString: { type: "boolean", description: "Read pattern literally and match it in this tool rather than in journalctl; the answer says that it did." },
				unanchored: { type: "boolean", description: "Ask for the reading that counts a match inside quoted payload material as a match. The anchored reading is the default: it drops those lines and names how many it dropped, because a payload the line quotes is not the event the line reports." },
				exclude: { type: "string", description: "A regular expression for lines to leave out, reported as excluded rather than silently dropped." },
				cap: { type: "number", description: "Lines to show (default 40, hard bound 200). The count of matches is stated separately and is not this number." },
				maxChars: { type: "number", description: "Per-line bound (default 240, hard bound 2000). A longer line arrives cut, with its full length named." },
				ceiling: { type: "number", description: "How many lines of the window are read at all (default 4000). Reaching it makes the answer say 'at least'." },
				around: { type: "number", description: "For find only: how many lines to take on each side of the match it found (default 3, hard bound 20); the lines either side are what turn one match into a sequence the agent can read as a run, and the answer names the window it read them from." },
				marker: { type: "string", description: "For `state` only: a string to count in the bytes of the artifact ExecStart names. The answer names the artifact path, its size and the count; the reading is of the file on disk and never of the running process, and an artifact that cannot be read says so." },
			},
		},
		async execute(_id: string, params: Record<string, unknown>, signal?: AbortSignal, _onUpdate?: unknown, _ctx?: any) {
			const answer = await journalAnswer(String(params?.action || ""), params as Record<string, unknown>, {
				// The journal readings start the programs they name - journalctl for a window, systemctl for a unit's
			// stamps - instead of handing them to the OpenSpec binary's argument line (row 1.3).
			runCli: (argv: string[], timeoutMs?: number, sig?: AbortSignal, cwd?: string) => deps.runProgram(argv, timeoutMs || 30000, signal || sig, cwd),
				stat: async (p: string) => { try { const st = statSync(p); return { mtimeMs: st.mtimeMs, size: st.size }; } catch { return null; } },
				// The marker reading counts bytes of the artifact ExecStart names (row 3.1). A Buffer arrives, not a
				// string: a text read would lose the bytes a decoder refused and quietly change what was counted.
				readBytes: async (p: string) => { try { return readFileSync(p); } catch { return null; } },
				readFile: async (p: string) => readFileSync(p, "utf8"),
				// Row 1.2: the state answer also carries the agent side of the deploy question - the copy of this
				// surface the answering process loaded, with its digest and write time beside the process start.
				agentSurface: agentSurfaceInfo(),
			});
			const refused = /^unknown action/.test(answer);
			return textResult(answer, { action: String(params?.action || ""), unit: String(params?.unit || ""), scope: String(params?.scope || "user"), refused: refused });
		},
	};
	const restartOwnHost = selfRestartTool(deps, host);
	// The reach rule of decision 1 of the-rules-name-the-way-to-a-tool-not-the-tools, applied here to the tools
	// that moved: in a codemode-only session every tool this unit registers is deferred, and the mode comes from
	// the harness, not from a name this repository keeps to itself. The question tool keeps the reach its own
	// definition gives it, which is what it had while it stood beside the workbench's tools.
	const handOffTool = startNextSessionTool(deps, handoff);
	const sendFile = sendFileTool(deps, pi);
	const tools = [restartOwnHost, serviceJournalTool, handOffTool, sendFile];
	if (mode !== SCRIPT_ONLY_MODE) return tools;
	return tools.map((tool: Record<string, unknown>) => ({ ...tool, exposure: "deferred" }));
}

/**
 * The reload door of add-reader-reload-door. pi's /reload is a built-in of the interactive mode
 * (interactive-mode.js intercepts the text and calls session.reload() itself), and the RPC protocol has no
 * reload command (docs/rpc-commands.md of the installed 1.8.0, rpc-mode.js's command switch) - so the one
 * door an RPC session has into its own reload is the extension command context: ctx.reload()
 * (ExtensionCommandContext, dist/core/extensions/types.d.ts), wired to session.reload() in rpc-mode.js.
 *
 * The handler does not cut the answer in flight: pi refuses a reload mid-run ("Wait for the current response
 * to finish before reloading", agent-session.js), so the wait comes first and the reload follows - the same
 * order the bridge's /restart holds. The outcome travels the way this unit's other facts travel: one journal
 * line through journalForSession, silent on the reader's own terminal, where pi draws its reload UI itself.
 */
export function reloadCommand(deps: Deps) {
	return {
		name: "reload",
		description: "Reload this session's extensions, skills, prompts, themes and context files without ending the process",
		async handler(_args: string, ctx: any) {
			const journal = journalForSession(deps, ctx);
			if (!ctx || typeof ctx.reload !== "function") {
				journal("reload: refused - this host's command context carries no reload");
				return;
			}
			try {
				if (typeof ctx.isIdle === "function" && !ctx.isIdle() && typeof ctx.waitForIdle === "function") {
					await ctx.waitForIdle();
				}
				await ctx.reload();
				journal("reload: reloaded at " + new Date(deps.now()).toISOString());
			} catch (e) {
				journal("reload: refused - " + (e instanceof Error ? e.message : String(e)));
			}
		},
	};
}

export type PiHost = {
	registerTool: (tool: unknown) => void;
	// The command door pi's ExtensionAPI offers (dist/core/extensions/types.d.ts:1281, registerCommand).
	// Optional here because a harness that offers only tools is a session this unit must still activate on.
	registerCommand?: (name: string, options: { description?: string; handler: (args: string, ctx: any) => Promise<void> }) => void;
	on?: (name: string, handler: (event: any, ctx?: any) => Promise<unknown> | unknown) => void;
	appendEntry?: (customType: string, data?: unknown) => void;
};

function rawHarnessMode(pi: PiHost): string {
	try {
		// SAFETY: pi's host interface does not declare getSettings yet (docs/extensions.md names it, and pi's own
		// codemode extension calls it); the line below checks that it is a function before calling it, so the cast
		// only describes what that check enforces.
		const host = pi as unknown as { getSettings?: () => { codemode?: { mode?: string } } | undefined };
		return typeof host.getSettings === "function" ? String(host.getSettings()?.codemode?.mode ?? "") : "";
	} catch {
		return "";
	}
}

export default function activate(pi: PiHost, injected?: Partial<Deps>) {
	const deps = makeDeps(injected);
	const host = makeHostRestartState();
	const handoff = makeHandoffState();
	// The reader's door to the reload pi's RPC protocol carries no command for (add-reader-reload-door):
	// registered here so a "/reload" prompt arriving over RPC is consumed by the session itself, the way the
	// bridge routes every command it does not own (internal/ui/telegram/bot.go, HandlePrompt).
	if (typeof pi.registerCommand === "function") {
		const reload = reloadCommand(deps);
		pi.registerCommand(reload.name, { description: reload.description, handler: reload.handler });
	}
	// The mode is asked when the tools are registered, not when the module loads: a session resumed under its own
	// transcript restores the loadout recorded there, and a deferral decided at load time would be a claim about a
	// session that has not started yet.
	const mode = modeFromHarness(deps.sessionMode() !== "" ? deps.sessionMode() : rawHarnessMode(pi));
	pi.registerTool(askDoorTool(deps));
	for (const tool of buildTools(deps, host, mode, handoff, pi)) pi.registerTool(tool);
	if (typeof pi.on === "function") {
		// The other half of restart_host (D3): the ask arms in the tool, the request is made here, once, at
		// pi's final boundary - after the answer this run wrote has been delivered. Row 2.1 of
		// bridge-tools-and-session-handoff moved the ask and this boundary together, which is the point of the
		// split: an armed act and the hand that carries it out do not stand in two units.
		const settled = hostSettledGuard(deps, host);
		pi.on("agent_settled", async (event: any, ctx: any) => settled(event, ctx));
		// Row 2.2 of bridge-tools-and-session-handoff: the run says what it reached, into the record the agent
		// keeps. pi hands this boundary the run's own messages (docs/extensions.md: event.messages are the
		// messages of that low-level run), so the measurement is made while the words are still here, and the
		// entry that carries it outlives the process that writes it.
		pi.on("agent_end", async (event: any, ctx: SessionContext) => {
			stateRunEnding(pi, deps, event?.messages || [], ctx);
			// Row 3.2 of bridge-tools-and-session-handoff (decision 3): the order a run armed is written here and
			// nowhere else - at the boundary pi hands the run's own messages, beside the statement of the ending.
			// Written from the tool call it would sit before this run's messages in the record, and the bridge
			// reads an order by where it stands after the run it belongs to.
			stateSessionHandoff(pi, deps, handoff, ctx);
		});
	}
}

// ---------------------------------------------------------------------------
// The run's own statement of how it ended (row 2.2 of bridge-tools-and-session-handoff).
// The writer of that statement is this unit; the workbench keeps only its own arrival lines.
//
// It came over from the workbench with its assertions unchanged: how a run ended is a fact the bridge reads
// across the pipe, so the unit that owns the bridge's tools owns the writer, and the entry type stays one
// spelling between this file and internal/agent/pi/run_ending_statement.go.
// ---------------------------------------------------------------------------
/**
 * The run's own statement of how it ended (run-ending-policy-belongs-to-the-extension, decisions 1 and 2).
 *
 * That a run ended, and what kind of ending it reached, is measured here and guessed across the pipe. Until
 * this change the bridge decided it, and the only record of that decision was a field in the bridge's own
 * memory (`endingPublishedFor`, git 2ff26f1). At 13:26:06 on 2026-11-17 the process of a session exited and
 * the bridge published a second, wordless ending for a draft whose run had written 2 410 runes one second
 * earlier (`emit run_end chat=123456789 draft="3" text=""`); that draft closed `refused` at 13:35:23, and the
 * reader had no answer from 13:18 onwards.
 *
 * The statement goes into the record the agent keeps about its own conversation: `pi.appendEntry` persists a
 * custom entry AND emits `{"type":"entry_appended","entry":...}` on the RPC stream (docs/extensions.md,
 * docs/json.md), so one write is durable and in reach of the living bridge at the same time, and a custom
 * entry never enters the LLM context. The bridge keeps allocating draft ids (decision 2), so this statement
 * names the agent side's own facts and the bridge pairs it with the run it holds open.
 */
export const RUN_ENDING_ENTRY_TYPE = "pibot:run-ending";
const RUN_ENDING_LOG = "run-ending:";

// The kind names are spelled exactly as `internal/contract/run_ending.go` spells them, because the value
// crosses the pipe and the interface words its line from it: a name that drifts by one word arrives as an
// unrecognised cause and the reader is told his run was interrupted when it was not.
export const RUN_ENDING_NO_ANSWER_WORDS = "without_answer_words";
export const RUN_ENDING_CALL_NOT_EXECUTED = "call_not_executed";
export const RUN_ENDING_ABORTED = "run_aborted";

// The two shapes of tool-call markup are copied from `internal/agent/pi/protocol.go:468-469`, where they are
// dated to the assistant texts recorded in this machine's session files on 2026-11-08, so that the reading
// made here and the reading made across the pipe call the same text what it is. The matching pair is written
// without the `g` flag on purpose: `String.prototype.replace` wants the global patterns, while `RegExp.test`
// with a `g` pattern advances `lastIndex` and answers differently on the next call - Go's `MatchString` has
// no such state, and a shared-looking pattern would quietly disagree with the Go rule it mirrors.
const answerToolCallBlocks = /<(?:tool_call|tool_result|antml:tool_call|antml:function_calls?)\b[\s\S]*?(?:<\/(?:tool_call|tool_result|antml:tool_call|antml:function_calls?)>|$)/g;
const answerToolCallFragments = /^[ \t]*<\/?(?:function|parameter|invoke|antml:[a-z_]+|tool_call|tool_result)\b.*$/gm;
const answerToolCallBlockMatch = /<(?:tool_call|tool_result|antml:tool_call|antml:function_calls?)\b/;
const answerToolCallFragmentMatch = /^[ \t]*<\/?(?:function|parameter|invoke|antml:[a-z_]+|tool_call|tool_result)\b/m;

/** The words a run really wrote as its answer: call markup out, the harness stop marker out, what is left trimmed. */
function answerWords(text: string): string {
	const noBlocks = text.replace(answerToolCallBlocks, "");
	const noFragments = noBlocks.replace(answerToolCallFragments, "");
	// The marker line is the harness's own closer, written into the streamed answer (the interface strips the
	// same line in `stripSynthesizedStopMarker`), and a run left with nothing but it wrote no answer.
	return noFragments.split("\n").filter((line) => !line.trim().startsWith("\ud83c\udfc1")).join("\n").trim();
}

function carriesCallMarkup(text: string): boolean {
	return answerToolCallBlockMatch.test(text) || answerToolCallFragmentMatch.test(text);
}

// The stop reasons pi spells for a run that reached its end on its own. The set is copied from
// `EndingKind` in `internal/agent/pi/protocol.go`, whose own comment says the exclusions of the measurement it
// splits were kept unchanged: a run the reader stopped, an interrupted run and an errored run each already
// have their own handling on this machine.
const finishedStopReasons = new Set(["stop", "end_turn", "end", "completed", "finalized", "eos", ""]);

/** Which ending this run reached, measured on the words it ended with rather than on the words it wrote along the way. */
function runEndingKind(stopReason: string, words: string, markup: boolean): string {
	const reason = String(stopReason || "").trim().toLowerCase();
	// pi spells an aborted run's stop reason "aborted" and carries "This operation was aborted" beside it -
	// measured 2026-11-09 at 16:08:36, 16:30:46 and 16:34:09, each seconds after a restart this bridge asked
	// for (the pair is dated in `internal/contract/run_ending.go`). A run stopped mid-work owes the reader a
	// resume, not a request for words, so this is asked before the words are looked at.
	if (reason === "aborted") return RUN_ENDING_ABORTED;
	if (words !== "") return "";
	if (markup) return RUN_ENDING_CALL_NOT_EXECUTED;
	return finishedStopReasons.has(reason) ? RUN_ENDING_NO_ANSWER_WORDS : "";
}

export type RunEndingStatement = {
	/** Which kind of ending this run reached, spelled as `internal/contract/run_ending.go` spells it; empty for a run that wrote its answer. */
	kind: string;
	/** Whether the run wrote answer words - the fact the bridge must not re-measure from the text it happens to hold. */
	wroteAnswer: boolean;
	/** pi's own word for why the run stopped, carried unchanged so a journal line can quote it. */
	stopReason: string;
	/** How many runes the answer ran to: the 13:26:05 and 13:26:06 pair is quoted in runes, and a count travels better than a sentence. */
	answerRunes: number;
	/** Whether an accepted self-restart ask stands for this project directory, read from the marker that outlived the host it ended. */
	restartAsked: boolean;
	/** The moment this statement was written, on the clock this process reads. */
	at: number;
};

/** The run's own words and pi's own word for why it stopped, read out of the messages this boundary was handed. */
function runAnswerText(messages: any[]): { text: string; stopReason: string } {
	let text = "";
	let stopReason = "";
	for (const m of messages || []) {
		if (!m || m.role !== "assistant") continue;
		if (typeof m.stopReason === "string") stopReason = m.stopReason;
		for (const c of (Array.isArray(m.content) ? m.content : [])) {
			if (c && c.type === "text" && typeof c.text === "string") text += c.text;
		}
	}
	return { text: text, stopReason: stopReason };
}

/** Whether the marker of an accepted self-restart ask still stands for this project directory at `at`. */
function restartAskStands(deps: Deps, at: number): boolean {
	if (typeof deps.restartMarkerFile !== "function" || typeof deps.readJson !== "function") return false;
	const where = deps.restartMarkerFile();
	if (!where) return false;
	const marker = deps.readJson(where);
	return !!(marker && typeof marker.at === "number" && at - marker.at < deps.selfRestartWindowMs);
}

/**
 * Measure one run's ending out of the messages pi handed this boundary.
 *
 * The assistant message is read the way the agent's own record writes it (`role`, `stopReason`, `content`
 * blocks of type `text`) - the same description `internal/agent/pi/protocol.go` reads that record with, so
 * the live reading and the record reading start from one shape of a message.
 */
export function runEndingStatement(deps: Deps, messages: any[]): RunEndingStatement {
	const got = runAnswerText(messages);
	const words = answerWords(got.text);
	const at = deps.now();
	// The marker, not this process's memory, is the fact: it is what outlived the host an accepted ask ended
	// (git 7b28cb6), so the statement repeats what the marker says instead of what this run remembers.
	return {
		kind: runEndingKind(got.stopReason, words, carriesCallMarkup(got.text)),
		wroteAnswer: words !== "",
		stopReason: got.stopReason,
		answerRunes: [...words].length,
		restartAsked: restartAskStands(deps, at),
		at: at,
	};
}

/**
 * Write this run's statement into the record the agent keeps, and say out loud when that cannot happen.
 *
 * Two shapes of failure are named rather than swallowed: a harness that offers no `appendEntry` at all (the
 * degradation case `layer-boundaries` requires be recorded, not hidden), and an entry write that the agent's
 * own record refuses. Neither is allowed to take the rest of this boundary down with it - the same handler
 * also carries the arrival line the settle probe writes, and the next boundary marks the ends a session did
 * not name - and neither is allowed to pass silently, because the bridge's next question about this run
 * ("did the agent side say how it ended?") is answered by exactly this entry.
 */
/**
 * Write the order this run armed into the record the agent keeps, once, and say out loud when it cannot.
 *
 * Only an armed ask travels: a run that asked nothing appends nothing here, and a run whose ask was refused never
 * armed anything. The moment is the moment of the ending - the read at the next host starts from it - and an ask
 * that cannot be written is named rather than dropped, because the bridge's next question is whether an order
 * stands for this conversation at all.
 */
/**
 * The ctx is pi's own context for the session, handed to every event handler (ExtensionHandler at
 * dist/core/extensions/types.d.ts:1232). Its mode is what says whether a reader of this process's error stream
 * exists at all; row 2.2 of that change is the row that reads it. It is named with a leading underscore until then.
 */
function stateSessionHandoff(pi: PiHost, deps: Deps, handoff: HandoffState, ctx?: SessionContext) {
	const journal = journalForSession(deps, ctx);
	if (!handoff.armed) return;
	if (typeof pi.appendEntry !== "function") {
		journal(HANDOFF_LOG + " not written: this harness gives the extension no appendEntry, so the order this run armed stands in no record a later process can read");
		return;
	}
	const order = { command: handoff.command, reason: handoff.reason, at: handoff.at === null ? deps.now() : handoff.at };
	try {
		pi.appendEntry(HANDOFF_ENTRY_TYPE, order);
	}
	catch (e: unknown) {
		journal(HANDOFF_LOG + " not written: the entry could not be appended to the agent's record - " + (e instanceof Error ? e.message : String(e)));
		return;
	}
	journal(HANDOFF_LOG + " written: one " + HANDOFF_ENTRY_TYPE + " entry carrying a " + [...order.command].length + "-rune command at " + new Date(order.at).toISOString() + ", appended at this run's ending where the bridge reads it");
}

function stateRunEnding(pi: PiHost, deps: Deps, messages: any[], ctx?: SessionContext) {
	const journal = journalForSession(deps, ctx);
	if (typeof pi.appendEntry !== "function") {
		journal(RUN_ENDING_LOG + " not written: this harness gives the extension no appendEntry, so nothing states this run's ending in the agent's own record, and a bridge that later finds this process gone has only the fact of the exit to decide from");
		return;
	}
	let statement: RunEndingStatement;
	try {
		statement = runEndingStatement(deps, messages);
	}
	catch (e: unknown) {
		journal(RUN_ENDING_LOG + " not written: measuring this run's ending failed - " + (e instanceof Error ? e.message : String(e)) + ", and no statement was made about it");
		return;
	}
	try {
		pi.appendEntry(RUN_ENDING_ENTRY_TYPE, statement);
	}
	catch (e: unknown) {
		journal(RUN_ENDING_LOG + " not written: the entry could not be appended to the agent's record - " + (e instanceof Error ? e.message : String(e)));
		return;
	}
	journal(RUN_ENDING_LOG + " stated: kind=" + statement.kind + " answer=" + statement.wroteAnswer + " runes=" + statement.answerRunes + " stop=" + statement.stopReason + " restartAsked=" + statement.restartAsked + " - written into the agent's own record as a " + RUN_ENDING_ENTRY_TYPE + " entry, where a later process can read it");
}