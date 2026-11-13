// Holds tools/agent-extensions/repo-index.ts - the pi glue over repo-index-core.js.
// The seam is pi and the child process, never ripwire: the CLI runs for real on a scratch
// fixture repository the test builds, so an invented flag or a wrong pass-through fails here.
//   node --test tools/agent-extensions/

import test from "node:test";
import assert from "node:assert/strict";
import { mkdtempSync, mkdirSync, writeFileSync, readFileSync, rmSync } from "node:fs";
import { spawnSync } from "node:child_process";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { buildTools, makeRunCli, defaultDeps, makeCache, makeWarming } from "./repo-index.ts";
import { toolCost } from "../measure/agent-tool-cost.mjs";

const BINARY = process.env.PIBOT_RIPWIRE_BIN || "ripwire";
const HAVE_CLI = spawnSync(BINARY, ["--version"], { encoding: "utf8" }).status === 0;
const SKIP_CLI = HAVE_CLI ? false : "the ripwire binary is not here, so the CLI parts cannot run";

function text(result) {
	return result.content.map((c) => c.text).join("");
}

function gitEnv(dir) {
	return {
		cwd: dir,
		env: Object.assign({}, process.env, {
			GIT_AUTHOR_NAME: "fixture", GIT_AUTHOR_EMAIL: "fixture@example.invalid",
			GIT_COMMITTER_NAME: "fixture", GIT_COMMITTER_EMAIL: "fixture@example.invalid",
		}),
	};
}

/** A two-file repository, committed, that ripwire indexes in a fraction of a second. */
function fixtureRepo() {
	const dir = mkdtempSync(join(tmpdir(), "repo-index-fixture-"));
	mkdirSync(join(dir, "src"));
	writeFileSync(join(dir, "src", "calc.c"), "int add(int a, int b) {\n\treturn a + b;\n}\n\nint main(void) {\n\treturn add(1, 2);\n}\n");
	writeFileSync(join(dir, "src", "greet.c"), "void greet(void) {\n\treturn;\n}\n");
	spawnSync("git", ["init", "-q", "."], gitEnv(dir));
	spawnSync("git", ["add", "-A"], gitEnv(dir));
	spawnSync("git", ["commit", "-qm", "fixture"], gitEnv(dir));
	return dir;
}

// The tests keep the artifacts they cause out of the machine's real cache directory, and a named
// cacheDir is what lets a test assert the exact path a call carried.
const CACHE_DIR = join(mkdtempSync(join(tmpdir(), "repo-index-cache-")), "c");

function toolsWith(overrides) {
	const deps = Object.assign(defaultDeps(), { cacheDir: CACHE_DIR }, overrides || {});
	const tools = {};
	for (const tool of buildTools(deps)) tools[tool.name] = tool;
	return tools;
}

function emptyRunner() {
	const calls = [];
	return { calls, runCli: async (argv, stdin, timeoutMs) => { calls.push({ argv, stdin, timeoutMs }); return { code: 0, stdout: "answer", stderr: "", killed: false, failedToStart: null }; } };
}

/**
 * A warmer the test closes by hand: spawn() hands out a child whose close or error the caller
 * triggers itself, so nothing here waits on a wall clock (AGENTS.md, "No real time in tests"). The
 * rows of first-index-call-waits-for-warm are the first in this file that need news from a child.
 */
function warmingChildren() {
	const children = [];
	return {
		spawn() {
			const handlers = {};
			const child = { pid: 4242 + children.length, on: (ev, cb) => { handlers[ev] = cb; }, unref() {} };
			children.push({
				child,
				pid: child.pid,
				close: (code) => { if (handlers.close) handlers.close(code); },
				fail: () => { if (handlers.error) handlers.error(new Error("the warmer did not start")); },
			});
			return child;
		},
		last: () => children[children.length - 1],
		get count() { return children.length; },
	};
}

const ANY_DIR = mkdtempSync(join(tmpdir(), "repo-index-any-"));

test("the extension registers exactly the tools it ships, each with a snippet and guidelines that name their tool", () => {
	const tools = toolsWith({});
	assert.deepEqual(Object.keys(tools).sort(), ["repo_edit", "repo_read", "ripwire_state", "ripwire_update"]);
	for (const name of Object.keys(tools)) {
		const tool = tools[name];
		assert.equal(typeof tool.execute, "function", name + " has no execute");
		assert.equal(tool.parameters.type, "object");
		assert.ok(tool.parameters.properties.path || tool.parameters.properties.clone, name + " must name its subject as an argument: path for a repository, clone for the ripwire build");
		assert.ok(typeof tool.promptSnippet === "string" && tool.promptSnippet.length > 20 && !tool.promptSnippet.includes("\n"), name + " snippet must be one line");
		assert.ok(Array.isArray(tool.promptGuidelines) && tool.promptGuidelines.length >= 4, name + " must carry rule bullets");
		for (const bullet of tool.promptGuidelines) {
			// pi appends these bullets to <rules> flat, with no tool name in front: a bullet
			// that says "use this tool" is unreadable to the model.
			assert.ok(bullet.includes(name), name + " carries a bullet that does not name it: " + bullet);
			assert.equal(/^\s*(use|for) this tool/i.test(bullet), false, "a bullet must not say 'this tool': " + bullet);
		}
	}
});

test("repo_read answers an orientation question and a symbol asked by file:line, against the real index", { skip: SKIP_CLI }, async () => {
	const dir = fixtureRepo();
	try {
		const tools = toolsWith({});
		const orient = await tools.repo_read.execute("t1", { path: dir, verb: "orientation", args: { task: "change the function that adds" } });
		assert.equal(orient.details.answered, 1, text(orient));
		assert.equal(orient.details.failed, 0);
		assert.ok(text(orient).includes("add"), "the task lens must name the symbol the fixture has");

		const seed = await tools.repo_read.execute("t2", { path: dir, verb: "line_context", args: { location: "src/calc.c:6" } });
		assert.equal(seed.details.answered, 1, text(seed));
		assert.equal(seed.details.failed, 0);
		assert.ok(text(seed).includes("main"), "line 6 of the fixture is inside main; the answer must say so");
	} finally {
		rmSync(dir, { recursive: true, force: true });
	}
});

