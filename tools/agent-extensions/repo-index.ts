// repo-index.ts - two tools for a coding agent over the ripwire CLI: repo_read and repo_edit.
//
// The verb table, the argument validation and the size bound live in repo-index-core.js, which
// is plain JavaScript and holds under node --test. This file is glue only: the pi registration,
// one child process per lookup, and the CLI's own refusals passed through unchanged.
//
// pibot's install.sh copies it to ~/.pi/agent/extensions/ ; a new pi process is what picks it up.

import { spawn } from "node:child_process";
import { existsSync, mkdirSync, readdirSync, statSync } from "node:fs";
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
	/** Where one index per repository root lives (D1); "" when there is no absolute place for it. */
	cacheDir: string;
	home: string;
	/** ripwire refuses a --cache whose parent is missing (measured), so the tool makes the directory. */
	ensureCacheDir: (dir: string) => void;
	/** Past this many milliseconds a call is allowed to name the wait a cold parse (D3). */
	parseBoundMs: number;
	/** Warming on or off, read from PIBOT_RIPWIRE_WARM (D2). */
	warm: boolean;
	/** The background warming process: no shell, no detached, unref'd, nobody awaits it (D2). */
	spawnChild: (binary: string, argv: string[], opts: Parameters<typeof spawn>[2]) => ReturnType<typeof spawn>;
	/** How long a call waits for the warming this process started before it gives up (row 1.2). */
	warmWaitMs: number;
	/** The timer that wait runs on: a test hands in a promise it resolves itself, never a wall clock. */
	after: (ms: number) => Promise<string>;
	/**
	 * What a root holds, asked before the index is: a bounded walk returning file paths relative to the root.
	 * The bound is the core's, because the gate that reads the result states it as a floor (row 4.1).
	 */
	listRootFiles: (root: string, limit: number) => string[];
};

// The ceiling D8 asks for: measured answers in this repository ran up to 47 806 bytes (row 1.3),
// so one call is bounded near a half of the biggest one seen, and the sweep splits what is left.
const DEFAULT_MAX_ANSWER_BYTES = 24000;
const DEFAULT_READ_TIMEOUT_MS = 120000;
const DEFAULT_EDIT_TIMEOUT_MS = 180000;
// D3: the bound past which a call may say the wait was a cold parse. Measured 2026-11-08 on this
// repository: a warm call 172-420 ms, the slowest warm verb (--cochange) 3.6 s, a cold parse 95-98 s.
// The number is an argument so a test crosses it on milliseconds (AGENTS.md, "No real time in tests").
const DEFAULT_PARSE_BOUND_MS = 10000;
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
				try { child.kill("SIGKILL"); } catch { /* already gone; a kill of a dead child owes no report */ }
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
	const home = process.env.HOME || "";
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
		home,
		cacheDir: process.env.PIBOT_RIPWIRE_CACHE_DIR || (home !== "" ? home + "/" + core.CACHE_HOME_SUBDIR : ""),
		ensureCacheDir: (dir: string) => { mkdirSync(dir, { recursive: true }); },
		parseBoundMs: envInt("PIBOT_REPO_INDEX_PARSE_BOUND_MS", DEFAULT_PARSE_BOUND_MS),
		// The bound of row 1.2: an argument with the core's 12 000 ms default under an environment
		// override, so a test crosses it on Milliseconds(1) instead of sitting through the parse.
		warmWaitMs: envInt("PIBOT_RIPWIRE_WARM_WAIT_MS", core.DEFAULT_WARM_WAIT_MS),
		after: (ms: number) => new Promise<string>((resolve) => {
			const t = setTimeout(() => resolve("timeout"), ms);
			if (t && typeof t.unref === "function") t.unref();
		}),
		warm: process.env.PIBOT_RIPWIRE_WARM !== "0",
		spawnChild: (binary: string, argv: string[], opts: Parameters<typeof spawn>[2]) => spawn(binary, argv, opts),
		listRootFiles: makeListRootFiles(),
	};
}

