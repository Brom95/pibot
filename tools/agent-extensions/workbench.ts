// openspec.ts - seven tools for a coding agent over the OpenSpec CLI: openspec_query (the reads),
// openspec_row_close (a row and its evidence), openspec_change (open and archive), openspec_project
// (stores, templates, and a root only behind a repeated path), openspec_install_state and
// openspec_install_update (the install itself: read it, plan the update in words), and
// restart_own_host, which ends the one process answering this session and no other.
//
// The action table, the row parser, the close rules and the version comparison live in
// openspec-core.js, plain JavaScript under node --test. This file is glue only: the pi registration,
// one child process per question, the file read and write a close needs, the upstream lookup, and the
// arming of the host's own close at the settle boundary.
//
// pibot install.sh copies it to ~/.pi/agent/extensions/ ; a new pi process is what picks it up.

import { createHash } from "node:crypto";
import { spawn, spawnSync } from "node:child_process";
import { existsSync, mkdirSync, readdirSync, readFileSync, statSync, writeFileSync } from "node:fs";
import { get } from "node:https";
import { homedir } from "node:os";
import { dirname, isAbsolute, join, relative, resolve } from "node:path";
import core from "./openspec-core.js";

export type RunResult = {
	code: number | null;
	stdout: string;
	stderr: string;
	killed: boolean;
	failedToStart: string | null;
};

export type Upstream = { tag: string | null; date: string | null };

export type Deps = {
	/** The openspec binary: a path or a name on PATH. */
	binary: string;
	/** One CLI call, no shell. Tests fake it; the real one is a child process. */
	runCli: (argv: string[], timeoutMs: number, signal?: AbortSignal, cwd?: string) => Promise<RunResult>;
	/** The directory the calling process works in, when it has one. */
	cwd: () => string;
	readFile: (p: string) => string;
	writeFile: (p: string, text: string) => void;
	existsDir: (p: string) => boolean;
	listDir: (p: string) => string[];
	/** Installed version, or null when there is no binary to ask. */
	installedVersion: () => string | null;
	/** When the installed binary was built or copied, as a date. */
	binaryDate: () => string | null;
	/** The newest upstream release tag and its date, from the network. */
	fetchUpstream: () => Promise<Upstream>;
	/** Where upstream facts are kept between calls, so a question does not hammer the network. */
	stateFile: string;
	readJson: (p: string) => Record<string, unknown> | null;
	writeJson: (p: string, value: Record<string, unknown>) => void;
	/** How long upstream facts stay fresh (D: cached, with a stated age). */
	ttlMs: number;
	/** Milliseconds, injectable so a test crosses the cache bound without sleeping. */
	now: () => number;
	/** Where the binary lives, named in the update plan. */
	binPath: () => string;
	/** The install command the CLI itself declares, run only on the reader's named word. */
	runInstall: (version: string) => RunResult;
	callTimeoutMs: number;
	maxAnswerChars: number;
	/** Where the accepted ask of a host restart is remembered, outside this process (D4 of the change). */
	restartMarkerFile: () => string;
	/** How long one accepted host restart keeps a second ask out of the way. */
	selfRestartWindowMs: number;
	/** Where the shell pointer writes its one line per event: a block, and a pass after the block. */
	log: (line: string) => void;
};

const DEFAULT_CALL_TIMEOUT_MS = 60000;
const DEFAULT_MAX_ANSWER_CHARS = 24000;
// Six hours: the state question is asked several times in a change, and a release does not move
// faster than that. The answer always states the age it used.
const DEFAULT_TTL_MS = 6 * 60 * 60 * 1000;
// Ten minutes (change the-agent-restarts-its-own-host, D4). The loop this stands in is a process
// restarting itself over and over, and one reload reads the code the deployment already installed;
// measured the day the guard was written, six restarts of pibot.service were asked for one session's
// extension reload, and three chats were being served.
const DEFAULT_SELF_RESTART_WINDOW_MS = 10 * 60 * 1000;
// What the accepted ask leaves in the journal, and what the reader can point an agent at afterwards.
const SELF_RESTART_LOG = "self-restart:";
const RELEASE_API = "https://api.github.com/repos/Fission-AI/openspec/releases/latest";

function envInt(name: string, fallback: number): number {
	const raw = process.env[name];
	if (raw === undefined) return fallback;
	const n = Number(raw);
	return Number.isFinite(n) && n > 0 ? n : fallback;
}

export function defaultDeps(): Deps {
	return {
		log: (line: string) => { console.error(line); },
		binary: process.env.PIBOT_OPENSPEC_BIN || "openspec",
		runCli: runCli,
		cwd: () => process.cwd(),
		readFile: (p) => readFileSync(p, "utf8"),
		writeFile: (p, text) => writeFileSync(p, text),
		existsDir: (p) => {
			try {
				return statSync(p).isDirectory();
			} catch {
				return false;
			}
		},
		listDir: (p) => {
			try {
				return readdirSync(p);
			} catch {
				return [];
			}
		},
		installedVersion: () => {
			const r = spawnSync(which(depsRef().binary) || depsRef().binary, ["--version"], { encoding: "utf8" });
			if (r.status !== 0) return null;
			const m = /(\d+\.\d+\.\d+[^\s]*)/.exec((r.stdout || "") + (r.stderr || ""));
			return m ? m[1] : null;
		},
		binaryDate: () => {
			const p = which(depsRef().binary);
			if (p === "") return null;
			try {
				return statSync(p).mtime.toISOString().slice(0, 10);
			} catch {
				return null;
			}
		},
		fetchUpstream: () => fetchUpstream(RELEASE_API),
		stateFile: join(process.env.XDG_CACHE_HOME || join(homedir(), ".cache"), "pibot", "openspec-tool-state.json"),
		readJson: (p) => {
			try {
				return JSON.parse(readFileSync(p, "utf8"));
			} catch {
				return null;
			}
		},
		writeJson: (p, value) => {
			try {
				mkdirSync(dirname(p), { recursive: true });
				writeFileSync(p, JSON.stringify(value));
			} catch {
				/* a cache that cannot be written costs the next call one network round trip */
			}
		},
		ttlMs: envInt("PIBOT_OPENSPEC_TTL_MS", DEFAULT_TTL_MS),
		now: () => Date.now(),
		binPath: () => which(depsRef().binary) || join(homedir(), ".local", "bin", "openspec"),
		runInstall: (version) => {
			const r = spawnSync(which(depsRef().binary) || depsRef().binary, ["install", version], { encoding: "utf8", timeout: 120000 });
			return { code: r.status, stdout: r.stdout || "", stderr: r.stderr || "", killed: !!r.error, failedToStart: r.error ? String(r.error.message) : null };
		},
		callTimeoutMs: envInt("PIBOT_OPENSPEC_TIMEOUT_MS", DEFAULT_CALL_TIMEOUT_MS),
		maxAnswerChars: envInt("PIBOT_OPENSPEC_MAX_ANSWER", DEFAULT_MAX_ANSWER_CHARS),
		// Keyed by the working directory, not by pi's session file: a raised session may be resumed under a
		// new file name, and a guard that disarms itself at the moment it is needed guards nothing. Two chats
		// working in one directory share one window, and the refusal says so.
		restartMarkerFile: () =>
			join(process.env.XDG_CACHE_HOME || join(homedir(), ".cache"), "pibot", "self-restart",
				createHash("sha256").update(process.cwd()).digest("hex").slice(0, 16) + ".json"),
		selfRestartWindowMs: envInt("PIBOT_SELF_RESTART_WINDOW_MS", DEFAULT_SELF_RESTART_WINDOW_MS),
	};
}

// A binary on PATH, resolved once per call site: an empty answer means the file is not there and
// the CLI will fail with a named error the wrapper turns into words.
function which(binary: string): string {
	if (isAbsolute(binary)) return existsSync(binary) ? binary : "";
	const r = spawnSync("sh", ["-c", "command -v " + JSON.stringify(binary)], { encoding: "utf8" });
	return r.status === 0 ? (r.stdout || "").trim() : "";
}

// The defaults are built once, and read the environment and the filesystem lazily: a call site
// that asks where the binary lives does not rebuild the world.
let depsRefCache: Deps | null = null;
function depsRef(): Deps {
	if (!depsRefCache) depsRefCache = defaultDeps();
	return depsRefCache;
}

// A caller that wants the machine's own answers (a live pi process, a driver script) passes what
// it wants to override and nothing else.
export function makeDeps(overrides?: Partial<Deps>): Deps {
	return { ...defaultDeps(), ...(overrides || {}) };
}

