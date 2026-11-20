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
import { existsSync, mkdirSync, readdirSync, readFileSync, realpathSync, statSync, writeFileSync } from "node:fs";
import { get } from "node:https";
import { homedir } from "node:os";
import { fileURLToPath } from "node:url";
import { dirname, isAbsolute, join, relative, resolve } from "node:path";
import core from "./openspec-core.js";
import { journalAnswer, JOURNAL_ACTIONS } from "./journal-core.js";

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
	/** Start a program of the machine by name: the head of argv is the program and the rest are its arguments.
	 * The journal readings go through this. A journal window belongs to `journalctl` and a unit's stamps to
	 * `systemctl`, and handing either to the OpenSpec CLI's argument line is the bug that made every reading on this
	 * machine answer "unknown command" (row 1.1 of the-journal-tool-runs-journalctl-and-systemctl, measured
	 * 2026-11-16, while its tests stayed green because the fake runner never looked at the program it was handed). */
	runProgram: (argv: string[], timeoutMs: number, signal?: AbortSignal, cwd?: string) => Promise<RunResult>;
	/** The directory the calling process works in, when it has one. */
	cwd: () => string;
	readFile: (p: string) => string;
	writeFile: (p: string, text: string) => void;
	existsDir: (p: string) => boolean;
	listDir: (p: string) => string[];
	mkdir: (p: string) => void;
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
	/** The session this process belongs to, as pi names it. The work record names it as the holder of a change,
	 * so another chat can be told who took the change. Empty when the harness has no session to name. */
	sessionId: () => string;
	/** The installers' own records of what they installed and from where, one entry per machine-wide surface
	 * (row 3.1 of agent-tool-surface-rework). Each file holds `installedPath<TAB>sha256<TAB>sourcePath` lines: the
	 * shape tools/agent-extensions/install.sh and tools/agent-skills/install.sh already keep, and which
	 * tools/agent-environment/agent-env.sh now keeps for the rules file too. A test points this at a fixture.
	 * The door below only reads these; it never guesses a path of its own. */
	surfaceRecords: () => { surface: string; path: string }[];
	/** What the harness this process runs under says about its own tools (row 3.2 of agent-tool-surface-rework):
	 * pi.getAllTools() and pi.getActiveTools(), narrowed to the three fields the counts need. The default answers
	 * null, and a harness that says nothing is answered with a refusal rather than a number; activate() replaces this
	 * with the live reading once the doors are registered. */
	sessionToolInventory: () => { registered: { name: string; exposure: string; source: string }[] | null; declared: string[] | null } | null;
	/** Where the harness that runs this session is installed, read from the machine (row 2.1 of
	 * measurements-outlive-the-run-that-made-them). The need was measured, not supposed: one run wrote the same
	 * remembered path twice in two `cd` attempts and both were wrong. The default reads the installer's own files
	 * and answers null when the machine says nothing; the answer then says it located nothing, and no remembered
	 * path is printed. */
	/** What the harness reports for its own tool mode: pi's `codemode.mode`, "on" or "only". Empty when the
	 * host answers nothing (rows 3.1 to 3.3 of the-rules-name-the-way-to-a-tool-not-the-tools). activate()
	 * replaces the default with the live reading of the process. */
	sessionMode: () => string;
	/** Replace the set of tools the harness declares to the model, through pi.setActiveTools. False when the
	 * host offers no such call, which is what an old pi and a test host both answer. */
	setDeclaredTools: (names: string[]) => boolean;
	harnessInstall: () => { version: string; versionFile: string; binPath: string; packageDir: string } | null;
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

// The tag every prompt this bridge writes for itself begins with, and the only thing that tells the extension a run
// was begun by the harness rather than by the human side of the conversation (row 3.4). The Go side spells it once as
// agent.HarnessPromptTag and pins every notice it writes to that constant in a test; the wiring test for this row
// matches the tag's own bytes, so if the two sides ever part the test fails before a live run can mistake the
// machine's words for the reader's. Measured live at 13:12:49: a driven self-restart wake-up cleared a block the
// agent had set on its own judgement at 13:09 - "openspec-work-cleared: work-resumes-on-the-readers-word - the goal
// was blocked" - with no reader message between the two journal lines.
const HARNESS_PROMPT_TAG = "[pibot]";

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
		runProgram: runProgram,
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
		// A delta lives at changes/<change>/specs/<capability>/spec.md, and that directory is not there until the
		// write puts it: the door makes the parent and only the parent, because the capability directory under
		// openspec/specs/ is refused before this line is reached.
		mkdir: (p) => { mkdirSync(p, { recursive: true }); },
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
		sessionId: () => process.env.PI_SESSION_ID || "",
		// The same three directories the installers of this machine write into, in the same convention they use:
		// install.sh installs extensions under `${PI_CONFIG_DIR:-~/.pi/agent}/extensions` and each installer leaves
		// its `.pibot-installed` record beside the files it wrote. PI_CODING_AGENT_DIR is what the machine's own
		// environment layer passes as `--agent-dir`, so the rules-file record is read from where it was written.
		surfaceRecords: () => {
			const agentDir = process.env.PI_CONFIG_DIR || process.env.PI_CODING_AGENT_DIR || join(process.env.HOME || "", ".pi/agent");
			return [
				{ surface: "extension files", path: join(agentDir, "extensions", ".pibot-installed") },
				{ surface: "skills", path: join(agentDir, "skills", ".pibot-installed") },
				{ surface: "rules file", path: join(agentDir, ".pibot-installed") },
			];
		},
		sessionToolInventory: () => null,
		sessionMode: () => "",
		setDeclaredTools: () => false,
		harnessInstall: () => readManagedPiInstall(),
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
	return runProcess(depsRef().binary, argv, timeoutMs, signal, cwd);
}

// runProgram starts the program named at the head of the vector, with the rest of the vector as its arguments.
// This is how a machine command is asked a question: the answer is the program's own, and the tool can name it.
function runProgram(argv: string[], timeoutMs: number, signal?: AbortSignal, cwd?: string): Promise<RunResult> {
	if (!argv.length) return Promise.resolve({ code: null, stdout: "", stderr: "", killed: false, failedToStart: "no program named" });
	return runProcess(argv[0], argv.slice(1), timeoutMs, signal, cwd);
}

function runProcess(program: string, argv: string[], timeoutMs: number, signal?: AbortSignal, cwd?: string): Promise<RunResult> {
	return new Promise((done) => {
		// cwd is the root the call named. Without it the CLI answers the project this process sits in while
		// the wrapper's own file reads answer the project the caller named - two roots in one reply (measured
		// 2026-11-10: a status asked with path=/tmp/brace-live reported the pibot repository as its root).
		const child = spawn(program, argv, { stdio: ["ignore", "pipe", "pipe"], ...(cwd ? { cwd } : {}) });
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
		child.stdout.on("data", (d: unknown) => (stdout += String(d)));
		child.stderr.on("data", (d: unknown) => (stderr += String(d)));
		child.on("error", (e: Error) => {
			clearTimeout(timer);
			done({ code: null, stdout: "", stderr: "", killed: false, failedToStart: String((e as Error).message) });
		});
		child.on("close", (code: number | null) => {
			clearTimeout(timer);
			done({ code: code, stdout: stdout, stderr: stderr, killed: killed, failedToStart: null });
		});
	});
}

// What the release API answers through: a stream that carries data and says when it is done. Named here
// because this file declares no dependency on @types/node, so the http module's own type is not in reach.
// The two events are one overloaded member, not two members of the same name.
type StreamOut = {
	on: ((event: "data", listener: (chunk: unknown) => void) => unknown) & ((event: "end", listener: () => void) => unknown);
};