test("a sweep answers its parts in order and names the failed one without discarding the rest", { skip: SKIP_CLI }, async () => {
	const dir = fixtureRepo();
	try {
		const tools = toolsWith({});
		const sweep = await tools.repo_read.execute("t3", {
			path: dir,
			calls: [
				{ verb: "orientation", args: { task: "change add" } },
				{ verb: "callers", args: { symbol: "add" } },
				{ verb: "uses", args: { symbol: "add" } },
				{ verb: "line_context", args: { location: "src/greet.c:1" } },
				{ verb: "calllerrs", args: { symbol: "add" } },
			],
		});
		const body = text(sweep);
		assert.equal(sweep.details.lookups, 5);
		assert.equal(sweep.details.answered, 4, "four good lookups must be answered; the answer was:\n" + body);
		assert.equal(sweep.details.failed, 1);
		assert.ok(body.includes("part 1 of 5"), body);
		assert.ok(body.includes("part 5 of 5"), body);
		assert.ok(body.indexOf("part 1 of 5") < body.indexOf("part 5 of 5"), "the order of the answer is the order of the request");
		assert.match(body, /calllerrs.*REFUSED/s, "the bogus fifth must be marked refused where it sits");
		assert.ok(body.includes("callers"), "an unknown verb must answer with the verbs it knows");
		assert.match(body, /5 lookups: 4 answered, 1 refused/, body);
	} finally {
		rmSync(dir, { recursive: true, force: true });
	}
});

test("a sweep that would overflow the bound keeps every part and shrinks each one", async () => {
	const calls = [];
	for (let i = 0; i < 5; i += 1) calls.push({ verb: "callers", args: { symbol: "f" + i } });
	// Each lookup answers with 100 KB: five parts must still arrive inside one bound of 6000 bytes.
	const bigRunner = async () => ({ code: 0, stdout: "y".repeat(100000), stderr: "", killed: false, failedToStart: null });
	const tools = toolsWith({ runCli: bigRunner, maxAnswerBytes: 6000 });
	const big = await tools.repo_read.execute("t5", { path: ANY_DIR, calls });
	const bigBody = text(big);
	assert.equal(big.details.answered, 5, "a part that was cut is still an answered part");
	assert.ok(Buffer.byteLength(bigBody, "utf8") <= 6000, "the whole answer stays inside the bound: " + Buffer.byteLength(bigBody, "utf8"));
	for (let i = 0; i < 5; i += 1) assert.ok(bigBody.includes("symbol=f" + i) || bigBody.includes("f" + i), "part " + i + " vanished from the answer");
	assert.ok(bigBody.includes("dropped"), "a cut part must say what was dropped");
	assert.ok(bigBody.includes("--limit"), "the line must say how to page what was cut");
});

test("a path that is not a repository directory is refused before anything is started", async () => {
	const runner = emptyRunner();
	const tools = toolsWith({ runCli: runner.runCli });
	const r = await tools.repo_read.execute("t6", { path: join(ANY_DIR, "no-such-repo"), verb: "callers", args: { symbol: "f" } });
	assert.equal(r.details.refused, true);
	assert.match(text(r), /repository directory/);
	assert.equal(runner.calls.length, 0, "nothing may be started for a path that does not exist");
});

test("an unknown verb is answered by the module, not by the CLI", async () => {
	const runner = emptyRunner();
	const tools = toolsWith({ runCli: runner.runCli });
	const r = await tools.repo_read.execute("t7", { path: ANY_DIR, verb: "find_symbol", args: { symbol: "f" } });
	assert.match(text(r), /unknown verb/);
	assert.ok(text(r).includes("callers"), "the answer must list the verbs that do exist");
	assert.equal(runner.calls.length, 0, "the CLI must not be started for a request the module can refuse");
});

test("repo_edit replaces one definition and leaves every byte outside its span identical", { skip: SKIP_CLI }, async () => {
	const dir = fixtureRepo();
	try {
		const file = join(dir, "src", "calc.c");
		const before = readFileSync(file);
		const tools = toolsWith({});
		const payload = "int add(int a, int b) {\n\treturn a + b + 1;\n}\n";
		const r = await tools.repo_edit.execute("t8", { path: dir, verb: "replace_body", symbol: "add", payload, skip_post_check: true });
		const after = readFileSync(file);
		const expected = Buffer.from(before.toString("utf8").replace("int add(int a, int b) {\n\treturn a + b;\n}", payload.replace(/\n+$/, "")), "utf8");
		assert.equal(r.details.refused, false, text(r));
		assert.ok(after.equals(expected), "every byte outside the definition span must be untouched:\n" + after.toString("utf8"));
		assert.match(text(r), /applied/);
	} finally {
		rmSync(dir, { recursive: true, force: true });
	}
});

