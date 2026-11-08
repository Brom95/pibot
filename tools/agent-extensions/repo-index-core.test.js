// Holds the verb table of tools/agent-extensions/repo-index-core.js.
// Run: node --test tools/agent-extensions/
//
// Two of these tests read `ripwire --help` from the machine they run on. That is deliberate:
// the guard is "the module never invents a flag", and only the CLI can say what exists. When
// ripwire is absent the test says so and skips - it does not pass by silence.

"use strict";

const test = require("node:test");
const assert = require("node:assert/strict");
const { execFileSync } = require("node:child_process");

const core = require("./repo-index-core.js");

// One set of arguments that satisfies every verb's required names, so the "all verbs render"
// sweep cannot quietly skip one.
const ARGS_BY_VERB = {
	orientation: { task: "change the callback handler" },
	task_command: { task: "add a telegram command" },
	file_map: {},
	docs_recall: { task: "compaction design" },
	interface_impls: { type: "DeliverLine" },
	imitate: { task: "a telegram button handler" },
	symbol: { symbol: "registerAdvertMenu", depth: 2, fanout: 8 },
	callers: { symbol: "registerAdvertMenu" },
	callees: { symbol: "registerAdvertMenu" },
	uses: { symbol: "Callback" },
	locate_name: { name: "handleRestartCommand" },
	line_context: { location: "internal/bot/bot.go:120" },
	definitions: { names: "Drain,Manager" },
	doc_mentions: { symbol: "run-interruption" },
	people: { symbol: "handleCallbackQuery" },
	cochange: { symbol: "Drain" },
	call_path: { endpoints: "HandleUpdate,firePendingRestart" },
	join_symbols: { symbols: "Drain,Manager,Bot" },
	graph_query: { expr: "callers(registersAdvertMenu)" },
	external_surface: {},
	reach: { symbol: "Client.Cut" },
	affected_tests: { symbol: "Drain::giveUpOn" },
	deletable: { symbol: "legacyWording" },
	check_claim: { claim: "Manager.agentWait is only read in sendPrompt" },
	trace: { file: "/tmp/trace.txt" },
	variable_flow: { symbol: "elapsed", flow: "both", depth: 3 },
	outline: { symbol: "handleStreamEvent" },
	search: { pattern: "registerAdvertMenu", scope: "internal/bot", context: 2 },
	sweep: { file: "/tmp/batch.txt" },
	replace_body: { symbol: "greet", payload: "/tmp/payload.go" },
	insert_before: { symbol: "greet", payload: "/tmp/payload.go" },
	insert_after: { symbol: "greet", payload: "/tmp/payload.go" },
};

function allVerbNames() {
	return core.verbNames("read").concat(core.verbNames("edit"));
}

test("every verb in the table renders argv, and its own flag is in it", () => {
	const names = allVerbNames();
	assert.ok(names.length >= 30, `expected a wide verb table, got ${names.length}`);
	for (const name of names) {
		assert.ok(Object.prototype.hasOwnProperty.call(ARGS_BY_VERB, name), `test fixture has no args for "${name}"`);
		const spec = core.lookup(name);
		const built = core.buildArgv({ path: "/repo", verb: name, args: ARGS_BY_VERB[name] });
		assert.equal(built.ok, true, `${name} was refused: ${built.reason}`);
		assert.equal(built.argv[0], "/repo", `${name} must carry the repository first`);
		assert.ok(
			built.argv.some((t) => t === spec.spec.flag || t.startsWith(spec.spec.flag + "=")),
			`${name} must carry ${spec.spec.flag} (got ${JSON.stringify(built.argv)})`,
		);
	}
});

test("the fixture table knows exactly the verbs the module exports", () => {
	assert.deepEqual(Object.keys(ARGS_BY_VERB).sort(), allVerbNames().sort());
});

test("reading and editing are separate kinds, and no verb is both", () => {
	const read = core.verbNames("read");
	const edit = core.verbNames("edit");
	for (const name of edit) {
		assert.notEqual(read.includes(name), true, `${name} cannot be both a read and an edit verb`);
		assert.equal(core.lookup(name).kind, "edit");
	}
	for (const name of read) assert.equal(core.lookup(name).kind, "read");
});