/**
 * A bounded walk of one root, for the gate of row 4.1: it returns paths relative to the root and stops at the
 * limit, so a refusal on a big tree costs a directory read rather than a walk of it.
 *
 * What it skips is stated because it changes an answer: `.git` (no source there, millions of objects here),
 * `node_modules` (a dependency's code is not this root's code), and symbolic links, which would otherwise
 * follow a tree back onto itself. Every count the gate reports is a floor, and a walk that stopped says so.
 */
function makeListRootFiles() {
	return function listRootFiles(root: string, limit: number): string[] {
		const found: string[] = [];
		const stack: string[] = [root];
		while (stack.length > 0 && found.length < limit) {
			const dir = stack.pop() as string;
			let entries;
			try {
				entries = readdirSync(dir, { withFileTypes: true });
			} catch {
				continue; // a directory the walk may not read shows up as files the counts never saw
			}
			for (const entry of entries) {
				const name = entry.name;
				if (name === ".git" || name === "node_modules") continue;
				if (entry.isSymbolicLink()) continue;
				if (entry.isDirectory()) { stack.push(dir + "/" + name); continue; }
				if (!entry.isFile()) continue;
				found.push(dir === root ? name : dir.slice(root.length + 1) + "/" + name);
				if (found.length >= limit) break;
			}
		}
		return found;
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

/**
 * One cache path per repository root (design D1). The key is the root, so two projects open on one
 * machine never read each other's artifact, and the directory is made here because ripwire refuses a
 * --cache whose parent does not exist rather than losing the cache quietly. A refusal is returned,
 * not swallowed: an answer built on the TMPDIR cache behind our back would be the defect we came to
 * remove, wearing the mask of success.
 */
export function makeCache(deps: Deps) {
	const byRoot = new Map<string, string>();
	return function cache(root: string): { path: string; reason: string } {
		const known = byRoot.get(root);
		if (known !== undefined) return { path: known, reason: "" };
		const made = core.cachePathFor(root, { home: deps.home, cacheDir: deps.cacheDir, mustNotContain: [deps.clone] });
		if (!made.ok) return { path: "", reason: made.reason };
		try {
			deps.ensureCacheDir(made.dir);
		} catch (err) {
			return { path: "", reason: "the cache directory " + made.dir + " could not be made: " + String(err) };
		}
		byRoot.set(root, made.path);
		return { path: made.path, reason: "" };
	};
}

/**
 * The background warming of this process' own root (design D2). One per root per process; the child
 * is unref'd and lives in our process group, so it dies with a drain instead of eating CPU on a
 * machine that runs a local model next door. Nothing awaits it and nothing blocks on it: a call that
 * arrives while it runs is answered by its own run of the CLI. PIBOT_RIPWIRE_WARM=0 starts nothing.
 */
/**
 * What this process has warming the index right now, and what a call has to know about it (design
 * D2, and rows 1.1-1.5 of first-index-call-waits-for-warm). At most one warming per root per
 * process, and a call that lands while it runs waits for it instead of starting a second parse of
 * the same tree: measured 2026-11-09, one cold parse of this repository on an idle machine runs
 * 19.4 s, and two of them at once serve nobody sooner.
 *
 * A warming that dies is not hidden behind a silent re-parse: exactly one waiter per root runs the
 * parse itself and says the warming died, the rest are refused with the parts named, and the root
 * is open to be warmed again afterwards.
 */
export function makeWarming(deps: Deps, cache: (root: string) => { path: string; reason: string }) {
	type WarmRecord = { done: Promise<{ ok: boolean; code: number | null }>; pid: number | null; cachePath: string; failed: boolean };
	const inFlight = new Map<string, WarmRecord>();
	// A root whose dead warming already found the one call allowed to re-run it: the others are
	// refused rather than left to stampede the same cache with parses.
	const recovered = new Set<string>();
	let pending = "";
	return {
		start(root: string) {
			if (deps.warm === false) {
				if (pending === "") pending = core.warmNotice({ state: "off" });
				return null;
			}
			if (typeof root !== "string" || root === "") return null;
			const previous = inFlight.get(root);
			// A live warming is never duplicated; a dead one may be tried again, which is what lets a
			// later call start a fresh warming (row 1.5).
			if (previous && !previous.failed) return null;
			// A request the module can refuse must not reach the machine: no cache path, no process.
			const cached = cache(root);
			if (cached.reason !== "") return null;
			const built = core.buildArgv({ path: root, verb: "file_map", cache: cached.path });
			if (!built.ok) return null;
			let child = null;
			try {
				// No `detached`, deliberately: an orphaned parser would outlive the drain and compete with
				// the local model for a core. No `shell` either - argv goes to the binary as built.
				child = deps.spawnChild(deps.binary, built.argv, { shell: false, stdio: "ignore" });
			} catch {
				// A child that would not even start is a warming that reports nothing; the wait is released on
				// the same path as a refused start, so the error itself has nowhere to be carried to.
				return null;
			}
			const record: WarmRecord = { pid: child && child.pid ? child.pid : null, cachePath: cached.path, failed: false, done: Promise.resolve({ ok: false, code: null }) };
			record.done = new Promise<{ ok: boolean; code: number | null }>((resolve) => {
				if (!child || typeof child.on !== "function") {
					// A child this module cannot watch is a warming that will never report; a waiter must
					// not sit through the whole bound waiting for news that cannot arrive.
					record.failed = true;
					resolve({ ok: false, code: null });
					return;
				}
				child.on("close", (code: number | null) => {
					record.failed = code !== 0;
					resolve({ ok: code === 0, code: code === 0 ? 0 : code });
				});
				// Without an error listener a failed start is an uncaught exception (node:events): the
				// waiter still has to be released, and the call itself still works either way.
				child.on("error", () => {
					record.failed = true;
					resolve({ ok: false, code: null });
				});
				if (typeof child.unref === "function") child.unref();
			});
			inFlight.set(root, record);
			recovered.delete(root);
			if (pending === "") pending = core.warmNotice({ state: "started", pid: record.pid, cachePath: cached.path, boundMs: deps.warmWaitMs });
			return child;
		},
		/**
		 * Row 1.1: the warming in flight for this root - its pid, the cache it is filling, and the
		 * promise that settles when it reports, either way - or null when this process is warming
		 * nothing. Deciding what a failure means belongs to the caller (see waitForWarm).
		 */
		warm(root: string): { pid: number | null; cachePath: string; done: Promise<{ ok: boolean; code: number | null }> } | null {
			if (typeof root !== "string") return null;
			const record = inFlight.get(root);
			if (!record) return null;
			return { pid: record.pid, cachePath: record.cachePath, done: record.done };
		},
		/**
		 * Row 1.5: exactly one waiter per root may answer by its own run after a warming died. The
		 * claimant takes that turn and drops the dead record, so a later call is free to warm again;
		 * anyone who misses the claim is refused with the parts named instead of piling on.
		 */
		claimRecovery(root: string): boolean {
			if (recovered.has(root)) return false;
			recovered.add(root);
			inFlight.delete(root);
			return true;
		},
		/** The one line this process owes the first answer that can carry it, or "" if it already paid. */
		noteOnce(): string {
			const line = pending;
			pending = "";
			return line;
		},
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
			verb: { type: "string", enum: verbs, description: "One lookup; give this or calls. Which verb answers which question: callers (who calls a function), callees, uses (where a name is referenced), reach (what one change would break), affected_tests (which tests to run), definitions and locate_name (where a type, struct or function is defined), fetch_body (its body, without reading the file), outline, file_map and orientation (get oriented in a codebase), variable_flow (how a value flows), deletable (dead code to delete), quality_baseline and quality_delta (what an edit costs). Verbs: " + verbList + "." },
			args: objectSchema({ description: "The verb's own arguments: a symbol or function name, a task in words, a grep-like pattern, endpoints, a file:line location, names, a claim to check, an expression." }),
				shape: objectSchema({ description: "How much comes back: rank_top, token_budget, max_tokens, limit, offset, rank_by, order, adaptive, detail, signatures_only, no_route, no_mention_boost, sections, handles, machine. token_budget is a soft row target. machine asks ripwire for JSON, which six verbs answer; limit and offset page only the verbs ripwire itself calls pageable. A knob this verb does not read is dropped from the call and the answer says which one - read that line and ask again without it, the answer in the other shape is already complete." }),
			calls: {
				type: "array",
				items: { type: "object", properties: { verb: { type: "string", enum: verbs }, args: objectSchema({}), shape: objectSchema({}) }, required: ["verb"] },
				description: "Several lookups in one call, answered in the order they are given. Give this or verb.",
			},
		},
		// Nothing is required: path defaults to the repository this process sits in, and either verb or
		// calls answers the request. Requiring verb here would refuse a calls-only request inside pi's
		// own validator, before this tool sees it (measured live 2026-11-08), and neither-of-them is a
		// refusal the tool names.
		required: [],
	};
}

function editParameters(verbs: string[]) {
	return {
		type: "object",
		properties: {
			path: { type: "string", description: "Which repository to change: leave it out for the one the working directory sits in." },
			verb: { type: "string", enum: verbs, description: "replace_body overwrites one whole definition; insert_before and insert_after put text around it." },
			symbol: { type: "string", description: "The definition to change: a function, method, type or struct name; file:name to pick one; or @FILE:LINE taken from a diff, an error or a stack frame." },
			payload: { type: "string", description: "For replace_body the complete new definition, signature through closing brace. For the inserts, the text to put in. Never empty." },
			target_file: { type: "string", description: "A path substring disambiguating a same-named definition." },
			skip_post_check: { type: "boolean", description: "Skip the folded edit_check and tests. Only when another repo_edit follows immediately." },
		},
		required: ["verb", "symbol", "payload"],
	};
}

/**
 * Rows 1.1-1.5, the half that lives in the call path: a call aimed at a root this process is still
 * warming waits for that warming, then answers from the cache it produced. The bound is
 * deps.warmWaitMs and the timer is deps.after, so a test crosses the bound on a promise it resolves
 * itself rather than sitting through twelve seconds (AGENTS.md, "No real time in tests"). Every
 * outcome but a clean settle is said in the answer's front lines: a refusal naming the five parts
 * (row 1.3), or a note naming the dead warming and this call's own parse in its place.
 */
async function waitForWarm(deps: Deps, warming: ReturnType<typeof makeWarming>, path: string, action: string): Promise<{ refuse: string; note: string }> {
	const inflight = warming.warm(path);
	if (!inflight) return { refuse: "", note: "" };
	const began = Date.now();
	const outcome = await Promise.race([
		inflight.done.then((r) => (r.ok ? "settled" : "died")),
		deps.after(deps.warmWaitMs).then(() => "timeout"),
	]);
	const waitedMs = Date.now() - began;
	if (outcome === "settled") return { refuse: "", note: "" };
	if (outcome === "died") {
		if (warming.claimRecovery(path)) {
			return { refuse: "", note: core.warmWaitNotice({ action, outcome: "died", pid: inflight.pid, cachePath: inflight.cachePath, waitedMs, exitCode: 1 }) };
		}
		return { refuse: core.warmWaitNotice({ action, outcome: "refuse-after-death", pid: inflight.pid, cachePath: inflight.cachePath, waitedMs }), note: "" };
	}
	return { refuse: core.warmWaitNotice({ action, outcome: "timeout", pid: inflight.pid, cachePath: inflight.cachePath, waitedMs }), note: "" };
}

async function runOne(deps: Deps, path: string, request: { verb: string; args: Record<string, unknown>; shape: Record<string, unknown> }, ceilingBytes: number, timeoutMs: number, signal?: AbortSignal, cachePath?: string) {
	const built = core.buildArgv({ path, verb: request.verb, args: request.args, shape: request.shape, cache: cachePath });
	if (!built.ok) {
		const hint = built.help && built.help.length ? " (it takes: " + built.help.join(", ") + ")" : "";
		return { ok: false, text: "REFUSED: " + built.reason + hint, notes: [] };
	}
	const began = Date.now();
	const ran = await deps.runCli(built.argv, built.stdin, timeoutMs, signal);
	const elapsedMs = Date.now() - began;
	if (ran.failedToStart) return { ok: false, text: "FAILED: " + deps.binary + " did not start: " + ran.failedToStart, notes: [] };
	if (ran.killed) return { ok: false, text: "FAILED: no answer within " + timeoutMs + " ms, the process was stopped", notes: [] };
	// Two boundaries the module keeps: ripwire often writes the answer on the SAME line as its format
	// legend, so only the comment span goes away (row 2.6 family, measured in the tests), and the
	// legend is removed only where it is a large share of the answer - see core's LEGEND_STRIPPED.
	const raw = joined(ran);
	const stripped = core.stripsLegend(request.verb) ? core.stripLegend(raw).text : raw;
	// The legend was also the place that explained what counts_floor="1" means. Where it was removed,
	// that one fact comes back, so a caller list is never read as the whole list of callers.
	const note = stripped === raw ? "" : core.floorNotice(stripped);
	// Row 4.4: the answer's own header, lifted out of the XML and placed before the first tag. ripwire writes
	// confidence, bodies, reason and margin inside the root element - and the legend that explained them is
	// stripped from structural answers - so without this line those numbers arrive unexplained.
	const header = core.answerNotice(stripped, elapsedMs);
	const front = [header, note].filter((line) => line !== "");
	const annotated = front.length ? front.join("\n") + "\n" + stripped : stripped;
	const cut = core.truncateAnswer({ text: annotated, ceilingBytes });
	// Notes go up to the top of the whole answer rather than into one part of it: a five-lookup sweep
	// must not say the same thing five times, and the first line is where a caller learns that the
	// wait it watched was a cold index build. Two kinds: what the call did to the request (a knob the
	// verb does not read - the module dropped it, and the caller still has to learn it was dropped, or
	// it reads a full text answer as if it had asked for JSON), and what the wait cost (design D3, and
	// the bound is an argument, so a test crosses it on milliseconds).
	const notes: string[] = [];
	const cold = core.coldParseNotice({ elapsedMs, boundMs: deps.parseBoundMs, cachePath: cachePath || "" });
	if (cold !== "") notes.push(cold);
	for (const d of built.dropped || []) notes.push("note: " + d + "");
	if (ran.code !== 0) return { ok: false, text: "REFUSED (exit " + ran.code + "): " + cut.text, notes };
	return { ok: true, text: cut.text, notes };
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

export function buildTools(
	deps: Deps,
	shared?: { cache?: ReturnType<typeof makeCache>; warming?: ReturnType<typeof makeWarming> },
) {
	const readVerbs = core.verbNames("read");
	const editVerbs = core.verbNames("edit");
	// One cache resolution and one warming state per process, shared by both surfaces so the two tools
	// cannot disagree about which artifact they are reading.
	const cache = (shared && shared.cache) || makeCache(deps);
	const warming = (shared && shared.warming) || makeWarming(deps, cache);

	// Every tool of this extension carries exposure "deferred". pi's discovery search loads only the tools whose
	// exposure it admits - isSearchable in dist/extensions/tool-search/tool.js - and a "direct" tool is never a
	// candidate there at all, however well its description is written, while it does occupy the first prompt of
	// every session. The words the search finds these by are the description and the schema below, guarded by
	// repo-index.discovery.test.mjs; that "deferred" is still the searchable exposure of the pi installed here
	// is guarded by repo-index.exposure.test.mjs, which reads the installed implementation rather than trusting
	// this sentence.
	const repoRead = {
		name: "repo_read",
		exposure: "deferred",
		label: "Repository read",
		// The fork lives where the choice is made, the way the built-in read/write pair route between
		// themselves ("Use read to examine files instead of cat or sed"): the agent decides here, and pays
		// for the sentence once per prompt instead of paying for a wrong verb every time it guesses.
		description: "Ask this repository through the ripwire index: the code questions a grep or a whole-file read answers expensively - where a symbol, function, method, type or struct is defined, who calls it and from where, where it is used or referenced, what one change would break and which tests to run, the blast radius and the dependency graph behind an edit, how one variable flows, the body of a definition and an outline of the codebase, code nothing references that is safe to delete. Answers are bounded in tokens, so a lookup here usually costs less than grep plus reading whole files. One call answers one lookup or a batch of them. A literal string in a source file is the ordinary grep's job, not this tool's.",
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
		async execute(_toolCallId: string, params: Record<string, any>, signal?: AbortSignal) {
			const asked = await resolvePath(deps, params.path);
			if (asked.reason !== "") {
				return textResult("repo_read: " + asked.reason, { refused: true });
			}
			const path = asked.path;
			if (!existsSync(path) || !statSync(path).isDirectory()) {
				return textResult("repo_read: path must be a repository directory, got " + JSON.stringify(path), { refused: true });
			}
			// Row 4.1: what this root holds is asked before anything is spawned. A root of nothing ripwire
			// parses used to cost a whole cold parse to find out - measured here: one orientation answer of
			// 37 506 B, about 14 600 tokens, carrying confidence="low" and bodies="0".
			const scan = core.languageGate(deps.listRootFiles(path, core.GATE_SCAN_LIMIT));
			if (scan.scanned > 0 && scan.parsable === 0) {
				return textResult("repo_read: " + core.gateRefusal(scan), { refused: true, gate: { scanned: scan.scanned, parsable: 0, unparsable: scan.unparsable, walkStopped: scan.walkStopped } });
			}
			// Row 1.1: nothing of this call reaches the machine while the same root is already being
			// parsed by the warming this process started. The action is named now, because the refusal of
			// row 1.3 has to say which call gave up.
			const warmWait = await waitForWarm(deps, warming, path, "repo_read " + (Array.isArray(params.calls) && params.calls.length > 0 ? params.calls.map((c: any) => String(c.verb)).join(",") : String(params.verb || "?")));
			if (warmWait.refuse !== "") {
				return textResult(warmWait.refuse, { refused: true, gaveUpOnWarmWait: true });
			}
			const cached = cache(path);
			if (cached.reason !== "") {
				return textResult("repo_read: " + cached.reason, { refused: true });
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
			const notes: string[] = [];
			let answered = 0;
			let failed = 0;
			for (let i = 0; i < requests.length; i += 1) {
				const label = describeRequest(requests[i]);
				const head = requests.length > 1 ? "part " + (i + 1) + " of " + requests.length + " - " + label : label;
				const ran = await runOne(deps, path, requests[i], ceiling, deps.readTimeoutMs, signal, cached.path);
				if (ran.ok) answered += 1; else failed += 1;
				for (const n of ran.notes) if (!notes.includes(n)) notes.push(n);
				parts.push("--- " + head + ": " + ran.text);
			}
			const summary = requests.length > 1 ? "\n" + requests.length + " lookups: " + answered + " answered, " + failed + " refused or failed." : "";
			// A mixed root answers, but says what it did not read: the files the index never looked at belong
			// to the answer's own reliability, the same way a dropped knob does.
			if (scan.scanned > 0 && scan.unparsable > 0) {
				notes.unshift(`note: of the ${scan.scanned} file(s) looked at in this root, ${scan.unparsable} hold nothing ripwire parses (${scan.topUnparsable}); the answer covers the ${scan.parsable} it does${scan.walkStopped ? ` - the walk stopped at ${core.GATE_SCAN_LIMIT} files, so these counts are a floor` : ""}`);
			}
			// details.refused means only "this call was refused whole"; a part that failed is
			// counted in failed, so the two never mean different things in the same field.
			const warm = warming.noteOnce();
			const front = [warm, warmWait.note].concat(notes).filter((line) => line !== "");
			return {
				content: [{ type: "text" as const, text: (front.length ? front.join("\n") + "\n" : "") + parts.join("\n") + summary }],
				details: { lookups: requests.length, answered, failed, ceilingBytes: ceiling, binary: deps.binary, cachePath: cached.path, warmLine: warm !== "" },
			};
		},
	};

	const repoEdit = {
		name: "repo_edit",
		exposure: "deferred",
		label: "Repository edit",
		description: "Change source code by address through the ripwire index: replace the body of one function, method, type or struct definition, or insert around it. The route that keeps every byte outside the addressed definition intact, and returns the post-check and the tests to run with the edit. An address is a definition name, file:name to pick one, or @FILE:LINE from a diff, an error or a stack frame; an ambiguous name lists its candidates and writes nothing. Prefer it over an exact-text edit when the question is which definition to change; an ordinary edit stays the answer for a literal string or a line outside any definition.",
		promptSnippet: "Replace or insert one whole definition by address (name, file:name, or @FILE:LINE); refusals name the fix and write nothing.",
		promptGuidelines: [
			"Address a replacement with repo_edit (replace_body, insert_before, insert_after): it is the route that keeps every byte outside the addressed definition intact.",
			"Before repo_edit replaces a definition, ask repo_read verb reach for its blast radius and verb people for who owns it.",
			"repo_edit payload is the whole new definition, signature through closing brace; an empty payload is refused, never read as a deletion.",
			"repo_edit passes the CLI's refusal through unchanged: an ambiguous name comes back with its candidates, a stale index names the read that clears it. Retry with the address the refusal asked for.",
			"The post-check and the tests to run ride in the receipt of every edit; set skip_post_check when another repo_edit follows at once.",
		],
		parameters: editParameters(editVerbs),
		async execute(_toolCallId: string, params: Record<string, any>, signal?: AbortSignal) {
			const asked = await resolvePath(deps, params.path);
			if (asked.reason !== "") {
				return textResult("repo_edit: " + asked.reason, { refused: true });
			}
			const path = asked.path;
			if (!existsSync(path) || !statSync(path).isDirectory()) {
				return textResult("repo_edit: path must be a repository directory, got " + JSON.stringify(path), { refused: true });
			}
			// The same gate as a read: an edit addressed through an index that cannot read this tree would
			// fail later and more expensively, so the refusal arrives before the spawn instead.
			const gateScan = core.languageGate(deps.listRootFiles(path, core.GATE_SCAN_LIMIT));
			if (gateScan.scanned > 0 && gateScan.parsable === 0) {
				return textResult("repo_edit: " + core.gateRefusal(gateScan), { refused: true, verb: String(params.verb), gate: { scanned: gateScan.scanned, parsable: 0, unparsable: gateScan.unparsable, walkStopped: gateScan.walkStopped } });
			}
			// The edit waits for the same warming as a read does: a parse is a parse, and an edit that
			// started its own would compete with it for the same cache file.
			const warmWait = await waitForWarm(deps, warming, path, "repo_edit " + String(params.verb));
			if (warmWait.refuse !== "") {
				return textResult(warmWait.refuse, { refused: true, gaveUpOnWarmWait: true });
			}
			const cached = cache(path);
			if (cached.reason !== "") {
				return textResult("repo_edit: " + cached.reason, { refused: true });
			}
			const request = {
				verb: String(params.verb),
				args: { symbol: params.symbol, payload: params.payload, target_file: params.target_file, skip_post_check: params.skip_post_check },
				shape: {},
			};
			const ran = await runOne(deps, path, request, deps.maxAnswerBytes, deps.editTimeoutMs, signal, cached.path);
			const warm = warming.noteOnce();
			const front = [warm, warmWait.note].concat(ran.notes).filter((line) => line !== "");
			const details = { verb: request.verb, symbol: String(params.symbol), refused: !ran.ok, binary: deps.binary, cachePath: cached.path, warmLine: warm !== "" };
			return textResult((front.length ? front.join("\n") + "\n" : "") + ("repo_edit " + request.verb + ": ") + ran.text, details);
		},
	};

	// Row 4.1: the version story, read-only. Design D4 - the answer is a revision comparison, because
	// an install can be ahead of the release tag and behind the branch in the same breath, and a
	// version compare would report equality. Nothing here builds, installs or checks anything out.
	const repoToolState = {
		name: "ripwire_state",
		exposure: "deferred",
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
		async execute(_toolCallId: string, params: Record<string, any>, signal?: AbortSignal) {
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
		exposure: "deferred",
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
		async execute(_toolCallId: string, params: Record<string, any>, signal?: AbortSignal) {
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
	const cache = makeCache(deps);
	const warming = makeWarming(deps, cache);
	for (const tool of buildTools(deps, { cache, warming })) pi.registerTool(tool);
	// D2: warm the root this process is about, in the background, and never let an answer wait for it.
	// The promise is not awaited - activation owes the tools, not the parse. Nothing logs here: pi's
	// stdout is the RPC channel and the bridge buffers its stderr to the end of the process, so the
	// one line the process owes is carried by the first answer that can hold it (core.warmNotice).
	void deps
		.repoRoot()
		.then((root) => {
			if (root !== "") warming.start(root);
		})
		.catch(() => {
			/* a root this process cannot name is a root it cannot warm; every call still names its cache */
		});
}
