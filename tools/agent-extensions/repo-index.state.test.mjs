// Row 4.1: the version story. The arithmetic is real git over a real fixture clone - no network,
// no waiting, no faked counts: the tool's own `git -C <clone> ...` argv runs against a repository
// this test builds, so ahead, behind and equal are what git says, not what the test asserts by fiat.
//   node --test tools/agent-extensions/repo-index.state.test.mjs

import test from "node:test";
import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { mkdtempSync, rmSync, readdirSync, readFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { fileURLToPath } from "node:url";

const HERE = fileURLToPath(new URL(".", import.meta.url));
let jitiFor = null;

async function stateTool(deps, name) {
	return toolNamed(name || "ripwire_state", deps);
}

async function toolNamed(name, deps) {
	if (!jitiFor) {
		const releases = join(process.env.HOME, ".pi/agent/install/releases");
		const entry = readdirSync(releases, { withFileTypes: true })
			.filter((e) => e.isDirectory())
			.map((e) => e.name)
			.sort()
			.reverse()
			.map((name) => join(releases, name, "node_modules/jiti/lib/jiti.mjs"))
			.find((p) => readdirSyncOK(p));
		const { createJiti } = await import(entry);
		jitiFor = createJiti(import.meta.url, { interopDefault: true });
	}
	const mod = await jitiFor.import(join(HERE, "repo-index.ts"));
	const activate = typeof mod.default === "function" ? mod.default : mod;
	const tools = {};
	await activate({ registerTool: (tool) => { tools[tool.name] = tool; } }, deps);
	return tools[name];
}

function readdirSyncOK(p) {
	try {
		return readFileSync(p, "utf8").length > 0;
	} catch {
		return false;
	}
}

function git(cwd, args, env) {
	const ran = spawnSync("git", ["-C", cwd].concat(args), { encoding: "utf8", env: Object.assign({}, process.env, env || {}) });
	if (ran.status !== 0) throw new Error("git " + args.join(" ") + " failed: " + ran.stderr);
	return ran.stdout.trim();
}

/**
 * A(tag v0.0.1, dated 2020-01-01) - B - C(tag v0.0.2 dated 2020-06-01, HEAD on main) - D (on `next`).
 * The tags are annotated and dated so "newest tag" is decided by the fixture, not by the clock, and
 * built_from picks which revision the tool is told is installed: A is behind both HEAD and the newest
 * tag, C equals HEAD, D is ahead of HEAD.
 */
function fixture() {
	const dir = mkdtempSync(join(tmpdir(), "ripwire-state-"));
	git(dir, ["init", "-q", "-b", "main"]);
	git(dir, ["config", "user.email", "t@example.invalid"]);
	git(dir, ["config", "user.name", "fixture"]);
	git(dir, ["commit", "-q", "--allow-empty", "-m", "A"]);
	const A = git(dir, ["rev-parse", "HEAD"]);
	git(dir, ["tag", "-a", "-m", "v0.0.1", "v0.0.1"], { GIT_COMMITTER_DATE: "2020-01-01T00:00:00 +0000", GIT_TAGGER_DATE: "2020-01-01T00:00:00 +0000" });
	git(dir, ["commit", "-q", "--allow-empty", "-m", "B"]);
	git(dir, ["commit", "-q", "--allow-empty", "-m", "C"]);
	const C = git(dir, ["rev-parse", "HEAD"]);
	git(dir, ["tag", "-a", "-m", "v0.0.2", "v0.0.2"], { GIT_COMMITTER_DATE: "2020-06-01T00:00:00 +0000", GIT_TAGGER_DATE: "2020-06-01T00:00:00 +0000" });
	git(dir, ["checkout", "-q", "-b", "next"]);
	git(dir, ["commit", "-q", "--allow-empty", "-m", "D"]);
	const D = git(dir, ["rev-parse", "HEAD"]);
	git(dir, ["checkout", "-q", "main"]);
	return { dir, A, C, D };
}

/** The tool's real argv to real git, with the version line supplied per case (no binary needed). */
function harness(cloneDir, builtFrom, opts) {
	const argvSeen = [];
	const deps = {
		binary: "ripwire-not-invoked",
		git: "git",
		clone: cloneDir,
		readTimeoutMs: 10000,
		fakeVersion: builtFrom,
		runCli: async (argv) => {
			argvSeen.push(["ripwire"].concat(argv));
			return { code: 0, stdout: "ripwire 9.9.9 (Release, GNU 13.3.0, built_from=" + builtFrom + ")\n", stderr: "", killed: false, failedToStart: null };
		},
		runGit: async (argv) => {
			argvSeen.push(["git"].concat(argv));
			if ((opts && opts.failFetch) && argv.includes("fetch")) {
				return { code: 128, stdout: "", stderr: "fatal: '" + cloneDir + "': does not appear to be a git repository\n", killed: false, failedToStart: null };
			}
			const ran = spawnSync("git", argv, { encoding: "utf8" });
			return { code: ran.status, stdout: ran.stdout || "", stderr: ran.stderr || "", killed: false, failedToStart: null };
		},
	};
	return { deps, argvSeen };
}

async function ask(tool, params) {
	const out = await tool.execute("tc-state", params || {}, undefined);
	return { text: out.content.map((b) => b.text).join("\n"), state: out.details.state, details: out.details };
}

test("equal, behind and ahead are git's own counts over a fixture clone (row 4.1 Verify)", async () => {
	const { dir, A, C, D } = fixture();
	const cases = [
		{ builtFrom: A, want: { relation: "behind", ahead: 0, behind: 2 } },
		{ builtFrom: C, want: { relation: "equal", ahead: 0, behind: 0 } },
		{ builtFrom: D, want: { relation: "ahead", ahead: 1, behind: 0 } },
	];
	try {
		for (const one of cases) {
			const h = harness(dir, one.builtFrom);
			const tool = await stateTool(h.deps);
			const answer = await ask(tool, { clone: dir, fetch: false });
			assert.equal(answer.state.installedRevision, one.builtFrom, "the build revision must come from the version line");
			assert.equal(answer.state.cloneHead, C, "the clone HEAD must come from git");
			assert.deepEqual(
				{ relation: answer.state.gapToHead.relation, ahead: answer.state.gapToHead.ahead, behind: answer.state.gapToHead.behind },
				one.want,
				"built_from " + one.builtFrom + " vs clone HEAD: " + answer.text,
			);
		}
	} finally {
		rmSync(dir, { recursive: true, force: true });
	}
});

test("the newest tag and its date are reported, and the counts against it are git's too", async () => {
	const { dir, A } = fixture();
	const h = harness(dir, A);
	const tool = await stateTool(h.deps);
	const answer = await ask(tool, { clone: dir, fetch: false });
	assert.equal(answer.state.latestTag, "v0.0.2", "the newest tag by date, not the first one alphabetically");
	assert.ok(answer.state.latestTagDate && answer.state.latestTagDate.startsWith("2020-06-01"), "the tag must carry its own date: " + +answer.state.latestTagDate);
	assert.deepEqual([answer.state.gapToTag.ahead, answer.state.gapToTag.behind], [0, 2]);
	assert.match(answer.text, /newest tag v0\.0\.2/);
	assert.match(answer.text, /installed vs v0\.0\.2: behind \(0 ahead, 2 behind\)/);
	rmSync(dir, { recursive: true, force: true });
});

test("a failing fetch names the part it could not reach and still answers the local story (row 4.2)", async () => {
	const { dir, C } = fixture();
	const h = harness(dir, C, { failFetch: true });
	const tool = await stateTool(h.deps);
	const answer = await ask(tool, { clone: dir });
	const ids = answer.state.unreachable.map((part) => part.id);
	assert.ok(ids.includes("fetch"), "the answer must name the unreachable part, got " + JSON.stringify(answer.state.unreachable));
	assert.equal(answer.state.cloneHead, C, "the local revisions are still reported");
	assert.equal(answer.state.gapToHead.relation, "equal");
	assert.match(answer.text, /not reach|not reached|fetch/);
	rmSync(dir, { recursive: true, force: true });
});

test("ripwire_update prints the plan and the revisions, and runs nothing that could build or install (row 4.3)", async () => {
	const { dir, A } = fixture();
	const h = harness(dir, A);
	const tool = await toolNamed("ripwire_update", h.deps);
	const first = await tool.execute("tc-1", { clone: dir, fetch: false, bin_path: "/tmp/ripwire-under-test" }, undefined);
	const text = first.content.map((b) => b.text).join("\n");
	assert.match(text, /behind by 2/);
	assert.match(text, /git -C .* fetch --tags/);
	assert.match(text, /cmake -S \. -B build/);
	assert.match(text, /cmake --build build -j/);
	assert.match(text, /install -D -m 755 .*\/build\/ripwire \/tmp\/ripwire-under-test/);
	assert.match(text, /ran none of them and wrote nothing/);
	assert.equal(first.details.plan.applied, false);
	assert.equal(first.details.plan.from.revision, A, "the plan must name the revision it comes from");
	assert.equal(first.details.plan.to.tag, "v0.0.2", "the plan must name the tag it goes to");
	// the plan must not have run: only read-only git ever reached the runner
	const banned = ["cmake", "install", "checkout", "reset", "commit", "push", "merge", "rebase"];
	for (const argv of h.argvSeen) assert.deepEqual(argv.filter((t) => banned.includes(t)), [], "the planner ran something it should not: " + argv.join(" "));
	const second = await tool.execute("tc-2", { clone: dir, fetch: false, bin_path: "/tmp/ripwire-under-test" }, undefined);
	assert.equal(second.content.map((b) => b.text).join("\n"), text, "the same question must give the same plan");
	assert.equal(git(dir, ["status", "--porcelain"]), "", "planning leaves the clone clean");
	assert.deepEqual(readdirSync(dir).filter((n) => n !== ".git" && n !== "build").sort(), [], "planning creates no directory either");
	assert.equal(readdirSync(dir).includes("build"), false, "planning must not create build/");
	rmSync(dir, { recursive: true, force: true });
});

test("a build that is not behind the newest tag is told so plainly, with no commands offered", async () => {
	const { dir, C } = fixture();
	const h = harness(dir, C);
	const tool = await toolNamed("ripwire_update", h.deps);
	const out = await tool.execute("tc-3", { clone: dir, fetch: false }, undefined);
	const text = out.content.map((b) => b.text).join("\n");
	assert.match(text, /nothing to update: the installed build is not behind v0\.0\.2/);
	assert.equal(out.details.plan.needed, false, "a build level with the newest tag needs no plan");
	assert.deepEqual(out.details.plan.commands, [], "no commands for a build that is not behind");
	rmSync(dir, { recursive: true, force: true });
});

test("one state call writes nothing and asks git for nothing but reads", async () => {
	const { dir, C } = fixture();
	const before = readdirSync(dir).filter((n) => n !== ".git").sort();
	const h = harness(dir, C);
	const tool = await stateTool(h.deps);
	await ask(tool, { clone: dir, fetch: false });
	assert.deepEqual(readdirSync(dir).filter((n) => n !== ".git").sort(), before, "a state call must not create files");
	assert.equal(git(dir, ["status", "--porcelain"]), "", "a state call must leave the tree clean");
	const banned = ["cmake", "install", "checkout", "reset", "commit", "push", "merge", "rebase", "build"];
	for (const argv of h.argvSeen) {
		const hit = argv.filter((token) => banned.includes(token));
		assert.deepEqual(hit, [], "a state call must not run anything that changes state: " + argv.join(" "));
	}
	assert.ok(h.argvSeen.some((argv) => argv.includes("rev-parse") || argv.includes("log")), "the tool must actually ask git: " + JSON.stringify(h.argvSeen));
	rmSync(dir, { recursive: true, force: true });
});
