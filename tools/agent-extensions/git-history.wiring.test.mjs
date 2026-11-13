// Holds git-history.ts: the tool it registers, the repository it reads, and the bound it owes the caller.
// Row 2.1 of universal-triggers-and-rows-with-owners asked for "a module test on a repository fixture": the
// fixture is real here - `git init` in a directory of its own, three commits and one dirty file - so the argv the
// core builds is met by the git that has to answer it, and a wrong argument fails the test instead of failing a
// live session.
//
//   node --test tools/agent-extensions/git-history.wiring.test.mjs

import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { mkdtempSync, mkdirSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import test from "node:test";

import activate, { buildTools } from "./git-history.ts";

const GIT_ENV = {
	...process.env,
	GIT_AUTHOR_NAME: "Fixture", GIT_AUTHOR_EMAIL: "fixture@example.invalid", GIT_AUTHOR_DATE: "2026-11-01T10:00:00+03:00",
	GIT_COMMITTER_NAME: "Fixture", GIT_COMMITTER_EMAIL: "fixture@example.invalid", GIT_COMMITTER_DATE: "2026-11-01T10:00:00+03:00",
	GIT_CONFIG_GLOBAL: "/dev/null", GIT_CONFIG_SYSTEM: "/dev/null",
};

/** A repository that exists, made by the test, for no reason but to be asked questions about. */
function fixtureRepository(commits) {
	const dir = mkdtempSync(join(tmpdir(), "pibot-git-history-"));
	const git = (args) => spawnSync("git", ["-C", dir, ...args], { encoding: "utf8", env: GIT_ENV });
	git(["init", "-q"]);
	mkdirSync(join(dir, "src"), { recursive: true });
	for (let i = 1; i <= commits; i++) {
		writeFileSync(join(dir, "src", "a.txt"), `${"line ".repeat(30)}commit ${i}\n`);
		git(["add", "-A"]);
		git(["commit", "-q", "-m", `fixture: the ${i}${i === 2 ? "nd" : i === 3 ? "rd" : "st"} commit`]);
	}
	// And one change nobody wrote down yet, because the first of the four questions asks about exactly that.
	writeFileSync(join(dir, "src", "a.txt"), "the working tree, as it stands now\n");
	return dir;
}

/** The tool, taken out of the host the way pi takes it out. */
function toolOf(deps) {
	const tools = [];
	activate({ registerTool: (t) => tools.push(t), log: () => {} }, deps || {});
	assert.equal(tools.length, 1, "this extension ships one tool");
	assert.equal(tools[0].name, "git_history", "and it is the name the machine's table names for the row");
	return tools[0];
}

test("the tool answers about the session's own repository, not about the process's", async () => {
	const repo = fixtureRepository(3);
	const other = fixtureRepository(1);
	try {
		const asked = [];
		const tool = toolOf({ runGit: async (argv, cwd) => { asked.push({ argv: argv, cwd: cwd }); return { code: 0, stdout: "one line\n", stderr: "", killed: false, truncated: false, failedToStart: null }; } });
		// The process and the session are different directories on this machine - the daemon sits in its home and
		// the chat sits in the repository - which is the hole row 1.4 of the same change found in the dispatcher.
		// A tool that asked the process here would read the wrong repository and say nothing about it.
		const call = await tool.execute("c1", { what: "log" }, undefined, undefined, { cwd: repo });
		assert.equal(asked[0].cwd, repo, "the repository the session is standing in");
		assert.match(call.content[0].text, /^pibot|.*- log:/, "the answer says which repository it read out of");
		// ... and a named repository wins over the session's own, because a session may hold questions about two
		// of them. Relative to the session, absolute, or omitted: the three ways a caller reaches a repository.
		await tool.execute("c2", { what: "status", repo: other }, undefined, undefined, { cwd: repo });
		assert.equal(asked[1].cwd, other, "an absolute repo is the repository asked for");
		await tool.execute("c3", { what: "status", repo: "second" }, undefined, undefined, { cwd: repo });
		assert.equal(asked[2].cwd, join(repo, "second"), "a relative one lies under the session's own directory");
		assert.deepEqual(asked[0].argv, ["log", "--no-color", "--date=iso-strict", "--pretty=%h %ad %an  %s"], "git is handed a fixed list, never a line of shell");
	} finally {
		rmSync(repo, { recursive: true, force: true });
		rmSync(other, { recursive: true, force: true });
	}
});

test("the journal arrives in the window asked for, with the rest of it counted and a cursor to read on", async () => {
	const repo = fixtureRepository(3);
	try {
		const tool = toolOf();
		const first = await tool.execute("l1", { what: "log", limit: 2 }, undefined, undefined, { cwd: repo });
		const text = first.content[0].text;
		// Three commits exist, two are shown, and the answer says all three of those things before its first
		// line of journal - which is the whole reason the row has an owner instead of a habit.
		assert.match(text, /- log: lines 1-2 of 3\./, `the bound, stated first: ${text.split("\n")[0]}`);
		assert.match(text, /1 more to read - ask log again with cursor=2/, "and the way on, given");
		assert.equal(text.split("\n").filter((l) => /fixture: the /.test(l)).length, 2, "exactly two journal lines, not three");
		assert.equal(first.details.shown, 2);
		assert.equal(first.details.left, 1);
		assert.equal(first.details.cursor, 2);
		// The cursor reads on from where the last answer stopped, and stops saying there is more when there is not.
		const next = await tool.execute("l2", { what: "log", limit: 2, cursor: 2 }, undefined, undefined, { cwd: repo });
		assert.match(next.content[0].text, /lines 3-3 of 3\./, "the second window is the tail of the same list");
		assert.doesNotMatch(next.content[0].text, /more to read/, "nothing is promised past the end of the history");
		assert.equal(next.details.left, 0);
		// Ask without a limit and the default window still holds: the bound is not a courtesy a caller may decline.
		const wide = await tool.execute("l3", { what: "log" }, undefined, undefined, { cwd: repo });
		assert.match(wide.content[0].text, /3 lines, and that is the whole answer\./, "a short history says it is short");
	} finally {
		rmSync(repo, { recursive: true, force: true });
	}
});

test("the statute question reports what is not written down, and the object question reports one object", async () => {
	const repo = fixtureRepository(3);
	try {
		const tool = toolOf();
		const st = await tool.execute("s1", { what: "status" }, undefined, undefined, { cwd: repo });
		assert.match(st.content[0].text, /status:/, "an answer, not a refusal: a dirty tree is a true thing to report");
		assert.match(st.content[0].text, /src\/a\.txt/, "and it names the file the working tree holds changed");
		const head = spawnSync("git", ["-C", repo, "rev-parse", "--short", "HEAD"], { encoding: "utf8", env: GIT_ENV }).stdout.trim();
		const shown = await tool.execute("o1", { what: "show", at: head }, undefined, undefined, { cwd: repo });
		assert.match(shown.content[0].text, new RegExp(head), "one object, named back");
		assert.match(shown.content[0].text, /fixture: the 3rd commit|fixture: the/, "with its own message");
		const diff = await tool.execute("d1", { what: "diff", at: `${head}~1..${head}` }, undefined, undefined, { cwd: repo });
		assert.match(diff.content[0].text, /diff --git|commit/, "a range arrives as a difference");
	} finally {
		rmSync(repo, { recursive: true, force: true });
	}
});

test("the tool has no verb that writes, and a call that asks for one starts no process", async () => {
	const repo = fixtureRepository(1);
	try {
		let started = 0;
		const tool = toolOf({ runGit: async () => { started++; return { code: 0, stdout: "", stderr: "", killed: false, truncated: false, failedToStart: null }; } });
		for (const writing of ["commit", "add", "push", "rebase"]) {
			const r = await tool.execute(`w-${writing}`, { what: writing }, undefined, undefined, { cwd: repo });
			assert.match(r.content[0].text, /the shell's row/, `${writing} is answered by pointing at the row that owns it`);
			assert.equal(r.details.gitRan, 0, `and nothing ran for ${writing}`);
		}
		assert.equal(started, 0, "the seam saw no git call at all: the writing verbs are absent from the tool, not refused by it");
	} finally {
		rmSync(repo, { recursive: true, force: true });
	}
});

test("a question git cannot answer comes back as git's own words, not as a crash", async () => {
	const repo = fixtureRepository(2);
	try {
		const tool = toolOf();
		const r = await tool.execute("b1", { what: "show", at: "deadbeefdeadbeef" }, undefined, undefined, { cwd: repo });
		assert.match(r.content[0].text, /answered with code/, "the caller is told git said no, and what git said");
		assert.equal(r.details.gitRan, 1, "one command did run, and the answer counts it");
		// A repository that is not a repository is the same shape of answer: a fact about the directory, with the
		// directory in it. Exceptions are how a tool teaches a caller to be afraid of it.
		const not = await tool.execute("b2", { what: "log" }, undefined, undefined, { cwd: tmpdir() });
		assert.match(not.content[0].text, /not a git repository|answered with code/, "and it says where it looked");
		// A session with no directory of its own says so instead of falling back to the process's home and reading
		// whatever repository the daemon happened to be standing in.
		const nowhere = await tool.execute("b3", { what: "log" }, undefined, undefined, {});
		assert.match(nowhere.content[0].text, /no directory to ask in/, "the refusal names the missing thing");
		assert.equal(nowhere.details.gitRan, 0);
	} finally {
		rmSync(repo, { recursive: true, force: true });
	}
});

test("the extension loads in a host that takes no tools, and says so once", () => {
	// The same shape every extension of this repository holds: a host without the seam must load without throwing,
	// because pi loads every extension it finds and one that throws takes the session with it.
	const logged = [];
	// The host is the first argument and the seams the tests bring are the second - the shape every extension of
	// this repository is activated with, and the reason the guard of a machine without the seam still reports the
	// fact somewhere a person will read it.
	assert.doesNotThrow(() => activate({}, { log: (l) => logged.push(l) }));
	assert.match(logged.join("\n"), /takes no tools/);
	// And the tool list the host is given is the four questions of the row, which is what the table promises.
	const one = buildTools({ runGit: async () => ({ code: 0, stdout: "", stderr: "", killed: false, truncated: false, failedToStart: null }), log: () => {} })[0];
	assert.deepEqual(one.parameters.properties.what.enum, ["status", "diff", "log", "show"]);
	assert.deepEqual(one.parameters.required, ["what"], "a question must be named; the rest the tool can ask without");
});

test("the row name is one name in three places, or the report counts a row nothing routes", async () => {
	const repo = fixtureRepository(1);
	try {
		const tool = toolOf();
		const call = await tool.execute("n1", { what: "log" }, undefined, undefined, { cwd: repo });
		const guardCore = await import("./route-guard-core.js");
		const censusSource = readFileSync(new URL("../measure/bash-census.mjs", import.meta.url), "utf8");
		const tableSource = readFileSync(new URL("../agent-rules/AGENTS.md", import.meta.url), "utf8");
		assert.equal(call.details.row, guardCore.default.GIT_READ_ROW, "what the tool reports is the row the guard routes by");
		assert.ok(tableSource.includes("`" + call.details.row + "`"), "and the machine's table carries a row of that name");
		assert.match(censusSource, /GIT_READ_ROW|history-questions/, "and the tally knows the row, or its report will not print it");
	} finally {
		rmSync(repo, { recursive: true, force: true });
	}
});