function fetchUpstream(url: string): Promise<Upstream> {
	return new Promise((done) => {
		const req = get(url, { headers: { "user-agent": "pibot-openspec-tool", accept: "application/vnd.github+json" } }, (res: StreamOut) => {
			let body = "";
			res.on("data", (d: unknown) => (body += String(d)));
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

// The capabilities a change holds deltas for: the directories under its specs/ that carry a spec.md,
// named the way a proposal names them (a path with slashes for a nested capability). Row 1.2 of
// archive-refuses-while-a-named-capability-has-no-delta.
function specDeltaCapabilities(deps: Deps, changeDir: string): string[] {
	const base = join(changeDir, "specs");
	const found: string[] = [];
	const walk = (dir: string, prefix: string) => {
		for (const entry of deps.listDir(dir)) {
			const where = join(dir, entry);
			if (deps.existsDir(where)) walk(where, prefix ? prefix + "/" + entry : entry);
			else if (entry === "spec.md" && prefix) found.push(prefix);
		}
	};
	if (deps.existsDir(base)) walk(base, "");
	return found;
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
				// A change's own work - what is next, what is attached to it, what blocks it - is not this
				// door's question. It belongs to openspec_work, asked with { action: "next", change: "<change>" };
				// the two doors answer different questions and each names the other's call.
					description:
						"What to ask: changes (every active change with its open/closed counts), rows (one change's open rows with their Verify lines), status, linked (one call, five parts: identity, artifact states, open rows with their Verify lines, the delta's capabilities, validation, and the counts), validate, show, spec, list, context, instructions, schemas, doctor. A write verb (new, archive, init) is refused here and belongs to openspec_change / openspec_project. Which row of a change is next to work, and what is attached to it, is not answered here: that is openspec_work, asked with { action: \"next\", change: \"<change>\" }.",
			},
			args: {
				type: "object",
				additionalProperties: true,
				// One value, one meaning, whichever word the caller already knows: the synonym is stated here as
				// well as in the tool description, because this is where an agent looks after a refusal. Measured
				// 2026-11-14: 2 of 14 openspec_query calls in one session were refused for giving validate the name
				// every other action of this tool uses.
				description:
					"The action's own arguments, and what each one changes in the answer. change and item name the same thing - a change for rows/status/linked/instructions/validate, a change or a spec for show/spec - and either word is accepted where the action reads the other, as long as the two do not disagree. requirements (a flag, on show or spec) asks the CLI for the spec with its scenarios left out, which is what a big spec's list is built from. requirement (a whole number above 0, on show or spec) reads one requirement by the number the list printed, scenarios and all; a number above the count is answered with the count. kind names which instructions to return (proposal, specs, design, tasks, apply) for action instructions. strict (on validate) is the CLI's own strict check: set it and `--strict` rides the command, set it false and the CLI's default verdict comes back, leave it out and a named item is still validated strictly as it has been since 2026-11-09 - the answer stamps the command that ran under its JSON. specs, changes and sort are the list action's own filters. store is a registered store id - the actions whose CLI takes --store accept it here, and the rest refuse it.",
			},
			project: { type: "string", description: "Which OpenSpec project this question is about: leave it out for the working directory's own, name another repository when the question is about it - it names a project, never a file inside one. The CLI is run in that project, not in this process's own directory." },
			calls: { type: "array", description: "Several questions in one call: a list of { action, args } objects, answered in the order they are given, each under its own heading, against the one root this call resolves. A call that carries this list and no action of its own is a complete call, answered from the list alone. When the call names an action as well, that question answers first, and a question the list already carries is answered once. Up to " + core.MAX_BATCH_CALLS + " at a time counting any question the call adds - a longer list is refused whole with the count it reached. A batch never writes." },
		},
		// A list of questions is a whole call on its own. The schema asked for `action` beside `calls`, and the
		// harness refused the call before this file ever saw it: measured 2026-11-15 at call #661 of one session,
		// three questions in the list refused for want of an action, one call lost to the refusal and one to redoing it.
		required: [],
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

/**
 * What one session is working on, held outside any tool call so that the work door and the pushing at the
 * work read one answer.
 *
 * `heldChange` is the change this session last asked about or wrote to. The settle-boundary continuation
 * (change-work-continuity) reads the same value, so the door that hands the next task and the loop that
 * hands it again cannot disagree about which change a run is working in.
 */
export type WorkState = { heldChange: string; briefedFor: string; sawDoorCall: boolean; declaredRest: boolean; modeNoticed: boolean };

export function makeWorkState(): WorkState {
	return { heldChange: "", briefedFor: "", sawDoorCall: false, declaredRest: false, modeNoticed: false };
}

// What the settle boundary hands the decision, as plain data: where the run works, which change this session
// took, whether the run was aborted, and the conversation - which is the only place a question to the reader
// can be seen, and the only honest source for whether it has been answered.
export type BoundaryFacts = { project?: string; change?: string; aborted?: boolean; messages?: unknown[]; piClosesOption?: boolean };

// The three answers the boundary can take: ask for one further turn with this entry, stop the pushing and say
// which end it took, or ask for nothing at all.
export type BoundaryAnswer = { kind: "continue" | "end" | "none"; entry: Record<string, unknown> | null; say: string };

// The decision at the boundary where a run would finish. The ends of the pushing are states, never a count of
// turns: every row closed, the goal set to blocked or paused, no open row left actionable, the reader stopping
// the run, and a question the reader has not answered. pi's own docs warn that an unconditional `continue: true`
// "can create an endless loop", and they are right - which is why every hand names the call that ends it, and
// why a row nobody can close is a row whose record says so before the loop stops.
export function boundaryContinue(deps: Deps, work: WorkState) {
	// The decision itself, unchanged in shape: it answers continue, end, or none and says why in one line.
	const decide = async (facts: BoundaryFacts): Promise<BoundaryAnswer> => {
		if (facts.aborted) return { kind: "none", entry: null, say: "the reader stopped this run: the loop asks for nothing over a run he stopped" };
		const asked = core.questionOutstanding(facts.messages || []);
		if (asked.open) return { kind: "none", entry: null, say: "a question to the reader is still standing in this conversation, and the pushing waits for his answer" };
		const where = locateRoot(deps, facts.project);
		if (where.reason !== "") return { kind: "none", entry: null, say: "no OpenSpec root to ask about: " + where.reason };
		const root = where.root;
		const open = activeChanges(deps, root);
		if (open.length === 0) return { kind: "none", entry: null, say: "no change is open in " + root + ": there is no work here for the loop to carry on" };
		const goals = goalStates(deps, root);
		const picked = core.chooseChange({ sessionChange: facts.change || work.heldChange, activeChanges: open, goals: goals });
		if (picked.change === "") {
			// Two changes open and neither taken: the loop does not guess which one a run is working on. It hands
			// the choice up, and the session asks the reader (row 4.1).
			return { kind: "continue", entry: { type: "custom_message", customType: "openspec-work-choose-change", content: core.pushChoose({ open: picked.open, source: picked.source }), display: false }, say: picked.source };
		}
		const change = picked.change;
		const tasksFile = tasksPath(deps, root, change);
		let tasksText = "";
		try {
			tasksText = deps.readFile(tasksFile);
			}
		catch {
			return { kind: "none", entry: null, say: "change " + change + " holds no tasks.md at " + tasksFile + ": the checklist is the work, and there is none to hand" };
		}
		const recordText = readRecord(deps, recordPath(deps, root, change));
		const n = core.nextTask(tasksText, recordText);
		const goal = n.record.goal;
		if (goal && (goal.state === "blocked" || goal.state === "paused" || goal.state === "interrupted")) {
			return { kind: "end", entry: null, say: change + ": its goal is " + goal.state + (goal.reason ? " - " + goal.reason : "") + " - the work is at rest by the agent's own record" };
		}
		if (n.noOpen) return { kind: "end", entry: null, say: "every row of this change is closed (" + change + "): the change is done, and the archive is the reader's word" };
		if (n.noneActionable) {
			return { kind: "end", entry: null, say: "no open row of the change is actionable: " + n.blocked.map((b: any) => b.id + " " + b.reason + " (" + b.whose + ")").join("; ") };
		}
		if (!n.row) return { kind: "none", entry: null, say: "no open row of " + change + " is handed: the checklist answered nothing" };
		const counts = n.counts;
		const share = core.shareOf(counts);
		const work0 = n.context || {};
		const content = core.pushHand({
			change: change,
			next: { id: n.row.id, title: n.row.title, verify: n.row.verify, note: (work0.notes || []).join("; ") || core.rowNote(n.row), files: work0.files || [], block: null },
			counts: { done: counts.done, open: counts.open, total: counts.total, share: share.percent },
			goal: goal,
			blocked: n.blocked,
		});
		return { kind: "continue", entry: { type: "custom_message", customType: "openspec-work-next-task", content: content, display: false }, say: "row " + n.row.id + " of " + change + " is still open (named from " + picked.source + ")" };
	};
	// Every decision is written down, the asking-for-nothing included. Measured 2026-11-17: three hours of a
	// session holding a change with open rows and an active goal carried no `openspec-work-loop` line at all, and
	// that silence cannot be read afterwards as anything specific - a boundary that never fired and a boundary
	// that decided to ask for nothing look identical in the journal. One line per decision, in the words the
	// decision already uses, is what makes the question answerable next time: row 5.1 of
	// work-resumes-on-the-readers-word.
	return async (facts: BoundaryFacts): Promise<BoundaryAnswer> => {
		const a = await decide(facts);
		let line;
		if (a.kind === "continue") line = "openspec-work-loop: continue - " + a.say + "; one further turn asked for";
		else if (a.kind === "end") line = "openspec-work-loop: the pushing ends - " + a.say;
		else line = "openspec-work-loop: none - " + a.say;
		// Row 5.3 of work-resumes-on-the-readers-word: pi's canContinue flag describes the context at the moment it
		// was computed - before the boundary's drafts - and pi re-checks it after they are committed
		// (dist/core/agent-session.js:683 and 1641). It is carried into the same line as the decision the state of
		// the work took, so one journal line holds both facts and a reading cannot confuse the loop's own end with
		// pi's closed option.
		if (facts && facts.piClosesOption) line += " (pi reported canContinue false at this boundary)";
		deps.log(line);
			return a;
	};
}

// Row 7.3 of work-resumes-on-the-readers-word: a run that settles without the session naming a stop leaves a mark
// in the record and the goal stays active. The prose is never censored - only the pretence that the work came to
// rest by itself is refused. A run the reader stopped himself is his own act and owes no mark.
function markUnannouncedEnd(deps: Deps, work: WorkState, facts: { project: string; aborted: boolean }): void {
	if (facts.aborted || work.declaredRest) return;
	const where = locateRoot(deps, facts.project);
	if (where.reason !== "") return;
	const root = where.root;
	const open = activeChanges(deps, root);
	if (open.length === 0) return;
	const change = core.chooseChange({ sessionChange: work.heldChange, activeChanges: open, goals: goalStates(deps, root) }).change || open[0];
	let tasksText = "";
	try {
		tasksText = deps.readFile(tasksPath(deps, root, change));
	}
	catch {
		return;
	}
	const file = recordPath(deps, root, change);
	const recordText = readRecord(deps, file);
	if (recordText === "") return;
	const held = core.parseWork(recordText);
	if (!held.goal || String(held.goal.state || "") !== "active") return;
	const n = core.nextTask(tasksText, recordText);
	if (n.noOpen) return;
	// SAFETY: the pure module answers with a refusal shape or with this whole shape, never a mix; the cast states
	// which of the two the lines below read.
	const written = core.renderWork(recordText, {
		kind: "unfinished_run", change: change, leftRow: n.row ? n.row.id : "",
		setAt: new Date().toISOString().replace(/\.\d{3}Z$/, "Z"),
	}, core.parseTasks(tasksText)) as unknown as { error?: string; text?: string; unfinished?: { at: string; row: string } | null };
	if (written.error || !written.text) {
		deps.log("openspec-work-unfinished: " + change + " - the record refused the mark: " + (written.error || "no text came back"));
		return;
	}
	deps.writeFile(file, written.text);
	const mark = written.unfinished || { at: "", row: "" };
	deps.log("openspec-work-unfinished: " + change + " - the run settled without naming a stop, at " + mark.at
		+ (mark.row === "" ? "" : ", leaving row " + mark.row + " open") + "; the goal stays active");
}

// Row 3.1 of work-resumes-on-the-readers-word: a rest the agent declared on his own judgement is the one the
// reader's word lifts. The clearing lives in the extension because the extension is the only writer of the work
// record, and it runs where his word arrives - the start of a run. The hand the record names is what decides:
// readersWordClears in the pure module keeps a state the reader set himself, and one the record cannot name a hand
// for, and says why in the line this writes into the journal.
// Row 4.3 of work-resumes-on-the-readers-word: a rest that keeps standing while no clearing ran must say so. The
// measured hole: the reader's own message of 11:13 reached a record whose goal stood "interrupted", set by the agent
// on row 4.2, and the extension wrote no line at all - five silent returns and one run shape the handler does not
// recognise can each do that. One line per run that leaves a rest standing, naming the state that stands, the hand
// that set it, the row it was left on and the check that stopped the clearing. A record with no rest standing owes
// no line: that silence is the right answer, not the hole this row closes.
function restStanding(deps: Deps, work: WorkState, facts: { project: string; why: string }): void {
	const where = locateRoot(deps, facts.project);
	if (where.reason !== "") {
		deps.log("openspec-work-rest: a rest may stand and no openspec root was found for "
			+ (facts.project === "" ? "this conversation" : facts.project) + "; the clearing did not run: " + facts.why);
		return;
	}
	const root = where.root;
	// The change is named by the session's own hand when it holds one, so a project whose open-change list came back
	// empty is not silently let off while a rest stands in the change this session was working.
	const open = activeChanges(deps, root);
	const change = work.heldChange !== "" ? work.heldChange
		: (core.chooseChange({ sessionChange: work.heldChange, activeChanges: open, goals: goalStates(deps, root) }).change || (open.length === 0 ? "" : open[0]));
	if (change === "") return;
	const recordText = readRecord(deps, recordPath(deps, root, change));
	if (recordText === "") {
		deps.log("openspec-work-rest: " + change + " - a rest may stand and there is no work record to read; the clearing did not run: " + facts.why);
		return;
	}
	// SAFETY: the pure module's decode answers with a loose shape; the lines below read three fields by name and
	// test each for absence before printing it.
	const g = core.parseWork(recordText).goal as any;
	if (!g) return;
	const standing = String(g.state || "");
	if (standing === "" || standing === "active") return;
	deps.log("openspec-work-rest: " + change + " - the goal stands " + standing + " set by "
		+ (String(g.set_by || "") === "" ? "a hand this record does not name" : String(g.set_by))
		+ (String(g.left_row || "") === "" ? "" : ", leaving row " + String(g.left_row))
		+ "; the clearing did not run: " + facts.why);
}

function clearAgentRest(deps: Deps, work: WorkState, facts: { project: string; session: string }): { change: string; state: string; reason: string; set_by: string; left_row: string } | null {
	const where = locateRoot(deps, facts.project);
	if (where.reason !== "") {
		restStanding(deps, work, { project: facts.project, why: "no openspec root was found for this conversation" });
		return null;
	}
	const root = where.root;
	const open = activeChanges(deps, root);
	if (open.length === 0) {
		restStanding(deps, work, { project: facts.project, why: "no open change was listed under " + root });
		return null;
	}
	const change = core.chooseChange({ sessionChange: work.heldChange, activeChanges: open, goals: goalStates(deps, root) }).change || open[0];
	let tasksText = "";
	try {
		tasksText = deps.readFile(tasksPath(deps, root, change));
	}
	catch {
		restStanding(deps, work, { project: facts.project, why: "the checklist could not be read: " + tasksPath(deps, root, change) });
		return null;
	}
	const file = recordPath(deps, root, change);
	const recordText = readRecord(deps, file);
	if (recordText === "") {
		restStanding(deps, work, { project: facts.project, why: "the work record is empty at " + relative(root, file) });
		return null;
	}
	// A goal that is active or absent is not a rest, so the run is not met with a sentence about nothing moving.
	const held = core.parseWork(recordText);
	if (!held.goal || String(held.goal.state || "") === "active") return null;
	// SAFETY: the pure module answers with a refusal shape or with this whole shape, never a mix; the cast states
	// which of the two the lines below read.
	const written = core.renderWork(recordText, {
		kind: "readers_word", change: change, agentHands: ["agent", facts.session], holder: facts.session, setBy: "agent",
		at: new Date().toISOString().slice(0, 10), setAt: new Date().toISOString().replace(/\.\d{3}Z$/, "Z"),
	}, core.parseTasks(tasksText)) as unknown as {
		error?: string; text?: string; kept?: string;
		cleared?: { state: string; reason: string; set_by: string; left_row: string } | null;
	};
	if (written.error) {
		deps.log("openspec-work-cleared: " + change + " - the record refused the write: " + written.error);
		return null;
	}
	const lifted = written.cleared || null;
	if (!lifted) {
		deps.log("openspec-work-cleared: " + change + " - nothing lifted: " + (written.kept || "the record holds no goal state"));
		return null;
	}
	deps.writeFile(file, written.text || "");
	deps.log("openspec-work-cleared: " + change + " - the goal was " + lifted.state + (lifted.reason ? " (" + lifted.reason + ")" : "")
		+ " set by " + (lifted.set_by || "a hand this record does not name") + "; the reader's word returned it to active");
	return { change: change, state: lifted.state, reason: lifted.reason, set_by: lifted.set_by, left_row: lifted.left_row };
}

// The mark a previous run left when it settled without naming a stop (row 7.3 of
// work-resumes-on-the-readers-word), or null when the record carries none.
function leftOpenMark(recordText: string): { at: string; row: string } | null {
	if (recordText === "") return null;
	const g = core.parseWork(recordText).goal as any;
	if (!g || String(g.unfinished_at || "") === "") return null;
	return { at: String(g.unfinished_at), row: String(g.unfinished_row || "") };
}

// The mark is spent by the run it was written for: one unannounced end buys one meeting at the start of a run,
// not a notice repeated for the rest of the session.
function spendLeftMark(deps: Deps, file: string, recordText: string, change: string): void {
	// SAFETY: the pure module answers with a refusal shape or with this whole shape, never a mix; the cast states
	// which of the two the lines below read.
	const spent = core.renderWork(recordText, { kind: "unfinished_read", change: change }, core.parseTasks("")) as unknown as { error?: string; text?: string; unfinished?: { at: string; row: string } | null };
	if (spent.error || !spent.text) {
		deps.log("openspec-work-unfinished: " + change + " - the mark could not be spent: " + (spent.error || "no text came back"));
		return;
	}
	deps.writeFile(file, spent.text);
	const mark = spent.unfinished || { at: "", row: "" };
	deps.log("openspec-work-unfinished-read: " + change + " - the mark of the run that ended at " + mark.at + " was handed to this run"
		+ (mark.row === "" ? "" : " with row " + mark.row));
}

// The briefing a session's first run is handed, so a fresh context window starts from the state of the work
// instead of spending its first turns rediscovering it (row 5.1). One briefing per session, in one project.
export function workBriefing(deps: Deps, work: WorkState) {
	return (facts: { project?: string; cleared?: { change: string; state: string; reason: string; set_by: string; left_row: string } | null }): Record<string, unknown> | null => {
		const where = locateRoot(deps, facts.project);
		if (where.reason !== "") return null;
		const root = where.root;
		// Row 6.1: the once-per-session guard answers only the first briefing. A later run in a project whose goal
		// is active is met with the same facts restated, unless the run before it read one of the OpenSpec doors -
		// a state the session asked for a minute ago is not a state it needs handed to it again.
		const sawDoorCall = work.sawDoorCall;
		work.sawDoorCall = false;
		const firstRun = work.briefedFor !== root;
		const open = activeChanges(deps, root);
		if (open.length === 0) return quietBriefing(deps, work, root, null);
		const goals = goalStates(deps, root);
		const picked = core.chooseChange({ sessionChange: work.heldChange, activeChanges: open, goals: goals });
		const change = picked.change === "" ? open[0] : picked.change;
		const tasksFile = tasksPath(deps, root, change);
		let tasksText = "";
		try {
			tasksText = deps.readFile(tasksFile);
		}
		catch {
			return null;
		}
		const recordText = readRecord(deps, recordPath(deps, root, change));
		// Row 7.3 of work-resumes-on-the-readers-word: the guard that keeps a run from being handed the state it
		// asked for a minute ago yields to a mark that the last run never named its own end. That is not a state the
		// session went looking for.
		const left = leftOpenMark(recordText);
		if (!firstRun && sawDoorCall && left === null) return null;
		const n = core.nextTask(tasksText, recordText);
		if (n.noOpen) {
			const share = core.shareOf(n.counts);
			return quietBriefing(deps, work, root, {
				change: change,
				counts: { done: n.counts.done, open: n.counts.open, total: n.counts.total, share: share.percent === null ? 0 : share.percent },
			});
		}
		work.briefedFor = root;
		const counts = n.counts;
		const share = core.shareOf(counts);
		const goalActive = !!(n.record.goal && n.record.goal.state === "active");
		// A reminder is met to a goal that is being carried on. Without an active goal the restatement would be a
		// sentence about counts and a row with nothing holding them together, and the quiet answer is better.
		if (!firstRun && !goalActive) return null;
		// SAFETY: the pure module's row entries are keyed by row number, and TypeScript cannot see that key type
		// through the JavaScript it is written in. The cast states the shape the module always writes.
		const taskEntries = n.record.tasks as unknown as Record<string, { files?: unknown; notes?: unknown } | undefined>;
		// The row the goal was left on comes back before the checklist's own next row, when that row is still open
		// and nobody has it blocked: his word lifted the rest, and the work resumes where it stood (row 3.1).
		let rowForHand: any = n.row;
		let labelLeftRow = false;
		const lifted = facts.cleared || null;
		const leftOnRow = !!(lifted && String(lifted.left_row || "") !== "");
		if (lifted && leftOnRow) {
			const wanted = String(lifted.left_row);
			// SAFETY: the pure module's findRow answers with { row } when the number or title matches and with
			// { error, nearest } when it does not; the cast states which of the two the lines below read, and
			// TypeScript cannot see the either/or the module keeps.
			const back = core.findRow(core.parseTasks(tasksText), wanted) as unknown as { error?: string; row?: { id: string; title: string; verify: string; done: boolean } };
			const backRow = back.row;
			const blockedIds = n.blocked || [];
			if (!back.error && backRow && !backRow.done && !blockedIds.some((b: any) => b.id === backRow.id)) rowForHand = backRow;
		}
		// The label is only owed when the row handed is not the checklist's own next row: when they are the same row,
		// saying it twice would be a second name for one thing. The comparison is by the row's number, because the
		// two objects come from different reads of the same checklist.
		labelLeftRow = !rowForHand || !n.row ? false : String(rowForHand.id) !== String(n.row.id);
		const rowEntry = rowForHand ? taskEntries[rowForHand.id] : undefined;
		const hand = {
			change: change,
			counts: { done: counts.done, open: counts.open, total: counts.total, share: share.percent },
			goal: n.record.goal,
			cleared: lifted,
			unfinished: left,
			openRows: left === null ? [] : (core.parseTasks(tasksText).filter(function (r: any) { return !r.done; }).slice(0, 12) as any[]),
			blocked: (n.blocked || []).map(function (b: any) { return { id: b.id, reason: b.reason || "", whose: b.whose || "" }; }),
			leftOnRow: labelLeftRow,
			next: rowForHand
				? {
					id: rowForHand.id, title: rowForHand.title, verify: rowForHand.verify,
					files: rowEntry && Array.isArray(rowEntry.files) ? rowEntry.files : [],
					notes: rowEntry && Array.isArray(rowEntry.notes) ? rowEntry.notes : [],
				}
				: {},
			now: deps.now(),
			metBefore: !firstRun,
		};
		if (firstRun) {
			// A message the reader never sees and never asked for should at least be nameable afterwards: the journal
			// says what was injected, on whose first run, and how big it was.
			deps.log("openspec-work-briefing: " + change + " - the state of the work handed to this session's first run, unasked");
		} else {
			deps.log("openspec-work-reminder: " + change + " - the goal, its age and the row handed to this run, because the run before it read none of the OpenSpec doors");
		}
		// The mark is spent here, after the text carrying it was composed: one unannounced end buys one meeting, not
		// a notice repeated for the rest of the session (row 7.3).
		if (left !== null) spendLeftMark(deps, recordPath(deps, root, change), recordText, change);
		return {
			customType: firstRun ? "openspec-work-briefing" : "openspec-work-reminder",
			content: core.briefingText(hand),
			display: false,
			details: { change: change, open: counts.open, done: counts.done, total: counts.total },
		};
	};
}

// The quiet half of the briefing: what a session is told when the project it opened in holds no open row. The
// archive is read newest-first and stops at the first checklist it can count, because an archived change is named
// by a date-prefixed directory and reading every archive entry to find the last one is work the answer does not need.
function quietBriefing(deps: Deps, work: WorkState, root: string, active: { change: string; counts: { done: number; open: number; total: number; share: number } } | null) {
	if (work.briefedFor === root) return null;
	const archiveDir = join(changesDir(deps, root), "archive");
	let names: string[] = [];
	try {
		names = deps.listDir(archiveDir).filter((n) => !n.startsWith("."));
	} catch {
		names = [];
	}
	names.sort();
	let recent = null;
	for (let i = names.length - 1; i >= 0; i -= 1) {
		const text = readOrEmpty(deps, join(archiveDir, names[i], "tasks.md"));
		if (text === "") continue;
		const c = core.countRows(text);
		recent = { change: names[i], counts: { done: c.done, open: c.open, total: c.total, share: core.shareOf(c).percent ?? 0 } };
		break;
	}
	work.briefedFor = root;
	deps.log("openspec-work-briefing: quiet - the project holds no open row (active: " + (active ? active.change : "none") + ", most recent archive: " + (recent ? recent.change : "none") + "), handed to this session's first run unasked");
	return {
		customType: "openspec-work-briefing",
		content: core.quietBriefingText({ active: active, recent: recent }),
		display: false,
		details: { change: active ? active.change : "", quiet: true, archived: recent ? recent.change : "", open: active ? active.counts.open : 0 },
	};
}

// Where a change's work record lives: beside its checklist, in the change's own directory (design D2).
/**
 * The session this process runs in, as the harness names it (the-goal-keeps-up-with-the-work, row 1.2).
 *
 * The name used to be read from process.env.PI_SESSION_ID, which pi sets for the subprocess of a tool and not
 * for the process the extension itself runs in - so a session resumed after a bridge restart had nothing to
 * name, and the work record refused to say its change was being worked. Measured 2026-11-16: the goal of
 * render-agent-markdown-whole-in-telegram stayed paused across two restarts for that reason alone, while the
 * rows were being closed in between. The session manager the harness hands every tool call is the first name;
 * the environment is the second, for a harness that names no session at all.
 */
function sessionName(deps: Deps, ctx?: any): string {
	const named = ctx && ctx.sessionManager && typeof ctx.sessionManager.getSessionId === "function" ? String(ctx.sessionManager.getSessionId() || "") : "";
	return named || deps.sessionId();
}

function recordPath(deps: Deps, root: string, change: string): string {
	return join(changesDir(deps, root), change, core.WORK_FILE);
}

// The record, or "" when the change has none. An absent record is a state of the work, not an error: the
// checklist answers alone, and the answer says so.
function readRecord(deps: Deps, file: string): string {
	try {
		return deps.readFile(file);
	} catch {
		return "";
	}
}

// Every open change's goal state, read from whichever records exist. One project carries one active goal, and
// the question "which change is this project's work on" is answered from these, never from a guess.
function goalStates(deps: Deps, root: string) {
	return activeChanges(deps, root).map((name) => {
		const w = core.parseWork(readRecord(deps, recordPath(deps, root, name)));
		return { change: name, state: w.goal ? w.goal.state : "", holder: w.goal ? w.goal.holder : "" };
	});
}

// Row 2.2 of agent-tool-surface-rework, decision 6. The three OpenSpec setup doors were measured at ZERO
// calls over the last 30 days of this machine's own session transcripts (48 files, 12 projects, 14732 tool
// calls, counted 2026-11-17), and they cost 4362 characters on every request of every session on this
// machine. `exposure: "deferred"` (pi's own reach field, docs/extensions.md "Tool Exposure", pi 1.5.2) keeps
// a door registered and callable - a codemode script reaches it the moment it is registered - while leaving
// it undeclared to the model, and the built-in `tool_search` finds it and declares it for the next call.
// The one-line class below is what a caller reads instead of the three doors' prose; the longer guidance
// travels in `instructions`, which pi does not list and a codemode script reads with describeNamespace.
// No loader of our own is added: measured in the same window, `tool_search` was called 119 times and
// `codemode` 2224 times, while a hand-made activation meta-tool (pi-lens's pi_lens_activate_tools) was
// called 0 times. Discovery goes through the two entries the agent already reaches for.
const openspecSetupNamespace = {
	name: "openspec_setup",
	aliases: ["openspec", "setup"],
	description:
		"the OpenSpec install and its project root: which stores are registered, what templates a schema resolves to, a project made an OpenSpec root behind a repeated path, and the installed version read against upstream",
	instructions:
		"A store is an argument (args.store), never a flag copied through prose; which stores exist is openspec_project action=stores. init runs only when confirm repeats the project's absolute path, and only when the reader wants a root there; it configures no agent instruction files, so the tool surface stays the surface. Never pass confirm on an update from your own judgement - the update replaces the binary a running agent may be using - and never on a version you did not read from the state answer. Quote the version pair from the answer, not from memory, and say whether the upstream facts were fresh or stale.",
};

// The mode a session of this machine runs in, and the only one the exposure rule below answers for today:
// "codemode-only" is a session whose tool calls go through a codemode script, which is how the bridge starts
// every pi process it owns. Passing any other word asks for the doors as their own definitions set them.
// The mode name this repository's exposure rule answers for, and the map from pi's own setting onto it
// (decision 1 of the-rules-name-the-way-to-a-tool-not-the-tools). pi spells the script-only mode "only" in
// codemode.mode; a host that answers nothing keeps the surface written for that mode, which is what this machine
// runs today. "plain-tools" is the mode the mode-visibility test already keeps: nothing here changes for it.
export const SCRIPT_ONLY_MODE = "codemode-only";
// pi's own model-side finding call, declared by `defaultTools: ["+tool_search"] on this machine.
export const MODEL_SIDE_FINDING_CALL = "tool_search";
export function modeFromHarness(raw: string): string {
	return raw === "on" ? "plain-tools" : SCRIPT_ONLY_MODE;
}

export function buildTools(deps: Deps, host: HostRestartState = makeHostRestartState(), work: WorkState = makeWorkState(), mode: string = "codemode-only") {
	// The lines about the record itself that every answer reading it says in the same words: whether it is
	// there, what it complains about, which of its entries name no row of the checklist.
	const recordLines = (record: { present: boolean; problems: string[] }, stale: string[]) => {
		const out: string[] = [];
		if (!record.present) out.push("record: no " + core.WORK_FILE + " for this change, so the checklist answers alone (attaching context to a row is openspec_work action=note)");
		for (const p of record.problems) out.push("  the record complains: " + p);
		if (stale.length) out.push("  entries that name no row of the checklist: " + stale.join(", ") + " - reported, and left where they are");
		return out;
	};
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
			// The table is a plain JS object keyed by action name; the key here is any string the call carried.
			if (!(core.ACTIONS as Record<string, unknown>)[action]) {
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
				const facts = narrowAns.ok ? core.specTitles(narrowAns.stdout) : { ok: false as const, count: 0, titles: [] as string[], error: narrowAns.message };
				if (facts.ok) said = "requirement " + String(args.requirement) + " is above the count: " + asked + " holds " + facts.count + " requirements, so the numbers that read one run 1 to " + facts.count + ". The CLI's own words were: " + picked.error;
				else said += ", and the question that would have counted them answered: " + facts.error;
			}
			return {
				text: said + ". Nothing else ran. Ask a number inside that count, or ask this item with no number at all and the answer is the numbered list of its requirements.",
				details: { root: root, argv: built.argv, cliRuns: runs, requirement: Number(args.requirement) },
				refused: false,
			};
		}
		if (!answer.ok) return refuse(answer.message || "the CLI answered with no message at all", { exit: (answer as any).exit ?? null, argv: built.argv, cliRuns: 1 });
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
					const facts = narrowAns.ok ? core.specTitles(narrowAns.stdout) : { ok: false as const, count: 0, titles: [] as string[], error: narrowAns.message };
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
				lines.push("  " + name + ": " + (s.present ? s.open + " open of " + s.total + " tasks (" + s.done + " closed)" : "no tasks.md yet"));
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
			// A limit cuts the list and never the counts: the answer says 23 open whether it lists 5 or 23, and
			// what it left out is named with the call that lists the rest (row 6.1 of the change).
			const cut = core.cutRowList(open, Number(args.limit || 0));
			const lines: string[] = ["Change " + change + ": " + cut.open + " open of " + s.total + " tasks (" + s.done + " closed) - " + file];
			for (const r of cut.listed) {
				const label = r.title.indexOf(r.id + " ") === 0 ? r.title : r.id + " " + r.title;
				lines.push("  [ ] " + label);
				if (r.verify) lines.push("      Verify: " + r.verify);
			}
			if (cut.open === 0) lines.push("  (every row is closed)");
			const left = core.rowListOmission({ change: change, open: cut.open, shown: cut.shown });
			if (left !== "") lines.push("  " + left);
			return { text: clip(lines.join("\n"), deps.maxAnswerChars), details: { root: root, change: change, open: cut.open, shown: cut.shown, omitted: cut.omitted, done: s.done, total: s.total, file: file, argv: built.argv, cliRuns: 1 }, refused: false };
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
				const cut = core.cutRowList(open, Number(args.limit || 0));
				lines.push("open rows (from " + rel + "): " + cut.open + " of " + s.total);
				for (const r of cut.listed) {
					const label = r.title.indexOf(r.id + " ") === 0 ? r.title : r.id + " " + r.title;
					lines.push("  [ ] " + label);
					if (r.verify) lines.push("      Verify: " + r.verify);
				}
				if (cut.open === 0) lines.push("  (every row is closed)");
				const left = core.rowListOmission({ change: change, open: cut.open, shown: cut.shown });
				if (left !== "") lines.push("  " + left);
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
		// The validation answer carries the command it ran, because the strict check is now a word the caller
		// chooses and an answer that does not say which check answered leaves the caller guessing. The CLI's own
		// JSON is kept whole; the stamp goes under it, in the voice the linked answer stamps its parts with.
		if (action === "validate") {
			const command = "openspec " + built.argv.join(" ");
			const which = args.strict === undefined
				? (args.item ? "strict by default for one named item, as this action has run it since 2026-11-09; pass strict: false for the CLI's own default check" : "the CLI's default check for a whole-tree validation; pass strict to ask it strictly")
				: args.strict ? "strict asked" : "strict asked as false: the CLI's default check";
			return { text: clip(String(answer.stdout).trimEnd() + "\n(the command that ran: " + command + " - " + which + ")", deps.maxAnswerChars), details: { root: root, argv: built.argv, cliRuns: 1, command: command }, refused: false };
		}
		return { text: clip(answer.stdout, deps.maxAnswerChars), details: { root: root, argv: built.argv, cliRuns: 1 }, refused: false };
	}

	const openspecQuery = {
		name: "openspec_query",
		label: "OpenSpec query",
		description:
			"Ask this OpenSpec project about itself without a shell - it never writes:" +
			" what changes are active, how many rows each has open and what each one is" +
			" about in its own words, which rows of one change are open and what their" +
			" Verify lines demand, status, a spec, validate with strict, doctor, the" +
			" linked set. Each action reads its own argument: rows, status, linked and" +
			" instructions read args.change (args.item names the same value), validate" +
			" reads args.item (args.change names the same value), show and spec read" +
			" args.item and narrow it with args.requirements: true for the list without" +
			" its scenarios or args.requirement: <n> for one requirement whole," +
			" instructions also reads args.kind, and changes, list, context, schemas," +
			" doctor and stores read no name at all. Several questions travel in one" +
			" call as a `calls` list: a call carrying that list without its own action" +
			" is answered from the list alone. The `project` argument names the" +
			" repository the CLI runs in, so a question about another repository is" +
			" answered there, file reads and CLI part alike. A spec that overflows the" +
			" bound comes back as the numbered list of its requirements with the count," +
			" never as half a spec; the number printed there is the number to ask the" +
			" requirement by. Ask { action: 'changes' } once, and every active change" +
			" comes back with its open and closed row counts and with the words it keeps" +
			" about itself: the note in its README.md, else the opening of its" +
			" proposal.md. A shell loop over each change's proposal.md to learn what" +
			" each is about, and a read of a change's tasks.md with grep, cat or a" +
			" program counting lines, are the same question this call answers. In the" +
			" shell this is `openspec list`, `status`, `show`, `validate`, `doctor` and" +
			" those two readings; a full-text search of the archive is not asked here," +
			" and neither is a write." +
			" " + core.doorNote("openspec_query"),
		promptSnippet: "Ask an OpenSpec project: active changes with row counts, a change's open rows with their Verify lines, status, validate, linked set.",
		promptGuidelines: [
			"For what is open across changes, or a change's open rows and their Verify lines, call openspec_query (actions changes, rows) instead of grepping tasks.md files.",
			"A rows answer is the completion criterion: quote its open count in a report from the answer, not from memory.",
			"When openspec_query says there is no OpenSpec root here, believe it: it checked the directory and created nothing. Name the path of the project you meant.",
			"To open a change or archive one, use openspec_change, not the shell: it checks the name before anything runs.",
			"The pipeline is propose (openspec_change new, then write proposal, spec delta, design, tasks), apply (work the rows, close each with openspec_row_close and its measured evidence), archive (openspec_change, on the reader's named word). Implementation belongs to the apply step, never to the propose step.",
			"Where an artifact's own guidance is wanted, ask for it: action=instructions with kind proposal|specs|design|tasks|apply and the change name. The CLI writes it, the tool passes it through; no skill restates it.",
			"A store is an argument (args.store), never a flag copied through prose. Which stores exist is openspec_project action=stores.",
			"A call that carries both an action and a list answers the action first, then the list; the same question in both places runs once. A list over the cap is refused whole with the count it reached.",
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
			// Neither a question of its own nor a list: the refusal names both shapes the call could have taken,
			// instead of reporting an unknown action the caller never wrote.
			if (action === "" && params.calls === undefined) {
				return textResult("openspec_query: the call asks nothing - give it action (one of " + Object.keys(core.ACTIONS).join(", ") + ") or calls (a list of { action, args } questions, answered in one call). No command ran.", { refused: true, cliRuns: 0, argv: null });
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
				// An agent that asks several questions at once may name one of them as the call's own action, or
				// leave the list to stand alone; both shapes are answered. Measured 2026-11-13: a call with both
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
			"Tick one task row in a change's tasks.md and write the evidence under it, in the shape this repository already uses. Evidence is required: a tick without measured evidence is refused, and the refusal quotes the row's Verify line. It writes two files and says so: the checklist, and one line of the change's work record - the goal, which the closing of a row carries back to active unless open rows of that change are still declared blocked. In the shell this is an editor over one line of a tasks.md, a note written by hand in the shape of the notes around it, and a grep to count what the tick changed. It answers one row per call, and its own arguments are those four: the change, the row by number or by a part of its title, the evidence that satisfies that row's Verify line, and the project when the work is not in the working directory. What it does not answer is the state of a change - that is openspec_query, whose `rows` and `linked` answers count the rows and quote the Verify lines - and no other OpenSpec file is written.",
		promptSnippet: "Close one OpenSpec task row: tick it, write the measured evidence as its note, return the diff and the new counts.",
		promptGuidelines: [
			"Put in the evidence what the Verify line asked for - the test named and its result, the commit, the number measured - in the words you would quote in the report.",
			"quote those counts from the answer.",
			"If the refusal names a Verify line you have not satisfied, the row stays open: say so in the report instead of ticking it.",
		],
			parameters: closeParameters(),
		async execute(_id: string, params: Record<string, unknown>, _signal?: AbortSignal, _onUpdate?: unknown, ctx?: any) {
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
			// SAFETY: renderClose answers with the refusal shape or with this whole shape, never a mix, and the
			// refusal shape was returned a line ago - so every field named below is present on this path. The
			// pure module keeps that either/or (openspec-core.js renderClose), which is what TypeScript cannot see.
			const closed = res as unknown as { rowId: string; before: string; after: string; note: string; diff: string; text: string; counts: { open: number; done: number; total: number } };
			deps.writeFile(file, closed.text);
			// The goal of the change moves with the row that closed (the-goal-keeps-up-with-the-work, row 2.4).
			// One line of the work record is written here and nowhere else in this call; the checklist above is
			// already on disk, and the refusal of a row without evidence returned a line ago.
			const recordFile = recordPath(deps, where.root, change);
			// SAFETY: the pure module answers with a refusal shape or with this whole shape, never a mix; the cast
			// states which of the two the lines below read. TypeScript cannot see the either/or it keeps.
			const moved = core.renderWork(readRecord(deps, recordFile), {
				kind: "close",
				change: change,
				row: closed.rowId,
				holder: sessionName(deps, ctx),
				// The hand that sets a goal state through this tool is the agent at work, and the record says so: the
				// reader's next message clears a state the agent set and leaves a pause he set himself alone, and that
				// judgment needs the record to name the hand rather than a later reader to guess it.
				setBy: "agent",
				at: new Date(deps.now()).toISOString().slice(0, 10),
			}, core.parseTasks(closed.text)) as unknown as {
				error?: string;
				text?: string;
				goal?: { state: string; reason: string; at: string; holder: string } | null;
				goalMoved?: boolean;
				goalHeld?: { id: string; reason: string; whose: string }[];
			};
			let goalLine = "";
			if (moved.error) {
				goalLine = "the work record was not moved: " + moved.error;
			} else if (moved.text) {
				deps.writeFile(recordFile, moved.text);
				if (moved.goalMoved) {
					goalLine = "goal: active - the closing of row " + closed.rowId + " carried the record back to active" + (moved.goal && moved.goal.holder ? " (held by session " + moved.goal.holder + ")" : ", held by an unnamed session until a call names one");
				} else if (moved.goalHeld && moved.goalHeld.length) {
					goalLine = "goal left where it was: " + moved.goalHeld.map((h) => "row " + h.id + " is blocked, in the hands of " + (h.whose || "someone")).join("; ");
				} else {
					goalLine = "goal: " + (moved.goal ? moved.goal.state : "none recorded") + ", unchanged by this row";
				}
			}
			const lines = [
				"Closed row " + closed.rowId + " of change " + change + " (" + file + ")",
				"  before: " + closed.before.trim(),
				"  after:  " + closed.after.trim(),
				"  note:   " + closed.note.trim(),
				"counts now: " + closed.counts.open + " open, " + closed.counts.done + " closed, " + closed.counts.total + " total",
				...(goalLine ? [goalLine] : []),
				"diff:",
				closed.diff,
			];
			return textResult(clip(lines.join("\n"), deps.maxAnswerChars), {
				change: change,
				row: closed.rowId,
				open: closed.counts.open,
				done: closed.counts.done,
				total: closed.counts.total,
				file: file,
				record: recordFile,
				goal: moved.goal ? moved.goal.state : "",
				goalMoved: !!moved.goalMoved,
			});
		},
	};

	// The writing door (artifacts-are-written-through-the-tool, row 1.1): the four artifacts of a change and one
	// row of its checklist, written through the same root resolution the read door uses. It does not shell out:
	// the CLI's surface already has its own door, and a second copy of it is what this project's spec forbids.
	// Every refusal returns before a single byte is written.
	const openspecWrite = {
		name: "openspec_write",
		label: "OpenSpec write",
		description:
			"Write an OpenSpec change's artifacts through the tool instead of by hand - its proposal.md, design.md and tasks.md, and a delta under specs/<capability>/spec.md - from content the call carries, written whole. The same door adds a task row to that change's checklist together with the context it was created with: the files the row touches go in `files`, what the next session would otherwise rediscover go in `notes`, and a call that carries neither is refused. A refused call writes no byte, and the answer carries the checklist's counts as they stand after the write." + " " + core.doorNote("openspec_write"),
		promptSnippet: "Write one OpenSpec artifact whole, or create one task row with the context it was created with; a refusal writes nothing.",
		promptGuidelines: [
			"Write artifacts with openspec_write, not by hand: first ask the project door for the shape the kind keeps - openspec_query { action: \"instructions\", args: { kind: \"proposal | specs | design | tasks | apply\" }, change: ... } - then write it whole in one call.",
		],
		parameters: {
			type: "object",
			properties: {
				change: { type: "string", description: "The change the artifact or the row belongs to (one kebab-case word)." },
				action: {
					type: "string",
					description:
						"\"artifact\" writes one artifact whole into the change directory; \"row\" adds one task row to that change's checklist with the context it was created with. This door takes no other action, and the questions it does not take live at the doors its description names: openspec_query for the project's own questions and the guidance a kind keeps, openspec_work for the next row to work, openspec_row_close to close a row with its evidence, openspec_change to open or archive a change."
				},
				kind: { type: "string", description: "For action artifact: proposal | design | tasks | specs (specs is the delta under specs/<capability>/spec.md)." },
				capability: { type: "string", description: "For a specs delta: the capability it changes - one directory name already held under openspec/specs/." },
				content: { type: "string", description: "For action artifact: the whole text of the artifact, its sections included." },
				title: { type: "string", description: "For action row: the row's own line of work in the shape that checklist already uses - a sentence naming what gets done, not a heading over one." },
				verify: { type: "string", description: "For action row: the criterion that says the row is done - the test named and run, or the command with the number it prints, or the document read. A row enters a checklist carrying one." },
				group: { type: "string", description: "For action row: which numbered group of the checklist takes the row, given by its number (\"2\"); leave it out and the row joins the last group the file holds." },
				files: { type: "array", items: { type: "string" }, description: "For action row: the paths this row touches." },
				notes: { type: "array", items: { type: "string" }, description: "For action row: what the row needs that its Verify line does not say." },
				project: { type: "string", description: "Which OpenSpec project; leave it out for the working directory's own." },
			},
			required: ["change", "action"],
		},
		async execute(_id: string, params: Record<string, unknown>, _signal?: AbortSignal, _onUpdate?: unknown, _ctx?: any) {
			const where = locateRoot(deps, params.project as string | undefined);
			if (where.reason !== "") return textResult("openspec_write: " + where.reason, { refused: true, created: false });
			const change = String(params.change || "");
			const named = core.changeNameProblem(change);
			if (named) return textResult("openspec_write: " + named, { refused: true, created: false });
			const changeDir = join(changesDir(deps, where.root), change);
			if (!deps.existsDir(changeDir)) {
				return textResult(
					"openspec_write: the project holds no change named " + JSON.stringify(change) + " at " + changeDir +
					". An artifact belongs to a change the project already holds: open it first with openspec_change { action: \"new\", change: " + JSON.stringify(change) + " } - it checks the name and refuses one already taken.",
					{ refused: true, created: false });
			}
			const action = String(params.action || "");
			if (action === "artifact") return writeArtifactAnswer(deps, where.root, change, params);
			if (action === "row") return writeRowAnswer(deps, where.root, change, params, work);
			return textResult(
				"openspec_write: this door writes no action " + JSON.stringify(action) + ". It takes \"artifact\" (kind: " + core.ARTIFACT_KINDS.join(" | ") + ", with `content`, and `capability` for a delta) and \"row\" (`title`, `verify`, and either `files` or `notes`). The rest of the surface: openspec_query asks the project's questions, openspec_work answers where the work stands, openspec_row_close closes a row with its evidence, openspec_change opens or archives a change.",
				{ refused: true, created: false });
		},
	};

	const openspecInstallState = {
		name: "openspec_install_state",
		label: "OpenSpec tool state",
		exposure: "deferred",
		namespace: openspecSetupNamespace,
		description:
			"Say what OpenSpec this machine runs and what upstream has: installed version, when the binary was built, the newest release tag and its date, whether the install is behind, and the age of the cached upstream facts. Reads only - it never updates anything. In the shell this is `openspec --version` read next to the install cache and the release channel, by hand, twice a session. It answers one thing: the install and its upstream. The update itself belongs to openspec_install_update, which prints a plan and runs nothing without the reader's named version, and nothing here changes a byte on disk.",
		promptSnippet: "Report the installed OpenSpec version against the newest upstream release, with the cache age; reads only.",
		promptGuidelines: [
			"Ask openspec_install_state before blaming the CLI for a surprise in its answers: a behind install explains a missing command.",
			"Quote the version pair from the answer, never from memory, and say whether the upstream facts were fresh or stale.",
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
			"Archive only after the reader asked for it, passing confirm equal to the change name; report the CLI's own answer about what it moved and synced.",
			"A refusal that names open rows is the completion criterion speaking: close the rows, do not pass confirm to get past it.",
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
				// Row 1.2 of archive-refuses-while-a-named-capability-has-no-delta: the promise in proposal.md is
				// checked against the deltas this change holds, before any command is built. Measured 2026-11-19:
				// without this, a change naming a capability and holding no delta was archived in silence (the CLI
				// answered specsUpdated false and the wrapper said nothing), and the requirement never reached the
				// live spec.
				const promisedDir = join(changesDir(deps, where.root), name);
				let promisedProposal = "";
				try { promisedProposal = deps.readFile(join(promisedDir, "proposal.md")); } catch { promisedProposal = ""; }
				const promised = core.checkCapabilityDeltas(promisedProposal, specDeltaCapabilities(deps, promisedDir));
				if (promised.missing.length) {
					return textResult(
						"openspec_change: the proposal names capabilities whose delta this change does not hold - " +
						promised.missing.map((c: string) => c + " (expected " + join(promisedDir, "specs", c, "spec.md") + ")").join("; ") +
						". Nothing ran and nothing moved: an archive that syncs no delta drops the promise the proposal made. Write the delta with openspec_write action=artifact kind=specs, or take the capability out of the proposal.",
						{ refused: true, moved: false, ran: false, missing: promised.missing, named: promised.named },
					);
				}
				const built = core.buildArgv("archive", archiveAsked);
				if (built.error) return textResult("openspec_change: " + built.error, { refused: true, moved: false });
				const answer = core.interpretRun(await deps.runCli(built.argv, deps.callTimeoutMs, signal, where.root));
				if (!answer.ok) return textResult("openspec_change: " + answer.message, { refused: true, moved: false, exit: (answer as any).exit ?? null, argv: built.argv });
				// A delta no capability line promised (row 1.3): the archive still runs - a change that documents
				// more than it promised is not punished - but the answer says which spec change arrived unpromised.
				const unpromisedNote = promised.unpromised.length
					? "\n\nspec deltas this change holds that no capability line in its proposal names: " + promised.unpromised.join(", ") + " - the sync applies them; the proposal did not promise them."
					: "";
				return textResult(clip(answer.stdout, deps.maxAnswerChars) + unpromisedNote, { moved: true, change: name, argv: built.argv, unpromised: promised.unpromised });
			}
			return textResult("openspec_change: action is new or archive, not " + JSON.stringify(action), { refused: true, ran: false });
		},
	};

	const openspecInstallUpdate = {
		name: "openspec_install_update",
		label: "OpenSpec update plan",
		exposure: "deferred",
		namespace: openspecSetupNamespace,
		description:
			"Print the command that would bring the OpenSpec install up to the newest release tag, and what it replaces, and write nothing. It runs the install only when the exact target version is given as confirm - and that belongs to the reader's named word in this conversation, because a running agent may be mid-task on the old version. In the shell this is `openspec install <version>` - the command this tool prints instead, and runs only on the reader's named version. It answers one question, the update; the state of the install is openspec_install_state, and the version numbers a report quotes come from that answer rather than from memory. A project's changes are nobody's business here: openspec_query reads them and openspec_change moves them.",
		promptSnippet: "Plan the OpenSpec update in words (runs nothing); apply it only on the reader's named version.",
		promptGuidelines: [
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
		exposure: "deferred",
		namespace: openspecSetupNamespace,
		description:
			"The three OpenSpec questions that were steps in the shell until now: which stores are registered, what templates a schema resolves to, and making a project into an OpenSpec root. Initialization configures no agent instruction files (--tools none), so a project initialized through this tool does not acquire a set of generated skills with it: the tools are the surface. init runs only when confirm repeats that project's path exactly - the `project` argument names the project, never a file inside it. In the shell this is `openspec store list`, `openspec templates` and `openspec init <project>`. What it does not do is move a change: opening and archiving belong to openspec_change, which takes a store id as an argument too. And of the three actions here, only `init` writes, and only on that repeated path - read it as the question that needs the reader's word, not as a step to take on the side of another one.",
		promptSnippet: "Which stores exist, what a schema's templates are, and a project root created only on a repeated path.",
		promptGuidelines: [
			"A project without a root is initialized with action=init and confirm equal to its absolute path, and only when the reader wants a root there. Never initialize on the side of another question.",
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

	// The work door: one change's work in one call. It takes its counts and its rows from the same pure
	// functions the wiring of the goal loop calls, so the task it hands a run and the task the loop would
	// hand it again are the same row, and the progress it quotes is the progress the footer quotes.
	const openspecWork = {
		name: "openspec_work",
		label: "OpenSpec work state",
		description:
			"Where one change's work stands, in one call: which row to work now (its number, its title, its Verify line whole, the files and notes attached to it) and how far the checklist has come (closed, open, total, and their share, counted from the file); everything the work record holds (the goal state with its reason and the session holding the change, each row's attached context, the rows blocked and whose hands they are in); whether the change can be carried to its close at all (the preflight: artifacts, strict validation, rows with no Verify line, rows waiting on a still-open row of the same change); and how to move that record (note, block, unblock, goal). In the shell this is a hand read of openspec/changes/<change>/tasks.md and of the proposal, plus a grep for the next unchecked box: the reading this replaces. The record is one file beside the checklist, openspec/changes/<change>/" + core.WORK_FILE + ", and a write here never touches the checklist: the row, its Verify line, its tick and its Measured evidence stay in tasks.md, and a row closes only through openspec_row_close. " + " " + core.doorNote("openspec_work"),
		promptSnippet: "One change's work: the next task with its attached context, its preflight, its blockers and its goal state.",
		promptGuidelines: [
			"When you learn something about a row that the next session would otherwise rediscover - which files it touches, a trap in it - record it with openspec_work action=note; say why a row is blocked with openspec_work action=block instead of leaving it open silently.",
			"openspec_work action=ready is the question to ask before starting work on a change: it names the rows nobody can close, the rows with nothing attached, and the rows that wait on a still-open row of the same change.",
			"An interruption is declared for two reasons only: a question nobody on this side can answer, whose hand is the reader's or another change's, or a finding the explore stage missed that you are compensating while working. openspec_work { action: \"goal\", state: \"interrupted\", reason: \"<the question, or what the explore stage missed>\" } then names the row it leaves open. A report of where the work stands is not a reason: a run that ends with a report declares nothing, the goal stays active, and the open rows are read back to the next run.",
		],
		parameters: {
			type: "object",
			properties: {
				action: {
					type: "string",
					enum: ["next", "state", "ready", "note", "block", "unblock", "goal"],
					description:
						"What to ask or write about one change's work: next (the row to work now, whole, with what is attached to it), state (the work record as it stands), ready (the preflight: can this change be carried to its close), note (attach files and notes to a row), block (declare a row blocked, with its reason and whose hands it is in), unblock (lift that block and offer the row again), goal (set the change's goal state: active, blocked, paused or interrupted - and interrupted is honest only for a question nobody on this side can answer, or for a finding the explore stage missed that you are compensating while working; a report of where the work stands is not a reason for it, and after a report the goal stays active). The project's own OpenSpec questions - every change's counts, one change's whole open row list, status, instructions, doctor, and above all strict validation - are openspec_query's questions, asked there with { action: \"validate\", args: { item: \"<change>\" } }; a write to the change itself (new, archive) belongs to openspec_change.",
				},
				change: { type: "string", description: "Which change the question is about. Leave it out when this session already took one, or when the project holds exactly one open change: two open changes with no goal recorded are answered by naming both, not by a guess." },
				project: { type: "string", description: "Which OpenSpec project: leave it out for the working directory's own; it names a project, never a file inside one." },
				row: { type: "string", description: "For note, block and unblock: the row the writing belongs to - its number (2.1), its title, or a distinctive part of a title. A row the checklist does not hold is refused with the numbers it does hold." },
				files: { type: "array", items: { type: "string" }, description: "For note: the paths this row touches, as paths - the files a session would otherwise go and find again. Stored against the row's number in the record, never in the checklist." },
				notes: { type: "array", items: { type: "string" }, description: "For note: what the row needs that its Verify line does not say - a trap in it, an invariant to hold, the seam to use - one short sentence each. These travel with the row to whoever works it next." },
				reason: { type: "string", description: "For block and for goal: why. A blocked row's reason and a blocked or paused goal's reason are what /status quotes and what the next session reads first; a state set without one is refused." },
				whose: { type: "string", description: "For block: whose hands the row is in - the reader, another change, another row. It is what makes a block an end rather than a pause. For goal: the hand that set the state - \"the reader\" when his word chose it, a pause he asked for or a rest he agreed to; left out (or \"agent\") when your own judgement did. The clearing at the start of his next run answers to this name, and an unrecognised one is refused rather than guessed." },
				state: { type: "string", enum: ["active", "blocked", "paused", "interrupted"], description: "For goal: the state to set. active means the work is being carried on, and one project holds one active goal; blocked means it cannot be carried on from this side and names a reason; paused means someone with a hand on it chose to stop it; interrupted is for the two cases that stop the work rather than pausing it - an unresolvable question whose hand is outside this session, or an explore-stage miss being compensated while working - and it names the reason and the row it leaves open. It is never the shape a report of where the work stands takes: after a report the goal stays active and the next run is met with the open rows." },
			},
			required: ["action"],
		},
		async execute(_id: string, params: Record<string, unknown>, signal?: AbortSignal, _onUpdate?: unknown, ctx?: any) {
			const action = String(params.action || "");
			const where = locateRoot(deps, params.project as string | undefined);
			if (where.reason !== "") return textResult("openspec_work: " + where.reason, { refused: true, ran: false });
			const root = where.root;
			const open = activeChanges(deps, root);
			const goals = goalStates(deps, root);
			const asked = String(params.change || "").trim();
			let change = asked;
			let source = asked !== "" ? "named in the call" : "";
			if (change === "") {
				const picked = core.chooseChange({ sessionChange: work.heldChange, activeChanges: open, goals: goals });
				if (picked.change === "") {
					return textResult(
						"openspec_work: " + picked.source + ". Name the change the question is about: { action: " + JSON.stringify(action) + ", change: \"<change>\" }. " + (picked.open.length ? "Open here: " + picked.open.join(", ") + "." : "Nothing is open in " + root + "."),
						{ refused: true, changes: picked.open, ran: false },
					);
				}
				change = picked.change;
				source = picked.source;
			}
			const changeDir = join(changesDir(deps, root), change);
			if (!deps.existsDir(changeDir)) {
				return textResult("openspec_work: no change " + JSON.stringify(change) + " is open in " + root + "; open here: " + (open.join(", ") || "(none)") + ". Nothing was written.", { refused: true, changes: open, ran: false });
			}
			// The session has taken this change: from here the goal loop, the footer and the next answer all
			// speak of the same one.
			work.heldChange = change;
			const tasksFile = tasksPath(deps, root, change);
			let tasksText = "";
			let tasksPresent = true;
			try {
				tasksText = deps.readFile(tasksFile);
			} catch {
				tasksPresent = false;
			}
			const file = recordPath(deps, root, change);
			const recordText = readRecord(deps, file);
			const rows = core.parseTasks(tasksText);

			if (action === "next") {
				const n = core.nextTask(tasksText, recordText);
				const goal = n.record.goal;
				const lines: string[] = [
					"next task in " + change + " - " + (n.share.text === "" ? "no checklist at " + relative(root, tasksFile) : n.share.text + " closed") + ", " + n.counts.open + " open of " + n.counts.total + " (the change is " + source + ")",
					core.goalLine(goal),
				];
				if (n.row) {
					lines.push("row " + n.row.id + ": " + n.row.title);
					lines.push(n.row.verify ? "  Verify: " + n.row.verify : "  this row carries no Verify line, so no measurement closes it: ask openspec_work { action: \"ready\", change: " + JSON.stringify(change) + " }");
					const c = n.context;
					if (c && (c.files.length || c.notes.length)) {
						if (c.files.length) lines.push("  files this row touches: " + c.files.join(", "));
						for (const note of c.notes) lines.push("  note: " + note);
					} else lines.push("  no attached context for this row: the first thing it asks is which files it touches (openspec_work action=note, or a note under the row in tasks.md, which this door also reads)");
					if (n.follow.length) lines.push("  what follows it, by number: " + n.follow.join(", "));
					lines.push("  close it with openspec_row_close { change: " + JSON.stringify(change) + ", row: " + JSON.stringify(n.row.id) + ", evidence: \"<what you measured>\" }");
				} else if (n.noneActionable) {
				lines.push("no row of the change is actionable: every open row is declared blocked. The reader's /status carries the change with the reason; ending the work is openspec_work action=goal.");
				} else {
					lines.push("every row of this change is closed - " + n.counts.done + " of " + n.counts.total + ". Archiving it is the reader's named word: openspec_change { action: \"archive\", change: " + JSON.stringify(change) + ", confirm: " + JSON.stringify(change) + " }.");
				}
				if (n.blocked.length) {
					lines.push("blocked rows passed over: " + n.blocked.length);
					for (const b of n.blocked) lines.push("  " + b.id + ": " + (b.reason || "no reason recorded") + " - in the hands of " + (b.whose || "not recorded") + " (lift it with openspec_work { action: \"unblock\", change: " + JSON.stringify(change) + ", row: " + JSON.stringify(b.id) + " })");
				}
				lines.push(...recordLines(n.record, n.stale));
				return textResult(clip(lines.join("\n"), deps.maxAnswerChars), { root: root, change: change, row: n.row ? n.row.id : "", open: n.counts.open, done: n.counts.done, total: n.counts.total, percent: n.share.percent, blocked: n.blocked.length, goal: goal ? goal.state : "", cliRuns: 0 });
			}

			if (action === "state") {
				const w = core.parseWork(recordText);
				const counts = core.countRows(tasksText);
				const share = core.shareOf(counts);
				const known: Record<string, boolean> = {};
				for (const r of rows) known[r.id] = true;
				const recordTasks = w.tasks as Record<string, { files: string[]; notes: string[]; block?: { reason: string; whose: string } }>;
				const entries = Object.keys(recordTasks);
				const lines: string[] = ["the work record of " + change + " (the change is " + source + ")", "counts: " + (share.text === "" ? "no checklist at " + relative(root, tasksFile) : share.text + " closed, " + counts.open + " open of " + counts.total)];
				lines.push(core.goalLine(w.goal));
				lines.push("rows with an entry in the record: " + (entries.length ? entries.join(", ") : "none"));
				for (const id of entries) {
					const e = recordTasks[id];
					const bits: string[] = [];
					if (e.files.length) bits.push(e.files.length + " file" + (e.files.length === 1 ? "" : "s") + ": " + e.files.join(", "));
					if (e.notes.length) bits.push(e.notes.length + " note" + (e.notes.length === 1 ? "" : "s") + ": " + e.notes.join(" | "));
					if (e.block) bits.push("blocked - " + (e.block.reason || "no reason recorded") + " (in the hands of " + (e.block.whose || "not recorded") + ")");
					lines.push("  " + id + (known[id] ? "" : " (this entry names no row of the checklist, so it is stale)") + ": " + (bits.join("; ") || "an empty entry"));
				}
				lines.push(...recordLines(w, core.staleWorkEntries(w, rows)));
				return textResult(clip(lines.join("\n"), deps.maxAnswerChars), { root: root, change: change, goal: w.goal ? w.goal.state : "", entries: entries.length, stale: core.staleWorkEntries(w, rows).length, open: counts.open, done: counts.done, total: counts.total, cliRuns: 0 });
			}

			if (action === "ready") {
				const p = core.preflightRows(tasksText, recordText);
				const artifacts = ["proposal.md", "tasks.md", "design.md"].map((n) => n + ": " + (readOrEmpty(deps, join(changeDir, n)) !== "" ? "present" : "absent"));
				const specsDir = join(changeDir, "specs");
				const caps = deps.existsDir(specsDir) ? deps.listDir(specsDir).filter((n) => deps.existsDir(join(specsDir, n))).length : -1;
				artifacts.push("specs/: " + (caps < 0 ? "absent" : caps + (caps === 1 ? " capability" : " capabilities")));
				const vBuilt = core.buildArgv("validate", { item: change });
				let validation = "not asked: " + (vBuilt.error || "");
				let totals: { items: number; passed: number; failed: number } | null = null;
				if (!vBuilt.error) {
					const ans = core.interpretRun(await deps.runCli(vBuilt.argv, deps.callTimeoutMs, signal, root));
					if (ans.ok) {
						let j: any = null;
						try {
							j = JSON.parse(ans.stdout);
						} catch {
							j = null;
						}
						totals = j && j.summary && j.summary.totals ? j.summary.totals : null;
						if (!totals) validation = "the CLI answered without a summary";
						else if (totals.failed) {
							// The CLI's own words, not a paraphrase: the issue lines are what says which part of the
							// change has to be fixed before a row of it can be carried to a close.
							const issues: string[] = [];
							for (const it of (j.items || [])) {
								if (it.valid) continue;
								for (const iss of it.issues || []) {
									if (issues.length >= 3) break;
									issues.push((iss.level ? iss.level + ": " : "") + (iss.message || "") + (iss.path ? " (" + iss.path + ")" : ""));
								}
							}
							validation = "the CLI refuses it: " + totals.failed + " of " + totals.items + " item(s) failed" + (issues.length ? " - " + issues.join("; ") : "");
						} else validation = "valid: " + totals.passed + " of " + totals.items + " item(s), the CLI's strict check";
					} else validation = "the CLI refuses it: " + ans.message;
				}
				const lines: string[] = ["the preflight for " + change + " - can this change be carried to its close?", "artifacts (" + relative(root, changeDir) + "): " + artifacts.join(", ")];
				lines.push("validation (openspec " + (vBuilt.argv ? vBuilt.argv.join(" ") : "not asked") + "): " + validation);
				if (!tasksPresent) {
					lines.push("no tasks.md at " + relative(root, tasksFile) + ": the change has no checklist to carry to a close, so there are no rows to name and no numbers to quote");
					return textResult(clip(lines.join("\n"), deps.maxAnswerChars), { root: root, change: change, ready: false, noVerify: 0, noContext: 0, waiting: 0, validation: validation, cliRuns: 1 });
				}
				if (p.noVerify.length) {
					lines.push("open rows carrying no Verify line: " + p.noVerify.length + " - a row without a criterion cannot be closed by anybody:");
					for (const r of p.noVerify) lines.push("  " + r.id + ": " + r.title);
				} else lines.push("open rows carrying no Verify line: none");
				if (p.noContext.length) {
					lines.push("open rows with no attached context: " + p.noContext.length + " - whoever works one starts by finding its files again:");
					for (const r of p.noContext.slice(0, 20)) lines.push("  " + r.id + ": " + r.title);
					if (p.noContext.length > 20) lines.push("  (" + (p.noContext.length - 20) + " more: openspec_query { action: \"rows\", args: { change: " + JSON.stringify(change) + " } })");
				} else lines.push("open rows with no attached context: none");
				if (p.waiting.length) {
					lines.push("open rows that wait on another open row of this change: " + p.waiting.length + " - a checklist should not carry a dependency of that shape, and it blocks the row asked for next:");
					for (const w of p.waiting) lines.push("  " + w.id + " waits on " + w.waitsOn + ", which is still open: put the rows in order, or open a change for what waits");
				} else lines.push("open rows that wait on another open row of this change: none - the checklist does not hold that shape");
				const goal = core.parseWork(recordText).goal;
				if (goal && (goal.state === "blocked" || goal.state === "paused" || goal.state === "interrupted")) lines.push(core.goalLine(goal) + (goal.state === "interrupted" ? " - the agent stopped working in order to speak, and this change's work waits on that answer" : ", so this change's work is not being carried on from here"));
				const ready = !p.noVerify.length && !p.waiting.length && !totals?.failed;
				const nextRow = ready && p.open ? core.nextTask(tasksText, recordText).row : null;
				lines.push("answer: " + (ready ? "ready - " + (nextRow ? "work row " + nextRow.id + " first" : "nothing is open") : "not ready: the parts named above are what has to be fixed before the first row of work"));
				lines.push(...recordLines(core.parseWork(recordText), p.stale));
				return textResult(clip(lines.join("\n"), deps.maxAnswerChars), { root: root, change: change, ready: ready, noVerify: p.noVerify.length, noContext: p.noContext.length, waiting: p.waiting.length, validation: validation, cliRuns: 1 });
			}

			if (["note", "block", "unblock", "goal"].indexOf(action) === -1) {
				return textResult(
					"openspec_work: action is next, state, ready, note, block, unblock or goal - not " + JSON.stringify(action) + ". The project's own questions (every change's counts, the whole row list, status, instructions, doctor, validation) are openspec_query's, and a change's archive is openspec_change's on the reader's named word.",
					{ refused: true, ran: false },
				);
			}
			// Row 3.3 of work-resumes-on-the-readers-word: the hand that set a goal state is the fact the clearing at
			// the start of a run answers to - his word lifts a rest the agent declared and leaves a rest he chose
			// standing. Two names are recognised; a third is refused rather than guessed, because guessing one decides
			// silently whether his next message lifts the rest.
			let goalHand = "agent";
			if (action === "goal") {
				const named = String(params.whose || "").trim();
				if (named !== "" && named !== "agent" && named !== "the reader") {
					return textResult(
						"openspec_work: the hand that set a goal state is either left out - your own judgement, written as \"agent\" - or named \"the reader\" when his word chose it: got " + JSON.stringify(named) + ". Nothing was written.",
						{ refused: true, ran: false, hands: ["agent", "the reader"] },
					);
				}
				goalHand = named === "" ? "agent" : named;
			}
			if (action === "goal" && String(params.state || "") === "active") {
				const others = goals.filter((g) => g.state === "active" && g.change !== change);
				if (others.length) {
					return textResult(
						"openspec_work: " + change + " cannot take an active goal: " + others.map((o) => o.change + (o.holder ? " (held by session " + o.holder + ")" : "")).join(" and ") + " already " + (others.length === 1 ? "holds" : "hold") + " this project's active goal. One project carries one active goal, or the machine pushing at the work cannot say which change it is pushing on. Put that one to rest first: openspec_work { action: \"goal\", change: " + JSON.stringify(others[0].change) + ", state: \"paused\", reason: \"<why>\" }. Nothing was written.",
						{ refused: true, activeGoal: others[0].change, active: goals.filter((g) => g.state === "active").map((g) => g.change), ran: false },
					);
				}
				// The holder used to be a precondition of this branch, and the name it wanted came from a variable
				// the harness does not hand this process - so a session resumed after a restart was told its own
				// work was not active (the-goal-keeps-up-with-the-work, row 1.1). The state of the work is the
				// fact the record owes; the missing name is a detail the answer says out loud instead of a refusal.
			}
			// SAFETY: the pure module answers with a refusal shape or with this whole shape, never a mix; the cast
			// states which of the two the lines below read, and TypeScript cannot see the either/or it keeps.
			const written = core.renderWork(
				recordText,
				{ kind: action, change: change, row: String(params.row || ""), files: params.files as string[] | undefined, notes: params.notes as string[] | undefined, reason: String(params.reason || ""), whose: String(params.whose || ""), state: String(params.state || ""), holder: sessionName(deps, ctx), setBy: goalHand, at: new Date().toISOString().slice(0, 10) },
				rows,
			) as unknown as {
				error?: string;
				text?: string;
				goal?: { state: string; reason: string; at: string; holder: string } | null;
				goalMoved?: boolean;
				goalHeld?: { id: string; reason: string; whose: string }[];
			};
			if (written.error) return textResult("openspec_work: " + written.error + " Nothing was written.", { refused: true, ran: false });
			deps.writeFile(file, written.text || "");
			if (action === "goal" && String(params.state || "") !== "active") {
				// Row 7.3: the session named where it stopped, so the settle boundary owes no mark for this run.
				work.declaredRest = true;
			}
			const after = core.parseWork(written.text || "");
			const share = core.shareOf(core.countRows(tasksText));
			const lines = ["the record for " + change + " was written at " + relative(root, file) + " (" + (share.text === "" ? "no checklist read" : share.text + " closed") + ")"];
			if (after.goal) lines.push(core.goalLine(after.goal));
			if (after.goal && after.goal.state === "active" && !after.goal.holder) {
				lines.push("the holder is unnamed: this process was given no session to name, and the next call that knows one writes it into the record");
			}
			if (written.goalMoved) {
				lines.push("the goal moved with this call: the work on this change is carried on again");
			} else if (written.goalHeld && written.goalHeld.length) {
				lines.push("the goal was left where it was: " + written.goalHeld.map((h) => "row " + h.id + " is blocked, in the hands of " + (h.whose || "someone")).join("; "));
			}
			if (action !== "goal") {
				const found = core.findRow(rows, String(params.row || ""));
				const id = found.row ? found.row.id : String(params.row || "");
				const e = (after.tasks as Record<string, { files: string[]; notes: string[]; block?: { reason: string; whose: string } }>)[id];
				const bits = e ? [e.files.length ? e.files.length + " file(s) attached: " + e.files.join(", ") : "", e.notes.length ? e.notes.length + " note(s): " + e.notes.join(" | ") : "", e.block ? "blocked - " + e.block.reason + " (in the hands of " + e.block.whose + ")" : "", action === "unblock" ? "the block is lifted: the row is offered again, and work may be taken up again where it stopped" : ""].filter(Boolean).join("; ") : "no entry left for it";
				lines.push("row " + id + ": " + bits);
			}
			lines.push("the checklist was not touched: a row closes with openspec_row_close and its measured evidence");
			return textResult(clip(lines.join("\n"), deps.maxAnswerChars), { root: root, change: change, record: file, goal: after.goal ? after.goal.state : "", cliRuns: 0 });
		},
	};

	// The journal reader. Everything in it is a question asked of the machine's own journal and unit files: it
	// starts nothing, stops nothing, restarts nothing - the reading of a control is the operator's or the
	// reader's named word, and this tool holds no such word. Its reason for existing is measured: 23 hand-built
	// journalctl calls in one session (2026-11-16), one false positive where a phrase the agent had written into
	// a log payload was counted as an event, and one restart armed on the belief that the unit rebuilt the binary
	// it starts when it did not.
	const serviceJournalTool = {
		name: "service_journal",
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
			" extension, the skills, the rules file - come from is `agent_surface`, not" +
			" this tool: that door names the source checkout and the installed-to-source" +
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
			const answer = await journalAnswer(String((params && params.action) || ""), params as Record<string, unknown>, {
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
			return textResult(answer, { action: String((params && params.action) || ""), unit: String((params && params.unit) || ""), scope: String((params && params.scope) || "user"), refused: refused });
		},
	};

	// Where the machine's own installed agent files come from. Deferred on purpose (decision 6 of this change):
	// the question is asked when a session is carrying a finding against an installed copy, not on every request,
	// and a deferred door is reachable from a codemode script the moment it is registered - measured the same day,
	// one script call answered the deferred stores question with no search at all.
	const agentSurfaceDoor = {
		name: "agent_surface",
		label: "Name the checkout the installed agent surface was built from",
		description:
			"The machine-wide agent surface - the extension files, the skills and the" +
			" rules file a session runs on - read out of the installers' own records: the" +
			" source checkout the copies came from, said to be present or absent, and for" +
			" each surface one counted line and one line per installed file, marked same," +
			" differs (edited after install), not installed (the record names it and the" +
			" disk does not hold it) or source gone (the checkout no longer carries it)." +
			" Nothing is written here and no path is guessed: a checkout this machine does" +
			" not hold is reported absent, because an invented path sends a session to edit" +
			" the wrong tree. Measured 2026-11-17: two defects were fixed in installed" +
			" copies of this surface while the row that found them named no source, and the" +
			" next install would have replaced the fix with the old bytes. The map comes from" +
			" the installers' own records - `tools/agent-extensions/install.sh` for the" +
			" extension files, `tools/agent-skills/install.sh` for the skills," +
			" `tools/agent-environment/agent-env.sh` for the rules file - so the answer is as" +
			" current as the last install run, and it names the record each line came from." +
			" A session in another project that finds a defect in an installed copy carries" +
			" this answer's checkout path and map line in its own row notes, so the fix" +
			" reaches the source instead of dying in the copy the next install replaces." +
			" \`action: counts\` answers a second question about this very process: how many" +
			" doors this extension registered and how many this session was actually shown," +
			" refusing when the harness names only one of the two - a resumed session" +
			" restores the tool loadout recorded in its own transcript, so a deferral can" +
			" exist and still be invisible to the session that reads the answer.",
		promptSnippet: "Where the machine's own installed agent files come from: the source checkout and the installed-to-source map, read from the installers' records.",
		promptGuidelines: [
			"A defect found in an installed copy is a defect in the source it came from: carry the checkout path and the map line into the notes of the row that found it.",
		],
		parameters: {
			type: "object",
			properties: {
				surface: { type: "string", description: "One surface by name - extension files, skills, rules file - to answer that map alone. Leave it out for all three." },
				action: { type: "string", enum: ["map", "counts"], description: "\"map\" (the default) is the installed-to-source map; \"counts\" is the pair of numbers about this process: doors registered by this extension and doors declared to this session." },
			},
		},
		execute: async (_id: string, params: Record<string, unknown>) => {
			const action = String((params && params.action) || "map");
			if (action === "counts") return surfaceCountsAnswer(deps);
			if (action !== "map") return textResult(`agent_surface answers two questions: action "map" (where the installed extension, skills and rules file came from) and action "counts" (how many doors this extension registered, and how many this session was shown). "${action}" is neither.`, { refused: "unknown action" });
			return surfaceMapAnswer(deps, params || {});
		},
		exposure: "deferred",
	};

	// Decision 5 of the-notice-for-an-unexecuted-call-names-the-mode: reach is a rule of the mode, not a field
	// written next to one door and forgotten at the next. A codemode-only session is shown only pi's own codemode
	// and tool_search, so every door registered here arrives deferred and stays reachable from inside a script
	// (measured 2026-11-18: 43 calls of these doors in one session record were made from inside scripts, and 2224
	// calls of codemode in another window; the old split of 30593 characters over 7 declared doors against the bound
	// of 34000, with 6839 more behind four deferred doors, is what this replaces for that mode). Any other mode
	// keeps the reach the doors carry in their own definitions, which is the second fixture of row 2.3.
	const doors = [openspecQuery, openspecRowClose, openspecWrite, openspecWork, openspecChange, openspecInstallState, openspecInstallUpdate, openspecProject, restartOwnHost, serviceJournalTool, agentSurfaceDoor];
	if (mode !== "codemode-only") return doors;
	return doors.map((door: Record<string, unknown>) => ({ ...door, exposure: "deferred" }));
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

/**
 * Which copy of this surface the answering process loaded, and when it started - row 1.2 of
 * agent-tool-surface-rework. Measured 2026-11-17 at 14:24:38, 14:25:20 and 14:26:24: the deploy question was
 * asked three times in fifteen minutes and every time as two calls, the second one a shell reading of the
 * installed copy's digest and of the process start. The digests here are read from the directory pi loaded this
 * module from, so the answer speaks of the copy that is running and not of a source tree that may be absent.
 */
export function agentSurfaceInfo(): { dir: string; files: { path: string; md5: string; writtenMs: number }[]; pid: string; processStartMs: number | null } {
	let dir = "";
	try { dir = dirname(fileURLToPath(import.meta.url)); } catch { dir = ""; }
	let files: { path: string; md5: string; writtenMs: number }[] = [];
	if (dir) {
		try {
			files = readdirSync(dir)
				.filter((f: string) => /\.(ts|js|mjs)$/.test(f))
				.slice(0, 6)
				.map((f: string) => {
					const p = join(dir, f);
					return { path: p, md5: createHash("md5").update(readFileSync(p)).digest("hex"), writtenMs: statSync(p).mtimeMs };
				});
		} catch { files = []; }
	}
	let processStartMs: number | null = null;
	try {
		const b = /btime\s+(\d+)/.exec(readFileSync("/proc/stat", "utf8"));
		const fields = readFileSync("/proc/self/stat", "utf8").trim().split(/\s+/);
		// /proc/self/stat field 2 is the command name in parentheses and may hold spaces, which shifts the rest:
		// the start time is the 20th field after the closing parenthesis.
		const close = fields.findIndex((x: string) => x.endsWith(")"));
		const ticks = Number(close >= 0 ? fields[close + 20] : fields[21]);
		if (b && Number.isFinite(ticks)) processStartMs = (Number(b[1]) + ticks / 100) * 1000;
	} catch { processStartMs = null; }
	return { dir, files, pid: String(process.pid), processStartMs };
}

// The installed-to-source map, read out of the installers' own records (row 3.1 of agent-tool-surface-rework).
//
// A session working in some other repository can hit a defect in the extension, a skill or the rules file this
// machine installed, and it holds no door that writes rows back into the repository that owns them. Measured
// 2026-11-17: two defects were fixed in the installed copy of the surface while the row that found them carried no
// source path, so the fix had nowhere to travel and the next install would have replaced it. The map is the
// installers' - each leaves `installedPath<TAB>sha256<TAB>sourcePath` lines beside what it wrote - and this reading
// only repeats them: the sha column is quoted, never re-derived, and a checkout the records name that this machine
// does not hold comes back absent. An invented path would send a session to edit the wrong tree, which is the one
// outcome the row exists to prevent.
/** Where the harness running this session is installed, read from the files its installer leaves behind.
 *
 * Measured on this machine by reading the launcher itself (/home/brom/.pi/agent/bin/pi): it reads
 * $pi_agent_dir/install/current-version, execs $root/releases/<version>/node_modules/.bin/pi and exports
 * PI_MANAGED_INSTALL_ROOT=$pi_agent_dir/install. So the three reads are that environment value, that version file
 * and the real target of that .bin/pi link, and the package directory is found by walking up from the real target
 * to the first directory under a node_modules that carries its own package.json - a scoped or unscoped layout then
 * reads the same way, and no path is composed from a name the machine did not give.
 */
export function readManagedPiInstall(env: Record<string, string | undefined> = process.env): { version: string; versionFile: string; binPath: string; packageDir: string } | null {
	const root = env.PI_MANAGED_INSTALL_ROOT;
	if (!root) return null;
	const versionFile = join(root, "current-version");
	let version: string;
	let binPath: string;
	let target: string;
	try {
		version = readFileSync(versionFile, "utf8").trim();
		if (!version || !/^[A-Za-z0-9._+-]+$/.test(version)) return null;
		binPath = join(root, "releases", version, "node_modules", ".bin", "pi");
		target = realpathSync(binPath);
	} catch {
		return null;
	}
	let dir = dirname(target);
	while (dir !== dirname(dir)) {
		if (existsSync(join(dir, "package.json")) && dir.includes("/node_modules/")) break;
		dir = dirname(dir);
	}
	if (!existsSync(join(dir, "package.json"))) return null;
	return { version: version, versionFile: versionFile, binPath: binPath, packageDir: dir };
}

// One sentence, in both answers that describe this process: where the harness running it is installed, and the
// file each part was read from. A session that has to read pi's own code - the source of a surprise in a tool
// answer - reaches it from this line instead of from memory.
function harnessInstallLine(deps: Deps): string {
	const found = deps.harnessInstall();
	if (!found) return "the harness that runs this session: not located - PI_MANAGED_INSTALL_ROOT is unset or unreadable here, and this door prints no path it did not read";
	return `the harness that runs this session: pi ${found.version}, version read from ${found.versionFile}; its code sits at ${found.packageDir}, read through ${found.binPath}`;
}

function surfaceMapAnswer(deps: Deps, params: Record<string, unknown>): ReturnType<typeof textResult> {
	const wanted = String((params && params.surface) || "");
	const declared = deps.surfaceRecords();
	const records = wanted ? declared.filter((r) => r.surface === wanted) : declared;
	const lines: string[] = ["agent surface: where the installed extension files, skills and rules file of this machine came from"];
	const refused = (body: string, details: Record<string, unknown>) => textResult(lines.concat(body).join("\n"), details);
	if (!records.length) return refused(`no installer record covers a surface called "${wanted}". The surfaces this machine declares: ${declared.map((r) => r.surface).join(", ")}`, { checkout: null, surfaces: [] });

	const read = records.map((r) => {
		let text: string | null = null;
		try { text = deps.readFile(r.path); } catch { text = null; }
		return { surface: r.surface, path: r.path, text: text };
	});
	const readable = read.filter((r) => r.text !== null);
	if (!readable.length) {
		return refused(`no installer record to read: ${read.map((r) => `${r.surface} at ${r.path}`).join("; ")}`, { checkout: null, surfaces: [] });
	}

	lines.push("source checkout: derived from the source paths the records name, and checked against this machine; the fix belongs to that tree, not to the installed copies");
	const sources: string[] = [];
	const surfaces: Record<string, unknown>[] = [];
	for (const record of readable) {
		const entries = String(record.text).split("\n").filter((l) => l.trim()).map((l) => l.split("\t")).filter((c) => c.length >= 3).map((c) => {
			const installed = c[0];
			const source = c[2];
			sources.push(source);
			return { installed: installed, source: source, status: surfaceEntryStatus(deps, installed, source) };
		});
		const counts = new Map<string, number>([["same", 0], ["differs", 0], ["not installed", 0], ["no source in this checkout", 0], ["source gone", 0]]);
		for (const e of entries) {
			if (e.status === "same") counts.set("same", (counts.get("same") || 0) + 1);
			else if (e.status === "differs") counts.set("differs", (counts.get("differs") || 0) + 1);
			else if (e.status === "source gone") counts.set("source gone", (counts.get("source gone") || 0) + 1);
			else {
				// One count for every file the disk does not hold, and a second count inside it for the lines that
				// cannot be brought back: the record is history, and a reader who is told only "not installed" will run
				// an installer that has nothing to install from.
				counts.set("not installed", (counts.get("not installed") || 0) + 1);
				if (e.status === SURFACE_NO_SOURCE) counts.set("no source in this checkout", (counts.get("no source in this checkout") || 0) + 1);
			}
		}
		const shown = entries.slice(0, 12);
		lines.push(`${record.surface}: ${entries.length} ${entries.length === 1 ? "line" : "lines"}, same ${counts.get("same")}, differs ${counts.get("differs")}, not installed ${counts.get("not installed")} (of which no source in this checkout ${counts.get("no source in this checkout")}), source gone ${counts.get("source gone")} (record ${record.path})`);
		for (const e of shown) lines.push(`  ${e.status}: ${e.installed} <- ${e.source}`);
		if (entries.length > shown.length) lines.push(`  ... and ${entries.length - shown.length} more: ask again with surface=${record.surface} and raise nothing, the count above is the whole list`);
		surfaces.push({ surface: record.surface, record: record.path, lines: entries.length, counts: Object.fromEntries(counts) });
	}

	const checkout = commonSourceDir(deps, sources);
	const present = checkout ? deps.existsDir(checkout.replace(/ \(the recorded sources share .*\)$/, "")) : false;
	lines.splice(1, 1, `source checkout: ${checkout ?? "unknown - the records name no source path"} (${present ? "present" : "absent - this machine does not hold that checkout; the records name it and nothing here invents a path"})`);
	lines.push(harnessInstallLine(deps));
	lines.push("Compared byte for byte against the source as it stands now; the sha column each record carries is the digest the installer wrote when it copied. Nothing was written here.");
	return textResult(lines.join("\n"), { checkout: checkout, present: present, surfaces: surfaces });
}

// One record line, classified. Order matters: a destination the disk does not hold is reported first, since that is
// the state a reader can act on (install it), and a source the checkout no longer carries is the state that means
// the copy on disk is an orphan of an older revision.
function surfaceEntryStatus(deps: Deps, installed: string, source: string): string {
	let installedBytes: string | null = null;
	let sourceBytes: string | null = null;
	try { installedBytes = deps.readFile(installed); } catch { installedBytes = null; }
	try { sourceBytes = deps.readFile(source); } catch { sourceBytes = null; }
	if (installedBytes === null) return sourceBytes === null ? SURFACE_NO_SOURCE : "not installed";
	if (sourceBytes === null) return "source gone";
	return installedBytes === sourceBytes ? "same" : "differs";
}

// The word for a record line the disk does not hold and the checkout cannot supply either - a line of history an
// older install left behind. Measured live in another project on 2026-11-18: 18 of 23 extension lines and 7 of 13
// skill lines were in this state (extensions and skills this repository has since renamed or removed), and the
// answer called them simply "not installed", which reads as work to do.
// The word for a record line the disk does not hold and the checkout cannot supply either - a line of history an
// older install left behind. Measured live in another project on 2026-11-18: 18 of 23 extension lines and 7 of 13
// skill lines were in this state (extensions and skills this repository has since renamed or removed), and the
// answer called them simply "not installed", which reads as work to do.
const SURFACE_NO_SOURCE = "not installed (no source in this checkout)";

// The two numbers a session can otherwise only guess: how many doors this extension registered, and how many the
// model was actually shown (row 3.2 of agent-tool-surface-rework). The need is measured, not supposed: in the
// process restarted for row 2.2, all ten doors this extension registers were still declared to the model, because a
// resumed session restores the loadout recorded in its own transcript, and `tool_search` answered "No matching tools
// found." to four queries including the exact tool name - searchAndLoad keeps only candidates that are searchable
// AND not already active. A half answer is refused rather than printed: one number alone reads to the next session
// as the whole surface.
function surfaceCountsAnswer(deps: Deps): ReturnType<typeof textResult> {
	const inv = deps.sessionToolInventory();
	if (!inv || !inv.registered || !inv.declared) {
		const halves = inv
			? `the harness answered one half only: ${inv.registered ? "the registered list arrived" : "no registered list"}, ${inv.declared ? "the declared list arrived" : "no declared list"}`
			: "the harness answers neither question: it gives no registered list and no declared list";
		return textResult(`agent_surface counts: refused - ${halves}. One count printed without the other reads like the whole surface, so neither number is given. The two readings this answer needs are pi.getAllTools() and pi.getActiveTools() (docs/extensions.md, "pi.getActiveTools() / pi.getAllTools()").`, { refused: inv ? "half an inventory" : "no inventory" });
	}
	const reading = surfaceReading(deps) as { ours: { name: string }[]; shown: { name: string }[]; hidden: { name: string }[]; dir: string };
	const list = (items: { name: string }[]) => items.map((t) => t.name).join(", ");
	const lines = [
		"agent_surface counts, read from this process and not from the machine:",
		`this extension registered ${reading.ours.length} doors${reading.dir ? ` from ${reading.dir}` : ""}: ${list(reading.ours)}`,
		`declared to this session ${reading.shown.length}: ${list(reading.shown)}`,
		`hidden from the model, registered and not declared ${reading.hidden.length}: ${reading.hidden.length ? list(reading.hidden) : "(none)"}`,
		harnessInstallLine(deps),
		"A deferred door is callable from a codemode script the moment it is registered, and tool_search declares it for the next call only while it is not already active. A session resumed under an older transcript restores the older declared set, which is why this answer names the two numbers instead of one.",
	];
	return textResult(lines.join("\n"), { registered: reading.ours.length, declared: reading.shown.length, hidden: reading.hidden.map((t) => t.name), from: reading.dir });
}

// The surface of this repository inside this process: the doors this extension registered, which of them the model was
// declared, and which are hidden. One reading for both answers that speak about it - the surface-counts door and the
// mode notice below - so the two can never hand a session different numbers about one and the same process.
function surfaceReading(deps: Deps): { ours: { name: string }[]; shown: { name: string }[]; hidden: { name: string }[]; foreign: { name: string }[]; dir: string } | null {
	const inv = deps.sessionToolInventory();
	if (!inv || !inv.registered || !inv.declared) return null;
	const dir = agentSurfaceInfo().dir;
	const ours = dir ? inv.registered.filter((t) => String(t.source || "").startsWith(dir)) : inv.registered;
	const shownSet = new Set(inv.declared.map((n) => String(n)));
	// Row 1.2 of tool-catalog-in-the-mode-message-names-what-a-tool-replaces: a tool another extension registers is
	// still a ready-made call a script can make. pi's own built-ins (source "builtin:...") are left out of the
	// catalog on purpose: the shell sentence below already names the shell, and a tag line for pi's own read and
	// edit would teach the run nothing it does not already have.
	const foreign = inv.registered.filter((t) => !shownSet.has(t.name) && !String(t.source || "").startsWith("builtin:")
		&& !(dir && String(t.source || "").startsWith(dir)));
	return {
		ours,
		shown: ours.filter((t) => shownSet.has(t.name)),
		hidden: ours.filter((t) => !shownSet.has(t.name)),
		foreign,
		dir,
	};
}

// Rows 3.1 and 3.3 of the-rules-name-the-way-to-a-tool-not-the-tools.
//
// A session whose harness routes every tool call through a script is nowhere told so: it is shown one call, it sees
// the shell inside that call, and it redoes in the shell the work a registered door already answers. The notice is
// handed at the start of a run, once per process, and carries the mode in the harness's own word, the names this
// process holds hidden, the way a script reaches them, and the three counts of the reading above.
//
// The withdrawal is the other half of the row. pi hides the declarations of active `direct` tools in mode "only" but
// not of `deferred` ones (prepareCodemodeLoadout, dist/extensions/codemode/tool.js near line 284), so the model-side
// finding call is the one thing that can put this extension's door text back into every later request: measured
// 2026-11-18 in one session of this bridge, a single call to it declared all eleven doors, and the counts of that
// process then answered "declared to this session 11" and "hidden 0" - 37432 characters back where the deferral had
// put them out of the request, while a script in the same session reached doors that had never been declared at all.
export type CatalogGroup = { work: string; tools: string[]; replaces: string };

// Row 1.1 of tool-catalog-in-the-mode-message-names-what-a-tool-replaces: the catalog the mode message carries, one
// group per kind of work, each tag naming the shell work that group takes over. Measured 2026-11-19 over one session
// file of 573 script runs: a shell call stood in 396 of them, grep in 246 and sed in 149, while the tools that answer
// the same work answered 2 calls between them. A tool the process reports that no group carries is named in the
// message, and the check in mode-notice-catalog.test.mjs refuses it, so adding a tool pays for its line in the change
// that adds it.
export const TOOL_CATALOG: CatalogGroup[] = [
	{ work: "what a change holds and where it stands", tools: ["openspec_query"], replaces: "grep over openspec/ and the reading of tasks.md and specs/" },
	{ work: "which row is next, and the preflight before the first edit", tools: ["openspec_work"], replaces: "the openspec command line, and a guess read off tasks.md" },
	{ work: "a change's artifacts, its checklist rows and their close", tools: ["openspec_write", "openspec_row_close", "openspec_change"], replaces: "editing proposal.md and tasks.md by hand, and git add of what they write" },
	{ work: "the project root, its stores and the OpenSpec install", tools: ["openspec_project", "openspec_install_state", "openspec_install_update"], replaces: "ls over openspec/ and the install files read by hand" },
	{ work: "the machine's own service: its log and its process state", tools: ["service_journal"], replaces: "journalctl and systemctl in a shell" },
	{ work: "the process that runs this session", tools: ["restart_own_host"], replaces: "a kill of the bridge, or a restart typed by hand" },
	{ work: "where this machine's extension, skills and rules file came from", tools: ["agent_surface"], replaces: "diffing the installed copies against the checkout by hand" },
	// Row 1.2: the tools another extension registers. These are the ones that answer the shell work the
	// baseline counts: over one session file, grep stood in 246 script runs and sed in 149, while these names were
	// called twice between them. A machine without these extensions simply never prints the lines.
	{ work: "searching the source by what it is rather than by its text", tools: ["symbol_search", "ast_grep_search", "ast_grep_outline", "ast_grep_replace"], replaces: "grep and sed over the source, then whole files read to see what matched" },
	{ work: "one symbol's source, or the shape of a module", tools: ["read_symbol", "read_enclosing", "module_report", "project_report"], replaces: "cat of a whole file and a scroll for the function inside it" },
	{ work: "what a setting resolves to, and what the types say about a file", tools: ["effective_config", "lsp_navigation", "lens_diagnostic_mark"], replaces: "config files read by hand, and a compile waited out to find the type error" },
	{ work: "what an earlier session of this machine decided", tools: ["vcc_recall"], replaces: "grep over the session files under ~/.pi/agent/sessions" },
	{ work: "a question put to the reader instead of written into the answer", tools: ["ask_user_question"], replaces: "a question left in the prose of a reply" },
];

// The catalog lines for the tools one process reports, and the untagged tail: a name the process reports that no
// group carries arrives in the message named as such, so a run never mistakes it for a tool that answers the work.
export function toolCatalog(names: string[]): string[] {
	const reported = new Set(names);
	const lines: string[] = [];
	const covered = new Set<string>();
	for (const group of TOOL_CATALOG) {
		const present = group.tools.filter((n) => reported.has(n));
		if (!present.length) continue;
		present.forEach((n) => covered.add(n));
		lines.push(`- ${group.work}: ${present.join(", ")} - replaces ${group.replaces}`);
	}
	const untagged = names.filter((n) => !covered.has(n));
	if (untagged.length) {
		lines.push(`- no tag covers: ${untagged.join(", ")} - a check over the catalog fails for these names until a line says what they take over`);
	}
	return lines;
}

// Row 1.3 of tool-catalog-in-the-mode-message-names-what-a-tool-replaces: exported so tools/agent-measure/tool-surface.mjs
// can read the size of the message as this file composes it, instead of keeping a hand-counted figure in the measure.
export function modeNoticeText(
	reading: { ours: { name: string }[]; shown: { name: string }[]; hidden: { name: string }[]; foreign?: { name: string }[] },
	findingCallWithdrawn: boolean,
): string {
	return [
		`This session runs in pi's ${SCRIPT_ONLY_MODE} tool mode (codemode.mode "only"): every tool call this agent makes goes through a codemode script, and a tool call written as a call of its own is not executed.`,
		`Surface of this repository as this process reports it: registered ${reading.ours.length}, declared to the model ${reading.shown.length}, hidden ${reading.hidden.length}.`,
		[
			`Ready-made tools the model is not shown - call one inside a script as tools.<name>({ ... }); the catalog groups them by the work each answers, and a tag names the shell work it takes over:`,
			...toolCatalog([...reading.hidden.map((t) => t.name), ...(reading.foreign || []).map((t) => t.name)]),
			// Row 1.3 of make-a-run-choose-the-ready-tool-by-wording-or-by-declaring: the three script-side routes are named
			// in the order of their price, and each carries the figure it was measured at. Today the run takes the dear one:
			// over 86 session files with 4183 codemode calls, ALL_TOOLS appears in 15 sessions against 9 for describeTool
			// and 7 for searchTools. Prices read from live processes on 2026-11-19: ALL_TOOLS 61676 characters for the 27
			// tools of one session, and in a 38-tool process one dump came back truncated at 14284 tokens; searchTools
			// 11447 characters for five results, its own default limit being 8; describeTool 1550 characters for symbol_search.
			`To find a tool a script can call: searchTools("<question>", { limit: 3 }) ranks them by the work asked (11447 characters for five answers, its default limit is 8), then describeTool("<name>") answers that one tool's arguments and declaration (1550 characters for symbol_search). ALL_TOOLS brings every tool's description at once and costs tens of thousands (61676 characters for 27 tools; a 38-tool process had one dump truncated at 14284 tokens) - take it only when the whole list is the answer. None of the three declares anything to the model.`,
		].join("\n"),
		"A ready-made tool comes before redoing its work in bash: the shell is the last resort, not the first call of a run.",
		findingCallWithdrawn
			? `The model-side finding call ${MODEL_SIDE_FINDING_CALL} was withdrawn from this session's declared tools, because every tool it would load is already callable from a script.`
			: `The model-side finding call ${MODEL_SIDE_FINDING_CALL} is still declared: this harness answers no call to change the declared set.`,
	].join("\n\n");
}

// Row 3.1 of enforced-drafts-and-mechanical-tool-choice. The names below are the ones this repository's own work table
// sends a session to for "searching the source by what it is rather than by its text"; the same table counts what
// stands in for them today (over one session file grep stood in 246 script runs and sed in 149, while these names
// were called twice between them). Asking the model to go and find them makes the tool choice a favour, so the run
// start puts them in the declared set. The list is repeated in that table on purpose: the table describes work for a
// reader, this list is what the code acts on, and the wiring test ties the two to the names it expects.
export const CODE_PATTERN_TOOLS = ["symbol_search", "ast_grep_search", "ast_grep_outline", "ast_grep_replace"];

// One run-start reading of the process: which of those names the process reports at all, and whether it already
// declares them. A process that reports none of them is a machine without the lens, and its surface is left as it is -
// with a journal line saying so, because a silent skip reads later like a declaration that worked.
function declareCodePatternTools(deps: Deps) {
	const inv = deps.sessionToolInventory();
	if (!inv || !Array.isArray(inv.registered) || !Array.isArray(inv.declared)) {
		deps.log("code-pattern-tools: the harness answers no tool inventory, so nothing could be read and the declared set stands as it is");
		return { declared: [], reason: "no inventory" };
	}
	const reported = inv.registered.map((entry) => String(entry && entry.name));
	const declaredNames = inv.declared.map((name) => String(name));
	const offered = CODE_PATTERN_TOOLS.filter((name) => reported.indexOf(name) >= 0);
	if (offered.length === 0) {
		deps.log(`code-pattern-tools: this process reports none of ${CODE_PATTERN_TOOLS.join(", ")}, so the lens offers nothing and the declared set stands as it is`);
		return { declared: [], reason: "the lens offers nothing" };
	}
	const missing = offered.filter((name) => declaredNames.indexOf(name) < 0);
	if (missing.length === 0) {
		deps.log(`code-pattern-tools: ${offered.join(", ")} already stand declared, nothing added`);
		return { declared: [], reason: "already declared" };
	}
	if (!deps.setDeclaredTools(declaredNames.concat(missing))) {
		deps.log(`code-pattern-tools: this process reports ${offered.join(", ")} but answers no setActiveTools, so the declared set stands as it is`);
		return { declared: [], reason: "no setActiveTools" };
	}
	deps.log(`code-pattern-tools: declared ${missing.join(", ")} for this run, from the tools the process reports; the declared set went from ${declaredNames.length} to ${declaredNames.length + missing.length} without a call by the model`);
	return { declared: missing, reason: "" };
}

// Row 3.3, applied on every run of such a session: a resumed session restores the declared set its own transcript
// carries, so the finding call comes back and is taken out again rather than remembered as gone.
function withdrawModelSideFindingCall(deps: Deps): boolean {
	const inv = deps.sessionToolInventory();
	if (!inv || !inv.declared || inv.declared.indexOf(MODEL_SIDE_FINDING_CALL) < 0) return false;
	const kept = inv.declared.filter((n: string) => n !== MODEL_SIDE_FINDING_CALL);
	if (!deps.setDeclaredTools(kept)) {
		deps.log(`codemode-mode-notice: the harness declares ${MODEL_SIDE_FINDING_CALL} to a ${SCRIPT_ONLY_MODE} session and answers no setActiveTools, so the declared set stands as it is`);
		return false;
	}
	deps.log(`codemode-mode-notice: ${MODEL_SIDE_FINDING_CALL} was withdrawn from the declared tools of a ${SCRIPT_ONLY_MODE} session; every tool it loads is callable from a script`);
	return true;
}

// Whether this session's harness keeps a declared name out of what the model is shown. pi's own rule, not a
// name table kept here: in mode "only" its loadout hides the callable tools of direct exposure that stand in the
// declared list (prepareCodemodeLoadout, dist/extensions/codemode/tool.js near line 284), so the declared list
// answers "was this call offered to the model" only together with the exposure the host records for the name.
function nameHiddenFromModel(deps: Deps, name: string): boolean {
	if (deps.sessionMode() !== "only") return false;
	const inv = deps.sessionToolInventory();
	if (!inv || !Array.isArray(inv.registered)) return false;
	for (const entry of inv.registered) {
		if (String(entry.name) !== name) continue;
		return String(entry.exposure) === "direct";
	}
	return false;
}

// Rows 1.1-1.4 of unexecuted-calls-are-carried-back-in-the-run. A run of a codemode-only session that writes its whole
// tool call as text ends today with the reader told about it and the agent told afterwards. The turn boundary pi offers
// is earlier: the finalized assistant message is already there, and the decision whether the run continues is still
// open, so the correction is handed to the model in the same run and one further provider request is asked for.
//
// The trigger is narrow on purpose: a message that is nothing but harness call markup, which is the bridge's own rule
// (harnessCallIsWhole in internal/ui/telegram/bot.go). Prose that quotes markup is the model answering, not asking, and
// it stays with the line the bridge writes beside an answer. Only names the script of this session can actually reach
// are corrected with a form; a name it cannot reach is left to the bridge's ending, because an invented form is the
// failure commit 1ac0616 closed on the Go side.
const HARNESS_CALL_OPEN = "<tool_call>";
const HARNESS_CALL_CLOSE = "</tool_call>";
// The same shape the bridge reads the name from (internal/contract/run_ending.go harnessCallFuncName).
const HARNESS_CALL_FUNC_NAME = /<function\s*(?:[=:]\s*([A-Za-z0-9_.\-]+)|name\s*=\s*"([^"]+)")/i;
// What a codemode script reaches without this repository registering anything: the four names the bridge's own
// codemodeCarriesToolName answers true for.
const PI_SCRIPT_TOOLS = ["read", "write", "edit", "bash"];

function assistantTextOf(message: any): string {
	if (!message) return "";
	if (typeof message === "string") return message;
	const blocks = Array.isArray(message.content) ? message.content : [];
	return blocks.filter((b: any) => b && b.type === "text" && typeof b.text === "string").map((b: any) => b.text).join("\n");
}

// The bridge's harnessCallStripTags, in TypeScript: from <tool_call> to its </tool_call> inclusive, and an
// opener with no closer swallows the rest of the text.
function stripHarnessCallBlocks(text: string): string {
	let out = "";
	let rest = text;
	for (;;) {
		const start = rest.indexOf(HARNESS_CALL_OPEN);
		if (start < 0) return out + rest;
		out += rest.slice(0, start);
		const end = rest.indexOf(HARNESS_CALL_CLOSE, start);
		if (end < 0) return out;
		rest = rest.slice(start + end + HARNESS_CALL_CLOSE.length);
	}
}

function isWholeWrittenCall(text: string): boolean {
	if (!text.includes(HARNESS_CALL_OPEN) || !text.includes("<function=")) return false;
	return stripHarnessCallBlocks(text).trim() === "";
}

function writtenCallName(text: string): string {
	const found = HARNESS_CALL_FUNC_NAME.exec(text);
	if (!found) return "";
	for (const group of found.slice(1)) {
		const trimmed = String(group || "").trim();
		if (trimmed !== "") return trimmed;
	}
	return "";
}

// protocol.go's nestedToolScriptName, in TypeScript: the underscores after the tools prefix belong to the shape, not
// to the name, and a prefix that was never followed by one gets no claim about a form at all.
export function nestedInnerToolName(name: string): string {
	const trimmed = String(name || "").trim();
	if (!trimmed.startsWith("tools")) return "";
	const rest = trimmed.slice("tools".length);
	const inner = rest.replace(/^_+/, "");
	if (inner === rest || inner === "" || /[\s"']/.test(inner)) return "";
	return inner;
}

function scriptNameLists(deps: Deps): { ours: string[]; shown: string[] } | null {
	const reading = surfaceReading(deps);
	if (!reading) return null;
	const nameOf = (entry: any) => (entry && typeof entry.name === "string" ? entry.name : String(entry));
	return { ours: reading.ours.map(nameOf), shown: reading.shown.map(nameOf) };
}

// The name a script of this session can reach, and the form that reaches it: pi's own four, or one of the doors this
// extension registered and the mode keeps hidden. Nothing else gets a form offered to it.
function scriptFormFor(names: { ours: string[] } | null, name: string): string {
	const inner = nestedInnerToolName(name);
	const bare = inner === "" ? String(name || "").trim() : "";
	const candidates = [inner, bare].filter((n) => n !== "");
	for (const candidate of candidates) {
		if (PI_SCRIPT_TOOLS.indexOf(candidate) >= 0) return "tools." + candidate + "({ ... })";
		if (names && names.ours.indexOf(candidate) >= 0) return "tools." + candidate + "({ ... })";
	}
	return "";
}

// Row 1.3 and 1.4 of the same change: how far the boundary may go. pi's own docs warn that an unconditional
// continuation request is re-evaluated after the next response and can loop, so the correction carries a bound - two
// asks for one run, and a name already corrected is refused before the bound is spent, because the first message
// already named the exact form. The bound is per run, not per session: measured 2026-11-18 one session wrote three such
// calls in a row, which is three runs of one process, and a session-long counter would let the first run spend it.
// Row 1.4: each ask writes one line, so the number of endings repaired inside a run is read from the journal.
export function writtenCallCorrection(deps: Deps, activeNames: () => string[] = () => []) {
	const bound = { asked: 0, names: [] as string[] };
	// Row 2.1, read live from a nested pi of this project: the message that ends a run without a tool call is never
	// seen by turn_end, because pi dispatches that boundary from the loop's finishTurn (dist/core/agent-session.js,
	// _dispatchTurnEndBoundary near line 569) and the ending this change answers does not pass through it.
	// agent_before_settle does fire there (near line 1636), and its event carries outcome and no message - so the
	// finalized assistant text is captured at message_end and read back at that boundary.
	let carried: { text: string; turnIndex: number } | null = null;
	const onMessageEnd = async function onMessageEnd(event: any): Promise<undefined> {
		if (deps.sessionMode() !== "only") return undefined;
		const message = event && event.message;
		if (message && message.role === "assistant") carried = { text: assistantTextOf(message), turnIndex: Number(event.turnIndex ?? -1) };
		else carried = null;
		return undefined;
	};
	async function decide(text: string, turnIndex: number, entriesRaw: unknown, outcome: string, boundary: string): Promise<Record<string, unknown> | undefined> {
		if (outcome !== "completed") return undefined;
		if (!isWholeWrittenCall(text)) return undefined;
		const asked = writtenCallName(text);
		if (asked === "") return undefined;
		const names = scriptNameLists(deps);
		// A name the model is shown as a call of its own is left to the ending the bridge writes: sending such a call
		// into a script would be the wrong correction on purpose. The reading is pi's own list of declared tools, not
		// this extension's filtered subset - codemode and the finding call are declared in this mode and are not ours,
		// and the fixture once handed a written codemode call a correction because only the filtered subset was asked.
		// A name the harness hides from the model is not that case: it stands on the declared list while the prompt
		// carries it nowhere (nameHiddenFromModel), so nothing was offered and the written text is the whole ask
		// (row 1.1 of a-written-call-to-a-hidden-tool-name-is-corrected-in-the-run, measured at 2026-11-19 02:43:55).
		if (activeNames().indexOf(asked) >= 0 && !nameHiddenFromModel(deps, asked)) return undefined;
		if (bound.names.indexOf(asked) >= 0) return undefined;
		if (bound.asked >= 2) return undefined;
		bound.names.push(asked);
		bound.asked += 1;
		const form = scriptFormFor(names, asked);
		const head = "Your last message was a tool call written as text: " + asked + ". Nothing ran, and no call of that name is offered to a model of this session. ";
		const body = form !== ""
			? head + "In this mode the call belongs inside a codemode script, as " + form + ". Make that call now, or write the answer the reader is waiting for."
			: head +
			  (nestedInnerToolName(asked) !== ""
					? "The shape tools_<name> says how a codemode script addresses a tool; this session's script declares no tool of that inner name, and no form is being claimed for it. "
					: "This session's script declares no tool of that name, and no form is being claimed for it. ") +
			  "From inside a codemode script, searchTools('what you need the machine to do'), describeTool('<name>') and ALL_TOOLS answer what a script can call. Ask there, then make the call, or write the answer the reader is waiting for.";
		deps.log(
			// The boundary the correction answers is named because pi fires both of them, and which one a
			// given ending reached is the thing a later reading asks of the journal (row 2.1 measured the live process
			// answering at turn where the first reading expected settle).
			"written-call-caught: turn=" + String(turnIndex) + " boundary=" + boundary + " name=" + asked + " form=" + (form !== "" ? form : "none") + " attempt=" + bound.asked,
		);
		return {
			entries: (Array.isArray(entriesRaw) ? (entriesRaw as unknown[]).slice() : []).concat([
				{
					type: "custom_message",
					customType: "written-call-correction",
					content: body,
					display: false,
					details: { asked: asked, form: form, turn: turnIndex },
				},
			]),
			continue: true,
		};
	}
	const onTurnEnd = async function onTurnEnd(event: any): Promise<Record<string, unknown> | undefined> {
		// Row 1.2's live defect: the mode is asked when the event arrives, not when the extension is loaded.
		// Gating registration on the activation-time read measured wrong on 2026-11-18 - three probes of this
		// project's own pi process printed the mode notice (which asks at run start) and never a correction.
		if (deps.sessionMode() !== "only") return undefined;
		if (!event) return undefined;
		// A turn that ran a call has nothing to correct: the model asked, and the harness heard it.
		if (Array.isArray(event.toolResults) && event.toolResults.length > 0) return undefined;
		const out = await decide(assistantTextOf(event.message), Number(event.turnIndex ?? -1), event.entries, String(event.outcome ?? "completed"), "turn");
		if (out) carried = null;
		return out;
	};
	const onBeforeSettle = async function onBeforeSettle(event: any): Promise<Record<string, unknown> | undefined> {
		if (deps.sessionMode() !== "only") return undefined;
		if (!carried) return undefined;
		const out = await decide(carried.text, carried.turnIndex, event && event.entries, String((event && event.outcome) || "completed"), "settle");
		carried = null;
		return out;
	};
	return {
		onTurnEnd,
		onBeforeSettle,
		onMessageEnd,
		// The bound belongs to one run, not to the session: pi starts a run for each prompt of the reader, and the
		// three written calls measured 2026-11-18 stood in three runs of one process, so a session-long counter would
		// let the first run spend what the next one is owed. The carried message belongs to a run too.
		reset: (): void => {
			bound.asked = 0;
			bound.names = [];
			carried = null;
		},
	};
}

export function codemodeModeNotice(deps: Deps, work: WorkState) {
	return async function onRunStart(): Promise<Record<string, unknown> | undefined> {
		if (deps.sessionMode() !== "only") return undefined;
		// The withdrawal first: the counts the notice carries are then the counts of the session as it now stands.
		const withdrawn = withdrawModelSideFindingCall(deps);
		if (work.modeNoticed) return undefined;
		const reading = surfaceReading(deps);
		if (!reading) return undefined;
		work.modeNoticed = true;
		deps.log(`codemode-mode-notice: a ${SCRIPT_ONLY_MODE} session was handed its mode with ${reading.ours.length} tool names and the counts ${reading.ours.length}/${reading.shown.length}/${reading.hidden.length}, plus ${reading.foreign.length} registered by other extensions: ${(reading.foreign || []).map((t) => t.name).join(", ") || "none"}`);
		return {
			message: {
				customType: "codemode-mode-notice",
				content: modeNoticeText(reading, withdrawn),
				display: false,
				details: { mode: "only", registered: reading.ours.length, declared: reading.shown.length, hidden: reading.hidden.length, finding_call_withdrawn: withdrawn },
			},
		};
	};
}

// Row 1.1 of the-machine-rules-come-from-the-extension: the standing machine rules are composed here instead of read
// from a file some installer copied into the machine beforehand. The section name becomes the tag pi renders
// (<machine_rules> ... </machine_rules>), so it must match /^[a-z][a-z0-9_-]*$/ and cannot be "preamble"
// (dist/core/system-prompt.js line 7). The empty composition below is the state row 1.1's Verify line asks to measure
// first: a test that prints "standing text: 0 characters" says the composition was not skipped by accident.
export const MACHINE_RULES_SECTION = "machine_rules";
// Row 1.1 of the-machine-rules-come-from-the-extension: the standing machine rules are composed here rather than
// copied into the machine by an installer. The blocks below are the six numbered rules; the two paragraphs rule 1 used
// to carry about this machine's tool surface are gone (row 1.2), because the run-start message above reports the mode,
// the hidden door names and the counts of this very process, live and current by construction. What stays is policy:
// the way to a door the session was not shown is named, and asking it comes before a shell. pi renders a custom section as <machine_rules> newline content newline </machine_rules>,
// diffs the sections a model already has against the desired ones, and patches only the part that changed
// (dist/core/system-prompt.js lines 106-136); a section name must match the pattern in that file's line 7 and cannot
// be "preamble". tools/agent-extensions/tool-surface-budget.test.mjs measures what this text costs every request of
// every project on this machine, and prints the number against its bound.
const MACHINE_RULES_BLOCKS: string[] = [
	"1. **Work that changes what the application does goes through the OpenSpec workflow.** Behaviour the reader can feel is written down there before it is built: the proposal, the spec delta, the work, the archive. A comment or a note is not that. A task row is created with the context found while exploring it. The tool that adds a row carries the files it touches and the notes about it. It refuses a row that carries neither, because context written later is written from memory. The artifacts of a change go through that same tool, in the sections its instructions answer names for the kind. They do not go through the session's file tools.\n\nA session of this machine calls tools only through a codemode script. Every tool this repository registers in it stays deferred: the session is not shown it. Three readings answer from inside the script and declare nothing to the model. searchTools ranks what a script can call, describeTool answers the arguments of one, and ALL_TOOLS lists them. A ready-made tool comes before the shell: before bash, a session asks searchTools, describeTool or ALL_TOOLS what exists already. Absence from the tools a session is shown is not absence of the tool.",
	"2. **Documentation and code are written in English.**",
	"3. **After a change is archived, offer the reader a session analysis.** An open change is unfinished business. The reader's word of 2026-11-16 is that analyses come after the archive, when the whole change is visible end to end. While a change is open, a run that stops owes him the work record and an honest report of what waits on whose hand. That report is not an analysis. From the analysis, offer the tool or the skill that would speed his work: a wrapper over repeated shell calls, or one call that replaces several. Say for each what it improves and how that will be checked. It also takes stock of what the session used: the tools, skills and rules it reached for. For each it says whether that is kept, reworked, narrowed, widened or retired, and what would change in it. New things alone are not an analysis; reworking what exists is usually the finding worth having (the reader's word, 2026-11-17). What it names is the shape of the friction, not one project's name for it. The act that repeats in any similar project goes in; what only this machine has stays out. A tool triggered by a proper noun of one repository is a script, not a tool: its arguments are what let it travel. An analysis that cannot name such an argument has found a habit to drop, not a tool to build. Measured 2026-11-16: one debugging analysis first described a reader of this project's own log lines. Rewritten with the unit, the pattern and the window as arguments, that reading answered any unit on any machine and found four bugs. A tool this repository adds goes into its workbench extension, where an existing description may be rewritten too. The skill review-agent-tools carries the checklist. A measurement a claim rests on goes where the next review can re-run it. A check over the repository's work files must outlive that work: it reads a change with all rows closed as finished work, and it fails naming the directory when such a file is missing, so a moved or misnamed one cannot pass for finished work. Measured 2026-11-18, the day a change closed its last row (6 of 6): the live check printed «OPEN ROWS READ 0 across 2 open change(s)» and died, because it asked only for open rows and the change had none left.",
	"4. **A research step goes beyond the checkout.** Inside an OpenSpec change or on a plain request of the reader, search the internet. A fact the repository does not hold is one search away; a guess about it costs more. An empty search answer says nothing about the internet. The evidence for a search claim names the engine swept and the status or error it returned. Measured 2026-11-17: the two engines this machine's search tool sweeps by default both returned nothing. One gave a 202 challenge page, the other a page its parser read as empty. A third engine the tool ships but does not enable answered five results in under a second.",
	"5. **A test goes red before the code that turns it green.** Write the test that names the behaviour the row asks for, run it, and read it fail for the reason the row's Verify line expects. Only then write the implementation. A test written after the code agrees with whatever the code does. It cannot say what it would have caught, and the row it closes stands unguarded. A measurement that is not a test - a count, a log line, a document - says so in its Verify line. Its evidence quotes the number it measured. The evidence under a closed row names the failure the test printed first, in the words it printed it. When the code the test targets is already in the tree, that failure is not quoted from memory. Take the run again against the commit the change starts from (a worktree is enough). The evidence names that commit, the file run, and what the reproduction printed. Measured 2026-11-17: a row was about to close on a red remembered from an earlier run. The reproduction printed something else: `1 failed | 17 passed (18)`, against the crash `deps.surfaceRecords is not a function` the remembered words described. Measured 2026-11-15: the first three rows of agent-works-until-the-change-closes were written code-then-test, and their notes name no failing run.",
	"6. **A script handed to a tool is passed as written, so the quoting inside it belongs to the writer.** JavaScript given to `codemode` is source, not a string. A template literal ends at the first backtick, and a here-document ends at the first line matching its name. Text meant for another program - a commit message, a quoted sentence, a file's contents - is a separate value, never text folded into one. Measured 2026-11-14: a batch of six edits died on one backtick in a commit message. Measured again 2026-11-16: three calls were refused the same way, two on a string carrying quoted evidence, one on two edits aimed at one span. The same rule holds a measurement that changes code. Read the text it means to replace from the file it is about to change. When that text is absent, the measurement refuses and says what it looked for. Measured that day: six runs of a mutation check whose anchor had been written from memory, run against a file rewritten in the meantime. Each printed a conclusion, and none measured anything. The same folding leaves a mark in a file. An escape a template literal needs around a dollar sign, left in a plain string, stands where a measured value should. Measured 2026-11-18: three closed rows of one change carried such a marker where a measured value should have stood, and were mended by hand afterwards. The writing tools now refuse a text that still carries the shape, naming the marker and the line and character it stands at. They write nothing until the call sends the value the marker stood for. A shape meant as documentation of the guard is quoted inside backticks or a fenced block. The guard reads that quoting as the shape itself, not as a leak of it."
];

export function standingMachineRules(): string { return MACHINE_RULES_BLOCKS.join("\n\n"); }

// One phrase that only the standing rules carry, used to notice that a run was already handed them as a context file.
const RULE_HEADS_FOR_DUPLICATE_CHECK = "Documentation and code are written in English";

// Written on every run, not once per process: pi answers a changed section with a patch for that section alone, so
// re-stating it is what lets a corrected rule reach a session already running instead of only the next one.
export function machineRulesSection(deps: Deps) {
	return async function onRunStart(event: any, _ctx: any): Promise<void> {
		const options = event && event.systemPromptOptions;
		const sections = options && options.sections;
		if (!sections) {
			deps.log("machine-rules-section: the run hands no mutable systemPromptOptions.sections, so the standing rules are not sent to this run");
			return;
		}
		// The transition, until the row that withdraws the installed copy lands: a machine that still reads these rules
		// as a context file (the installer wrote it at the agent directory) is sent the same text once, not twice -
		// measured 2026-11-18, the standing composition is 8968 characters and the installed file carries 13742, so
		// paying both is 8968 characters on every request of every project. The guard reads the content of the context
		// files the run was handed (dist/core/system-prompt.js renderProjectContext, entries of { path, content }),
		// so it also stands when a reader keeps rules of his own at that path.
		const carried = (options.contextFiles || []).find((f: any) => String((f && f.content) || "").includes(RULE_HEADS_FOR_DUPLICATE_CHECK));
		if (carried) {
			deps.log("machine-rules-section: this run already reads the standing rules as a context file at " + String(carried.path || "(unnamed)") + ", so no section is added on top of it");
			return;
		}
		const section = standingMachineRules();
		sections[MACHINE_RULES_SECTION] = section;
		// Row 2.2 of the-machine-rules-come-from-the-extension: this is the only trace, per process, that the standing text
		// was sent. pibot pipes pi's stderr into the journal (internal/agent/pi/stderr_journal_test.go), so a later
		// review asks the journal for this line and the character count instead of trying to read a prompt.
		deps.log("machine-rules-section: added " + section.length + " characters of standing rules as the \"" + MACHINE_RULES_SECTION + "\" part of this run's prompt");
	};
}

// The longest directory path shared by every recorded source. For a one-line record that is the directory of that
// one source, and the answer says so by naming the path it checked: the point is not a tidy repository root, it is
// a path the reader can cd into, or an honest statement that it is not there.
function commonSourceDir(deps: Deps, paths: string[]): string | null {
	if (!paths.length) return null;
	const parts = paths.map((p) => p.split("/"));
	let shared = parts[0].slice(0, -1);
	for (const p of parts) {
		let i = 0;
		while (i < shared.length && i < p.length - 1 && shared[i] === p[i]) i++;
		shared = shared.slice(0, i);
	}
	const joined = shared.join("/") || "/";
	// The common directory of the recorded sources is the deepest path the records prove. Where that directory sits
	// inside a git checkout, the checkout itself is the tree a fix belongs to, so it is named as well - but only when
	// a `.git` directory is actually seen above it: the alternative is a root guessed from the shape of the path.
	let root = joined;
	for (let hop = 0; hop < 5; hop++) {
		const parent = root.replace(/\/[^/]*\/?$/, "") || "/";
		if (parent === root || parent === "/") break;
		if (!deps.existsDir(join(parent, ".git"))) break;
		root = parent;
	}
	return root === joined ? joined : `${root} (the recorded sources share ${joined})`;
}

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
function stateRunEnding(pi: PiHost, deps: Deps, messages: any[]) {
	if (typeof pi.appendEntry !== "function") {
		deps.log(RUN_ENDING_LOG + " not written: this harness gives the extension no appendEntry, so nothing states this run's ending in the agent's own record, and a bridge that later finds this process gone has only the fact of the exit to decide from");
		return;
	}
	let statement: RunEndingStatement;
	try {
		statement = runEndingStatement(deps, messages);
	}
	catch (e: unknown) {
		deps.log(RUN_ENDING_LOG + " not written: measuring this run's ending failed - " + (e instanceof Error ? e.message : String(e)) + ", and no statement was made about it");
		return;
	}
	try {
		pi.appendEntry(RUN_ENDING_ENTRY_TYPE, statement);
	}
	catch (e: unknown) {
		deps.log(RUN_ENDING_LOG + " not written: the entry could not be appended to the agent's record - " + (e instanceof Error ? e.message : String(e)));
		return;
	}
	deps.log(RUN_ENDING_LOG + " stated: kind=" + statement.kind + " answer=" + statement.wroteAnswer + " runes=" + statement.answerRunes + " stop=" + statement.stopReason + " restartAsked=" + statement.restartAsked + " - written into the agent's own record as a " + RUN_ENDING_ENTRY_TYPE + " entry, where a later process can read it");
}

export type PiHost = {
	registerTool: (tool: unknown) => void;
	on?: (name: string, handler: (event: any, ctx?: any) => Promise<unknown> | unknown) => void;
	appendEntry?: (customType: string, data?: unknown) => void;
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
		// The block stops the whole shell line, not only the covered verb. Measured 2026-11-18 at call 3167 of
		// this session: an `openspec validate ... && git commit -q -F /tmp/msg.txt` line was refused, the commit
		// went with it without a word, and the next command's log is what showed the commit missing. A `cd` at the
		// head of a line changes nothing outside the line, so naming it would bury the commands really lost.
		const lost = command
			.split(/[;&|]{1,2}/)
			.map((piece: string) => piece.trim())
			.filter((piece: string) => piece.length > 0 && !core.shellLeak(piece) && !/^cd(\s|$)/.test(piece));
		deps.log("openspec-pointer: a shell run of openspec " + leak.verb + " was blocked; the call that asks the same question is " + leak.callText + (lost.length ? "; " + lost.length + " chained command(s) in the same line did not run either" : ""));
		return {
			block: true,
			reason:
				"openspec " + leak.verb + " is a question the openspec tools answer, so the whole line did not run. Make this call instead: " + leak.callText + "." +
				(lost.length
					? " With it, " + lost.length + " command" + (lost.length === 1 ? "" : "s") + " chained to the covered verb did not run either: " + lost.map((piece: string) => "\u00ab" + piece.slice(0, 80) + "\u00bb").join(", ") + ". Send those as their own call, once the OpenSpec question is asked through the tool."
					: "") +
				" The shell stays available when it is really wanted: send the same command again and it runs, with a line in the journal.",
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
/** The marker guard, standing with the shell pointer and the row-tick guard: a writing door whose text still
 *  carries the escape a template literal leaves behind is answered before the door runs, and each such event
 *  leaves one journal line. The shape list and the wording of the refusal live with the other writing rules, in
 *  openspec-core.js, so the guard, the door and the tests read one table and cannot name different arguments.
 *  One deliberate difference from the two guards beside it: an identical repeat is answered the same way rather
 *  than let through. For a shell line a repeat means the agent insists on a question the tool could answer; for a
 *  write the repeat would write the leak, which is the thing being refused. A false refusal is answered by
 *  changing the text - the shape quoted inside backticks is documentation of it, and the archived session
 *  analysis writes it that way - so the guard still costs one call and cannot wedge a run.
 *
 *  A shell line is not read here on purpose: splitting one line into its commands is what the archived change's
 *  row on chained shell lines showed to be unreliable, and a shape inside a commit message wants a different fix
 *  (the message is not a file this machine writes).
 */
export function markerGuard(deps: Deps) {
	return async function onWriteCall(event: any): Promise<unknown> {
		const name = String((event && event.toolName) || "");
		if (name !== "openspec_write" && name !== "openspec_row_close") return undefined;
		// The host hands a tool call's arguments in `input`; `args` is what the wiring fixtures of this repository
		// send. Reading either keeps the guard from silently doing nothing when one of the two shapes changes.
		const input = (event && (event.input || event.args)) || {};
		const hit = core.markerInParams(name, input);
		if (!hit) return undefined;
		deps.log(
			"openspec-marker: " + name + " refused before the file; " + hit.piece + " carries " + hit.where.shape +
			" at line " + hit.where.line + ", character " + hit.where.character + " of the text (" + hit.where.sighted + ")"
		);
		return { block: true, reason: hit.text };
	};
}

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

// The artifact half of the writing door: the four artifacts of one change, each at the path the project's layout
// names, from content the call carries. It reads what the rules need before asking the pure writer - the
// capabilities the project holds (the directory names under openspec/specs/) and this change's checklist, whose
// counts come back with the answer - and it writes only after the guard on the path has passed. A refusal writes
// no byte: every return before the writeFile line leaves the disk as it was.
function writeArtifactAnswer(deps: Deps, root: string, change: string, params: Record<string, unknown>) {
	const caps = deps.listDir(join(root, "openspec", "specs")).filter((n: string) => deps.existsDir(join(root, "openspec", "specs", n)));
	let tasksText = "";
	try { tasksText = deps.readFile(tasksPath(deps, root, change)); } catch { tasksText = ""; }
	// SAFETY: the pure writer answers with a refusal shape or with this whole shape, never a mix; the cast states
	// which of the two the lines below read. TypeScript cannot see the either/or the module keeps.
	const res = core.renderArtifactWrite(
		{ kind: params.kind, capability: params.capability, content: params.content },
		{ capabilities: caps, tasksText: tasksText },
	) as unknown as { error?: string; file?: string; text?: string; kind?: string; counts?: { open: number; done: number; total: number } };
	if (res.error) return textResult("openspec_write: " + res.error, { refused: true, created: false });
	const rel = join("changes", change, String(res.file)).split("\\").join("/");
	if (!core.isArtifactPath(rel)) {
		return textResult("openspec_write: refusing to write " + rel + ": the writing door writes only a change's proposal.md, design.md, tasks.md and specs/<capability>/spec.md - never a path outside one change directory.", { refused: true, created: false });
	}
	const file = join(root, "openspec", "changes", change, String(res.file));
	const chars = String(res.text);
	deps.mkdir(dirname(file));
	deps.writeFile(file, chars);
	// The number named here is the length of the text the call carried, in characters. It is not the size of the
	// file on disk: this project's prose holds em-dashes, and a UTF-8 file with them is larger in bytes than the
	// string it was written from (measured 2026-11-17: the answer said 7,061 for a file wc counts at 7,067).
	deps.log("openspec-write: wrote " + rel + " (" + chars.length + " characters) of " + change);
	// For a rewritten checklist the counts the answer carries are the counts of the file the call just wrote -
	// "after the write" is not "before it" (the row-creation requirement says so in as many words).
	const counts = (res.kind === "tasks" ? core.countRows(chars) : res.counts) as { open: number; done: number; total: number };
	return textResult(
		"openspec_write: wrote " + rel + " (" + chars.length + " characters), kind " + res.kind + ".\n" + countsLine(change, counts) +
		(tasksText === "" && res.kind !== "tasks"
			? " - this change holds no tasks.md yet: write it with { action: \"artifact\", kind: \"tasks\", ... }, then its rows with { action: \"row\" }, each carrying its files or its notes."
			: ""),
		{ file: file, rel: rel, kind: res.kind, counts: counts, created: true, refused: false });
}

// The row half of the writing door: one act for both halves, the checklist gaining the row and the record beside it
// gaining the context that row was created with, under the number the checklist actually gave the row. A refusal in
// either half wrote nothing at all, which is what this door exists to make impossible.
function writeRowAnswer(deps: Deps, root: string, change: string, params: Record<string, unknown>, work: WorkState) {
	const file = tasksPath(deps, root, change);
	let tasksText = "";
	try {
		tasksText = deps.readFile(file);
	} catch {
		return textResult(
			"openspec_write: no tasks.md for " + change + " at " + file + ": a row joins a checklist. Write the checklist first with this door: openspec_write { action: \"artifact\", change: " + JSON.stringify(change) + ", kind: \"tasks\", content: \"# Tasks\\n\\n## 1. ...\\n\" }",
			{ refused: true, created: false });
	}
	const recordFile = recordPath(deps, root, change);
	// SAFETY: composeRowWrites answers with a refusal shape or with this whole shape, never a mix; the cast states
	// which of the two the lines below read. TypeScript cannot see the either/or the pure module keeps.
	const res = core.composeRowWrites(tasksText, readRecord(deps, recordFile), {
		group: params.group, title: params.title, verify: params.verify, files: params.files, notes: params.notes,
	}) as unknown as { error?: string; verify?: string; tasksText?: string; workText?: string; rowId?: string; title?: string; counts?: { open: number; done: number; total: number }; context?: { files: string[]; notes: string[] } };
	if (res.error) return textResult("openspec_write: " + res.error, { refused: true, created: false, verify: res.verify || "" });
	deps.writeFile(file, String(res.tasksText));
	deps.mkdir(dirname(recordFile));
	deps.writeFile(recordFile, String(res.workText));
	const attached = res.context || { files: [], notes: [] };
	deps.log("openspec-write: added row " + res.rowId + " of " + change + " with " + attached.files.length + " file(s) and " + attached.notes.length + " note(s)");
	// The row just written is the row the work door offers next, and the change is now the one this session holds.
	work.heldChange = change;
	const counts = res.counts as { open: number; done: number; total: number };
	return textResult(
		"openspec_write: wrote row " + res.rowId + " of " + change + " (" + res.title + ") with " + attached.files.length +
		" file(s) and " + attached.notes.length + " note(s) attached in " + core.WORK_FILE + ".\n" + countsLine(change, counts) +
		"\nAsk the work door for it: openspec_work { action: \"next\", change: " + JSON.stringify(change) + " }.",
		{ rowId: res.rowId, counts: counts, files: attached.files, notes: attached.notes, file: file, record: recordFile, created: true, refused: false });
}

// What the writing door answers about the checklist it just changed: the same counts the project door answers for
// that change, in the words the work door uses.
function countsLine(change: string, c: { open: number; done: number; total: number }) {
	return "the checklist of " + change + " after this write: " + c.done + "/" + c.total + " closed, " + c.open + " open of " + c.total;
}

export default function activate(pi: PiHost, injected?: Partial<Deps>) {
	const deps = makeDeps(injected);
	const host = makeHostRestartState();
	// One session's memory of which change it is working on: the work door writes it, the loop at the settle
	// boundary reads it, and the two cannot disagree about which change a run concerns.
	const work = makeWorkState();
	// Rows 3.1 to 3.3 of the-rules-name-the-way-to-a-tool-not-the-tools: three readings of the harness this process
	// runs under, wired before the doors are built because two of them decide what gets built. The mode is pi's own
	// setting, the surface is the two tool lists pi answers, and the declared set is something an extension is allowed
	// to change (docs/extensions.md, pi.getActiveTools() / pi.getAllTools() / pi.setActiveTools()). A host that answers
	// nothing keeps the surface this repository registers today, which is what the wiring tests whose fake host carries
	// only registerTool depend on.
	deps.sessionMode = () => {
		try {
	// SAFETY: pi's host interface does not declare getSettings yet (docs/extensions.md names it, and
		// pi's own codemode extension calls it); the call site checks that it is a function before calling it,
		// so the cast only describes what that check enforces.
		const host = pi as unknown as { getSettings?: () => { codemode?: { mode?: string } } | undefined };
			return typeof host.getSettings === "function" ? String(host.getSettings()?.codemode?.mode ?? "") : "";
		} catch {
			return "";
		}
	};
	deps.setDeclaredTools = (names: string[]) => {
// SAFETY: same host interface, same runtime check - pi documents setActiveTools as an extension
		// call and older hosts answer without it, which deps.setDeclaredTools reports as false.
		const host = pi as unknown as { setActiveTools?: (names: string[]) => void };
		if (typeof host.setActiveTools !== "function") return false;
		host.setActiveTools(names);
		return true;
	};
	// Decision 1: the exposure rule follows the mode the harness reports, not a name this repository keeps to itself.
	// On this machine codemode.mode is "only", the mode every door here is registered deferred under.
	for (const tool of buildTools(deps, host, work, modeFromHarness(deps.sessionMode()))) pi.registerTool(tool);
	// Row 3.2: what this process was actually shown. A session resumed under its own transcript restores the tool
	// loadout recorded there - measured 2026-11-18 in the process restarted for row 2.2, where all ten doors were
	// still declared and `tool_search` answered "No matching tools found." to four queries including the exact tool
	// name, because searchAndLoad (dist/extensions/tool-search/tool.js) keeps only candidates that are searchable and
	// not already active. These two lists are the only honest way to answer "did the deferral reach this session?".
	deps.sessionToolInventory = () => {
		try {
			// SAFETY: pi's host interface does not declare these two methods yet; the call site checks at runtime
			// that each one is a function before calling it, so the cast only describes what that check enforces.
			const tools = pi as unknown as { getAllTools?: () => unknown[]; getActiveTools?: () => unknown[] };
			const all = typeof tools.getAllTools === "function" ? tools.getAllTools() : null;
			const active = typeof tools.getActiveTools === "function" ? tools.getActiveTools() : null;
			if (!all || !active) return null;
			return {
				registered: (all as any[]).map((t: any) => ({ name: String(t.name), exposure: String(t.exposure ?? ""), source: String((t.sourceInfo && t.sourceInfo.path) || "") })),
				declared: (active as any[]).map(String),
			};
		} catch {
			return null;
		}
	};
	if (typeof pi.on === "function") {
		// One subscription, three questions asked of every tool call: is this the CLI in a shell, is this a row
		// ticked without its evidence, and does a writing door carry a substitution marker in its text. The guards
		// stand in one list, each with its own memory, and the first one that answers wins - so adding a guard is
		// adding it to the list, not rewriting the subscription.
		const guards = [shellPointer(deps), rowTickGuard(deps), markerGuard(deps), sourceSearchGuard(deps)];
		pi.on("tool_call", async (event: any) => {
			// Row 6.1 keeps one memory of its own: whether the run that just finished asked the OpenSpec doors
			// anything. A run that did already holds the state of the work, so the next one is not handed it again.
			if (event && typeof event.toolName === "string" && event.toolName.startsWith("openspec_")) work.sawDoorCall = true;
			for (const guard of guards) {
				const answer = await guard(event);
				if (answer !== undefined) return answer;
			}
			return undefined;
		});
		// A session's first run in a project holding an open change is handed the state of that work, unasked, so
		// a fresh context window does not spend its first turns rediscovering what the checklist already says.
		// Rows 3.1 and 3.3: the mode reports itself at the start of a run, once per process, and pi's model-side finding
		// call is taken out of the declared set of every run of such a session. Registered as its own subscription
		// because one run-start handler injects one message, and pi keeps the message of each (agent-session.js,
		// _prepareRun: every handler's message is pushed into the starting messages).
		const modeNotice = codemodeModeNotice(deps, work);
		pi.on("before_agent_start", async () => modeNotice());
		// Row 3.1: the declared set is read and, when the process reports the code-pattern tools, widened - before
		// the model is asked anything in the run. No message is handed with it: the widened set is the whole statement.
		pi.on("before_agent_start", async () => { declareCodePatternTools(deps); });
		// Row 4.1 of enforced-drafts-and-mechanical-tool-choice: one entry per compaction, naming the recall door and the
		// arguments that make it travel. Its own subscription, because a compaction is an event of its own and a failed
		// entry write must not reach into the run-start handlers.
		pi.on("session_compact", async (event: any, ctx?: any) => { stateCompactionRecallPointer(pi, deps, event, ctx); });
		// Rows 1.1-1.4 of unexecuted-calls-are-carried-back-in-the-run: the boundary where pi still decides
		// whether a run continues. These subscriptions are made for every host, and each handler asks the harness its
		// mode when the event arrives. Gating the registration itself on the activation-time mode read was measured
		// wrong live on 2026-11-18: three probes of this project's own pi process printed the mode notice (which asks
		// at run start) every time and printed no correction once, because at activation the host answered nothing for
		// codemode.mode - and a correction that exists only when the harness happened to be ready early is no
		// correction (the fixture in written-call-pi-runner.test.mjs drives that host shape).
		const declaredNames = (): string[] => {
			// SAFETY: pi documents getActiveTools() as the tools a session is declared (docs/extensions.md,
			// "pi.getActiveTools() / pi.getAllTools() / pi.setActiveTools()"), and this harness hands extensions no type
			// for the host object; the code below re-reads the entry shape before trusting it, and a host that answers
			// nothing yields an empty list, which only means every name is treated as undeclared.
			const host = pi as unknown as { getActiveTools?: () => unknown[] };
			if (typeof host.getActiveTools !== "function") return [];
			return host
				.getActiveTools()
				.map((entry: any) => (typeof entry === "string" ? entry : entry && typeof entry.name === "string" ? entry.name : ""))
				.filter((name: string) => name !== "");
		};
		const correctWrittenCall = writtenCallCorrection(deps, declaredNames);
		pi.on("agent_start", async () => correctWrittenCall.reset());
		pi.on("message_end", async (event: any) => correctWrittenCall.onMessageEnd(event));
		pi.on("turn_end", async (event: any) => correctWrittenCall.onTurnEnd(event));
		pi.on("agent_before_settle", async (event: any) => correctWrittenCall.onBeforeSettle(event));
		// Row 1.1: the standing machine rules ride the run's prompt as one named section. Its own subscription, because
		// it mutates systemPromptOptions.sections in place instead of injecting a message (docs/extensions.md,
		// before_agent_start: collections are mutable, and later handlers see the change).
		const rulesSection = machineRulesSection(deps);
		pi.on("before_agent_start", async (event: any, ctx: any) => { await rulesSection(event, ctx); });
		const brief = workBriefing(deps, work);
		pi.on("before_agent_start", async (event: any, ctx: any) => {
			// Row 3.1 of work-resumes-on-the-readers-word: a run begun by the human side of this conversation lifts a
			// rest the agent declared on his own judgement. pi runs this hook only from _prepareRun, the one place a
			// prompt begins a run (dist/core/agent-session.js:1552), and a continuation the loop asked for does not go
			// through it - measured 2026-11-17 at 10:06:50, where the pushed turn wrote no briefing and no reminder -
			// so a turn the loop asked for cannot be mistaken for his word.
			const promptText = event && event.messageType === "user" && typeof event.prompt === "string" ? String(event.prompt).trim() : "";
			// A prompt the harness wrote is not his word, and a rest the agent set on its own judgement stands through
			// it: the tag names whose hand opened the run.
			const words = promptText.startsWith(HARNESS_PROMPT_TAG) ? "" : promptText;
			// A run begins: whatever the last one declared about its own end stops being true of this one.
			work.declaredRest = false;
			// Row 4.3: a run that did not come from the reader leaves a rest standing, and that is the answer - but it
			// is the answer the journal has to give, because the same silence hides the five checks that can stop a
			// clearing over a message that did come from him.
			let cleared: { change: string; state: string; reason: string; set_by: string; left_row: string } | null = null;
			if (words === "") {
				restStanding(deps, work, {
					project: (ctx && ctx.cwd) || "",
					why: "this run is not a reader message (messageType \"" + String((event && event.messageType) || "none") + "\", promptChars="
						+ (typeof (event && event.prompt) === "string" ? String(event.prompt).length : 0) + ")"
						+ (promptText.startsWith(HARNESS_PROMPT_TAG)
							? " - the prompt begins with the harness tag \"" + HARNESS_PROMPT_TAG
							+ "\", which is how this bridge names the prompts it writes itself, so the clearing answers to the reader's words and not to this one"
							: ""),
				});
			}
			else {
				cleared = clearAgentRest(deps, work, { project: (ctx && ctx.cwd) || "", session: sessionName(deps, ctx) });
			}
			const handed = brief({ project: (ctx && ctx.cwd) || "", cleared: cleared });
			return handed ? { message: handed } : undefined;
		});
		// The loop that keeps a run at its change: pi's final actionable boundary, where a handler may append
		// entries and ask for one further turn. pi's docs warn that an unconditional `continue: true` "can create
		// an endless loop", and they are right - so the decision belongs to the state of the work and its record,
		// and every hand names the one call that ends the pushing. An aborted run never reaches this boundary:
		// pi goes from agent_end to agent_settled, skipping it (docs, the lifecycle diagram).
		// Row 5.4 of work-resumes-on-the-readers-word: the boundary a run ends on is named, not assumed. pi's
		// lifecycle draws agent_end, then the actionable agent_before_settle, then agent_settled, and its docs say an
		// aborted run goes from agent_end straight to agent_settled, skipping the middle one. Which of the three
		// reaches this extension for a run the bridge drove is a line to read rather than a claim to reason out, so
		// each settle event writes one arrival line at the entry of its handler, before its guards: a reading of one
		// pid's window then says which arrived, and a missing line means the event never came. Without these lines a
		// quiet run and an undelivered boundary look identical in the journal, which is how this question stayed open
		// for three hours of a session holding an active goal.
		pi.on("agent_end", async (event: any) => {
			deps.log("openspec-settle: agent_end reached");
			// Row 1.1 of run-ending-policy-belongs-to-the-extension: the run says what it reached, into the
			// record the agent keeps. pi hands this boundary the run's own messages (docs/extensions.md:
			// event.messages are the messages of that low-level run), so the measurement is made while the
			// words are still here, and the entry that carries it outlives the process that writes it.
			stateRunEnding(pi, deps, (event && event.messages) || []);
		});
		const push = boundaryContinue(deps, work);
		pi.on("agent_before_settle", async (event: any, ctx: any) => {
			deps.log("openspec-settle: agent_before_settle reached");
			// Row 5.3 of work-resumes-on-the-readers-word: this handler used to end itself on pi's flag before it
			// read the state of the work. Measured 2026-11-17 at 09:43:52 (pid 2112596, one bridge-driven turn): the
			// arrival lines for agent_end, agent_before_settle and agent_settled all came in the same second, so the
			// boundary is delivered; and pi computes canContinue from the context before the boundary's drafts, then
			// re-checks it after they are committed. The entry this loop appends is a custom_message, which is what
			// makes the context runnable - so pi's first flag is a fact to carry in the line, and the decision belongs
			// to the work and its record. A real refusal from pi is still reported by pi itself, in its own words.
			const got = await push({
				project: (ctx && ctx.cwd) || "",
				change: work.heldChange,
				messages: (event && event.context && event.context.contextMessages) || [],
				piClosesOption: !!(event && event.context && event.context.canContinue === false),
			});
			if (got.kind !== "continue" || !got.entry) return undefined;
			// The decider writes the one line this decision deserves; the handler adds nothing, so a quiet run
			// leaves one line and a pushing run leaves one line naming the row it handed.
			return { entries: [...((event && event.entries) || []), got.entry], continue: true };
		});
		// The other half of restart_own_host (D3): the ask arms in the tool, the request is made here, once, at
		// pi's final boundary - after the answer this run wrote has been delivered.
		const settled = hostSettledGuard(deps, host);
		pi.on("agent_settled", async (event: any, ctx: any) => {
			// The arrival line is written here too: agent_end reached, agent_before_settle not reached and
			// agent_settled reached is the shape of a run pi ended as aborted, and it is only readable if all three
			// events speak when they come.
			deps.log("openspec-settle: agent_settled reached");
			// Row 7.3 of work-resumes-on-the-readers-word: this is where a run is known to have ended without the
			// session naming a stop, so it is where the mark belongs. The restart ask below is untouched by it.
			markUnannouncedEnd(deps, work, { project: (ctx && ctx.cwd) || "", aborted: !!(event && event.aborted) });
			return settled(event, ctx);
		});
	}
}

// Row 3.2 of enforced-drafts-and-mechanical-tool-choice: a text search aimed at source files. The cost is counted by
// this repository's own session scanner (125 searches aimed at source files in one session, against 3 calls of the
// semantic tools) and by the work table above (grep stood in 246 script runs and sed in 149 over one transcript, while
// the code-pattern names were called twice between them). The suffixes below are the set the scanner counts with
// (tools/agent-measure/session-scan.mjs, its source-glob default); they stand a second time here because an installed
// extension carries no module from that directory, and the wiring test reads both files to tie them.
export const SOURCE_SUFFIXES = ["go", "ts", "tsx", "mjs", "js", "py"];
const TEXT_SEARCH_VERBS = ["grep", "egrep", "fgrep", "rg", "ag", "ack"];

// Words of a shell piece, quoted runs kept whole. Not a shell parser: it answers one question, which token names a
// file or a glob.
function shellTokensOf(piece: string): string[] {
	const out: string[] = [];
	const re = /"([^"]*)"|'([^']*)'|(\S+)/g;
	let token = re.exec(piece);
	while (token !== null) {
		const value = token[1] !== undefined ? token[1] : token[2] !== undefined ? token[2] : token[3];
		if (value) out.push(value);
		token = re.exec(piece);
	}
	return out;
}

// The suffix of a word, and only when the word names a file and the suffix is of a source kind. A directory, a log,
// a configuration file and a session transcript answer the empty string, which is what keeps the reading of them
// running: a .go file is source, settings.json and run.jsonl are not.
function sourceSuffixOf(word: string): string {
	const base = word.slice(word.lastIndexOf("/") + 1).replace(/"/g, "");
	const dot = base.lastIndexOf(".");
	if (dot <= 0) return "";
	const suffix = base.slice(dot + 1).toLowerCase();
	return SOURCE_SUFFIXES.indexOf(suffix) >= 0 ? suffix : "";
}

// One refusal per command, then the same command runs: the pointer with a memory the OpenSpec shell leak already uses.
// A guard that reads paths can be wrong about a path, and a refusal that cannot be answered is worse than a pointer
// that can be. A search over a whole tree is left to run: no path rule tells a source tree from a tree of records.
function sourceSearchGuard(deps: Deps) {
	const refused = new Map<string, boolean>();
	return async function onToolCall(event: any): Promise<unknown> {
		if (!event || event.toolName !== "bash") return undefined;
		const command = event.input && typeof event.input.command === "string" ? event.input.command : "";
		if (!command.trim()) return undefined;
		let hit: { verb: string; pattern: string; target: string; suffix: string } | null = null;
		for (const piece of command.split(/[;&|]{1,2}/)) {
			const tokens = shellTokensOf(piece.trim());
			const verbIndex = tokens.findIndex((token) => TEXT_SEARCH_VERBS.indexOf(String(token).split("/").pop() ?? "") >= 0);
			if (verbIndex < 0) continue;
			const verb = String(tokens[verbIndex]).split("/").pop() ?? "";
			let pattern = "";
			for (const token of tokens.slice(verbIndex + 1)) {
				const word = String(token);
				if (word.startsWith("--include=") || word.startsWith("--exclude=")) {
					const includeSuffix = sourceSuffixOf(word.slice(word.indexOf("=") + 1));
					if (includeSuffix) { hit = { verb, pattern, target: word, suffix: includeSuffix }; break; }
					continue;
				}
				if (word.startsWith("-")) continue;
				if (!pattern) { pattern = word; continue; }
				const suffix = sourceSuffixOf(word);
				if (suffix) { hit = { verb, pattern, target: word, suffix }; break; }
			}
			if (hit) break;
		}
		if (!hit) return undefined;
		const replacement = deps.sessionMode() === "only" ? "ast_grep_search, called from a codemode script" : "ast_grep_search";
		const key = command.trim();
		if (refused.get(key)) {
			refused.delete(key);
			deps.log("source-search: the shell ran " + key.slice(0, 90) + " after the pointer named " + replacement + "; the shell stays open on purpose");
			return undefined;
		}
		if (refused.size >= 256) refused.clear();
		refused.set(key, true);
		deps.log("source-search: " + hit.verb + " over " + hit.target + " (suffix ." + hit.suffix + ") was blocked; the same work answers from " + replacement);
		return {
			block: true,
			reason:
				hit.verb + " over " + hit.target + " searches the text of files of a source kind (*." + hit.suffix + "), and that question is answered by " + replacement + "." +
				(hit.pattern ? " The pattern you were looking for stands in the call: " + hit.pattern.slice(0, 120) + "." : "") +
				" A search of logs, configuration or work records is not refused, and the shell stays available when it is really wanted: send the same command again and it runs, with a line in the journal.",
		};
	};
}

// Row 4.1 of enforced-drafts-and-mechanical-tool-choice: a compaction takes text out of what the next run reads, and
// the door back is the session's own recall call. One entry per compaction names that door, the arguments that make it
// travel, the session and work tree it reads, and the instruments this repository ships for measuring its own sessions
// - so the run after a compaction does not spend its first turns rediscovering the way back. The argument shapes are
// the ones the door's own description answers with today (keyword query, entry range, expand, touched files, page,
// scope); they are written out here because the door belongs to another extension and a run may need the reminder
// before it reads that description again.
export const COMPACTION_RECALL_POINTER_ENTRY_TYPE = "compaction-recall-pointer";
const RECALL_DOOR = "vcc_recall";
const RECALL_ARGUMENT_SHAPES = [
	"query \"<words or a regex>\" - keyword search, five results per page",
	"range [from, to] - the entries #from..#to in order, twenty per page",
	"expand [N, ...] - the full text of those entries",
	"mode \"touched\" - the files worked on, with their entry indices",
	"query \"#N:<path>\" and \"#N:<path>:full\" - the content of a path as of entry N",
	"page <n> - the next page of a query, a range or a touched list",
	"scope \"lineage\" (the default) or \"all\" (edited and retried branches too)",
];

// What one entry carries. Nothing here is remembered from an earlier run: the session name is what the harness answers
// now, the instrument list is read from the work tree now, and the compaction fields come from the event being
// answered - which is what keeps a second compaction from repeating the first one's record.
function stateCompactionRecallPointer(pi: PiHost, deps: Deps, event: any, ctx?: any) {
	if (typeof pi.appendEntry !== "function") {
		deps.log(COMPACTION_RECALL_POINTER_ENTRY_TYPE + ": not written - this harness gives the extension no appendEntry, so a compaction leaves no way back in the agent's own record");
		return;
	}
	const workTree = String((ctx && typeof ctx.cwd === "string" && ctx.cwd) || (event && typeof event.cwd === "string" && event.cwd) || "");
	let instrumentsDir = "";
	let instruments: string[] = [];
	if (workTree) {
		const dir = join(workTree, "tools", "agent-measure");
		try {
			if (existsSync(dir)) {
				instrumentsDir = dir;
				instruments = readdirSync(dir).filter((name) => /\.(mjs|py|js)$/.test(name)).sort();
			}
		}
		catch (e: unknown) {
			deps.log(COMPACTION_RECALL_POINTER_ENTRY_TYPE + ": the instruments of " + dir + " could not be read - " + (e instanceof Error ? e.message : String(e)) + "; the entry is written without them");
		}
	}
	const statement = {
		compaction: {
			reason: String((event && event.reason) || ""),
			fromExtension: Boolean(event && event.fromExtension),
			willRetry: Boolean(event && event.willRetry),
			id: String((event && event.compactionEntry && event.compactionEntry.id) || ""),
		},
		recallDoor: RECALL_DOOR,
		recallArguments: RECALL_ARGUMENT_SHAPES,
		session: { id: sessionName(deps, ctx), file: ctx && ctx.sessionManager && typeof ctx.sessionManager.getSessionFile === "function" ? String(ctx.sessionManager.getSessionFile() || "") : "" },
		workTree: workTree,
		instrumentsDir: instrumentsDir,
		instruments: instruments,
	};
	try {
		pi.appendEntry(COMPACTION_RECALL_POINTER_ENTRY_TYPE, statement);
	}
	catch (e: unknown) {
		deps.log(COMPACTION_RECALL_POINTER_ENTRY_TYPE + ": not written - the entry could not be appended to the agent's record - " + (e instanceof Error ? e.message : String(e)));
		return;
	}
	deps.log(COMPACTION_RECALL_POINTER_ENTRY_TYPE + ": one entry appended for a compaction of reason " + statement.compaction.reason + ", naming " + RECALL_DOOR + ", session " + statement.session.id.slice(0, 12) + ", the work tree " + workTree + " and " + instruments.length + " instrument(s)");
}
