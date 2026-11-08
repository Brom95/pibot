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
	git: string;
	runGit: (argv: string[], stdin: string | undefined, timeoutMs: number, signal?: AbortSignal) => Promise<RunResult>;
	/** The repository the working directory belongs to: "" when it belongs to none. */
	repoRoot: () => Promise<string>;
	clone: string;
	binPath: string;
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
	const git = process.env.PIBOT_GIT_BIN || "git";
	const runGit = makeRunCli(git);
	return {
		binary,
		runCli: makeRunCli(binary),
		readTimeoutMs: envInt("PIBOT_REPO_INDEX_READ_MS", DEFAULT_READ_TIMEOUT_MS),
		editTimeoutMs: envInt("PIBOT_REPO_INDEX_EDIT_MS", DEFAULT_EDIT_TIMEOUT_MS),
		maxAnswerBytes: envInt("PIBOT_REPO_INDEX_MAX_BYTES", DEFAULT_MAX_ANSWER_BYTES),
		git,
		runGit,
		repoRoot: makeRepoRoot(runGit),
		clone: process.env.PIBOT_RIPWIRE_CLONE || "/home/brom/ripwire",
		binPath: process.env.PIBOT_RIPWIRE_BIN_PATH || (process.env.HOME ? process.env.HOME + "/.local/bin/ripwire" : ".local/bin/ripwire"),
	};
}

/**
 * Which repository a call means, decided by the tool rather than by the agent: the working
 * directory's own repository when the caller named none. Measured 2026-11-08 over 830 ripwire calls
 * in the session files: 110 of them named no path at all and worked on the surrounding directory.
 */
function makeRepoRoot(runGit: Deps["runGit"]) {
	let cached: string | null = null;
	return async function repoRoot(): Promise<string> {
		if (cached !== null) return cached;
		const ran = await runGit(["rev-parse", "--show-toplevel"], undefined, 10000);
		cached = ran.failedToStart || ran.code !== 0 ? "" : ran.stdout.trim().split("\n")[0];
		return cached;
	};
}

async function resolvePath(deps: Deps, given: unknown): Promise<{ path: string; reason: string }> {
	if (typeof given === "string" && given.trim() !== "") return { path: given, reason: "" };
	const root = await deps.repoRoot();
	if (root === "") return { path: "", reason: "the working directory sits in no git repository, so name the repository yourself" };
	return { path: root, reason: "" };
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
			path: { type: "string", description: "Which repository to ask: leave it out for the one the working directory sits in, name another when the question is about it (absolute, or relative to the working directory)." },
			verb: { type: "string", enum: verbs, description: "One lookup. Verbs: " + verbList + "." },
			args: objectSchema({ description: "The verb's own arguments (symbol, task, pattern, endpoints, location, file, names, claim, expr...)." }),
				shape: objectSchema({ description: "How much comes back: rank_top, token_budget, max_tokens, limit, offset, rank_by, order, adaptive, detail, signatures_only, no_route, no_mention_boost, sections, handles, machine. token_budget is a soft row target. machine asks ripwire for JSON, which six verbs answer; limit and offset page only the verbs ripwire itself calls pageable. A knob this verb does not read is dropped from the call and the answer says which one - read that line and ask again without it, the answer in the other shape is already complete." }),
			calls: {
				type: "array",
				items: { type: "object", properties: { verb: { type: "string", enum: verbs }, args: objectSchema({}), shape: objectSchema({}) }, required: ["verb"] },
				description: "Several lookups in one call, answered in the order they are given.",
			},
		},
		required: ["verb"],
	};
}

function editParameters(verbs: string[]) {
	return {
		type: "object",
		properties: {
			path: { type: "string", description: "Which repository to change: leave it out for the one the working directory sits in." },
			verb: { type: "string", enum: verbs, description: "replace_body overwrites one whole definition; insert_before and insert_after put text around it." },
			symbol: { type: "string", description: "The definition to address: its name, file:name to pick one, or @FILE:LINE taken from a diff, an error or a stack frame." },
			payload: { type: "string", description: "For replace_body the complete new definition, signature through closing brace. For the inserts, the text to put in. Never empty." },
			target_file: { type: "string", description: "A path substring disambiguating a same-named definition." },
			skip_post_check: { type: "boolean", description: "Skip the folded edit_check and tests. Only when another repo_edit follows immediately." },
		},
		required: ["verb", "symbol", "payload"],
	};
}

