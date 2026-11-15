// user-ask.ts - ask_user_question as pibot's own tool, so a question reaches the reader as taps.
//
// The shape rules, the bounds, the title text, the per-option yes/no plan and the answer wording live
// in user-ask-core.js, plain JavaScript under node --test. This file is glue only: the pi registration
// and the walk over the host's dialogs.
//
// WHY THIS FILE EXISTS. The tool used to come from a third-party package whose non-TUI branch asked
// every multiSelect question with ui.input - free typing, no choice shown - and whose typed-answer
// path was a ctx.cwd custom() call, which answers null the moment no terminal is attached (its own
// dist/index.js: the ui.input call, and "return custom(...)" only in the TUI branch). The bridge drives
// pi over RPC, so that is the branch taken, and the reader got a paragraph to answer with a number.
// Here the same multiSelect becomes a yes/no per option on ui.select, and the typed answer is
// ui.input on every host.
//
// The name is the one the agent already reaches for. pi documents that an extension replaces a BUILT-IN
// tool by registering its name (docs/extensions.md:2344); between two extensions claiming the same name
// it documents nothing, so this one cannot be installed alongside @juicesharp/rpiv-ask-user-question and
// be believed. The package entry in ~/.pi/agent/settings.json has to go for the reader's word to be the
// answer that comes back. The installer test proves this entry point registers the name at all.
//
// pibot's tools/agent-extensions/install.sh copies it to <dest>/user-ask/index.ts; a new pi process is
// what picks it up.

import core from "./user-ask-core.js";

type Dialogs = {
	select: (title: string, options: string[], opts?: Record<string, unknown>) => Promise<string | undefined | null>;
	confirm: (title: string, detail?: string) => Promise<boolean | undefined | null>;
	input: (title: string, placeholder?: string) => Promise<string | undefined | null>;
};

type RunResult = { kind: string; value: string | null };

export type Deps = {
	/** The host's dialogs, or null when there is no one to ask (a pipe, a --print run). */
	dialogs: (ctx: any) => Dialogs | null;
	/** True when the host is an RPC client - the bridge - where custom() answers null. */
	isRpcHost: (ctx: any) => boolean;
	/** One dialog, given up on when the caller's signal fires or the bound runs out. */
	withTimeout: <T>(what: () => Promise<T>, signal: AbortSignal | undefined, boundMs: number) => Promise<RunResult>;
	boundMs: () => number;
	chars: (s: unknown) => number;
};

export function makeDeps(injected?: Partial<Deps>): Deps {
	const deps: Partial<Deps> = injected || {};
	return {
		dialogs:
			deps.dialogs ||
			((ctx: any) => {
				const d = ctx && ctx.ui && typeof ctx.ui.select === "function" ? ctx.ui : null;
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
			(async <T,>(what: () => Promise<T>, signal: AbortSignal | undefined, boundMs: number): Promise<RunResult> => {
				let timer: ReturnType<typeof setTimeout> | null = null;
				let onAbort: (() => void) | null = null;
				try {
					const raced: Promise<RunResult>[] = [
						what().then((value: any) => {
							if (value === undefined || value === null) return { kind: "no-answer", value: null };
							return { kind: "answered", value: String(value) };
						}),
						new Promise<RunResult>((done) => {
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
					return { kind: "errored", value: null, ...(error && error.message ? { note: String(error.message).slice(0, 200) } : {}) };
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
						question: { type: "string", description: "The whole question, in the words you would say out loud." },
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
async function askSeveralAnswers(deps: Deps, dialogs: Dialogs, question: any, position: number, total: number, signal?: AbortSignal) {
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
export async function ask(deps: Deps, ctx: any, questions: any, signal?: AbortSignal) {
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
		// the reader answered with "я не могу ответить на вопросы" on 2026-11-13, several questions where one was
		// asked (change one-question-several-answers).
		if (question.multiSelect) {
			const one = await askSeveralAnswers(deps, dialogs, question, position, total, signal);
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

export default function activate(pi: { registerTool: (tool: unknown) => void }, injected?: Partial<Deps>) {
	const deps = makeDeps(injected);
	pi.registerTool({
		name: "ask_user_question",
		label: "Ask the reader",
		description:
			"Ask the reader one or more structured questions during execution and get his choice back as a tap: it is the door for a decision that is his to make - a preference, a confirmation, a choice between options - and not for a fact this project can answer, because a fact in the code, the journal or a search is one read away and asking him costs an interruption. Each question becomes a control he answers by tapping, with a typed row last. Never write the question into prose instead of calling this tool, and never write a tool call out as text: prose has no buttons where the reader is reading, and a run that ends on a written-out call reaches him with no answer at all. Use multiSelect when several answers are valid - the reader taps the options he wants, which mark themselves, and taps \"Done - send these\" once; the choices come back as one answer. Every question needs 2-4 options, each with a label (the short thing he taps) and a description (what choosing it means). Give options[].preview markdown when an option weighs better side by side - a mockup, a code snippet, a config; previews are single-select only. If one option is your recommendation, put it first and append \" (Recommended)\" to its label. In a run whose harness gives no direct tool calls this is a call made from inside the script as `tools.ask_user_question({...})`, and it behaves the same there. A question written as answer text instead calls nothing: no dialog opens, the run does not wait, and what the reader receives is your own prose where his answer should have been. The questionnaire is measured before anyone is asked: an option label over 60 characters, or its description over 200, refuses the whole call and names the length that went over - measured 2026-11-14, two calls spent on exactly that - so write the two bounds into the option rather than discovering them from the refusal.",
		promptSnippet: "Ask the reader a question and get his choice back as a tap.",
		promptGuidelines: [
			"Ask once, with everything grouped into 1-4 questions, before the work that would go the wrong way without the answer.",
			"A question waits without a time limit: it stays open until he answers, so a run that stands waiting on one is waiting, not stuck, and an unanswered question is not a reason to ask him the same thing twice.",
			"Never write the question as prose and never write a tool call out as text - only this call reaches the reader, and a run that ends on a written-out call ends with nothing in his hands.",
			"Put the consequence in the description and keep the label short: the label is what he taps, and it lives inside a button.",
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
	});
}