test("an ambiguous address writes nothing and hands its candidate list to the agent verbatim", { skip: SKIP_CLI }, async () => {
	const dir = fixtureRepo();
	try {
		writeFileSync(join(dir, "src", "a.c"), "int dup(void) {\n\treturn 0;\n}\n");
		writeFileSync(join(dir, "src", "b.c"), "int dup(void) {\n\treturn 1;\n}\n");
		const a = readFileSync(join(dir, "src", "a.c"));
		const b = readFileSync(join(dir, "src", "b.c"));
		const tools = toolsWith({});
		const r = await tools.repo_edit.execute("t9", { path: dir, verb: "replace_body", symbol: "dup", payload: "int dup(void) {\n\treturn 2;\n}\n", skip_post_check: true });
		assert.equal(r.details.refused, true, "an ambiguous address must not report success");
		assert.match(text(r), /ambiguous/);
		assert.ok(text(r).includes("src/a.c") && text(r).includes("src/b.c"), "the candidates must reach the agent: " + text(r));
		assert.ok(readFileSync(join(dir, "src", "a.c")).equals(a), "a refused edit must not write a byte");
		assert.ok(readFileSync(join(dir, "src", "b.c")).equals(b), "a refused edit must not write a byte");
	} finally {
		rmSync(dir, { recursive: true, force: true });
	}
});

test("an empty payload is refused without starting the CLI, so it can never read as a deletion", async () => {
	const runner = emptyRunner();
	const tools = toolsWith({ runCli: runner.runCli });
	const r = await tools.repo_edit.execute("t10", { path: ANY_DIR, verb: "replace_body", symbol: "f", payload: "" });
	assert.equal(r.details.refused, true);
	assert.match(text(r), /needs "payload"|never be read as deleting/);
	assert.equal(runner.calls.length, 0);
});

test("the CLI's own refusal words reach the agent unchanged, stale index included", async () => {
	const refusal = "ripwire: the index is stale (call any read verb first); nothing was written";
	const tools = toolsWith({ runCli: async () => ({ code: 1, stdout: "", stderr: refusal, killed: false, failedToStart: null }) });
	const r = await tools.repo_edit.execute("t11", { path: ANY_DIR, verb: "replace_body", symbol: "f", payload: "int f(void) {}" });
	assert.equal(r.details.refused, true);
	assert.ok(text(r).includes(refusal), "the refusal must arrive as the CLI wrote it, not paraphrased");
	assert.match(text(r), /exit 1/);
});

test("a call that outlives its bound is stopped, and the answer says so", async () => {
	const ran = await makeRunCli("sleep")(["5"], undefined, 100);
	assert.equal(ran.killed, true, "the child must be stopped at the bound");
});

test("an aborted call stops the child process", async () => {
	const ac = new AbortController();
	setTimeout(() => ac.abort(), 50);
	const ran = await makeRunCli("sleep")(["5"], undefined, 5000, ac.signal);
	assert.equal(ran.killed, true, "a cancelled tool call must not leave a process behind");
});

test("a missing binary is an answer, not an exception", async () => {
	const ran = await makeRunCli("repo-index-no-such-binary")(["--version"], undefined, 1000);
	assert.notEqual(ran.failedToStart, null, "the tool must report that the CLI did not start");
	const tools = toolsWith({ runCli: async () => ({ code: null, stdout: "", stderr: "", killed: false, failedToStart: "ENOENT repo-index-no-such-binary" }) });
	const r = await tools.repo_read.execute("t12", { path: ANY_DIR, verb: "callers", args: { symbol: "f" } });
	assert.equal(r.details.failed, 1, "the call answered, and what it answered is a failure");
	assert.equal(r.details.answered, 0);
	assert.match(text(r), /did not start/);
});

test("a call naming no repository is aimed at the working directory's own, and asked of the CLI once", async () => {
	const dir = fixtureRepo();
	const runner = emptyRunner();
	let askedOf = 0;
	const tools = toolsWith({ ...runner, repoRoot: async () => { askedOf++; return dir; } });
	const out = await tools.repo_read.execute("t-nopath", { verb: "callers", args: { symbol: "add" } });
	assert.equal(askedOf, 1, "the tool resolved the repository once per call");
	assert.equal(runner.calls.length, 1, "one CLI run, aimed where the working directory points");
	assert.equal(runner.calls[0].argv[0], dir, "the repository the CLI was given: " + JSON.stringify(runner.calls[0].argv));
	assert.notEqual(out.details && out.details.refused, true, text(out));
	rmSync(dir, { recursive: true, force: true });
});

test("a repository named by the caller still wins over the working directory", async () => {
	const here = fixtureRepo();
	const there = fixtureRepo();
	const runner = emptyRunner();
	const tools = toolsWith({ ...runner, repoRoot: async () => here });
	await tools.repo_read.execute("t-named", { path: there, verb: "callers", args: { symbol: "add" } });
	assert.equal(runner.calls[0].argv[0], there, "the caller's repository is the one asked");
	rmSync(here, { recursive: true, force: true });
	rmSync(there, { recursive: true, force: true });
});

test("a working directory inside no repository is refused with the reason named, and no child starts", async () => {
	const runner = emptyRunner();
	const tools = toolsWith({ ...runner, repoRoot: async () => "" });
	const out = await tools.repo_read.execute("t-norepo", { verb: "callers", args: { symbol: "add" } });
	assert.match(text(out), /sits in no git repository/);
	assert.equal(runner.calls.length, 0, "a refusal the tool can see never reaches the CLI");
});

test("the default repository is the git toplevel of the working directory", async () => {
	const { spawnSync } = await import("node:child_process");
	const { existsSync } = await import("node:fs");
	const probe = spawnSync("git", ["rev-parse", "--show-toplevel"], { encoding: "utf8" });
	const root = await defaultDeps().repoRoot();
	if (probe.status !== 0) {
		assert.equal(root, "", "outside a repository the answer is an empty string, which the tool turns into a named refusal");
		return;
	}
	assert.equal(root, probe.stdout.trim().split("\n")[0]);
	assert.ok(existsSync(root), "and it is a directory that exists");
});