function runCli(argv: string[], timeoutMs: number, signal?: AbortSignal, cwd?: string): Promise<RunResult> {
	return new Promise((done) => {
		// cwd is the root the call named. Without it the CLI answers the project this process sits in while
		// the wrapper's own file reads answer the project the caller named - two roots in one reply (measured
		// 2026-11-10: a status asked with path=/tmp/brace-live reported the pibot repository as its root).
		const child = spawn(depsRef().binary, argv, { stdio: ["ignore", "pipe", "pipe"], ...(cwd ? { cwd } : {}) });
		let stdout = "";
		let stderr = "";
		let killed = false;
		const timer = setTimeout(() => {
			killed = true;
			child.kill("SIGKILL");
		}, timeoutMs);
		signal?.addEventListener("abort", () => {
			killed = true;
			child.kill("SIGKILL");
		});
		child.stdout.on("data", (d) => (stdout += String(d)));
		child.stderr.on("data", (d) => (stderr += String(d)));
		child.on("error", (e) => {
			clearTimeout(timer);
			done({ code: null, stdout: "", stderr: "", killed: false, failedToStart: String((e as Error).message) });
		});
		child.on("close", (code) => {
			clearTimeout(timer);
			done({ code: code, stdout: stdout, stderr: stderr, killed: killed, failedToStart: null });
		});
	});
}

function fetchUpstream(url: string): Promise<Upstream> {
	return new Promise((done) => {
		const req = get(url, { headers: { "user-agent": "pibot-openspec-tool", accept: "application/vnd.github+json" } }, (res) => {
			let body = "";
			res.on("data", (d) => (body += String(d)));
			res.on("end", () => {
				try {
					const j = JSON.parse(body);
					done({ tag: j.tag_name || null, date: j.published_at ? String(j.published_at).slice(0, 10) : null });
				} catch {
					done({ tag: null, date: null });
				}
			});
		});
		req.on("error", () => done({ tag: null, date: null }));
		req.setTimeout(15000, () => {
			req.destroy();
			done({ tag: null, date: null });
		});
	});
}

function textResult(text: string, details: Record<string, unknown>) {
	return { content: [{ type: "text" as const, text: text }], details: details };
}

function clip(text: string, limit: number): string {
	if (text.length <= limit) return text;
	return text.slice(0, limit) + "\n... the answer is cut at " + limit + " characters; ask a narrower question or read the named file";
}

// Where the questions go: the repository directory that holds an openspec/ folder.
function locateRoot(deps: Deps, rawPath: string | undefined) {
	const base = rawPath && String(rawPath).trim() !== "" ? resolve(deps.cwd(), String(rawPath)) : deps.cwd();
	if (!existsSafe(deps, base)) return { root: "", reason: "no such directory: " + base };
	if (deps.existsDir(join(base, "openspec"))) return { root: base, reason: "" };
	return { root: "", reason: core.rootState(false, "changes").message };
}

function existsSafe(_deps: Deps, p: string): boolean {
	try {
		return statSync(p).isDirectory();
	} catch {
		return false;
	}
}

function changesDir(_deps: Deps, root: string): string {
	return join(root, "openspec", "changes");
}

// Where a spec lives, said in the words a caller can act on: the path under the root the call named. The
// answer names it as the last door, after the narrowed question, not instead of it.
function specFileHint(root: string, item: string): string {
	return relative(root, join(root, "openspec", "specs", item, "spec.md"));
}

function activeChanges(deps: Deps, root: string): string[] {
	return deps
		.listDir(changesDir(deps, root))
		.filter((n) => n !== "archive" && !n.startsWith(".") && deps.existsDir(join(changesDir(deps, root), n)));
}

function tasksPath(deps: Deps, root: string, change: string): string {
	return change === "" || change === "." ? join(root, "openspec", "tasks.md") : join(changesDir(deps, root), change, "tasks.md");
}

// A file the answer quotes only if it is there: a change made by hand may keep no README.md at all, and a
// quote that is missing is answered in words, not as an empty line.
function readOrEmpty(deps: Deps, file: string): string {
	try {
		return deps.readFile(file);
	} catch {
		return "";
	}
}

/** The counts the CLI does not report: rows are counted here, in the call that read the file (D4). */
function rowSummary(deps: Deps, file: string) {
	let text = "";
	try {
		text = deps.readFile(file);
	} catch {
		return { present: false, open: 0, done: 0, total: 0, rows: [] as ReturnType<typeof core.parseTasks> };
	}
	const rows = core.parseTasks(text);
	const open = rows.filter((r) => !r.done);
	return { present: true, open: open.length, done: rows.length - open.length, total: rows.length, rows: rows };
}

function queryParameters() {
	return {
		type: "object",
		properties: {
			action: {
				type: "string",
				// The write verbs sit in the action table for the tools that ask for a named word first; this
				// enum offers only what a read may ask (core.WRITE_ACTIONS names them).
				enum: Object.keys(core.ACTIONS).filter(core.isReadOnlyAction),
				description:
					"What to ask: changes (every active change with its open/closed counts), rows (one change's open rows with their Verify lines), status, linked (one call, five parts: identity, artifact states, open rows with their Verify lines, the delta's capabilities, validation, and the counts), validate, show, spec, list, context, instructions, schemas, doctor. A write verb (new, archive, init) is refused here and belongs to openspec_change / openspec_project.",
			},
			args: {
				type: "object",
				additionalProperties: true,
				// One value, one meaning, whichever word the caller already knows: the synonym is stated here as
				// well as in the tool description, because this is where an agent looks after a refusal. Measured
				// 2026-11-14: 2 of 14 openspec_query calls in one session were refused for giving validate the name
				// every other action of this tool uses.
				description:
					"The action's own arguments, and what each one changes in the answer. change and item name the same thing - a change for rows/status/linked/instructions/validate, a change or a spec for show/spec - and either word is accepted where the action reads the other, as long as the two do not disagree. requirements (a flag, on show or spec) asks the CLI for the spec with its scenarios left out, which is what a big spec's list is built from. requirement (a whole number above 0, on show or spec) reads one requirement by the number the list printed, scenarios and all; a number above the count is answered with the count. kind names which instructions to return (proposal, specs, design, tasks, apply) for action instructions. specs, changes and sort are the list action's own filters. store is a registered store id - the actions whose CLI takes --store accept it here, and the rest refuse it.",
			},
			project: { type: "string", description: "Which OpenSpec project this question is about: leave it out for the working directory's own, name another repository when the question is about it - it names a project, never a file inside one. The CLI is run in that project, not in this process's own directory." },
			calls: { type: "array", description: "Several questions in one call: a list of { action, args } objects, answered in the order they are given, each under its own heading, against the one root this call resolves. The call's own action, which the schema requires, answers too - as the first question of the batch, unless the list already asks it. Up to " + core.MAX_BATCH_CALLS + " at a time counting that first question - a longer list is refused whole with the count it reached. A batch never writes." },
		},
		required: ["action"],
	};
}

function changeParameters() {
	return {
		type: "object",
		properties: {
			action: { type: "string", enum: ["new", "archive"], description: "new opens a change directory, archive moves a finished one into openspec/changes/archive and syncs the specs." },
			change: { type: "string", description: "The change the call is about: for new the name to create (one kebab-case word), for archive the change to move." },
			confirm: { type: "string", description: "For archive only: the change name repeated exactly. Without it nothing runs." },
			schema: { type: "string", description: "Optional workflow schema for new; leave it out for the project's own default." },
			description: { type: "string", description: "Optional one-line description stored with a new change." },
			store: { type: "string", description: "Optional store id: a registered store is the OpenSpec root the change lives in. Both actions pass it to the CLI, which takes --store for new change and archive." },
			project: { type: "string", description: "Which OpenSpec project; leave it out for the working directory's own." },
		},
		required: ["action", "change"],
	};
}

function closeParameters() {
	return {
		type: "object",
		properties: {
			change: { type: "string", description: "The change whose row is closing." },
			row: { type: "string", description: "Which row: its number (2.1), its title, or a distinctive part of a title." },
			evidence: {
				type: "string",
				description:
					"What satisfies the row's Verify line, in the words that were measured: the test named and its result, the commit, the command and its number. Required - a tick without evidence is refused.",
			},
			project: { type: "string", description: "Which OpenSpec project; leave it out for the working directory's own." },
		},
		required: ["change", "row", "evidence"],
	};
}

function updateParameters() {
	return {
		type: "object",
		properties: {
			confirm: {
				type: "string",
				description: "Leave this out to get the plan. Give the exact target version (for example 1.16.1) to run openspec install - and only when the reader named the update in this conversation.",
			},
		},
		required: [],
	};
}

async function upstreamFacts(deps: Deps) {
	const cached = deps.readJson(deps.stateFile);
	const age = cached && typeof cached.at === "number" ? deps.now() - (cached.at as number) : null;
	if (cached && age !== null && age <= deps.ttlMs && (cached.tag || cached.unreachable)) {
		return { tag: (cached.tag as string) || null, date: (cached.date as string) || null, at: cached.at as number, fresh: true };
	}
	const got = await deps.fetchUpstream();
	const stamp = deps.now();
	deps.writeJson(deps.stateFile, { at: stamp, tag: got.tag, date: got.date, unreachable: got.tag === null });
	return { tag: got.tag, date: got.date, at: stamp, fresh: false };
}

