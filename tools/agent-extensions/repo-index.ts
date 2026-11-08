// repo-index.ts - two tools for a coding agent over the ripwire CLI: repo_read and repo_edit.
//
// The verb table, the argument validation and the size bound live in repo-index-core.js, which
// is plain JavaScript and holds under node --test. This file is glue only: the pi registration,
// one child process per lookup, and the CLI's own refusals passed through unchanged.
//
// pibot's install.sh copies it to ~/.pi/agent/extensions/ ; a new pi process is what picks it up.

import { spawn } from "node:child_process";
import { existsSync, statSync } from "node:fs";
import core from "./repo-index-core.js";

export type RunResult = {
	code: number | null;
	stdout: string;
	stderr: string;
	killed: boolean;
	failedToStart: string | null;
};

export type Deps = {
	binary: string;
	runCli: (argv: string[], stdin: string | undefined, timeoutMs: number, signal?: AbortSignal) => Promise<RunResult>;
	readTimeoutMs: number;
	editTimeoutMs: number;
	maxAnswerBytes: number;
};

// The ceiling D8 asks for: measured answers in this repository ran up to 47 806 bytes (row 1.3),
// so one call is bounded near a half of the biggest one seen, and the sweep splits what is left.
const DEFAULT_MAX_ANSWER_BYTES = 24000;
const DEFAULT_READ_TIMEOUT_MS = 120000;
const DEFAULT_EDIT_TIMEOUT_MS = 180000;
const RESERVE_PER_PART = 320; // the lines that frame and summarise a part of a sweep
const MIN_PART_BYTES = 400; // under this a truncated answer is not worth reading

function envInt(name: string, fallback: number): number {
	const raw = process.env[name];
	if (raw === undefined) return fallback;
	const parsed = Number(raw);
	return Number.isInteger(parsed) && parsed > 0 ? parsed : fallback;
}

/** One child process, no shell: argv goes to the binary exactly as the module built it. */
export function makeRunCli(binary: string) {
	return function runCli(argv: string[], stdin: string | undefined, timeoutMs: number, signal?: AbortSignal): Promise<RunResult> {
		return new Promise<RunResult>((resolve) => {
			let child;
			try {
				child = spawn(binary, argv, { shell: false, stdio: ["pipe", "pipe", "pipe"], signal });
			} catch (err) {
				resolve({ code: null, stdout: "", stderr: String(err), killed: false, failedToStart: String(err) });
				return;
			}
			let out = "";
			let err = "";
			let killed = false;
			let settled = false;
			let startError: string | null = null;
			const finish = (code: number | null) => {
				if (settled) return;
				settled = true;
				clearTimeout(timer);
				resolve({ code, stdout: out, stderr: err, killed: killed || Boolean(signal && signal.aborted), failedToStart: startError });
			};
			const timer = setTimeout(() => {
				killed = true;
				try { child.kill("SIGKILL"); } catch (e) { /* already gone */ }
			}, timeoutMs);
			child.stdout.on("data", (d) => { out += String(d); });
			child.stderr.on("data", (d) => { err += String(d); });
			child.on("error", (e) => { startError = String(e); });
			child.on("close", (code) => finish(code));
			if (stdin !== undefined && child.stdin) {
				child.stdin.on("error", () => { /* the CLI refused before reading: exit code and stderr tell the story */ });
				child.stdin.end(stdin);
			}
		});
	};
}

export function defaultDeps(): Deps {
	const binary = process.env.PIBOT_RIPWIRE_BIN || "ripwire";
	return {
		binary,
		runCli: makeRunCli(binary),
		readTimeoutMs: envInt("PIBOT_REPO_INDEX_READ_MS", DEFAULT_READ_TIMEOUT_MS),
		editTimeoutMs: envInt("PIBOT_REPO_INDEX_EDIT_MS", DEFAULT_EDIT_TIMEOUT_MS),
		maxAnswerBytes: envInt("PIBOT_REPO_INDEX_MAX_BYTES", DEFAULT_MAX_ANSWER_BYTES),
	};
}

/**
 * Name a request well enough that the parts of a sweep are tellable apart in one answer:
 * the verb alone is not enough when the same verb ran five times with five symbols.
 */
function describeRequest(request: { verb: string; args: Record<string, unknown> }): string {
	let label = "verb " + request.verb;
	for (const key of Object.keys(request.args).slice(0, 2)) {
		const raw = String(request.args[key]).replace(/\s+/g, " ");
		label += " " + key + "=" + (raw.length > 40 ? raw.slice(0, 40) + "..." : raw);
	}
	return label.length > 90 ? label.slice(0, 90) : label;
}