test("ripgwire's format legend never reaches the agent", { skip: SKIP_CLI }, async () => {
	const dir = fixtureRepo();
	const tools = toolsWith({});
	const out = await tools.repo_read.execute("t-legend", { path: dir, verb: "callers", args: { symbol: "add" } });
	const body = text(out);
	assert.ok(!body.includes("<!--"), "no legend in the answer: " + body.slice(0, 300));
	assert.ok(body.includes("add"), "the answer itself is still there: " + body.slice(0, 300));
	const mapped = await tools.repo_read.execute("t-legend-kept", { path: dir, verb: "file_map" });
	assert.ok(text(mapped).includes("<!--"), "file_map keeps its legend: there the map is the payload");
	rmSync(dir, { recursive: true, force: true });
});

// The 0.6.10 contract, live against the real index: a caller may ask a text verb for JSON and for a
// page, and ripwire answers neither by ignoring the knob quietly - it exits 1 and the answer is gone.
// Both knobs come off the call, the answer still arrives, and the answer names what came off.
test("a text verb asked for JSON and a page still answers, and names the knobs it dropped", { skip: SKIP_CLI }, async () => {
	const dir = fixtureRepo();
	try {
		const tools = toolsWith({});
		const ran = await tools.repo_read.execute("t-drop", {
			path: dir,
			verb: "symbol",
			args: { symbol: "add" },
			shape: { machine: true, limit: 2 },
		});
		const body = text(ran);
		assert.equal(ran.details.answered, 1, body);
		assert.equal(body.startsWith("REFUSED"), false, `the drop must not cost the answer:\n${body}`);
		assert.match(body, /note: machine: --around answers in text/, body);
		assert.match(body, /note: limit: --around has no page/, body);
	} finally {
		rmSync(dir, { recursive: true, force: true });
	}
});

// rank_top is a third measured case, and the live probe that found it cost an answer: asked of
// verb search with shape rank_top, the tool part came back saying
//   REFUSED (exit 1): ripwire: --top-k narrows only ...
// (2026-11-08). The set below is every read verb probed with --top-k=2 against this build that
// evening; the ones listed here exit 1 and lose the answer, the rest read it or say so in text.
test("rank_top is dropped and named on the verbs whose call --top-k refuses, and still sent where it is read", async () => {
	const runner = emptyRunner();
	const tools = toolsWith({ ...runner });
	const refuses = ["callers", "callees", "uses", "definitions", "reach", "search", "file_map", "people", "cochange", "locate_name", "doc_mentions", "deletable", "external_surface", "call_path", "check_claim", "quality_baseline"];
	for (const verb of refuses) {
		const noArgs = ["file_map", "external_surface", "quality_baseline", "people", "cochange"].includes(verb);
		const argsByVerb = { definitions: { names: "Manager" }, check_claim: { claim: "Manager exists in the index" }, call_path: { endpoints: "Manager Manager" }, search: { pattern: "Manager" }, locate_name: { name: "Manager" } };
		const args = noArgs ? undefined : (argsByVerb[verb] ?? { symbol: "Manager" });
		const asked = { verb, ...(args ? { args } : {}), shape: { rank_top: 7 } };
		const out = await tools.repo_read.execute("tk-" + verb, { path: ANY_DIR, ...asked });
		const argv = runner.calls[runner.calls.length - 1].argv;
		assert.equal(argv.some((t) => t.startsWith("--top-k")), false, verb + " must not be sent --top-k: this build exits 1 on it and the answer is lost");
		assert.match(text(out), /note: rank_top: --top-k is refused by /, verb + " has to say what was dropped: " + text(out));
	}
	for (const verb of ["orientation", "outline", "fetch_body", "line_context", "docs_recall", "imitate"]) {
		const asked = verb === "orientation" || verb === "docs_recall" || verb === "imitate"
			? { verb, args: { task: "t" }, shape: { rank_top: 7 } }
			: { verb, args: { symbol: "Manager" }, shape: { rank_top: 7 } };
		const out = await tools.repo_read.execute("tkok-" + verb, { path: ANY_DIR, ...asked });
		const argv = runner.calls[runner.calls.length - 1].argv;
		assert.ok(argv.includes("--top-k=7"), verb + " reads --top-k and must keep it: " + JSON.stringify(argv));
		assert.equal(text(out).includes("rank_top"), false, verb + " kept the knob, so there is nothing to say: " + text(out));
	}
});


// ---------------------------------------------------------------------------
// The cache path, the warming, the cold bound and the byte ceilings of the declarations.
// Rows 1.1, 1.2, 1.3, 2.1 and 5.6 of openspec/changes/the-index-is-warmed-and-the-agent-is-told.
// ---------------------------------------------------------------------------

test("every call names the cache of its own root, and the directory is made before the CLI is started", async () => {
	const one = mkdtempSync(join(tmpdir(), "repo-index-root-"));
	const two = mkdtempSync(join(tmpdir(), "repo-index-root-"));
	const order = [];
	const calls = [];
	const tools = toolsWith({
		ensureCacheDir: (dir) => order.push("mkdir " + dir),
		runCli: async (argv, stdin, timeoutMs) => { order.push("cli"); calls.push({ argv, stdin, timeoutMs }); return { code: 0, stdout: "answer", stderr: "", killed: false, failedToStart: null }; },
	});
	const argOf = (i) => calls[i].argv.find((t) => t.startsWith("--cache="));
	const first = await tools.repo_read.execute("cache1", { path: one, verb: "callers", args: { symbol: "f" } });
	await tools.repo_read.execute("cache2", { path: one, verb: "callers", args: { symbol: "f" } });
	await tools.repo_read.execute("cache3", { path: two, verb: "callers", args: { symbol: "f" } });
	try {
		assert.ok(argOf(0), "a call that does not name its cache leaves the artifact to a temp tree: " + JSON.stringify(calls[0].argv));
		assert.equal(calls[0].argv[1], argOf(0), "the cache is named right behind the repository, before any verb flag");
		assert.equal(argOf(0).startsWith("--cache=" + CACHE_DIR + "/"), true, "under the directory this tool owns: " + argOf(0));
		assert.equal(argOf(1), argOf(0), "one root, one artifact, over and over");
		assert.notEqual(argOf(2), argOf(0), "two roots must not read each other's artifact");
		assert.equal(first.details.cachePath, argOf(0).slice("--cache=".length), "the answer says which artifact it read");
		// Made again for the second root, and that repetition is the point: a directory something outside
		// this process removed is repaired before the next call rather than refused, and ripwire answers a
		// --cache whose parent is missing with a refusal that names the missing directory.
		assert.deepEqual(order, ["mkdir " + CACHE_DIR, "cli", "cli", "mkdir " + CACHE_DIR, "cli"], "no CLI run is ever the first thing this tool does about the cache directory of a root");
	} finally {
		rmSync(one, { recursive: true, force: true });
		rmSync(two, { recursive: true, force: true });
	}
});

