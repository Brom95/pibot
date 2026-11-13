// git-history-core.js - the four questions about a repository's history, as data.
//
// Why this tool exists is written once, here, and it is the whole reason the row has an owner: a shell
// `git log --oneline -20` brings twenty lines, and a shell `git log` without `-n` brings every line the
// repository holds straight into the model's window. The reader's objection to a tool that only renames a
// command is exactly this, and design §5 of universal-triggers-and-rows-with-owners states it as the rule:
// the bound and the cursor are not garnish on a git call, they are the tool. An answer here that could grow
// into an unbounded wall of text would be a bug in the reason the file exists.
//
// What it does NOT touch is the other half of the table's `version-history` row: `git add`, `git commit`,
// `git push`, `git branch`, `git rebase`. Writing history is the shell's, by the reader's own row, and there is
// no verb in this file that reaches the object database - not a refused verb, an absent one.
//
// Pure module: no file system, no process, no clock (tools/agent-rules/AGENTS.md, "the core files hold no
// file-system calls"). The wiring beside it, git-history.ts, is where the child process lives.

/** The row of the machine's table this tool owns. It is a new row, not a take-over of `version-history`: the
 * writing verbs keep their own row and their own owner, which is the reader's decision, written down. */
export const GIT_READ_ROW = "history-questions";

/**
 * The four questions, and the git arguments that ask each one.
 *
 * Every argv here is a fixed list, and the caller's two optional words are appended after `--` or as a range.
 * Nothing the caller writes can add a flag, which is why `at` and `path` are checked against shapes rather than
 * escaped: escaping is what you do when you mean to build a shell string, and this list is handed to an exec.
 * A reading tool that accepts a flag from its caller is a reading tool that will one day accept a writer.
 */
export const QUESTIONS = new Map([
	// "Что не записано" - the working tree as it stands, in the stable form the porcelain interface promises.
	["status", { argv: ["status", "--porcelain=v1", "--branch"], window: 200 }],
	// "Чем отличается" - the difference the caller named, or the unstaged difference when it named nothing.
	["diff", { argv: ["diff", "--no-color"], window: 200 }],
	// "Что было" - the journal, one line a commit, newest first.
	["log", { argv: ["log", "--no-color", "--date=iso-strict", "--pretty=%h %ad %an  %s"], window: 40 }],
	// "Что это за объект" - one object, its own message and its own difference.
	["show", { argv: ["show", "--no-color", "--format=%h %ad %an%n%s%n%b", "--patch"], window: 200 }],
]);

/** The window a caller that asks for nothing gets, and the largest window this tool will cut. */
export const DEFAULT_WINDOW = 40;
export const MAX_WINDOW = 400;
/** The backstop under the window: 64 KiB of git's own writing per read, so the cap a caller sees is a cap on
 * lines and this is the ceiling under it that stops a `git log` of a million commits being read into memory. */
export const MAX_BYTES = 64 * 1024;

/** A commit-ish or a range, in the shapes a person actually types, and nothing else. */
const SAFE_AT = /^[A-Za-z0-9][A-Za-z0-9_./~^@{}:+-]*$/;
const SAFE_PATH = /^[A-Za-z0-9_.][A-Za-z0-9_./~[+\]-]*$/;

/**
 * The git arguments for one question, or the reason the call is refused.
 *
 * @param {{what: string, at?: string, path?: string}} ask
 * @returns {{argv: string[], window: number} | {error: string}}
 */
export function plan(ask) {
	const what = String((ask && ask.what) || "").toLowerCase();
	const question = QUESTIONS.get(what);
	if (!question) {
		// A refusal that names the four the tool does hold: the caller is a model that picked a verb out of a
		// heading, and the four it may ask are exactly the four the row promises.
		return { error: `no such question of history: "${what}". Ask one of: ${[...QUESTIONS.keys()].join(", ")}. The writing of history - add, commit, push, branch, rebase - is the shell's row, and this tool cannot do it.` };
	}
	const at = ask && ask.at !== undefined && ask.at !== null && ask.at !== "" ? String(ask.at) : "";
	const path = ask && ask.path !== undefined && ask.path !== null && ask.path !== "" ? String(ask.path) : "";
	if (at && !SAFE_AT.test(at)) {
		return { error: `"${at}" is not a shape this tool will hand to git. Name a commit (a7f3c21, HEAD~3), a tag, a branch, or a range like a1b2c3..d4e5f6.` };
	}
	// A URL or a dot-path is not a question about an object this repository holds: that is how a remote helper
	// gets invoked, and a reading tool has no business reaching over a network.
	if (at && (at.includes("://") || at.startsWith("./") || at.startsWith("/"))) {
		return { error: `"${at}" is not an object of this repository. Name a commit, a tag, a branch or a range.` };
	}
	if (path && !SAFE_PATH.test(path)) return { error: `"${path}" is not a path this tool will pass to git.` };
	if (at && what === "status") {
		// The working tree has no object to name, and quietly dropping the argument would be worse: a caller
		// that asked about one commit would get the state of the whole tree and no sign of the difference.
		return { error: `status is the working tree as it stands now - it takes no commit. Ask "diff" or "show" with at=${at} to see that commit's own difference.` };
	}
	const argv = [...question.argv];
	if (at) argv.push(at);
	if (path) { argv.push("--"); argv.push(path); }
	return { argv, window: question.window };
}