export function buildTools(deps: Deps, host: HostRestartState = makeHostRestartState()) {
	// One question, answered exactly as a single call would answer it: the same argv, the same refusals,
	// the same clip. The batch branch and the single branch share this function, so a question asked inside
	// a list cannot come back shaped differently from the same question asked alone (design D1).
	async function answerOne(
		action: string,
		args: Record<string, unknown>,
		root: string,
		signal?: AbortSignal,
		countRun?: (n: number) => void,
	): Promise<{ text: string; details: Record<string, unknown>; refused: boolean }> {
		const refuse = (msg: string, details: Record<string, unknown>) => ({
			text: "openspec_query: " + msg,
			details: Object.assign({ refused: true }, details),
			refused: true,
		});
		// openspec_query answers reads. The write verbs live in the same action table because the argv must
		// come from what the CLI declares, and they are refused here (measured 2026-11-10: a query carrying
		// action "archive" built "archive <name> --json --yes" and ran it, so a read answered with an archive
		// and never asked for the reader's named word).
		if (!core.isReadOnlyAction(action)) {
			if (!core.ACTIONS[action]) {
				const built0 = core.buildArgv(action, args);
				return refuse(built0.error || "unknown action " + JSON.stringify(action), { actions: Object.keys(core.ACTIONS) });
			}
			return refuse(
				action + " writes to the project; openspec_query never writes. Ask it of " + (action === "init" ? "openspec_project" : "openspec_change") + ", which asks for the name to be repeated first. 0 commands ran.",
				{ cliRuns: 0, action: action },
			);
		}
		const built = core.buildArgv(action, args);
		if (built.error) return refuse(built.error, { actions: Object.keys(core.ACTIONS) });
		// An instruction belongs to one change (measured 2026-11-09: the CLI answers "Missing required
		// option --change" whenever a second change is active). One active change is filled in; several are
		// listed and the caller picks; none is the CLI's own answer to give.
		if (action === "instructions" && !args.change) {
			const many = activeChanges(deps, root);
			if (many.length > 1) {
				return refuse(
					"the instructions for " + JSON.stringify(args.kind || "") + " belong to one change, and this root holds " + many.length + " active changes: " + many.join(", ") + ". Name it in args.change.",
					{ changes: many },
				);
			}
			if (many.length === 1) built.argv = built.argv.slice(0, 2).concat(["--change", many[0], "--json"]);
		}
		// The root the call named is the directory the CLI runs in. Measured 2026-11-10: the CLI was spawned
		// with no cwd, so a call that named another repository got that repository's rows (read through deps)
		// and this process's own CLI answer in the same response - two roots in one reply, which is exactly
		// what a caller cannot see and cannot correct.
		const ran = await deps.runCli(built.argv, deps.callTimeoutMs, signal, root);
		if (countRun) countRun(1);
		const answer = core.interpretRun(ran);
		// One requirement, asked by the number the title list prints. The CLI answers that question with its own
		// envelope holding the one requirement and its scenarios; a number above the count is a failure the CLI
		// names ("Requirement 999 not found", measured 2026-11-14), and this answers it with the count the
		// caller should have stayed inside, not with the code.
		if ((action === "show" || action === "spec") && args.requirement !== undefined) {
			const asked = String(args.item !== undefined ? args.item : args.change || "");
			// The raw stdout, not the interpreted one: a run that exits 1 keeps its envelope in stdout, and that
			// envelope is the sentence worth quoting (interpretRun would hand back only its first words).
			const raw = String(ran.stdout || "");
			const picked = core.requirementAnswered(raw);
			if (picked.ok) {
				return {
					text: "requirement " + String(args.requirement) + " of " + asked + ", in the CLI's own answer to openspec " + built.argv.join(" ") + " (" + raw.length + " characters, its scenarios included):" + "\n" + clip(raw, deps.maxAnswerChars),
					details: { root: root, argv: built.argv, cliRuns: 1, requirement: Number(args.requirement), chars: raw.length },
					refused: false,
				};
			}
			const narrow = core.buildArgv(action, Object.assign({}, args, { requirement: undefined, requirements: true }));
			let said = "the CLI answered the number asked (" + String(args.requirement) + ") with: " + picked.error;
			let runs = 1;
			if (!narrow.error) {
				runs = 2;
				const narrowRan = await deps.runCli(narrow.argv, deps.callTimeoutMs, signal, root);
				if (countRun) countRun(1);
				const narrowAns = core.interpretRun(narrowRan);
				const facts = narrowAns.ok ? core.specTitles(narrowAns.stdout) : { ok: false, error: narrowAns.message };
				if (facts.ok) said = "requirement " + String(args.requirement) + " is above the count: " + asked + " holds " + facts.count + " requirements, so the numbers that read one run 1 to " + facts.count + ". The CLI's own words were: " + picked.error;
				else said += ", and the question that would have counted them answered: " + facts.error;
			}
			return {
				text: said + ". Nothing else ran. Ask a number inside that count, or ask this item with no number at all and the answer is the numbered list of its requirements.",
				details: { root: root, argv: built.argv, cliRuns: runs, requirement: Number(args.requirement) },
				refused: false,
			};
		}
		if (!answer.ok) return refuse(answer.message, { exit: (answer as any).exit ?? null, argv: built.argv, cliRuns: 1 });
		// Two shapes of one question, both about size. Measured 2026-11-14 on this repository's biggest spec,
		// telegram-bridge: its whole JSON answer is 153,615 characters against the bound this tool keeps of
		// 24,000, and the clipped answer carried 88 of its 122 requirement names, stopped mid-string, with the
		// requirement the session had just archived in the part it stopped short of - which is why that session
		// went and read the file by hand. The bound is what keeps one reply from eating the session, so it
		// stays; what changes is that the tool asks the CLI's own narrower question when the whole one will not
		// fit, and says in the answer what it narrowed and how to read the rest.
		if (action === "show" || action === "spec") {
			const whole = String(answer.stdout);
			const asked = String(args.item !== undefined ? args.item : args.change || "");
			// The whole answer will not fit: ask the same item in the CLI's narrowed shape and answer with the
			// titles, numbered by the number that reads one.
			if (whole.length > deps.maxAnswerChars) {
				const narrow = core.buildArgv(action, Object.assign({}, args, { requirements: true }));
				if (!narrow.error) {
					const narrowRan = await deps.runCli(narrow.argv, deps.callTimeoutMs, signal, root);
					if (countRun) countRun(1);
					const narrowAns = core.interpretRun(narrowRan);
					const facts = narrowAns.ok ? core.specTitles(narrowAns.stdout) : { ok: false, error: narrowAns.message };
					if (facts.ok) {
						const askLine = "args: { item: " + JSON.stringify(asked) + ", requirement: <n> }";
						const listed = core.titleListAnswer(asked, facts, whole.length, deps.maxAnswerChars, askLine, specFileHint(root, asked));
						return {
							text: listed.overBound ? clip(listed.text, deps.maxAnswerChars) : listed.text,
							details: { root: root, argv: built.argv, narrowArgv: narrow.argv, cliRuns: 2, wholeChars: whole.length, requirements: listed.count, titlesShown: listed.shown, titlesLeftOut: listed.leftOut, overBound: listed.overBound },
							refused: false,
						};
					}
					// The item named no requirements to list, so it is a change rather than a spec. The clipped
					// whole answer stays, and the answer says that is what happened instead of hiding it.
					return {
						text: clip(whole, deps.maxAnswerChars) + "\n\nopenspec-workflow-access: this item names no requirements to list (" + facts.error + "), so the answer above is the whole answer clipped at " + deps.maxAnswerChars + " characters, from openspec " + built.argv.join(" ") + ".",
						details: { root: root, argv: built.argv, narrowArgv: narrow.argv, cliRuns: 2, wholeChars: whole.length },
						refused: false,
					};
				}
			}
		}
		// The counts are the wrapper's job (D4): the CLI reports artifact states, the project's completion
		// criterion is a row count, so they are added here, in the call that read them.
		if (action === "changes") {
			const list = activeChanges(deps, root);
			const lines: string[] = ["Active changes in " + root];
			let openTotal = 0;
			let fromNote = 0;
			let fromProposal = 0;
			let fromNothing = 0;
			for (const name of list) {
				const s = rowSummary(deps, tasksPath(deps, root, name));
				openTotal += s.open;
				lines.push("  " + name + ": " + (s.present ? s.open + " open of " + s.total + " rows (" + s.done + " closed)" : "no tasks.md yet"));
				// What the change is about, in its own files (D7): the note its README.md keeps, else the
				// opening of its proposal. This is the reading a session paid for in shell on 2026-11-14.
				const dir = join(changesDir(deps, root), name);
				const a = core.changeAbout(readOrEmpty(deps, join(dir, "README.md")), readOrEmpty(deps, join(dir, "proposal.md")));
				if (!a.present) {
					fromNothing++;
					lines.push("      what it is about: this change keeps no words about itself - no note in its README.md, no opening paragraph under ## Why in its proposal.md");
					continue;
				}
				if (a.source === "README.md") fromNote++; else fromProposal++;
				const cut = a.truncated ? " (kept to " + core.CHANGE_ABOUT_MAX + " of " + a.wholeChars + " characters; " + a.leftOut + " left out)" : "";
				const stamp = a.source === "README.md" ? "" : " - words from proposal.md, the plan as it was written rather than a summary of the work";
				lines.push("      what it is about: " + a.text + cut + stamp);
			}
			if (list.length === 0) lines.push("  (no active changes)");
			lines.push("open rows across active changes: " + openTotal);
			lines.push("the counts are counted from each change's tasks.md and the words come from its own README.md note, the one `openspec new change --description` writes there, or else from the opening of its proposal.md, each kept to " + core.CHANGE_ABOUT_MAX + " characters: one CLI command for the list, the rest read from the files.");
			return { text: clip(lines.join("\n"), deps.maxAnswerChars), details: { root: root, changes: list.length, openRows: openTotal, aboutNote: fromNote, aboutProposal: fromProposal, aboutNone: fromNothing, argv: built.argv, cliRuns: 1 }, refused: false };
		}
		if (action === "rows") {
			const change = String(args.change || "");
			const file = tasksPath(deps, root, change);
			const s = rowSummary(deps, file);
			if (!s.present) return refuse("no tasks.md for change " + JSON.stringify(change) + " under " + changesDir(deps, root), { file: file });
			const open = s.rows.filter((r: any) => !r.done);
			const lines: string[] = ["Change " + change + ": " + open.length + " open of " + s.total + " rows (" + s.done + " closed) - " + file];
			for (const r of open) {
				const label = r.title.indexOf(r.id + " ") === 0 ? r.title : r.id + " " + r.title;
				lines.push("  [ ] " + label);
				if (r.verify) lines.push("      Verify: " + r.verify);
			}
			if (open.length === 0) lines.push("  (every row is closed)");
			return { text: clip(lines.join("\n"), deps.maxAnswerChars), details: { root: root, change: change, open: open.length, done: s.done, total: s.total, file: file, argv: built.argv, cliRuns: 1 }, refused: false };
		}
		if (action === "linked") {
			const change = String(args.change || "");
			const source = "openspec " + built.argv.join(" ");
			const file = tasksPath(deps, root, change);
			const s = rowSummary(deps, file);
			let status: any = null;
			try {
				status = JSON.parse(answer.stdout);
			} catch {
				status = null;
			}
			const lines: string[] = ["Linked answer for " + change + " - one call, six parts, each stamped with where it came from."];
			// Part 1: identity. The CLI's own words, not a re-derivation.
			lines.push("");
			lines.push("identity (from " + source + "):");
			if (status) {
				lines.push("  change: " + (status.changeName || change) + "; schema: " + (status.schemaName || "unknown") + "; planning home: " + ((status.planningHome && status.planningHome.kind) || "unknown"));
				lines.push("  root: " + ((status.planningHome && status.planningHome.root) || root));
			} else lines.push("  the CLI answer was not JSON; its own words: " + String(answer.stdout).slice(0, 200));
			// Part 2: artifact states, in the CLI's words.
			lines.push("");
			lines.push("artifacts (from " + source + "):");
			if (status && Array.isArray(status.artifacts)) {
				for (const a of status.artifacts) lines.push("  " + a.id + ": " + a.status);
				if (status.artifacts.length === 0) lines.push("  (none)");
			} else lines.push("  the CLI answer named no artifacts");
			// Part 3: the open rows and the Verify lines they demand - the project's own completion criterion.
			lines.push("");
			const rel = relative(root, file);
			if (!s.present) lines.push("open rows (from " + rel + "): no tasks.md for this change");
			else {
				const open = s.rows.filter((r: any) => !r.done);
				lines.push("open rows (from " + rel + "): " + open.length + " of " + s.total);
				for (const r of open) {
					const label = r.title.indexOf(r.id + " ") === 0 ? r.title : r.id + " " + r.title;
					lines.push("  [ ] " + label);
					if (r.verify) lines.push("      Verify: " + r.verify);
				}
				if (open.length === 0) lines.push("  (every row is closed)");
			}
			// Part 4: the capabilities the delta touches - the one read the tool did not have before this
			// change, so the answer can say "no specs/" instead of being silent about it.
			lines.push("");
			const specsDir = join(root, "openspec", "changes", change, "specs");
			const caps: string[] = [];
			for (const name of deps.listDir(specsDir).sort()) {
				if (name.startsWith(".") || !deps.existsDir(join(specsDir, name))) continue;
				const files = deps.listDir(join(specsDir, name)).filter((n) => n.endsWith(".md"));
				caps.push("  " + name + " - " + files.map((n) => "specs/" + name + "/" + n).join(", "));
			}
			lines.push("delta capabilities (under openspec/changes/" + change + "/specs/):");
			if (caps.length) lines.push(...caps);
			else lines.push("  no specs/ directory for this change: its delta touches no capability");
			// Part 5: validation, in the same call. A refusal here is an answer, not a missing part.
			lines.push("");
			const vBuilt = core.buildArgv("validate", { item: change });
			let validationState = "not asked";
			const validationSource = "openspec " + (vBuilt.error ? "(not asked)" : vBuilt.argv.join(" "));
			let cliRuns = 2;
			if (!vBuilt.error) {
				const vRan = await deps.runCli(vBuilt.argv, deps.callTimeoutMs, signal, root);
				const vAns = core.interpretRun(vRan);
				if (vAns.ok) {
					let vJson: any = null;
					try {
						vJson = JSON.parse(vAns.stdout);
					} catch {
						vJson = null;
					}
						const t = vJson && vJson.summary && vJson.summary.totals ? vJson.summary.totals : null;
					validationState = t ? (t.failed ? "FAILED: " + t.failed + " of " + t.items + " items" : "passed (" + t.passed + " of " + t.items + " items)") : "answered without a summary";
				} else {
					// A refusal is an answer here, in the CLI's own words: the row's completion criterion reads
					// this part, and silence about a failing validation is the wrong-number shape this change stops.
					validationState = "refused - " + vAns.message;
				}
			} else validationState = "not asked: " + vBuilt.error;
			lines.push("validation (from " + validationSource + "): " + validationState);
			// Part 6: the counts - the row numbers the report quotes.
			lines.push("");
			lines.push("counts (from " + rel + "): " + (s.present ? s.open + " open, " + s.done + " closed, " + s.total + " total" : "no tasks.md, so no counts"));
			return {
				text: clip(lines.join("\n"), deps.maxAnswerChars),
				details: { root: root, change: change, open: s.open, done: s.done, total: s.total, capabilities: caps.length, cliRuns: cliRuns, argv: built.argv },
				refused: false,
			};
		}
		return { text: clip(answer.stdout, deps.maxAnswerChars), details: { root: root, argv: built.argv, cliRuns: 1 }, refused: false };
	}

	const openspecQuery = {
		name: "openspec_query",
		label: "OpenSpec query",
		description:
			"Ask this OpenSpec project about itself without a shell: what changes are active, how many rows each has open and what each one is about in its own words, which rows of one change are open and what their Verify lines demand, what status/validate/doctor/link... say. One call answers one question or a list of them (calls), each under its own heading, against one root. Answers are size-bounded, and every count in one is the number the tool counted, not a floor. In the shell this is `openspec list`, `status`, `show`, `instructions`, `validate`, `doctor` and the rest, each with its output parsed by hand; a shell run of a verb this tool covers is refused, and this call answers instead. Each action reads its own argument: rows, status, linked and instructions read args.change (args.item names the same value), validate reads args.item (args.change names the same value), show and spec read args.item and narrow it with args.requirements: true for the requirement list without its scenarios or args.requirement: <n> for one requirement whole, instructions also reads args.kind, and changes, list, context, schemas, doctor and stores read no name at all. A spec that overflows the bound comes back as the numbered list of its requirements with the count, and the number printed there is the number to ask the requirement with: { action: 'spec', args: { item: 'telegram-bridge', requirement: 37 } }. What this tool never answers is a write - new, archive and init belong to openspec_change, and init to openspec_project, both of which ask for the name to be repeated first - and a full-text search of the archive; there the shell is the right door, and taking it is not a leak. Two calls that are always well formed: { action: 'changes' } asks the active changes of this project - each with its row counts and, under them, its own words about what it is about: the note its README.md keeps, else the opening of its proposal.md - and { action: 'rows', args: { change: 'my-change' }, project: '/home/me/repos/other' } asks one change's open rows in another repository. A shell read of a change's tasks.md - a grep, a cat, a python program counting lines - is this call's own question: `changes` counts them for every change, `rows` for one. A shell loop over each change's proposal.md to learn what each one is about is the same question: `changes` answers it in that one call, and says in words when a change holds no such words.",
		promptSnippet: "Ask an OpenSpec project: active changes with row counts, a change's open rows with their Verify lines, status, validate, linked set.",
		promptGuidelines: [
			"For what is open across changes, or a change's open rows and their Verify lines, call openspec_query (actions changes, rows) instead of grepping tasks.md files.",
			"A rows answer is the completion criterion: quote its open count in a report from the answer, not from memory.",
			"When openspec_query says there is no OpenSpec root here, believe it: it checked the directory and created nothing. Name the path of the project you meant.",
			"openspec_query never writes. To tick a row, use openspec_row_close with the evidence.",
			"To open a change or archive one, use openspec_change, not the shell: it checks the name before anything runs.",
			"The pipeline is propose (openspec_change new, then write proposal, spec delta, design, tasks), apply (work the rows, close each with openspec_row_close and its measured evidence), archive (openspec_change, on the reader's named word). Implementation belongs to the apply step, never to the propose step.",
			"Where an artifact's own guidance is wanted, ask for it: action=instructions with kind proposal|specs|design|tasks|apply and the change name. The CLI writes it, the tool passes it through; no skill restates it.",
			"A store is an argument (args.store), never a flag copied through prose. Which stores exist is openspec_project action=stores.",
			"Several questions in one call travel as calls: a list of { action, args } answered in the order given, each under its own heading, against one root and one path. A call that carries both an action and a list answers the action first, then the list; the same question in both places runs once. A list over the cap is refused whole with the count it reached.",
			"linked is the whole-change answer: identity, artifact states, open rows with their Verify lines, the delta's capabilities, validation and counts, each stamped with its source. One call is enough to pick a change back up.",
			"The `project` argument names the repository the CLI runs in, so a question about another repository is answered from that repository, both the file reads and the CLI part; it names a project, never a file inside one.",
		],
		parameters: queryParameters(),
		async execute(_id: string, params: Record<string, unknown>, signal?: AbortSignal) {
			const action = String(params.action || "");
			// An argument belongs under args. Measured 2026-11-09: a validate asked with `item` at the top level was
			// dropped without a word, the call ran `validate --all`, and the whole tree came back as the answer to a
			// question about one change. This is the one mistake in the file that costs a wrong answer instead of a
			// refusal, so it is refused and nothing runs.
			const declaredShape = ["action", "args", "project", "calls"];
			const stray = Object.keys(params || {}).filter((k) => declaredShape.indexOf(k) === -1);
			if (stray.length > 0) {
				return textResult("openspec_query: " + stray.map((k) => JSON.stringify(k)).join(", ") + " arrived at the top level of the call; an action's own arguments belong under args, as { action: " + JSON.stringify(action) + ", args: { " + stray[0] + ": ... } }. No command ran.", { refused: true, stray: stray, cliRuns: 0 });
			}
			const where = locateRoot(deps, params.project as string | undefined);
			if (where.reason !== "") return textResult("openspec_query: " + where.reason, { refused: true, created: false });
			// One root for the whole call: a batch asks its questions against the root this call resolved, and
			// no element gets to point somewhere else.
			const root = where.root;
			if (params.calls !== undefined) {
				if (!Array.isArray(params.calls)) {
					return textResult("openspec_query: calls must be a list of { action, args }; it arrived as " + (params.calls === null ? "null" : typeof params.calls) + ". 0 commands ran.", { refused: true, cliRuns: 0 });
				}
				const list = params.calls as unknown[];
				// The schema requires `action` even when the call carries a list, so an agent that asks several
				// questions at once must also name one of them. Measured 2026-11-13: such a call answered the list
				// alone and said nothing about the question it had dropped, and the agent paid two further calls for
				// it - the second for an argument name that action does not read. So the call's own action is the
				// first question of the batch it carries, unless the list already carries that same question, which
				// is what an agent does when it copies the first element into the field the schema demands.
				const topArgs = (params.args || {}) as Record<string, unknown>;
				const sameQuestion = (v: unknown) =>
					!!v && typeof v === "object" && !Array.isArray(v) && String((v as Record<string, unknown>).action || "") === action && JSON.stringify((v as Record<string, unknown>).args || {}) === JSON.stringify(topArgs);
				const asked: unknown[] = [];
				let joinedNote = "";
				if (action !== "") {
					if (list.some(sameQuestion)) joinedNote = "note: the call's own action " + JSON.stringify(action) + " is already in the list, so it was asked once.";
					else asked.push({ action: action, args: topArgs });
				}
				for (const el of list) asked.push(el);
				if (asked.length === 0) return textResult("openspec_query: calls arrived as an empty list, so there is nothing to answer. 0 commands ran.", { refused: true, cliRuns: 0 });
				if (asked.length > core.MAX_BATCH_CALLS) {
					return textResult("openspec_query: a batch of " + asked.length + " questions is over the cap this call answers at once (" + core.MAX_BATCH_CALLS + "); split it into two calls. 0 commands ran.", { refused: true, asked: asked.length, cap: core.MAX_BATCH_CALLS, cliRuns: 0 });
				}
				let cliRuns = 0;
				let refusedCount = 0;
				const answers: { label: string; text: string }[] = [];
				for (let i = 0; i < asked.length; i++) {
					const el = asked[i];
					if (!el || typeof el !== "object" || Array.isArray(el)) {
						refusedCount++;
						answers.push({ label: "element " + (i + 1), text: "openspec_query: element " + (i + 1) + " of the batch is not an { action, args } object, so nothing ran for it." });
						continue;
					}
					const element = el as Record<string, unknown>;
					const elStray = Object.keys(element).filter((k) => k !== "action" && k !== "args");
					if (elStray.length > 0) {
						refusedCount++;
						answers.push({
							label: "element " + (i + 1),
							text: "openspec_query: " + elStray.map((k) => JSON.stringify(k)).join(", ") + " arrived at the top level of batch element " + (i + 1) + "; an action's own arguments belong under args. No command ran for it.",
						});
						continue;
					}
					const elAction = String(element.action || "");
					const elArgs = (element.args || {}) as Record<string, unknown>;
					const one = await answerOne(elAction, elArgs, root, signal, (n: number) => {
						cliRuns += n;
					});
					if (one.refused) refusedCount++;
					answers.push({ label: core.batchLabel(elAction || "(no action)", elArgs), text: one.text });
				}
				const said = core.composeBatch(answers) + (joinedNote ? "\n\n" + joinedNote : "");
				if (asked.length > list.length) {
					return textResult(clip(said + "\n\nnote: the call's own action " + JSON.stringify(action) + " ran as question 1 of the batch, before its " + list.length + " question" + (list.length === 1 ? "" : "s") + ".", deps.maxAnswerChars), {
						root: root,
						questions: asked.length,
						answered: asked.length - refusedCount,
						refused: refusedCount,
						topLevelAsked: true,
						cliRuns: cliRuns,
					});
				}
				return textResult(clip(said, deps.maxAnswerChars), {
					root: root,
					questions: asked.length,
					answered: asked.length - refusedCount,
					refused: refusedCount,
					cliRuns: cliRuns,
				});
			}
			const one = await answerOne(action, (params.args || {}) as Record<string, unknown>, root, signal);
			return textResult(one.text, one.details);
		},
	};

	const openspecRowClose = {
		name: "openspec_row_close",
		label: "OpenSpec row close",
		description:
			"Tick one task row in a change's tasks.md and write the evidence under it, in the shape this repository already uses. Evidence is required: a tick without measured evidence is refused, and the refusal quotes the row's Verify line. No other OpenSpec file is ever written. In the shell this is an editor over one line of a tasks.md, a note written by hand in the shape of the notes around it, and a grep to count what the tick changed. It answers one row per call, and its own arguments are those four: the change, the row by number or by a part of its title, the evidence that satisfies that row's Verify line, and the project when the work is not in the working directory. What it does not answer is the state of a change - that is openspec_query, whose `rows` and `linked` answers count the rows and quote the Verify lines - and it never writes any OpenSpec file but the one tasks.md.",
		promptSnippet: "Close one OpenSpec task row: tick it, write the measured evidence as its note, return the diff and the new counts.",
		promptGuidelines: [
			"Close a row with openspec_row_close, never by editing tasks.md: the call refuses an empty evidence and repeats a closed row.",
			"Put in the evidence what the Verify line asked for - the test named and its result, the commit, the number measured - in the words you would quote in the report.",
			"The answer carries the before line, the after line, the diff and the new counts; quote those counts from the answer.",
			"If the refusal names a Verify line you have not satisfied, the row stays open: say so in the report instead of ticking it.",
		],
		parameters: closeParameters(),
		async execute(_id: string, params: Record<string, unknown>) {
			const where = locateRoot(deps, params.project as string | undefined);
			if (where.reason !== "") return textResult("openspec_row_close: " + where.reason, { refused: true, created: false });
			const change = String(params.change || "");
			const file = tasksPath(deps, where.root, change);
			const rel = relative(where.root, file);
			if (!core.isWritablePath(rel)) return textResult("openspec_row_close: refusing to write " + rel + "; the only file this tool writes is a change's tasks.md", { refused: true });
			let text: string;
			try {
				text = deps.readFile(file);
			} catch {
				return textResult("openspec_row_close: no tasks.md for change " + JSON.stringify(change) + " at " + file, { refused: true, file: file });
			}
			const res = core.renderClose(text, params.row as string, params.evidence as string, { now: new Date(deps.now()).toISOString().slice(0, 10) });
			if (res.error) return textResult("openspec_row_close: " + res.error, { refused: true, verify: res.verify || "", file: file });
			deps.writeFile(file, res.text);
			const lines = [
				"Closed row " + res.rowId + " of change " + change + " (" + file + ")",
				"  before: " + res.before.trim(),
				"  after:  " + res.after.trim(),
				"  note:   " + res.note.trim(),
				"counts now: " + res.counts.open + " open, " + res.counts.done + " closed, " + res.counts.total + " total",
				"diff:",
				res.diff,
			];
			return textResult(clip(lines.join("\n"), deps.maxAnswerChars), {
				change: change,
				row: res.rowId,
				open: res.counts.open,
				done: res.counts.done,
				total: res.counts.total,
				file: file,
			});
		},
	};

	const openspecInstallState = {
		name: "openspec_install_state",
		label: "OpenSpec tool state",
		description:
			"Say what OpenSpec this machine runs and what upstream has: installed version, when the binary was built, the newest release tag and its date, whether the install is behind, and the age of the cached upstream facts. Reads only - it never updates anything. In the shell this is `openspec --version` read next to the install cache and the release channel, by hand, twice a session. It answers one thing: the install and its upstream. The update itself belongs to openspec_install_update, which prints a plan and runs nothing without the reader's named version, and nothing here changes a byte on disk.",
		promptSnippet: "Report the installed OpenSpec version against the newest upstream release, with the cache age; reads only.",
		promptGuidelines: [
			"Ask openspec_install_state before blaming the CLI for a surprise in its answers: a behind install explains a missing command.",
			"Quote the version pair from the answer, never from memory, and say whether the upstream facts were fresh or stale.",
			"openspec_install_state writes nothing; an update is openspec_install_update, and it needs the reader's named word.",
		],
		parameters: { type: "object", properties: {}, required: [] },
		async execute() {
			const facts = await upstreamFacts(deps);
			const answer = core.stateAnswer({
				installed: deps.installedVersion(),
				binaryDate: deps.binaryDate(),
				upstream: facts.tag,
				upstreamDate: facts.date,
				cachedAt: facts.at,
				now: deps.now(),
				ttlMs: deps.ttlMs,
			});
			return textResult(answer.text + "\nthis answer read no project files and wrote nothing", { behind: answer.behind, fresh: facts.fresh, installed: deps.installedVersion() });
		},
	};

	const openspecChange = {
		name: "openspec_change",
		label: "OpenSpec change lifecycle",
		description:
			"Open a change directory or archive a finished one through the CLI, without a shell. Opening refuses a name that is not one kebab-case word, or one already taken. Archiving refuses until the caller repeats the change name exactly, and says how many rows are still open: an archive moves the directory and syncs the specs, so it belongs to the reader's named word, not to the agent's judgement. Its own arguments: `action` is new or archive; `change` is the name in both cases; `confirm` is the change name repeated, and without it nothing runs; `schema` and `description` belong to new only (a workflow schema, and a one-line note kept with the change); `store` is a registered store id when the change lives in one; `project` names another repository. Ask openspec_query first when you are not sure the change is open or whether its rows are shut: its `linked` answer arrives with the open rows and their Verify lines, and the refusal that quotes them is cheaper than an archive that will be refused. In the shell this is `openspec new change <name>` and `openspec archive <name>`, with the name and the open-row count checked by eye first. What this tool never does is write inside a change: proposal.md, tasks.md, design.md and the spec deltas are files, and a row is closed by openspec_row_close.",
		promptSnippet: "Open a change, or archive one behind a repeated name; refuses on a bad name and quotes the open rows.",
		promptGuidelines: [
			"Open a change with openspec_change (action=new) instead of the shell: the name is checked before anything runs, and an existing name is refused.",
			"Archive only after the reader asked for it, passing confirm equal to the change name; report the CLI's own answer about what it moved and synced.",
			"A refusal that names open rows is the completion criterion speaking: close the rows, do not pass confirm to get past it.",
			"A change that lives in a registered store is opened and archived with store given as an argument, so the call cannot land on the wrong root.",
		],
		parameters: changeParameters(),
		async execute(_id: string, params: Record<string, unknown>, signal?: AbortSignal) {
			const action = String(params.action || "");
			const name = String(params.change || "");
			const where = locateRoot(deps, params.project as string | undefined);
			if (where.reason !== "") return textResult("openspec_change: " + where.reason, { refused: true, ran: false });
			if (action === "new") {
				const problem = core.changeNameProblem(name);
				if (problem) return textResult("openspec_change: " + problem + "; nothing was created.", { refused: true, created: false });
				if (name === "archive") return textResult('openspec_change: "archive" names the directory finished changes move into, so it is not a change name.', { refused: true, created: false });
				const target = join(changesDir(deps, where.root), name);
				if (deps.existsDir(target)) return textResult("openspec_change: change " + JSON.stringify(name) + " already exists at " + target + "; nothing was created.", { refused: true, created: false, path: target });
				const asked: Record<string, string> = { name: name };
				if (params.schema) asked.schema = String(params.schema);
				if (params.description) asked.description = String(params.description);
				if (params.store) asked.store = String(params.store);
				const built = core.buildArgv("new", asked);
				if (built.error) return textResult("openspec_change: " + built.error, { refused: true, created: false });
				const answer = core.interpretRun(await deps.runCli(built.argv, deps.callTimeoutMs, signal, where.root));
				if (!answer.ok) return textResult("openspec_change: " + answer.message, { refused: true, created: false, exit: (answer as any).exit ?? null, argv: built.argv });
				return textResult(clip(answer.stdout, deps.maxAnswerChars), { created: true, root: where.root, change: name, argv: built.argv });
			}
			if (action === "archive") {
				const s = rowSummary(deps, tasksPath(deps, where.root, name));
				if (String(params.confirm || "") !== name || name === "") {
					return textResult(
						"openspec_change: archive needs confirm equal to the change name " + JSON.stringify(name) + ", and only the reader's named word entitles it. Nothing ran. " +
							(s.present ? "Its open rows: " + s.open + " of " + s.total + " - the change's own completion criterion." : "No tasks.md was found for it at " + tasksPath(deps, where.root, name) + "."),
						{ refused: true, moved: false, open: s.open, total: s.total, ran: false },
					);
				}
				const archiveAsked: Record<string, string> = { change: name };
				if (params.store) archiveAsked.store = String(params.store);
				const built = core.buildArgv("archive", archiveAsked);
				if (built.error) return textResult("openspec_change: " + built.error, { refused: true, moved: false });
				const answer = core.interpretRun(await deps.runCli(built.argv, deps.callTimeoutMs, signal, where.root));
				if (!answer.ok) return textResult("openspec_change: " + answer.message, { refused: true, moved: false, exit: (answer as any).exit ?? null, argv: built.argv });
				return textResult(clip(answer.stdout, deps.maxAnswerChars), { moved: true, change: name, argv: built.argv });
			}
			return textResult("openspec_change: action is new or archive, not " + JSON.stringify(action), { refused: true, ran: false });
		},
	};

	const openspecInstallUpdate = {
		name: "openspec_install_update",
		label: "OpenSpec update plan",
		description:
			"Print the command that would bring the OpenSpec install up to the newest release tag, and what it replaces, and write nothing. It runs the install only when the exact target version is given as confirm - and that belongs to the reader's named word in this conversation, because a running agent may be mid-task on the old version. In the shell this is `openspec install <version>` - the command this tool prints instead, and runs only on the reader's named version. It answers one question, the update; the state of the install is openspec_install_state, and the version numbers a report quotes come from that answer rather than from memory. A project's changes are nobody's business here: openspec_query reads them and openspec_change moves them.",
		promptSnippet: "Plan the OpenSpec update in words (runs nothing); apply it only on the reader's named version.",
		promptGuidelines: [
			"Plan with openspec_install_update (no confirm) to tell the reader what the update would do; it changes nothing.",
			"Never pass confirm on your own judgement: the update replaces the binary a running agent may be using. Ask the reader first.",
			"After an approved run, report the version before and after from the answer.",
		],
		parameters: updateParameters(),
		async execute(_id: string, params: Record<string, unknown>) {
			const before = deps.installedVersion();
			const facts = await upstreamFacts(deps);
			const target = facts.tag ? String(facts.tag).replace(/^[vV]/, "") : null;
			const bin = deps.binPath();
			if (!target) {
				return textResult("openspec_install_update: the newest upstream release is unknown right now (the release channel did not answer), so there is nothing to plan. Nothing was run.", { refused: true, installed: before });
			}
			const cmp = core.compareVersions(before, facts.tag);
			const plan = [
				"plan: openspec install " + target,
				"effect: replaces " + bin + " (currently " + (before || "not installed") + ", dated " + (deps.binaryDate() || "unknown") + ")",
				"upstream: " + facts.tag + (facts.date ? ", published " + facts.date : ""),
				"behind: " + (cmp.behind === null ? "unknown - " + cmp.note : cmp.behind ? "yes" : "no - this install is already at or past " + target),
				"this call ran nothing and wrote nothing; confirm=" + JSON.stringify(target) + " runs it, and only after the reader names the update in this conversation.",
			];
			const confirm = String(params.confirm || "");
			if (confirm === "") return textResult(plan.join("\n"), { planned: target, installed: before, behind: cmp.behind, ran: false });
			if (confirm !== target) {
				return textResult(
					"openspec_install_update: confirm must be the exact target version (" + target + ") - and only the reader's named word entitles it. Nothing was run.",
					{ refused: true, expected: target, got: confirm, ran: false },
				);
			}
			const ran = deps.runInstall(target);
			const after = deps.installedVersion();
			// SAFETY: runInstall answers with the same record runCli does - code, stdout, stderr, killed,
			// failedToStart - and the tests build both by hand in that shape. The cast states that invariant;
			// nothing in this call reads a field the two do not share.
			const answer = core.interpretRun(ran as unknown as RunResult);
			const lines = [
				"ran: openspec install " + target,
				"version before: " + (before || "not installed"),
				"version after:  " + (after || "unknown"),
				"replaced: " + bin,
				"the agent's own next question to openspec_install_state will report the new version",
			];
			if (!answer.ok) lines.push("the CLI said: " + answer.message);
			return textResult(clip(lines.join("\n"), deps.maxAnswerChars), { ran: true, before: before, after: after, ok: answer.ok });
		},
	};

	function projectParameters() {
		return {
			type: "object",
			properties: {
				action: { type: "string", enum: ["stores", "templates", "init"], description: "stores (which stores are registered on this machine), templates (the artifact templates a schema resolves to), init (make a project an OpenSpec root)." },
				project: { type: "string", description: "For init: the project to initialize, given as its absolute path. Left out for the reads." },
				schema: { type: "string", description: "For templates: which schema to resolve (the CLI's default otherwise)." },
				confirm: { type: "string", description: "For init only: the same absolute path, repeated exactly. Without it nothing runs - this is the one action of this tool that writes a directory." },
			},
			required: ["action"],
		};
	}

	const openspecProject = {
		name: "openspec_project",
		label: "OpenSpec project questions",
		description:
			"The three OpenSpec questions that were steps in the shell until now: which stores are registered, what templates a schema resolves to, and making a project into an OpenSpec root. Initialization configures no agent instruction files (--tools none), so a project initialized through this tool does not acquire a set of generated skills with it: the tools are the surface. init runs only when confirm repeats that project's path exactly - the `project` argument names the project, never a file inside it. In the shell this is `openspec store list`, `openspec templates` and `openspec init <project>`. What it does not do is move a change: opening and archiving belong to openspec_change, which takes a store id as an argument too. And of the three actions here, only `init` writes, and only on that repeated path - read it as the question that needs the reader's word, not as a step to take on the side of another one.",
		promptSnippet: "Which stores exist, what a schema's templates are, and a project root created only on a repeated path.",
		promptGuidelines: [
			"For a store, ask rather than guess: openspec_project action=stores answers in the CLI's own words, and its id is what args.store carries on every other call.",
			"A project without a root is initialized with action=init and confirm equal to its absolute path, and only when the reader wants a root there. Never initialize on the side of another question.",
			"init writes no generated agent instruction files, so the tool surface stays the surface; an initialization that configures AI tools belongs to the reader at a terminal.",
		],
		parameters: projectParameters(),
		async execute(_id: string, params: Record<string, unknown>, signal?: AbortSignal) {
			const action = String(params.action || "");
			if (action === "init") {
				const target = String(params.project || "");
				if (!isAbsolute(target)) return textResult("openspec_project: init needs the project in project, given as its absolute path (it was " + JSON.stringify(target) + "); nothing ran.", { refused: true, created: false, ran: false });
				if (String(params.confirm || "") !== target) {
					return textResult(
						"openspec_project: init writes an openspec/ directory into " + target + " and configures no agent instruction files (--tools none). It runs only when confirm repeats that path exactly - creating a root belongs to the reader's named word, not to a question that failed. Nothing ran.",
						{ refused: true, created: false, ran: false, path: target },
					);
				}
				const built = core.buildArgv("init", { project: target });
				if (built.error) return textResult("openspec_project: " + built.error, { refused: true, created: false });
				const answer = core.interpretRun(await deps.runCli(built.argv, deps.callTimeoutMs, signal));
				if (!answer.ok) return textResult("openspec_project: " + answer.message, { refused: true, created: false, exit: (answer as any).exit ?? null, argv: built.argv });
				return textResult(clip(answer.stdout, deps.maxAnswerChars), { created: true, root: target, agentFiles: "none", argv: built.argv });
			}
			const asked: Record<string, string> = {};
			if (action === "templates" && params.schema) asked.schema = String(params.schema);
			const built = core.buildArgv(action, asked);
			if (built.error) return textResult("openspec_project: " + built.error, { refused: true, argv: null });
			const answer = core.interpretRun(await deps.runCli(built.argv, deps.callTimeoutMs, signal));
			if (!answer.ok) return textResult("openspec_project: " + answer.message, { refused: true, exit: (answer as any).exit ?? null, argv: built.argv });
			return textResult(clip(answer.stdout, deps.maxAnswerChars), { action: action, argv: built.argv });
		},
	};

	const restartOwnHost = selfRestartTool(deps, host);

	return [openspecQuery, openspecRowClose, openspecChange, openspecInstallState, openspecInstallUpdate, openspecProject, restartOwnHost];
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

function selfRestartTool(deps: Deps, host: HostRestartState) {
	return {
		name: "restart_own_host",
		label: "End the host answering this session",
		description:
			"End the host process that is answering this session, so the reader's next message is read by a fresh process on the code the machine has already installed. It is the reload a session can do for itself: until now a session that changed its own extension text had to say so in its answer and wait, while the operator typed the restart command - and that command rebuilds the binary and restarts the service, taking the bridge, every other chat and every run in flight with it. This tool rebuilds nothing and reaches nothing outside the calling process: no build, no service manager, no signal to the bridge, the daemon, or another chat's host. Ask for it when the reader has said in this conversation that he wants the new code read: the tool cannot check that, so the machine-side guard it does hold is a window - one accepted ask per project directory per ten minutes, overridable by PIBOT_SELF_RESTART_WINDOW_MS - written to a marker outside this process, because the process that restarted is the one that must not restart again. The host is not ended at the ask: the ask arms it, and pi's own settle boundary makes the single request, so the answer in flight reaches the reader first. What this never reloads is the Go code of the bridge itself: that is the reader's restart command, and the description says so because the tool cannot. `note` carries the reader's ask into the marker and the journal line, where a reason outlives the process it was said in, and nothing branches on it.",
		promptSnippet: "End the agent host answering this session so the next message runs on the code already installed; never the service, never another chat.",
		promptGuidelines: [
			"restart_own_host ends only the process answering you, and reloads only what is already installed for that session - extension and skill text. It runs no build, so a change to the Go code is still the reader's restart command.",
			"Ask for it on the reader's word in the conversation, not on your own: the tool cannot check his word, and the ten-minute window per project directory is the only machine-side guard against a process restarting itself in a loop.",
			"After an accepted ask, tell the reader in his own language, before your turn ends, that this session's host is ending and why: the fresh process will not announce it, and nothing was cut.",
			"Do not leave a question open in the chat when the host ends: the bridge closes an open question as a refusal the moment the process that asked it is gone.",
		],
		parameters: {
			type: "object",
			properties: {
				note: { type: "string", description: "Optional: the reader's ask in his own words, in one sentence. It is written into the marker and into the journal line so the restart has a reason attached that outlives this process; nothing branches on it, and leaving it out changes nothing about what the call does." },
			},
		},
		async execute(_id: string, params: Record<string, unknown>, _signal?: AbortSignal, _onUpdate?: unknown, ctx?: any) {
			const where = deps.restartMarkerFile();
			const windowMs = deps.selfRestartWindowMs;
			const now = deps.now();
			const note = String((params && params.note) || "").replace(/\s+/g, " ").trim().slice(0, 200);
			// A marker that cannot be read back is no guard, and an ask that cannot be guarded is not taken:
			// the window is the whole of the machine-side bound, so a marker that failed to land refuses the ask
			// instead of letting the next host restart again an instant later.
			const marker = deps.readJson(where);
			if (marker && typeof marker.at === "number" && now - marker.at < windowMs) {
				const since = now - marker.at;
				const clearsAt = marker.at + windowMs;
				deps.log(SELF_RESTART_LOG + " refused: the accepted ask of this project directory is " + clockWords(since) + " old and the window is " + clockWords(windowMs) + "; the next ask runs after " + new Date(clearsAt).toISOString());
				return textResult(
					"restart_own_host: refused, and no process ended. The last accepted ask for this project directory is " + clockWords(since) + " old, and the window this machine holds is " + clockWords(windowMs) + ": the next ask runs after " + new Date(clearsAt).toISOString() + ". The marker is " + where + "; it lives outside this process because the process that restarted is the one that must not restart again, and it is keyed to the project directory, so a second session working in the same directory shares the same window.\n" +
						"What you may do: finish the turn and tell the reader the reload is waiting on the window; or ask again once it clears. What this tool never does is reach the service - a change to the bridge's own Go code is the reader's restart command, because that restart takes the bridge and every other chat with it.",
					{ refused: true, ended: false, marker: where, sinceMs: since, windowMs: windowMs },
				);
			}
			if (!ctx || typeof ctx.shutdown !== "function") {
				deps.log(SELF_RESTART_LOG + " refused: this harness hands the extension no shutdown request, so no process could be ended and no marker was written");
				return textResult(
					"restart_own_host: refused, and nothing was written or ended. This harness gives the extension no shutdown request to make (`ctx.shutdown` is absent), so there is no way for this process to end itself politely - which is the only way this tool ends a host. In a terminal session of pi the same act is Ctrl+C or the reader's /quit; under the bridge, ask again from a session pi runs for the chat.",
					{ refused: true, ended: false, markerWritten: false },
				);
			}
			deps.writeJson(where, { at: now, windowMs: windowMs, note: note });
			const written = deps.readJson(where);
			if (!written || written.at !== now) {
				deps.log(SELF_RESTART_LOG + " refused: the window marker at " + where + " did not read back, so the guard would not hold and no process ended");
				return textResult(
					"restart_own_host: refused, and no process ended. The window marker for this project directory could not be written and read back at " + where + ", and the window is the only machine-side guard this act has: an unguarded restart is one a run could repeat until the machine stops. Nothing armed, nothing ended.",
					{ refused: true, ended: false, markerWritten: false, marker: where },
				);
			}
			host.armed = true;
			deps.log(SELF_RESTART_LOG + " armed: the host ends at this run's settle, the marker is " + where + " at " + new Date(now).toISOString() + ", window " + clockWords(windowMs) + (note === "" ? "" : ", the ask named: " + note) + ", so the next ask for this project directory runs after " + new Date(now + windowMs).toISOString());
			return textResult(
				"restart_own_host: armed, nothing has ended yet. At this run's settle boundary pi will be asked to shut down - one request, made by the extension that armed it - so the answer you are writing reaches the reader before the process goes, and the session is not left marked running. The marker is at " + where + ", and the next ask for this project directory runs after " + new Date(now + windowMs).toISOString() + ".\n" +
					"Before this turn ends, in the reader's language: say that this session's host is ending and why, and that a change to the bridge's Go code is still his restart command; ask nothing of him, because a question open when the host ends is closed as a refusal; end what matters now - commits, closed task rows - because the fresh process reads the code that is installed now, and the session record with it.",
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
	return async function onSettled(_event: unknown, ctx: any): Promise<unknown> {
		if (!host.armed || host.requested) return undefined;
		if (!ctx || typeof ctx.shutdown !== "function") {
			deps.log(SELF_RESTART_LOG + " the run settled with the ask armed, but this harness hands the extension no shutdown request: nothing ends");
			return undefined;
		}
		host.requested = true;
		deps.log(SELF_RESTART_LOG + " the run settled with the ask armed: pi is asked to shut down now, and the reader's answer went out before it");
		ctx.shutdown();
		return undefined;
	};
}

export type PiHost = {
	registerTool: (tool: unknown) => void;
	on?: (name: string, handler: (event: any, ctx?: any) => Promise<unknown> | unknown) => void;
};

/**
 * The shell pointer (change the-openspec-skills-call-the-tools-not-the-shell).
 *
 * The six generated openspec-* skills name the CLI 110 times, 84 of them questions the tools here answer;
 * a measurement window of 130 tool calls still held 6 shell runs of those same questions (openspec-core.js,
 * the LEAK_COVERED table, carries the numbers). The skills cannot be edited - they are regenerated by
 * "openspec update" - so the pointer lives here, in pi's own tool_call hook (docs/extensions.md: "can block
 * or mutate input"): the first shell attempt of a covered question is blocked and the reason carries the
 * exact call to make instead; a repeat of the same command runs, because the project rule lets the shell
 * through on a stated reason and a refusal that never yields would overstate it. One journal line per event.
 *
 * The memory is per process, so a restart does not hand out a pass.
 */
export function shellPointer(deps: Deps) {
	const pointed = new Map<string, boolean>();
	return async function onToolCall(event: any): Promise<unknown> {
		if (!event || event.toolName !== "bash") return undefined;
		const command = event.input && typeof event.input.command === "string" ? event.input.command : "";
		const leak = core.shellLeak(command);
		if (!leak) return undefined;
		const key = command.trim();
		if (pointed.get(key)) {
			pointed.delete(key);
			deps.log("openspec-pointer: the shell ran \"" + key.slice(0, 90) + "\" after the pointer offered " + leak.callText);
			return undefined;
		}
		if (pointed.size >= 256) pointed.clear();
		pointed.set(key, true);
		deps.log("openspec-pointer: a shell run of openspec " + leak.verb + " was blocked; the call that asks the same question is " + leak.callText);
		return {
			block: true,
			reason:
				"openspec " + leak.verb + " is a question the openspec tools answer, so it did not run. Make this call instead: " + leak.callText +
				". The shell stays available when it is really wanted: send the same command again and it runs, with a line in the journal.",
		};
	};
}

/**
 * A row ticked by hand meets the closer first (2026-11-12, the reader's "почему write вместо инструментов openspec").
 *
 * Measured that day over three transcripts: 16 `edit` calls ticked rows of `tasks.md` while `openspec_row_close`
 * was called 9 times - and every hand tick is a closed row with no evidence under it, which is the exact defect
 * the closer was built to refuse. The shell leak of the same family (an `openspec` command in a shell) has had a
 * pointer since change 6; the edit path had nothing, because the census only looked at the shell.
 *
 * One refusal per row per session. A second identical call runs: the guard is a pointer with a memory, not a
 * lock, and the agent in front of it knows the file better than this does. What the guard refuses is the quiet
 * case - the tick nobody was asked about.
 */
export function rowTickGuard(deps: Deps, state?: { refused: Set<string> }) {
	const refused = state ? state.refused : new Set<string>();
	const TICK_TOOLS = ["edit", "multiedit", "multi_edit", "write", "create_file", "write_file", "str_replace"];
	return async function onTick(event: any): Promise<unknown> {
		const name = String((event && event.toolName) || "").toLowerCase();
		if (TICK_TOOLS.indexOf(name) === -1) return undefined;
		const input = (event && event.input) || {};
		const rawPath = String(input.path || input.file_path || input.filePath || "");
		if (rawPath === "" || core.activeTasksChange(rawPath) === null) return undefined;
		const where = isAbsolute(rawPath) ? rawPath : resolve(deps.cwd(), rawPath);
		let disk: string | null = null;
		try {
			disk = deps.readFile(where);
		} catch {
			disk = null;
		}
		const hit = core.handTickedRows({ toolName: name, input: { ...input, path: where } }, disk);
		if (!hit) return undefined;
		const ids = hit.ticks.map((t: any) => t.id);
		const key = hit.change + "::" + ids.join(",");
		if (refused.has(key)) {
			deps.log("openspec-rowtick: allowed the second time - row(s) " + ids.join(", ") + " of " + hit.change + " ticked by hand, no evidence written");
			return undefined;
		}
		if (refused.size >= 256) refused.clear();
		refused.add(key);
		const lines = hit.ticks.map((t: any) =>
			"  - " + t.id + ": " + t.title.slice(0, 80) +
			(t.verify ? " - its Verify line asks for: " + t.verify.slice(0, 160) : " - this row carries no Verify line")
		);
		const one = hit.ticks[0];
		deps.log("openspec-rowtick: a hand tick of row(s) " + ids.join(", ") + " of " + hit.change + " was refused; the closer is openspec_row_close");
		return {
			block: true,
			reason:
				"A row of an OpenSpec change closes with its evidence, and this call ticks the box without carrying any, so nothing ran. " +
				"It came to close, by hand, " + hit.ticks.length + " row(s) of " + hit.change + ":\n" + lines.join("\n") +
				"\nMake this call instead: openspec_row_close { change: " + JSON.stringify(hit.change) + ", row: " + JSON.stringify(one.id) +
				", evidence: \"<what you measured, in the words the Verify line above asks for>\" } - it ticks the row and writes the evidence under it, in the shape this repository already uses."
				+ (hit.ticks.length > 1 ? " (one call per row, so each row keeps its own evidence)" : "") +
				" The file stays yours to edit: prose, a new row, a retitle all pass untouched. And if you really mean this exact tick by hand, send the same call again - it will run, and the journal records that it did, without evidence.",
		};
	};
}

export default function activate(pi: PiHost, injected?: Partial<Deps>) {
	const deps = makeDeps(injected);
	const host = makeHostRestartState();
	for (const tool of buildTools(deps, host)) pi.registerTool(tool);
	if (typeof pi.on === "function") {
		// One subscription, two questions asked of every tool call: is this the CLI in a shell, and is this a row
		// ticked without its evidence. Each guard keeps its own memory, and the first one that answers wins.
		const pointer = shellPointer(deps);
		const ticks = rowTickGuard(deps);
		pi.on("tool_call", async (event: any) => {
			const fromPointer = await pointer(event);
			if (fromPointer !== undefined) return fromPointer;
			return ticks(event);
		});
		// The other half of restart_own_host (D3): the ask arms in the tool, the request is made here, once, at
		// pi's final boundary - after the answer this run wrote has been delivered.
		const settled = hostSettledGuard(deps, host);
		pi.on("agent_settled", async (event: any, ctx: any) => settled(event, ctx));
	}
}