test("a cache that cannot be named is a named refusal, and nothing is started on somebody else's cache", async () => {
	const runner = emptyRunner();
	const tools = toolsWith({ ...runner, cacheDir: "", home: "" });
	const out = await tools.repo_read.execute("cache-bad", { path: ANY_DIR, verb: "callers", args: { symbol: "f" } });
	assert.equal(out.details.refused, true);
	assert.match(text(out), /no absolute directory to hold the index/);
	assert.equal(runner.calls.length, 0, "a call with nowhere to put its artifact must not run at all");
});

test("a call past its cold-parse bound names the bound on its first line; a call inside it says nothing", async () => {
	// D3 in practice: the bound arrives as an argument, so this test costs milliseconds and never sits
	// through a parse. Three milliseconds of a real call are enough to outlive a one-millisecond bound.
	const slowRunner = async () => {
		await new Promise((resolve) => setTimeout(resolve, 3));
		return { code: 0, stdout: "answer", stderr: "", killed: false, failedToStart: null };
	};
	const crossed = await toolsWith({ runCli: slowRunner, parseBoundMs: 1 }).repo_read.execute("cold", { path: ANY_DIR, verb: "callers", args: { symbol: "f" } });
	const body = text(crossed);
	assert.match(body, /^note: this answer took \d+ ms, past the 1 ms bound/, body);
	assert.ok(body.split("\n")[0].includes(CACHE_DIR), "the line names the cache whose build it may have been: " + body.split("\n")[0]);
	assert.ok(body.includes("answer"), "the note does not eat the answer");
	const inside = await toolsWith({ runCli: slowRunner, parseBoundMs: 1000000 }).repo_read.execute("warm", { path: ANY_DIR, verb: "callers", args: { symbol: "f" } });
	assert.equal(text(inside).includes("bound"), false, "a warm answer is not annotated: " + text(inside));
	assert.equal(text(inside).includes("note:"), false, text(inside));
});

test("the environment decides whether this process warms anything, and defaultDeps is where it is read", () => {
	const was = process.env.PIBOT_RIPWIRE_WARM;
	try {
		process.env.PIBOT_RIPWIRE_WARM = "0";
		assert.equal(defaultDeps().warm, false, "PIBOT_RIPWIRE_WARM=0 turns warming off at the door");
		process.env.PIBOT_RIPWIRE_WARM = "1";
		assert.equal(defaultDeps().warm, true, "any other value leaves warming on");
		delete process.env.PIBOT_RIPWIRE_WARM;
		assert.equal(defaultDeps().warm, true, "unset means on");
	} finally {
		if (was === undefined) delete process.env.PIBOT_RIPWIRE_WARM;
		else process.env.PIBOT_RIPWIRE_WARM = was;
	}
});

test("the warming runs once per root per process, is not detached, unrefs its child, and starts nothing when refused", () => {
	const spawned = [];
	const spawnChild = (binary, argv, opts) => {
		const child = { events: [], unrefCalls: 0, on(ev) { child.events.push(ev); }, unref() { child.unrefCalls += 1; } };
		spawned.push({ binary, argv, opts, child });
		return child;
	};
	const deps = Object.assign(defaultDeps(), { cacheDir: CACHE_DIR, spawnChild });
	const warming = makeWarming(deps, makeCache(deps));
	const started = warming.start(ANY_DIR);
	assert.equal(spawned.length, 1, "one warming per root per process");
	assert.equal(warming.start(ANY_DIR), null, "a second request for the same root starts nothing");
	assert.equal(spawned.length, 1, "still one process");
	assert.ok(started && started.unrefCalls === 1, "the child is unref'd: nothing in this process waits for it");
	const { binary, argv, opts, child } = spawned[0];
	assert.equal(binary, deps.binary, "the warming asks the same CLI the calls ask");
	assert.equal(argv[0], ANY_DIR, "and asks it about the root this process sits in");
	assert.equal(argv.includes("--tree"), true, "the warming is a whole-tree pass: " + JSON.stringify(argv));
	assert.ok(argv.some((t) => t.startsWith("--cache=")), "it warms the very artifact the calls will read: " + JSON.stringify(argv));
	assert.equal("detached" in opts, false, "a detached parser would outlive the drain and eat a core next to the local model: " + JSON.stringify(opts));
	assert.notEqual(opts.detached, true, "detached:false would be the same promise, spelled");
	assert.equal(opts.shell, false, "argv goes to the binary as built, never through a shell");
	assert.equal(opts.stdio, "ignore", "nobody reads the warming's output");
	assert.ok(child.events.includes("error"), "a child that fails to start must have a listener, or its error is uncaught");
	// A request the module refuses never reaches the machine.
	const refusedDeps = Object.assign(defaultDeps(), { cacheDir: "", home: "", spawnChild });
	assert.equal(makeWarming(refusedDeps, makeCache(refusedDeps)).start(ANY_DIR), null);
	assert.equal(spawned.length, 1, "a root with nowhere to put its artifact starts no process");
	// Switched off means no process at all; that the calls still work is the next test's question.
	const offDeps = Object.assign(defaultDeps(), { cacheDir: CACHE_DIR, warm: false, spawnChild });
	assert.equal(makeWarming(offDeps, makeCache(offDeps)).start(ANY_DIR), null, "warm=false starts nothing");
	assert.equal(spawned.length, 1, "off means off");
});