async function runOne(deps: Deps, path: string, request: { verb: string; args: Record<string, unknown>; shape: Record<string, unknown> }, ceilingBytes: number, timeoutMs: number, signal?: AbortSignal) {
	const built = core.buildArgv({ path, verb: request.verb, args: request.args, shape: request.shape });
	if (!built.ok) {
		const hint = built.help && built.help.length ? " (it takes: " + built.help.join(", ") + ")" : "";
		return { ok: false, text: "REFUSED: " + built.reason + hint };
	}
	const ran = await deps.runCli(built.argv, built.stdin, timeoutMs, signal);
	// A knob the verb does not read was already dropped by the module; the caller still has to learn
	// it was dropped, or it reads a full text answer as if it had asked for JSON.
	const droppedText = (built.dropped || []).map((d) => "note: " + d + "").join("\n");
	const withDrops = (text: string) => (droppedText ? droppedText + "\n" + text : text);
	if (ran.failedToStart) return { ok: false, text: "FAILED: " + deps.binary + " did not start: " + ran.failedToStart };
	if (ran.killed) return { ok: false, text: "FAILED: no answer within " + timeoutMs + " ms, the process was stopped" };
	// Two boundaries the module keeps: ripwire often writes the answer on the SAME line as its format
	// legend, so only the comment span goes away (row 2.6 family, measured in the tests), and the
	// legend is removed only where it is a large share of the answer - see core's LEGEND_STRIPPED.
	const raw = joined(ran);
	const stripped = core.stripsLegend(request.verb) ? core.stripLegend(raw).text : raw;
	// The legend was also the place that explained what counts_floor="1" means. Where it was removed,
	// that one fact comes back, so a caller list is never read as the whole list of callers.
	const note = stripped === raw ? "" : core.floorNotice(stripped);
	const annotated = note ? note + "\n" + stripped : stripped;
	const cut = core.truncateAnswer({ text: annotated, ceilingBytes });
	if (ran.code !== 0) return { ok: false, text: withDrops("REFUSED (exit " + ran.code + "): " + cut.text) };
	return { ok: true, text: withDrops(cut.text) };
}

/**
 * Two `rev-list --count` calls are the whole comparison, stated from the installed build's side:
 * ahead = commits the build has that `reference` lacks, behind the other way. A revision the clone
 * has never heard of is an answer, not a crash: it is named, and the rest of the story is reported.
 */
async function countGap(deps: Deps, clone: string, revision: string, reference: string, signal?: AbortSignal) {
	if (revision === reference) return core.versionGap(0, 0);
	const aheadCmd = core.revCountCommand(clone, reference, revision);
	const behindCmd = core.revCountCommand(clone, revision, reference);
	if (!aheadCmd.ok) return { ok: false, reason: aheadCmd.reason };
	if (!behindCmd.ok) return { ok: false, reason: behindCmd.reason };
	const ahead = await deps.runGit(aheadCmd.argv, undefined, deps.readTimeoutMs, signal);
	const behind = await deps.runGit(behindCmd.argv, undefined, deps.readTimeoutMs, signal);
	const bad = ahead.code !== 0 ? ahead : behind.code !== 0 ? behind : null;
	if (bad) {
		const words = joined(bad).slice(0, 160);
		return { ok: false, reason: "git cannot compare " + revision + " with " + reference + " in this clone: " + words };
	}
	return core.versionGap(ahead.stdout.trim(), behind.stdout.trim());
}

/**
 * The read-only reads both ripwire tools need, in one place so the two answers cannot drift: the
 * CLI's version line, the clone HEAD, the newest tag, and the steps that could not be reached.
 */
