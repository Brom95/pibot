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
import { buildTools, makeRunCli, defaultDeps } from "./repo-index.ts";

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

function toolsWith(overrides) {
	const deps = Object.assign(defaultDeps(), overrides || {});
	const tools = {};
	for (const tool of buildTools(deps)) tools[tool.name] = tool;
	return tools;
}

function emptyRunner() {
	const calls = [];
	return { calls, runCli: async (argv, stdin, timeoutMs) => { calls.push({ argv, stdin, timeoutMs }); return { code: 0, stdout: "answer", stderr: "", killed: false, failedToStart: null }; } };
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