/**
 * The window a caller asked for, cut out of what git wrote, with the rest of it declared.
 *
 * This is the function the row exists for. It answers three things in one shape, because a caller handed a wall
 * of text cannot tell whether it holds everything, and a caller that is not told how to ask for more reaches
 * for the shell and prints the rest there:
 *
 * - `shown` - the lines the caller sees, never more than the window it asked for;
 * - `left` - the lines behind this window; `null` when the read itself was cut at a byte ceiling, which is a
 *   different fact and deserves different words ("stopped at 64 KiB" is not "75 lines are left");
 * - `cursor` - the value to send back as `cursor` to read on from here.
 */
export function windowOf(stdout, { limit = DEFAULT_WINDOW, cursor = 0, cappedBytes = 0 } = {}) {
	const lines = stdout === undefined || stdout === null || stdout === "" ? [] : String(stdout).replace(/\n$/, "").split("\n");
	const from = Math.max(0, Math.trunc(Number(cursor) || 0));
	const size = Math.min(MAX_WINDOW, Math.max(1, Math.trunc(Number(limit) || DEFAULT_WINDOW)));
	const shown = lines.slice(from, from + size);
	const left = lines.length - from - shown.length;
	return {
		text: shown.join("\n"),
		from,
		shown: shown.length,
		total: lines.length,
		left: left > 0 ? left : 0,
		cursor: from + shown.length,
		empty: shown.length === 0,
		// A byte ceiling and a window are kept apart because a caller acts on them differently: a window out of
		// a known list is read on from the cursor, while a read the machine stopped says the list itself is
		// unknown and the line count it printed is a floor, not a total.
		capped: cappedBytes > 0 ? cappedBytes : 0,
	};
}

/**
 * The answer as one string: the bound stated first, the text after it, and the way on named whenever there is
 * one. The order is deliberate - a header a caller has to hunt for under a wall of text is a header it reads
 * only after it has paid for the wall.
 */
export function answer(win, ask, head = "") {
	const where = head ? `${head} - ` : "";
	if (win.empty) {
		return win.from > 0
			? `${where}${ask.what}: nothing past line ${win.from} - the whole answer was ${win.total} line${win.total === 1 ? "" : "s"}.`
			: `${where}${ask.what}: nothing to report. The history is empty, or that path holds nothing.`;
	}
	const stated = win.capped > 0
		// A read the machine stopped at a byte ceiling has no total to state: the lines behind the cap were never
		// seen, so every number printed below it is a floor, and a header that reads "of 100" would be a promise the
		// tool has not earned.
		? `${where}${ask.what}: lines ${win.from + 1}-${win.from + win.shown} of at least ${win.total} - the read stopped at ${win.capped} bytes.`
		: win.from === 0 && win.left === 0 && win.total === win.shown
			? `${where}${ask.what}: ${win.shown} line${win.shown === 1 ? "" : "s"}, and that is the whole answer.`
			: `${where}${ask.what}: lines ${win.from + 1}-${win.from + win.shown} of ${win.total}.`;
	// The cursor and the ceiling are not alternatives, and treating them as one was the mistake this file's first
	// test caught: within the lines actually read the cursor works, and past them there is nothing to read on to.
	const on = win.left > 0
		? ` ${win.left} more to read - ask ${ask.what} again with cursor=${win.cursor} and it reads on from here.`
		: win.capped > 0
			? ` There may be more behind these lines: the read hit its byte ceiling, so no cursor reaches past them - name a narrower path or an at= range.`
			: "";
	return `${stated}${on}\n\n${win.text}`;
}

export default { GIT_READ_ROW, QUESTIONS, DEFAULT_WINDOW, MAX_WINDOW, MAX_BYTES, plan, windowOf, answer };
