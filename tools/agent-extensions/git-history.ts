// git-history.ts - the extension that owns the machine's table row `history-questions`.
//
// One tool, four questions, one bound. The bound is not decoration: `git log` in a shell carries every line the
// repository holds into the model's window, and the only argument for a tool over that shell is that the tool
// says where its answer stops and how to ask for the next piece (design §5 of
// universal-triggers-and-rows-with-owners). Take the window out of this file and what is left is a rename of git
// with extra bytes attached - which is the failure the reader named when he asked for the row to have an owner.
//
// The absence beside it is the other half of the reason it exists: there is no verb here that writes. No add, no
// commit, no push, no branch, no rebase. The reader's own row `version-history` gives the writing of history to
// the shell on purpose, and this extension has no door into that room - not a locked door, an absent one.
//
// Installed as git-history/index.ts by tools/agent-extensions/install.sh; a new pi process loads it.

import { spawn } from "node:child_process";

import core from "./git-history-core.js";

export type GitResult = {
	code: number;
	stdout: string;
	stderr: string;
	killed: boolean;
	truncated: boolean;
	failedToStart: string | null;
};

export type GitDeps = {
	/** Run one git argv list in one directory. A seam so the tests can hand a repository of their own and so a
	 * caller can see that no shell is involved: this is a spawn of a fixed list, never a command line. */
	runGit: (argv: string[], cwd: string, signal?: AbortSignal) => Promise<GitResult>;
	log: (line: string) => void;
};

function textResult(text: string, details: Record<string, unknown>) {
	return { content: [{ type: "text" as const, text: text }], details: details };
}

/** Where a repository's own dir begins, out of the words a caller may use: absolute, relative to the session,
 * or nothing at all - which is the session's own directory, read off ctx and not off this process. */
function resolveRoot(ctx: { cwd?: string } | undefined, given: unknown) {
	const base = (ctx && typeof ctx.cwd === "string" && ctx.cwd !== "" ? ctx.cwd : "") || "";
	const at = text(given);
	if (!at) return base;
	if (at.startsWith("/") || at.startsWith("~")) return at;
	return base === "" ? at : `${base.replace(/\/$/, "")}/${at.replace(/^\.\//, "")}`;
}

/**
 * The tool's four questions, as data the host can hand to a model.
 *
 * `runGit` is injected so the module test can read a fixture repository of its own making instead of the one
 * this machine happens to be standing in - the rule the machine's own skills state about measuring: a live
 * number is replaced by a fixture a test can fail on.
 */
// The row of the machine's table this tool owns, spelled out here because the table's owner is the guard's core
// and a tool that imported the guard to print one word in its details would tie two extensions together for a
// label. tools/agent-extensions/route-guard-core.js names the same row, and route-guard.wiring.test.mjs refuses
// the two of them ever to part company over it.
const HISTORY_ROW = "history-questions";

/** The parameters of a call, in the shape the host hands them: everything arrives untyped, and this file reads
 * each one where it is used rather than pretending the host guaranteed anything. */
type GitParams = { what?: unknown; at?: unknown; path?: unknown; limit?: unknown; cursor?: unknown; repo?: unknown };

/** One field read as a text value, or "" for anything the host did not fill in. */
function text(value: unknown): string {
	return typeof value === "string" ? value.trim() : "";
}

/** One field read as a number, or the fallback when it is absent, blank or not a number at all. */
function number(value: unknown, fallback: number): number {
	if (value === undefined || value === null || value === "") return fallback;
	const n = Number(value);
	return Number.isFinite(n) ? Math.trunc(n) : fallback;
}