test("the first answer says what this process did about warming, states the bound, and no second answer repeats it", async () => {
	const dir = mkdtempSync(join(tmpdir(), "repo-index-warm-"));
	const runner = emptyRunner();
	const cache = makeCache(Object.assign(defaultDeps(), { cacheDir: CACHE_DIR }, runner));
	// A warmer the test closes by hand: the contract under test is that a first call waits for the
	// warming and answers from the cache it left, so the test decides when the warming reports - a wall
	// clock would be the repository rule broken (AGENTS.md, "No real time in tests").
	const children = warmingChildren();
	const deps = Object.assign(defaultDeps(), { cacheDir: CACHE_DIR }, runner, { spawnChild: () => children.spawn() });
	const warming = makeWarming(deps, cache);
	const tools = {};
	for (const tool of buildTools(deps, { cache, warming })) tools[tool.name] = tool;
	assert.ok(warming.start(dir), "the warming actually started a process");
	children.last().close(0);
	const first = text(await tools.repo_read.execute("id", { path: dir, verb: "file_map" }));
	// The reader is told both what the process did and what a first call may cost: the bound sits in the
	// sentence because a reader watching a slow first call has to know what is being waited for.
	assert.match(first, /started warming its own repository index in the background/, "the reader is told what the process did: " + first);
	assert.match(first, /waits for it up to 12\.0 s/, "the bound the first call honours is stated: " + first);
	assert.equal(runner.calls.length, 1, "the call ran once, after the warming reported");
	const second = text(await tools.repo_read.execute("id2", { path: dir, verb: "file_map" }));
	assert.equal(second.includes("started warming"), false, "the fact is about the process, so the process says it once: " + second);
});
test("the warming line is paid once per process, on either surface, and an off warming says so", async () => {
	const quiet = async () => ({ code: 0, stdout: "answer", stderr: "", killed: false, failedToStart: null });
	const dir = mkdtempSync(join(tmpdir(), "repo-index-warm-line-"));
	const children = warmingChildren();
	const deps = Object.assign(defaultDeps(), { cacheDir: CACHE_DIR, runCli: quiet }, { spawnChild: () => children.spawn() });
	const cache = makeCache(deps);
	const warming = makeWarming(deps, cache);
	const tools = {};
	for (const tool of buildTools(deps, { cache, warming })) tools[tool.name] = tool;
	assert.ok(warming.start(dir), "a started warming is what the first answer reports");
	children.last().close(0);
	const first = await tools.repo_read.execute("warm1", { path: dir, verb: "callers", args: { symbol: "f" } });
	assert.equal(first.details.warmLine, true, "the answer says out loud that it carried the line");
	const second = await tools.repo_read.execute("warm2", { path: dir, verb: "callers", args: { symbol: "f" } });
	assert.equal(text(second).includes("started warming"), false, "one line per process, not one per call: " + text(second));
	assert.equal(second.details.warmLine, false);
	// The same debt, on the other surface: whichever call comes first pays it, once.
	const offDeps = Object.assign(defaultDeps(), { cacheDir: CACHE_DIR, runCli: quiet, warm: false, spawnChild: () => ({ on() {}, unref() {} }) });
	const offCache = makeCache(offDeps);
	const offWarming = makeWarming(offDeps, offCache);
	offWarming.start(dir);
	const offTools = {};
	for (const tool of buildTools(offDeps, { cache: offCache, warming: offWarming })) offTools[tool.name] = tool;
	const edit = await offTools.repo_edit.execute("warmedit", { path: dir, verb: "replace_body", symbol: "f", payload: "int f(void) {}" });
	assert.match(text(edit), /PIBOT_RIPWIRE_WARM=0/, "a switched-off warming is said once too: " + text(edit));
	const againEdit = await offTools.repo_edit.execute("warmedit2", { path: dir, verb: "replace_body", symbol: "f", payload: "int f(void) {}" });
	assert.equal(text(againEdit).includes("PIBOT_RIPWIRE_WARM"), false, text(againEdit));
});

// ---- rows 1.1-1.5 of first-index-call-waits-for-warm -------------------------------------------
// The bound is an argument and the timer is handed in (AGENTS.md, "No real time in tests"): these
// tests name their bound in milliseconds and decide themselves when a wait ends, by closing the
// warming child, so none of them sits through the production twelve seconds.
const MILLISECONDS = (n) => n;

function warmingFixture(overrides) {
	const runner = emptyRunner();
	const children = warmingChildren();
	const deps = Object.assign(defaultDeps(), { cacheDir: CACHE_DIR }, runner, {
		spawnChild: () => children.spawn(),
		// A timer that never fires: closing the child is what ends a wait in these tests.
		after: () => new Promise(() => {}),
	}, overrides || {});
	const cache = makeCache(deps);
	const warming = makeWarming(deps, cache);
	const tools = {};
	for (const tool of buildTools(deps, { cache, warming })) tools[tool.name] = tool;
	return { deps, cache, warming, tools, runner, children };
}