function textResult(text: string, details: Record<string, unknown>) {
	return { content: [{ type: "text" as const, text }], details };
}

function joined(ran: RunResult): string {
	const both = ran.stdout && ran.stderr ? ran.stdout + "\n" + ran.stderr : ran.stdout || ran.stderr;
	return both.trim() === "" ? "(the CLI wrote nothing)" : both;
}

function objectSchema(extra: Record<string, unknown>) {
	return { type: "object", additionalProperties: true, ...extra };
}

function readParameters(verbs: string[]) {
	const verbList = verbs.join(", ");
	return {
		type: "object",
		properties: {
			path: { type: "string", description: "The repository this question is about: absolute, or relative to the working directory." },
			verb: { type: "string", enum: verbs, description: "One lookup. Verbs: " + verbList + "." },
			args: objectSchema({ description: "The verb's own arguments (symbol, task, pattern, endpoints, location, file, names, claim, expr...)." }),
			shape: objectSchema({ description: "How much comes back: rank_top, token_budget, max_tokens, limit, offset, rank_by, order, adaptive, detail, signatures_only, no_route, no_mention_boost, sections, handles, machine." }),
			calls: {
				type: "array",
				items: { type: "object", properties: { verb: { type: "string", enum: verbs }, args: objectSchema({}), shape: objectSchema({}) }, required: ["verb"] },
				description: "Several lookups in one call, answered in the order they are given.",
			},
		},
		required: ["path"],
	};
}

function editParameters(verbs: string[]) {
	return {
		type: "object",
		properties: {
			path: { type: "string", description: "The repository to change." },
			verb: { type: "string", enum: verbs, description: "replace_body overwrites one whole definition; insert_before and insert_after put text around it." },
			symbol: { type: "string", description: "The definition to address: its name, file:name to pick one, or @FILE:LINE taken from a diff, an error or a stack frame." },
			payload: { type: "string", description: "For replace_body the complete new definition, signature through closing brace. For the inserts, the text to put in. Never empty." },
			target_file: { type: "string", description: "A path substring disambiguating a same-named definition." },
			skip_post_check: { type: "boolean", description: "Skip the folded edit_check and tests. Only when another repo_edit follows immediately." },
		},
		required: ["path", "verb", "symbol", "payload"],
	};
}

async function runOne(deps: Deps, path: string, request: { verb: string; args: Record<string, unknown>; shape: Record<string, unknown> }, ceilingBytes: number, timeoutMs: number, signal?: AbortSignal) {
	const built = core.buildArgv({ path, verb: request.verb, args: request.args, shape: request.shape });
	if (!built.ok) {
		const hint = built.help && built.help.length ? " (it takes: " + built.help.join(", ") + ")" : "";
		return { ok: false, text: "REFUSED: " + built.reason + hint };
	}
	const ran = await deps.runCli(built.argv, built.stdin, timeoutMs, signal);
	if (ran.failedToStart) return { ok: false, text: "FAILED: " + deps.binary + " did not start: " + ran.failedToStart };
	if (ran.killed) return { ok: false, text: "FAILED: no answer within " + timeoutMs + " ms, the process was stopped" };
	const cut = core.truncateAnswer({ text: joined(ran), ceilingBytes });
	if (ran.code !== 0) return { ok: false, text: "REFUSED (exit " + ran.code + "): " + cut.text };
	return { ok: true, text: cut.text };
}