test("flag mapping is spelled one by one, not left to the generic sweep", () => {
	const cases = [
		[{ path: "r", verb: "symbol", args: { symbol: "X", depth: 2 } }, ["r", "--around=X", "--around-depth=2"]],
		[{ path: "r", verb: "callers", args: { symbol: "X" } }, ["r", "--callers=X"]],
		[{ path: "r", verb: "call_path", args: { endpoints: "A,B" } }, ["r", "--path=A,B"]],
		[{ path: "r", verb: "variable_flow", args: { symbol: "v", flow: "both", depth: 3 } }, ["r", "--slice=v", "--slice-flow=both", "--slice-depth=3"]],
		[{ path: "r", verb: "search", args: { pattern: "p", scope: "internal/bot", context: 2 } }, ["r", "--grep=p", "--grep-scope=internal/bot", "--grep-context=2"]],
		[{ path: "r", verb: "line_context", args: { location: "internal/bot/bot.go:120" } }, ["r", "--at=internal/bot/bot.go:120"]],
		[{ path: "r", verb: "replace_body", args: { symbol: "g", payload: "/tmp/p.go", skip_post_check: true } }, ["r", "--replace-symbol-body=g", "--edit-payload=/tmp/p.go", "--no-post-check"]],
		[{ path: "r", verb: "search", args: { pattern: "p" }, shape: { machine: true, limit: 20 } }, ["r", "--grep=p", "--json", "--limit=20"]],
		[{ path: "r", verb: "orientation", args: { task: "change the callback handler" } }, ["r", "--for=change the callback handler"]],
	];
	for (const [request, expected] of cases) {
		const built = core.buildArgv(request);
		assert.equal(built.ok, true, JSON.stringify(request.verb) + " refused: " + built.reason);
		assert.deepEqual(built.argv, expected);
	}
});

test("an unknown verb is refused with the list of verbs, and builds no argv", () => {
	const built = core.buildArgv({ verb: "calllerrs", args: {} });
	assert.equal(built.ok, false);
	assert.match(built.reason, /unknown verb "calllerrs"/);
	assert.ok(built.help.includes("callers"));
	assert.equal(built.argv, undefined);
});

test("a verb without its required argument is refused and names the argument", () => {
	const built = core.buildArgv({ verb: "callers", args: {} });
	assert.equal(built.ok, false);
	assert.match(built.reason, /verb "callers" needs "symbol"/);
	assert.equal(built.argv, undefined);
});

test("an edit verb without a payload file is refused", () => {
	for (const verb of ["replace_body", "insert_before", "insert_after"]) {
		const built = core.buildArgv({ verb, args: { symbol: "g" } });
		assert.equal(built.ok, false, `${verb} must not build argv without a payload`);
		assert.match(built.reason, /needs "payload"/);
	}
});

test("an argument the verb does not take is refused with the arguments it does take", () => {
	const built = core.buildArgv({ path: "r", verb: "callers", args: { symbol: "X", depth: 2 } });
	assert.equal(built.ok, false);
	assert.match(built.reason, /verb "callers" does not take "depth"/);
	assert.ok(built.help.includes("symbol"));
});

test("a shape knob that does not exist is refused", () => {
	const built = core.buildArgv({ path: "r", verb: "search", args: { pattern: "p" }, shape: { everything: true } });
	assert.equal(built.ok, false);
	assert.match(built.reason, /"everything" is not a shape knob/);
});

test("a shape knob the verb already carries is refused, not emitted twice", () => {
	const built = core.buildArgv({ path: "r", verb: "replace_body", args: { symbol: "g", payload: "/tmp/p.go", skip_post_check: true }, shape: { no_post_check: true } });
	assert.equal(built.ok, false);
	assert.match(built.reason, /asked for twice/);
});

test("numbers are whole numbers or nothing", () => {
	for (const bad of ["2.5", "-1", "many", "NaN"]) {
		const built = core.buildArgv({ path: "r", verb: "symbol", args: { symbol: "X", depth: bad } });
		assert.equal(built.ok, false, `"${bad}" must not pass as a number`);
	}
});

test("the repository arrives first, and a call without one is refused", () => {
	assert.equal(core.buildArgv({ verb: "file_map", args: {}, path: "/x/y" }).argv[0], "/x/y");
	for (const missing of [undefined, "", null]) {
		const built = core.buildArgv({ verb: "file_map", args: {}, path: missing });
		assert.equal(built.ok, false, `a call with path=${JSON.stringify(missing)} must not build argv`);
		assert.match(built.reason, /repository path is required/);
	}
});

function helpFlags() {
	const out = execFileSync("ripwire", ["--help"], { encoding: "utf8", maxBuffer: 8 * 1024 * 1024 });
	return new Set([...out.matchAll(/--[a-z][a-z0-9-]*/g)].map((m) => m[0]));
}

test("no flag this module can emit is invented: every one appears in ripwire --help", (t) => {
	let flags;
	try {
		flags = helpFlags();
	} catch {
		t.skip("ripwire is not installed here, so the flag list cannot be checked");
		return;
	}
	const missing = core.allFlags().filter((f) => !flags.has(f));
	assert.deepEqual(missing, [], "the module speaks flags the CLI does not declare");
});

test("the table is not silently growing flags the tests never saw", () => {
	const known = new Set([
		...Object.values(core.READ_VERBS).map((s) => s.flag),
		...Object.values(core.EDIT_VERBS).map((s) => s.flag),
		...Object.values(core.SHAPE_FLAGS).map((k) => k.flag),
		"--no-post-check",
		...Object.values(core.EDIT_VERBS).flatMap((s) => Object.values(s.args).filter((a) => typeof a === "object").map((a) => a.flag)),
		...Object.values(core.READ_VERBS).flatMap((s) => Object.values(s.args).filter((a) => typeof a === "object").map((a) => a.flag)),
	]);
	assert.deepEqual(core.allFlags().sort(), [...known].sort());
});