test("a call during a running warm waits and spawns no second parse", async () => {
	const dir = mkdtempSync(join(tmpdir(), "repo-index-wait-"));
	const f = warmingFixture({});
	f.warming.start(dir);
	const call = f.tools.repo_read.execute("wait1", { path: dir, verb: "file_map" });
	await new Promise((r) => setImmediate(r));
	assert.equal(f.runner.calls.length, 0, "the call had not reached the CLI while the warming had not reported");
	assert.equal(f.children.count, 1, "and it started no second parse of the same tree");
	f.children.last().close(0);
	const answer = await call;
	assert.equal(f.runner.calls.length, 1, "it answers by its own run once the cache the warming filled exists");
	assert.ok(text(answer).includes("answer"), "the answer arrived: " + text(answer));
});

test("the wait refuses at the bound the test gave it", async () => {
	const dir = mkdtempSync(join(tmpdir(), "repo-index-bound-"));
	// The row's Milliseconds(1): a bound crossed on a resolved promise, not on a wall clock. The
	// production default (core.DEFAULT_WARM_WAIT_MS, 12 000 ms) stays behind it, under
	// PIBOT_RIPWIRE_WARM_WAIT_MS.
	const f = warmingFixture({ warmWaitMs: MILLISECONDS(1), after: async () => "timeout" });
	f.warming.start(dir);
	const answer = await f.tools.repo_read.execute("bound1", { path: dir, verb: "file_map" });
	assert.equal(answer.details.refused, true, "the call refused rather than parsing the tree a second time");
	assert.equal(answer.details.gaveUpOnWarmWait, true, "and says which wait it gave up on");
	assert.equal(f.runner.calls.length, 0, "no parse was started, which is what the refusal says");
});

test("the refusal says what it gave up on", async () => {
	const dir = mkdtempSync(join(tmpdir(), "repo-index-refusal-"));
	const f = warmingFixture({ warmWaitMs: MILLISECONDS(1), after: async () => "timeout" });
	f.warming.start(dir);
	const answer = await f.tools.repo_read.execute("refuse1", { path: dir, verb: "outline", args: { symbol: "main" } });
	const said = text(answer);
	const cachePath = f.cache(dir).path;
	// Row 1.3, the five parts by name. Missing any one of them the caller cannot decide between
	// retrying the call, lowering the bound, and going back to grep - which is the whole point.
	assert.match(said, /repo_read outline/, "1. the action it gave up on: " + said);
	assert.ok(said.includes(cachePath), "2. the cache path: " + said);
	assert.match(said, /pid 4242/, "3. the warming pid: " + said);
	assert.match(said, /waited \d+ ms/, "4. the time it waited: " + said);
	assert.match(said, /no parse was started/i, "5. and that nothing was parsed: " + said);
});

test("concurrent calls share one warming", async () => {
	const dir = mkdtempSync(join(tmpdir(), "repo-index-share-"));
	const f = warmingFixture({});
	f.warming.start(dir);
	const readCall = f.tools.repo_read.execute("share1", { path: dir, verb: "file_map" });
	const editCall = f.tools.repo_edit.execute("share2", { path: dir, verb: "replace_body", symbol: "main", payload: "int main(void) { return 0; }" });
	await new Promise((r) => setImmediate(r));
	assert.equal(f.children.count, 1, "two calls, one warming child, and neither spawned another parse");
	assert.equal(f.runner.calls.length, 0, "and neither reached the CLI before the warming reported");
	f.children.last().close(0);
	await Promise.all([readCall, editCall]);
	assert.equal(f.children.count, 1, "still one after both were answered");
});

test("a dead warming is told, not hidden", async () => {
	const dir = mkdtempSync(join(tmpdir(), "repo-index-dead-"));
	const f = warmingFixture({});
	f.warming.start(dir);
	const firstCall = f.tools.repo_read.execute("dead1", { path: dir, verb: "file_map" });
	const otherCall = f.tools.repo_read.execute("dead2", { path: dir, verb: "callers", args: { symbol: "main" } });
	await new Promise((r) => setImmediate(r));
	f.children.last().close(1); // the warming exits nonzero
	const said = text(await firstCall);
	// The sentence row 1.5 asks for: the caller learns the warming died and that this call parsed
	// instead, rather than reading a slow answer as a cold cache it should have waited for.
	assert.match(said, /the background warming .*died with exit 1/, "the death is told: " + said);
	assert.match(said, /ran the index itself/, "and the recovery is named: " + said);
	assert.equal(f.runner.calls.length, 1, "exactly one call ran the parse itself");
	const refused = text(await otherCall);
	assert.match(refused, /only one call per process may re-run the parse itself/, refused);
	assert.equal(f.runner.calls.length, 1, "the other waiter piled no second parse on top");
	// The last clause of the row: a later call may warm the root again. The dead record does not
	// haunt the process for the rest of its life.
	assert.ok(f.warming.start(dir), "a later warming of the same root is allowed after a dead one");
	assert.equal(f.children.count, 2, "the second spawn the row names is that fresh warming");
});

// Row 5.6: a codemode script reaches a registered tool as `tools.<name>.execute(id, params)`, and
// that is the whole surface it needs. Held as a test, because a live run only proves that one tool
// was visible to one process at one moment.
test("both surfaces answer a caller that reaches them the way codemode does, content and details included", async () => {
	const runner = emptyRunner();
	const tools = toolsWith({ ...runner });
	for (const name of ["repo_read", "repo_edit"]) {
		const tool = tools[name];
		assert.equal(typeof tool.execute, "function", name + " must hand execute to a script caller");
		assert.equal(typeof tool.name, "string", name + " must be reachable by name");
		assert.equal(tool.parameters.type, "object", name + " must declare the arguments a script caller passes");
	}
	const read = await tools.repo_read.execute("script1", { path: ANY_DIR, verb: "callers", args: { symbol: "Manager" } });
	assert.ok(Array.isArray(read.content) && read.content.length > 0, "content[] is what a script caller reads");
	assert.ok(read.content.every((part) => part.type === "text" && typeof part.text === "string"), JSON.stringify(read.content));
	assert.equal(typeof read.details, "object", "details is what a script caller counts");
	const sweep = await tools.repo_read.execute("script2", { path: ANY_DIR, calls: [{ verb: "callers", args: { symbol: "Manager" } }, { verb: "uses", args: { symbol: "Client" } }] });
	assert.equal(sweep.details.lookups, 2, "one entry for a list of lookups, so a script caller asks twice in one round trip");
	assert.equal(runner.calls.length, 3, "2 + 1 CLI runs");
	const edit = await tools.repo_edit.execute("script3", { path: ANY_DIR, verb: "replace_body", symbol: "f", payload: "int f(void) {}" });
	assert.equal(edit.details.refused, false, text(edit));
});