async function gather(deps: Deps, clone: string, fetch: boolean, signal?: AbortSignal) {
	const plan = core.stateCommands({ clone, fetch });
	if (!plan.ok) return { ok: false as const, reason: plan.reason };
	const unreachable: { id: string; error: string }[] = [];
	const ran: Record<string, RunResult> = {};
	for (const step of plan.steps) {
		const isCli = step.binary === "cli";
		const out = await (isCli ? deps.runCli : deps.runGit)(step.argv, undefined, deps.readTimeoutMs, signal);
		const name = isCli ? deps.binary : deps.git;
		if (out.failedToStart) unreachable.push({ id: step.id, error: name + " did not start: " + out.failedToStart });
		else if (out.killed) unreachable.push({ id: step.id, error: name + " gave no answer within " + deps.readTimeoutMs + " ms and was stopped" });
		else if (out.code !== 0) unreachable.push({ id: step.id, error: name + " " + step.argv.join(" ") + " exited " + out.code + ": " + joined(out).slice(0, 200) });
		else ran[step.id] = out;
	}
	const version = ran.version ? core.parseInstalledVersion(ran.version.stdout) : { ok: false as const, reason: "the version step never answered" };
	const head = ran.head ? core.parseHeadLine(ran.head.stdout) : { ok: false as const, reason: "the clone HEAD was not read" };
	const tags = core.parseTagList(ran.tags ? ran.tags.stdout : "");
	const newest = tags.length > 0 ? tags[0] : null;
	return { ok: true as const, unreachable, version, head, newest, revision: version.ok ? version.builtFrom : null };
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
			"repo_read answers are size-bounded, and every count in one is a floor: when a part says what was dropped, page it (shape limit, offset, rank_top, token_budget) or narrow the verb, and the same request repeated unchanged returns the same cut.",
			"When repo_read refuses, read its words: an unknown verb comes back with the list of verbs, a missing argument names the argument it needs.",
			"When a task belongs to a change in openspec/changes, ask repo_read verb docs_recall for its design and decisions before choosing between them.",
			"Every count a repo_read answer reports is a floor, never a total, and an attribute on a row belongs to that row: ripwire's format legend is removed from the structural lookups, the numbers keep the meaning it spelled out.",
		],
		parameters: readParameters(readVerbs),
		async execute(toolCallId: string, params: Record<string, any>, signal?: AbortSignal) {
			const asked = await resolvePath(deps, params.path);
			if (asked.reason !== "") {
				return textResult("repo_read: " + asked.reason, { refused: true });
			}
			const path = asked.path;
			if (!existsSync(path) || !statSync(path).isDirectory()) {
				return textResult("repo_read: path must be a repository directory, got " + JSON.stringify(path), { refused: true });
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
			"Address a replacement with repo_edit (replace_body, insert_before, insert_after): it is the route that keeps every byte outside the addressed definition intact.",
			"Before repo_edit replaces a definition, ask repo_read verb reach for its blast radius and verb people for who owns it.",
			"repo_edit payload is the whole new definition, signature through closing brace; an empty payload is refused, never read as a deletion.",
			"repo_edit passes the CLI's refusal through unchanged: an ambiguous name comes back with its candidates, a stale index names the read that clears it. Retry with the address the refusal asked for.",
			"The post-check and the tests to run ride in the receipt of every edit; set skip_post_check when another repo_edit follows at once.",
		],
		parameters: editParameters(editVerbs),
		async execute(toolCallId: string, params: Record<string, any>, signal?: AbortSignal) {
			const asked = await resolvePath(deps, params.path);
			if (asked.reason !== "") {
				return textResult("repo_edit: " + asked.reason, { refused: true });
			}
			const path = asked.path;
			if (!existsSync(path) || !statSync(path).isDirectory()) {
				return textResult("repo_edit: path must be a repository directory, got " + JSON.stringify(path), { refused: true });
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

	// Row 4.1: the version story, read-only. Design D4 - the answer is a revision comparison, because
	// an install can be ahead of the release tag and behind the branch in the same breath, and a
	// version compare would report equality. Nothing here builds, installs or checks anything out.
	const repoToolState = {
		name: "ripwire_state",
		label: "Ripwire state",
		description: "Say what ripwire is installed and how far it sits from the local clone and the newest release tag, as revision counts: installed version and build revision, clone HEAD, newest tag and its date, ahead/behind between them. Read-only; it can fetch tags and never builds or installs.",
		promptSnippet: "Report the installed ripwire build revision and its ahead/behind against the clone HEAD and the newest release tag; read-only, never updates anything.",
		promptGuidelines: [
			"ripwire_state answers about the ripwire build itself, not about a repository: it takes clone rather than path, and repo_read and repo_edit stay the tools for the code.",
			"Before claiming anything about the ripwire version, read it from ripwire_state and quote its counts: a build can be ahead of the release tag and behind the branch at once.",
			"ripwire_state never changes anything, and nothing installed here updates ripwire; an applied update is the reader's to ask for by name.",
			"When ripwire_state names a part it could not reach, quote that name and leave the value a fetch would have given unsaid.",
		],
		parameters: {
			type: "object",
			additionalProperties: false,
			properties: {
				clone: { type: "string", description: "The ripwire checkout to compare against. Defaults to " + deps.clone + "." },
				fetch: { type: "boolean", description: "Refresh tags in the clone first (default true). False answers from what the clone already holds - the offline form of the same question." },
			},
		},
		async execute(toolCallId: string, params: Record<string, any>, signal?: AbortSignal) {
			const clone = typeof params.clone === "string" && params.clone !== "" ? params.clone : deps.clone;
			const fetch = params.fetch !== false;
			const got = await gather(deps, clone, fetch, signal);
			if (!got.ok) return textResult("ripwire_state: " + got.reason, { refused: true });
			const { unreachable, version, head, newest, revision } = got;
			let gapToHead: any = { ok: false, reason: revision ? "the clone HEAD is unknown" : "the installed build revision is unknown, so there is nothing to compare" };
			let gapToTag: any = { ok: false, reason: revision ? "there is no tag to compare with" : "the installed build revision is unknown, so there is nothing to compare" };
			if (revision && head.ok) gapToHead = await countGap(deps, clone, revision, head.sha, signal);
			if (revision && newest) gapToTag = await countGap(deps, clone, revision, newest.tag, signal);
			const state = {
				clone,
				fetched: fetch,
				installedLine: version.ok ? version.line : null,
				installedVersion: version.ok ? version.version : null,
				installedRevision: revision,
				cloneHead: head.ok ? head.sha : null,
				cloneDate: head.ok ? head.date : null,
				latestTag: newest ? newest.tag : null,
				latestTagDate: newest ? newest.date : null,
				gapToHead,
				gapToTag,
				unreachable,
			};
			const answer = core.formatState(state);
			return {
				content: [{ type: "text" as const, text: answer.text }],
				details: { state, binary: deps.binary, git: deps.git, refused: false },
			};
		},
	};

	// Row 4.3: the update plan, in words. It runs the same read-only reads as ripwire_state and
	// executes none of the commands it prints; applying a plan is row 4.4 and the reader's to ask for.
	const ripwireUpdate = {
		name: "ripwire_update",
		label: "Ripwire update plan",
		description: "Print the exact commands that would bring the ripwire binary up to the newest release tag, with the revision it comes from and the tag it goes to, and write nothing. It never builds, never installs and runs no command it prints.",
		promptSnippet: "Print the commands that would update ripwire to the newest release tag, with the revisions involved; it runs nothing and writes nothing.",
		promptGuidelines: [
			"ripwire_update plans in words only: it runs the same read-only git reads as ripwire_state and executes none of the commands it prints.",
			"Never run the plan ripwire_update printed just because it printed it: applying an update is the reader's step, asked by name.",
			"Quote the revision before and the tag after out of ripwire_update's own answer; do not compose them from memory or from an earlier run.",
			"When ripwire_update says the install is not behind the newest tag, there is nothing to plan - say that and offer no build.",
		],
		parameters: {
			type: "object",
			additionalProperties: false,
			properties: {
				clone: { type: "string", description: "The ripwire checkout to plan from. Defaults to " + deps.clone + "." },
				bin_path: { type: "string", description: "Where the built binary would be installed. Defaults to " + deps.binPath + "." },
				fetch: { type: "boolean", description: "Refresh tags before planning (default true). False plans from what the clone already holds." },
			},
		},
		async execute(toolCallId: string, params: Record<string, any>, signal?: AbortSignal) {
			const clone = typeof params.clone === "string" && params.clone !== "" ? params.clone : deps.clone;
			const binPath = typeof params.bin_path === "string" && params.bin_path !== "" ? params.bin_path : deps.binPath;
			const got = await gather(deps, clone, params.fetch !== false, signal);
			if (!got.ok) return textResult("ripwire_update: " + got.reason, { refused: true });
			if (!got.revision) {
				return textResult("ripwire_update: the installed build revision is unknown (" + (got.version.ok ? "the version line carries no built_from" : got.version.reason) + "), so there is nothing to plan from", { refused: true, unreachable: got.unreachable });
			}
			if (!got.newest) return textResult("ripwire_update: the clone holds no release tag, so there is nothing to plan against", { refused: true, unreachable: got.unreachable });
			const gapToTarget = await countGap(deps, clone, got.revision, got.newest.tag, signal);
			const built = core.updatePlan({ clone, target: got.newest, installed: got.version.ok ? got.version : null, gapToTarget, binPath });
			if (!built.ok) return textResult("ripwire_update: " + built.reason, { refused: true });
			const answer = core.formatPlan(built);
			return {
				content: [{ type: "text" as const, text: answer.ok ? answer.text : built.reason }],
				details: { plan: built, unreachable: got.unreachable, refused: false },
			};
		},
	};

	return [repoRead, repoEdit, repoToolState, ripwireUpdate];
}

export default function activate(pi: { registerTool: (tool: unknown) => void }, injected?: Partial<Deps>) {
	const deps: Deps = { ...defaultDeps(), ...(injected || {}) };
	for (const tool of buildTools(deps)) pi.registerTool(tool);
}