export function buildTools(deps: GitDeps) {
	return [
		{
			name: "git_history",
			description:
				"Ask the four reading questions about a git repository's history, and get an answer of a stated size. " +
				"What the tool holds: status - the working tree as it stands, in the porcelain form; diff - what differs, over a range or a path; log - the journal, one line a commit; show - one object with its own difference. " +
				"What it does not hold: the writing of history. git add, git commit, git push, git branch, git rebase belong to the shell, by the machine's own routing table, and this tool cannot do them at all. " +
				"The answer states its own bound up front - how many lines it shows out of how many - and when lines are left behind it gives the cursor that reads on. That is why it exists: `git log` in a shell brings the whole history into the window.",
			// pi omits a custom tool from the prompt's Available tools section when it declares no snippet
			// (pi's own words on `promptSnippet`, in core/extensions/types.d.ts). Measured 2026-11-13, seven
			// days of sessions read by the census: 352 of the four history questions were asked of the shell
			// and `git_history` answered 0 - a tool the model is never shown a line for is a tool it does not
			// reach for, however good its description is.
				promptSnippet:
					"The four asking verbs of a repository's history - status, diff, log, show - in an answer of a stated size, with the cursor to read on.",
				promptGuidelines: [
					"For what is uncommitted, what differs, what the journal holds, or what one commit changed, ask git_history; `git log` in the shell brings the whole history into the window and leaves no cursor to read on.",
				],			parameters: {
				type: "object",
				properties: {
					what: { type: "string", enum: ["status", "diff", "log", "show"], description: "Which question of the four." },
					at: { type: "string", description: "The commit, tag, branch or range to ask about: a7f3c21, HEAD~3, a1b2c3..d4e5f6. Not for status, which asks about the working tree as it stands." },
					path: { type: "string", description: "A file or directory to keep the question inside." },
					limit: { type: "number", description: "How many lines the answer may hold. Default 40; the ceiling this tool will not go past is 400." },
					cursor: { type: "number", description: "Read on from here: the number the previous answer gave as its cursor." },
					repo: { type: "string", description: "Which repository: absolute, or relative to the session's own directory. Leave it out for the repository the session is standing in." },
				},
				required: ["what"],
			},
			async execute(_id: string, params: GitParams, signal?: AbortSignal, _onUpdate?: unknown, ctx?: { cwd?: string }) {
				const ask = { what: text(params?.what), at: text(params?.at) || undefined, path: text(params?.path) || undefined };
				const planned = core.plan(ask);
				if ("error" in planned) {
					// A refusal that names the four questions the tool does hold, so the caller's next call is a
					// question and not another guess. Nothing ran, and the answer says so.
					return textResult(`git_history: ${planned.error} Nothing ran.`, { refused: true, gitRan: 0 });
				}
				const root = resolveRoot(ctx, params?.repo);				if (root === "") return textResult("git_history: no directory to ask in - the session named none and this process has one no session owns. Pass repo with the path. Nothing ran.", { refused: true, gitRan: 0 });
				const ran = await deps.runGit(planned.argv, root, signal);
				if (ran.failedToStart) return textResult(`git_history: git could not start in ${root} - ${ran.failedToStart}`, { refused: false, gitRan: 0, root: root, argv: planned.argv });
				if (ran.code !== 0) {
					// Not an exception: the caller asked a real question of a real repository and the repository
					// answered "unknown revision". The answer carries git's own words, trimmed, and the command
					// that was run, so the caller can correct the object name instead of guessing at a bug.
					const said = String(ran.stderr || ran.stdout || "").trim().split("\n").slice(0, 3).join(" / ");
					return textResult(`git_history: git ${ask.what} in ${root} answered with code ${ran.code}: ${said}`, { refused: false, gitRan: 1, root: root, argv: planned.argv, code: ran.code });
				}
				const win = core.windowOf(ran.stdout, {
					limit: number(params?.limit, planned.window),
					cursor: number(params?.cursor, 0),
					cappedBytes: ran.truncated ? core.MAX_BYTES : 0,
				});
				const head = root.split("/").filter(Boolean).pop() || root;
				return textResult(core.answer(win, ask, head), {
					row: HISTORY_ROW,
					root: root,
					argv: planned.argv,
					shown: win.shown,
					from: win.from,
					left: win.left,
					total: win.total,
					cursor: win.cursor,
					capped: win.capped,
					gitRan: 1,
				});
			},
		},
	];
}

/** The host's own git runner: a fixed argv list spawned in one directory, with the byte ceiling the core names.
 * Nothing here passes a string to a shell, which is what makes `at` and `path` safe to carry at all. */
function makeDeps(injected?: Partial<GitDeps>): GitDeps {
	const given = injected || {};
	return {
		log: given.log || ((line: string) => { console.error(line); }),
		runGit: given.runGit || (async (argv: string[], cwd: string, signal?: AbortSignal) => {
			// A fixed argv list spawned in one directory, with the byte ceiling the core names. Nothing here goes
			// through a shell, which is what makes it safe at all to carry the caller's `at` and `path` as words: a
			// list handed to spawn cannot gain a flag, a redirect or a second command the way a string can.
			return await new Promise<GitResult>((resolve) => {
				let stdout = "";
				let stderr = "";
				let truncated = false;
				let child: ReturnType<typeof spawn> & { stdout: any; stderr: any };
				try {
					child = spawn("git", argv, { cwd: cwd, signal: signal }) as any;
				} catch (e) {
					resolve({ code: 127, stdout: "", stderr: String(e), killed: false, truncated: false, failedToStart: String(e) });
					return;
				}
				child.stdout.on("data", (chunk: Buffer) => {
					if (truncated) return;
					stdout += chunk.toString("utf8");
					if (Buffer.byteLength(stdout, "utf8") > core.MAX_BYTES) {
						// The cap cuts the text and stops the child; it does not fail the call. An answer of the first
						// 64 KiB, stated as capped, is worth more to a caller than an error, and the window it prints
						// keeps its count honest either way.
						stdout = stdout.slice(0, core.MAX_BYTES);
						truncated = true;
						try { child.kill("SIGTERM"); } catch { /* the child is already gone */ }
					}
				});
				child.stderr.on("data", (chunk: Buffer) => { if (stderr.length < 4000) stderr += chunk.toString("utf8"); });
				child.on("error", (e: Error) => resolve({ code: 127, stdout: stdout, stderr: stderr, killed: false, truncated: truncated, failedToStart: String(e && e.message ? e.message : e) }));
				child.on("close", (code: number | null, sig: NodeJS.Signals | null) => {
					// A kill of our own, from the byte cap, is not git failing: it is the ceiling working. Reporting
					// it as a failure would tell the caller its question was wrong when its question was too big.
					resolve({ code: truncated ? 0 : code === null ? 1 : code, stdout: stdout, stderr: stderr, killed: sig !== null && !truncated, truncated: truncated, failedToStart: null });
				});
			});
		}),
	};
}

export default function activate(pi: any, injected?: Partial<GitDeps>) {
	const deps = makeDeps(injected);
	if (typeof pi.registerTool !== "function") {
		deps.log("git-history: this host takes no tools, so the history row has no owner here");
		return;
	}
	for (const tool of buildTools(deps)) pi.registerTool(tool);
}