export function buildTools(deps: Deps) {
	const readVerbs = core.verbNames("read");
	const editVerbs = core.verbNames("edit");

	const repoRead = {
		name: "repo_read",
		label: "Repository read",
		description: "Ask this repository through the ripwire index: what is here, who calls what, what a change touches, how one variable flows, what a name is worth deleting. One call answers one lookup or a list of them.",
		promptSnippet: "Read a repository through its index: orientation, symbols, callers and uses, blast radius, one variable's flow, many lookups in one call.",
		promptGuidelines: [
			"For who-calls-this, what-touches-this or what-a-change-is-worth use repo_read (verbs callers, callees, uses, reach, affected_tests), not grep and not a whole-file read.",
			"For a literal string in the code the ordinary grep stays the answer; repo_read's search verb is for a pattern whose enclosing function you want named.",
			"Ask repo_read for several lookups in its calls array in one turn instead of several calls in a row; the answer keeps their order and names the part that failed.",
			"repo_read answers are size-bounded. When a part says what was dropped, page it (shape limit, offset, rank_top, token_budget) or narrow the verb - do not re-run the same request unchanged.",
			"When repo_read refuses, read its words: an unknown verb comes back with the list of verbs, a missing argument names the argument it needs.",
			"When a task belongs to a change in openspec/changes, ask repo_read verb docs_recall for its design and decisions before choosing between them.",
		],
		parameters: readParameters(readVerbs),
		async execute(toolCallId: string, params: Record<string, any>, signal?: AbortSignal) {
			const path = typeof params.path === "string" ? params.path : "";
			if (path === "" || !existsSync(path) || !statSync(path).isDirectory()) {
				return textResult("repo_read: path must be a repository directory, got " + JSON.stringify(params.path), { refused: true });
			}
			const requests: { verb: string; args: Record<string, unknown>; shape: Record<string, unknown> }[] = [];
			if (Array.isArray(params.calls) && params.calls.length > 0) {
				for (const one of params.calls) requests.push({ verb: one.verb, args: one.args || {}, shape: one.shape || {} });
			} else if (typeof params.verb === "string" && params.verb !== "") {
				requests.push({ verb: params.verb, args: params.args || {}, shape: params.shape || {} });
			} else {
				return textResult("repo_read: give one verb, or a calls array of them", { refused: true, verbs: readVerbs });
			}
			const ceiling = Math.floor((deps.maxAnswerBytes - RESERVE_PER_PART * requests.length) / requests.length);
			if (ceiling < MIN_PART_BYTES) {
				const most = Math.floor(deps.maxAnswerBytes / (MIN_PART_BYTES + RESERVE_PER_PART));
				return textResult("repo_read: at most " + most + " lookups in one call (the answer bound is " + deps.maxAnswerBytes + " bytes)", { refused: true });
			}
			const parts: string[] = [];
			let answered = 0;
			let failed = 0;
			for (let i = 0; i < requests.length; i += 1) {
				const label = describeRequest(requests[i]);
				const head = requests.length > 1 ? "part " + (i + 1) + " of " + requests.length + " - " + label : label;
				const ran = await runOne(deps, path, requests[i], ceiling, deps.readTimeoutMs, signal);
				if (ran.ok) answered += 1; else failed += 1;
				parts.push("--- " + head + ": " + ran.text);
			}
			const summary = requests.length > 1 ? "\n" + requests.length + " lookups: " + answered + " answered, " + failed + " refused or failed." : "";
			// details.refused means only "this call was refused whole"; a part that failed is
			// counted in failed, so the two never mean different things in the same field.
			return {
				content: [{ type: "text" as const, text: parts.join("\n") + summary }],
				details: { lookups: requests.length, answered, failed, ceilingBytes: ceiling, binary: deps.binary },
			};
		},
	};

	const repoEdit = {
		name: "repo_edit",
		label: "Repository edit",
		description: "Change one definition by address through the ripwire index: replace a whole definition, or insert text before or after it. An ambiguous address lists candidates and writes nothing.",
		promptSnippet: "Replace or insert one whole definition by address (name, file:name, or @FILE:LINE); refusals name the fix and write nothing.",
		promptGuidelines: [
			"Address a replacement with repo_edit (replace_body, insert_before, insert_after), never with a splice through bash, sed or a hand-written block edit.",
			"Before repo_edit replaces a definition, ask repo_read verb reach for its blast radius and verb people for who owns it.",
			"repo_edit payload is the whole new definition, signature through closing brace; an empty payload is refused, never read as a deletion.",
			"repo_edit passes the CLI's refusal through unchanged: an ambiguous name comes back with its candidates, a stale index names the read that clears it. Retry with the address the refusal asked for.",
			"Leave skip_post_check off unless another repo_edit follows immediately: the post-check folds edit_check and the tests to run into the answer.",
		],
		parameters: editParameters(editVerbs),
		async execute(toolCallId: string, params: Record<string, any>, signal?: AbortSignal) {
			const path = typeof params.path === "string" ? params.path : "";
			if (path === "" || !existsSync(path) || !statSync(path).isDirectory()) {
				return textResult("repo_edit: path must be a repository directory, got " + JSON.stringify(params.path), { refused: true });
			}
			const request = {
				verb: String(params.verb),
				args: { symbol: params.symbol, payload: params.payload, target_file: params.target_file, skip_post_check: params.skip_post_check },
				shape: {},
			};
			const ran = await runOne(deps, path, request, deps.maxAnswerBytes, deps.editTimeoutMs, signal);
			const details = { verb: request.verb, symbol: String(params.symbol), refused: !ran.ok, binary: deps.binary };
			return textResult(("repo_edit " + request.verb + ": ") + ran.text, details);
		},
	};

	return [repoRead, repoEdit];
}

export default function activate(pi: { registerTool: (tool: unknown) => void }, injected?: Partial<Deps>) {
	const deps: Deps = { ...defaultDeps(), ...(injected || {}) };
	for (const tool of buildTools(deps)) pi.registerTool(tool);
}