// ---------------------------------------------------------------------------
// The shape a caller outside the module uses. Found live, 2026-11-08: a codemode script asked
// repo_read for a calls array alone and pi's own validator answered
//   Validation failed for tool "repo_read": - verb: missing
// before the tool's code ever ran. A parameter the schema requires is a promise to every caller,
// so the promise is held here as a test, not in a comment.
// ---------------------------------------------------------------------------

test("a calls-only request survives the harness validator, because the schema does not demand verb", () => {
	const read = toolsWith({}).repo_read.parameters;
	assert.equal(Array.isArray(read.required), true, "required is a list the harness validates against");
	assert.equal(read.required.includes("verb"), false, "a schema that requires verb refuses the calls array it advertises: " + JSON.stringify(read.required));
	assert.equal(read.required.includes("path"), false, "path stays optional: leaving it out asks the repository the process sits in");
	assert.deepEqual(read.properties.calls.items.required, ["verb"], "inside the list every entry still names its own verb");
	assert.equal(read.properties.verb.enum.length > 1, true, "and the single-lookup shape stays offered");
});

test("neither a verb nor a calls list is a named refusal, and a calls list alone is answered", async () => {
	const runner = emptyRunner();
	const tools = toolsWith({ ...runner });
	const neither = await tools.repo_read.execute("no-verb", { path: ANY_DIR });
	assert.equal(neither.details.refused, true);
	assert.match(text(neither), /give one verb, or a calls array/, text(neither));
	assert.ok(Array.isArray(neither.details.verbs) && neither.details.verbs.length > 1, "the refusal brings the verbs with it");
	assert.equal(runner.calls.length, 0, "a request that names nothing must not start the CLI");
	const only = await tools.repo_read.execute("calls-only", { path: ANY_DIR, calls: [{ verb: "callers", args: { symbol: "f" } }, { verb: "uses", args: { symbol: "g" } }] });
	assert.equal(only.details.answered, 2, text(only));
});
// The byte ceilings of the four declarations, measured in this run by the rule the measuring script
// owns (tools/measure/agent-tool-cost.mjs against the repository copy). 2026-11-10, the change
// tool-search-names-the-index-tools-for-code-tasks: repo_read 5239 (desc 706, schema 3160, guidelines
// 1227 in 7 bullets), repo_edit 2497 (desc 623, schema 1000, guidelines 741), ripwire_state 1395,
// ripwire_update 1334, total 10465 over 4 tools. The +1415 B buys discovery: pi's search index reads
// the description and the schema's descriptions and property names and nothing else, so the words that
// make an agent find these tools for a code task - where a name is defined, who calls it, what a change
// breaks, replace one body - had to go into those two fields (before: desc 326 and 180; the tools ranked
// 8th or were absent for the queries in the change's table). The ceilings below are those measurements
// rounded up by 1-5 B. Growing past a ceiling here means re-measuring, not rounding the ceiling.
const MAX_PROMPT_BYTES = { repo_read: 5240, repo_edit: 2500, ripwire_state: 1395, ripwire_update: 1334, total: 10470 };

test("MAX_PROMPT_BYTES: the routing between the index and a literal search sits in the description, at the measured size", () => {
	const tools = toolsWith({});
	let sum = 0;
	for (const name of ["repo_read", "repo_edit", "ripwire_state", "ripwire_update"]) {
		const cost = toolCost(tools[name]);
		sum += cost.total;
		assert.ok(cost.total <= MAX_PROMPT_BYTES[name], name + " costs " + cost.total + " B, over the measured " + MAX_PROMPT_BYTES[name] + " B: re-measure with tools/measure/agent-tool-cost.mjs and say so in the row");
	}
	assert.ok(sum <= MAX_PROMPT_BYTES.total, "the four together cost " + sum + " B, over the measured " + MAX_PROMPT_BYTES.total + " B");
	// The description carries two things at once since 2026-11-10 (the change that moved the discovery
	// words into the searchable fields): the questions the index answers, in the words an agent types
	// before it knows these tools exist, and the boundary against a plain search. Both are asserted as
	// claims, not as one frozen sentence, because the wording has to stay free to chase a query.
	const read = tools.repo_read.description;
	assert.match(read, /literal string in a source file is grep's job, not this tool's/, "the description must send a literal search elsewhere");
	assert.match(read, /who calls it and from where/, "and keep the index's own questions here");
	assert.match(read, /which tests to run/, "including the one a change has to answer before it edits");
	assert.match(read, /[Ww]here a symbol, function, method, type or struct is defined/, "starting where the code lives - the claim, in either capitalisation, since the moment sentence in front may make it a sentence opening");
	assert.equal(read.includes("mcp__ripwire__"), false, "the description names no MCP verb: this tool drives the ripwire CLI itself, and an MCP name there would send the model down a road the tool does not walk");
	assert.ok(Buffer.byteLength(read, "utf8") <= 706, "the description alone stays the measured 706 B: " + Buffer.byteLength(read, "utf8"));
	// The schema grew with the verb glosses for the same reason; the ceilings above hold both.
});

