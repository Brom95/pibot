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

async function stateTool(deps) {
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
	return tools.ripwire_state;
}

function readdirSyncOK(p) {
	try {
		return readFileSync(p, "utf8").length > 0;
	} catch {
		return false;
	}
}

function git(cwd, args) {
	const ran = spawnSync("git", ["-C", cwd].concat(args), { encoding: "utf8" });
	if (ran.status !== 0) throw new Error("git " + args.join(" ") + " failed: " + ran.stderr);
	return ran.stdout.trim();
}

/**
 * A(tag v0.0.1) - B - C (HEAD on main) - D (on `next`). Built_from picks which revision the tool
 * is told is installed, and that choice is the whole test: C equals HEAD, A is behind HEAD,
 * D is ahead of it.
 */
function fixture() {
	const dir = mkdtempSync(join(tmpdir(), "ripwire-state-"));
	git(dir, ["init", "-q", "-b", "main"]);
	git(dir, ["config", "user.email", "t@example.invalid"]);
	git(dir, ["config", "user.name", "fixture"]);
	git(dir, ["commit", "-q", "--allow-empty", "-m", "A"]);
	const A = git(dir, ["rev-parse", "HEAD"]);
	git(dir, ["tag", "v0.0.1"]);
	git(dir, ["commit", "-q", "--allow-empty", "-m", "B"]);
	git(dir, ["commit", "-q", "--allow-empty", "-m", "C"]);
	const C = git(dir, ["rev-parse", "HEAD"]);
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
	assert.equal(answer.state.latestTag, "v0.0.1");
	assert.ok(answer.state.latestTagDate && answer.state.latestTagDate.length > 10, "the tag must carry a date: " + answer.state.latestTagDate);
	assert.deepEqual([answer.state.gapToTag.ahead, answer.state.gapToTag.behind], [0, 0]);
	assert.match(answer.text, /newest tag v0\.0\.1/);
	assert.match(answer.text, /installed vs v0\.0\.1: the same revision/);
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
