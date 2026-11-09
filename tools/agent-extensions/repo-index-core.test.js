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
	cochange: { file: "internal/bot/bot.go" },
	call_path: { endpoints: "HandleUpdate,firePendingRestart" },
	join_symbols: { symbols: "Drain,Manager,Bot" },
	graph_query: { expr: "callers(registersAdvertMenu)" },
	external_surface: {},
	reach: { symbol: "Client.Cut" },
	affected_tests: { symbol: "Drain::giveUpOn" },
	deletable: { symbol: "legacyWording" },
	check_claim: { claim: "Manager.agentWait is only read in sendPrompt" },
	quality_baseline: {},
	quality_delta: { rev: "HEAD~1..HEAD", kinds: "complexity,clones", scope: "internal/bot/**" },
	trace: { file: "/tmp/trace.txt" },
	variable_flow: { symbol: "elapsed", flow: "both", depth: 3 },
	outline: { symbol: "handleStreamEvent" },
	fetch_body: { names: "Drain,Manager" },
	search: { pattern: "registerAdvertMenu", scope: "internal/bot", context: 2 },
	replace_body: { symbol: "greet", payload: "void greet() { }" },
	insert_before: { symbol: "greet", payload: "// a comment" },
	insert_after: { symbol: "greet", payload: "// a comment" },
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

test("the legend comment is removed and the answer that shares its line survives", () => {
	// How ripwire really writes: legend, then the answer element, on ONE line (measured --at).
	const answer =
		'<!-- ripwire at schema=ripwire.at/v1: enclosing-definition chain at p=:l=: sym= innermost -->' +
		'<at schema="ripwire.at/v1" p="src/calc.c" l="6" sym="main"><s n="main" t="fn" l="5"/></at>';
	const cut = core.stripLegend(answer);
	assert.ok(!cut.text.includes("<!--"), "the legend is gone");
	assert.ok(cut.text.startsWith('<at '), "the answer that shared the line survives: " + cut.text);
	assert.ok(cut.text.includes('sym="main"'), "the payload is intact");
	assert.ok(cut.removedBytes > 60, `the removed bytes are reported, got ${cut.removedBytes}`);
	assert.equal(core.stripLegend(cut.text).removedBytes, 0, "a second pass removes nothing more");
});

test("two legends on one line go, an indented comment stays, an unclosed one stays", () => {
	const answer = ["<!-- first legend --><!-- second --><rows/>", "<!-- a template comment inside quoted source -->", "  <!-- indented: the answer's own -->", "<!-- never closed", "keep me"].join("\n");
	const cut = core.stripLegend(answer);
	assert.equal(cut.text.split("\n")[0], "<rows/>", "both column-0 legends go, the element stays");
	assert.ok(!cut.text.includes("a template comment inside quoted source"), "the accepted boundary: a source line starting at column 0 with a comment is dropped too - the row's file:line still names the finding");
	assert.ok(cut.text.includes("<!-- indented: the answer's own -->"), "an indented comment is content, not legend");
	assert.ok(cut.text.includes("<!-- never closed"), "guessing where a block ends would eat the answer");
	assert.ok(cut.text.includes("keep me"), "the text after it survives");
});

test("the legend is removed where it costs bytes and kept where the document is the payload", () => {
	// Measured shares on this repository 2026-11-08: --uses 315/390, --around 2237/3316,
	// --recall 114/15023, --tree 459/12531. Only the first kind is worth stripping.
	for (const verb of ["callers", "symbol", "uses", "affected_tests", "search", "fetch_body", "line_context"]) {
		assert.equal(core.stripsLegend(verb), true, verb + " answers are mostly legend");
	}
	for (const verb of ["docs_recall", "file_map", "orientation", "task_command"]) {
		assert.equal(core.stripsLegend(verb), false, verb + " carries a document or a map: every byte is payload");
	}
});

test("the floor that a stripped legend used to explain rides back as one line", () => {
	// Measured on this repository 2026-11-08: the legend is 37% of --callers, 22% of --impact, and it
	// is where "count= is a FLOOR" is written. Stripping it must not quietly make a partial list read
	// as a complete one, so the fact comes back when - and only when - the answer declares it.
	const floorAnswer = '<callers schema="ripwire.callers/v1" of="stopRun" count="7" counts_floor="1" graph_unresolved="161"><s n="Bot.HandleUpdate"/></callers>';
	assert.match(core.floorNotice(core.stripLegend(floorAnswer).text), /FLOOR, not a total/);
	assert.ok(core.floorNotice(floorAnswer).includes('counts_floor="1"'), "the line names the attribute it explains");
	assert.equal(core.floorNotice('<uses schema="ripwire.uses/v1" of="x" total="4"><s n="a"/></uses>'), "", "an answer that claims a total gets no note");
	assert.ok(Buffer.byteLength(core.FLOOR_NOTE, "utf8") < 220, "the note stays one line: " + Buffer.byteLength(core.FLOOR_NOTE, "utf8") + " B");
});

test("quality verbs are read verbs, and the cycle they serve is the edit cycle", () => {
	for (const verb of ["quality_baseline", "quality_delta"]) {
		assert.equal(core.lookup(verb).kind, "read", verb + " reads, it never edits");
		// The legend of --quality-delta is the sentence "only what your change made WORSE". Its answer is
		// a few hundred bytes, so the bytes saved are not worth the meaning lost: an empty report must not
		// read as "nothing searched".
		assert.equal(core.stripsLegend(verb), false, verb + " says what its answer means in the legend");
	}
});

test("flag mapping is spelled one by one, not left to the generic sweep", () => {
	const cases = [
		[{ path: "r", verb: "symbol", args: { symbol: "X", depth: 2 } }, ["r", "--around=X", "--around-depth=2"]],
		[{ path: "r", verb: "callers", args: { symbol: "X" } }, ["r", "--callers=X"]],
		[{ path: "r", verb: "call_path", args: { endpoints: "A,B" } }, ["r", "--path=A,B"]],
		[{ path: "r", verb: "variable_flow", args: { symbol: "v", flow: "both", depth: 3 } }, ["r", "--slice=v", "--slice-flow=both", "--slice-depth=3"]],
		[{ path: "r", verb: "search", args: { pattern: "p", scope: "internal/bot", context: 2 } }, ["r", "--grep=p", "--grep-scope=internal/bot", "--grep-context=2"]],
		[{ path: "r", verb: "line_context", args: { location: "internal/bot/bot.go:120" } }, ["r", "--at=internal/bot/bot.go:120"]],
		[{ path: "r", verb: "fetch_body", args: { names: "Drain,Manager" } }, ["r", "--expand=Drain,Manager"]],
		[{ path: "r", verb: "replace_body", args: { symbol: "g", payload: "int f() {}", skip_post_check: true } }, ["r", "--replace-symbol-body=g", "--edit-payload=-", "--no-post-check"]],
		[{ path: "r", verb: "search", args: { pattern: "p" }, shape: { machine: true, limit: 20 } }, ["r", "--grep=p", "--limit=20"]],
		[{ path: "r", verb: "callers", args: { symbol: "X" }, shape: { machine: true } }, ["r", "--callers=X", "--json"]],
		[{ path: "r", verb: "orientation", args: { task: "change the callback handler" } }, ["r", "--for=change the callback handler"]],
		[{ path: "r", verb: "people", args: {} }, ["r", "--owners"]],
		[{ path: "r", verb: "people", args: { symbol: "Drain" } }, ["r", "--owners=Drain"]],
		[{ path: "r", verb: "cochange", args: {} }, ["r", "--cochange"]],
		[{ path: "r", verb: "quality_baseline", args: {} }, ["r", "--quality-baseline"]],
		[{ path: "r", verb: "quality_delta", args: {} }, ["r", "--quality-delta"]],
		[{ path: "r", verb: "quality_delta", args: { rev: "HEAD~3..HEAD" } }, ["r", "--quality-delta=HEAD~3..HEAD"]],
		[{ path: "r", verb: "quality_delta", args: { rev: "A..B", kinds: "complexity,clones", scope: "internal/bot/**" } }, ["r", "--quality-delta=A..B", "--quality-kinds=complexity,clones", "--scope=internal/bot/**"]],
		[{ path: "r", verb: "search", args: { pattern: "p" }, shape: { limit: 20, offset: 40 } }, ["r", "--grep=p", "--limit=20", "--offset=40"]],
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

test("the payload is handed to the caller to pipe, never put on the command line", () => {
	const payload = "line one\nline two\nwith \"quotes\" and $(a subst)";
	const built = core.buildArgv({ path: "r", verb: "replace_body", args: { symbol: "g", payload } });
	assert.equal(built.ok, true, built.reason);
	assert.equal(built.argv.includes("--edit-payload=-"), true);
	assert.equal(built.argv.some((t) => t.includes("line one")), false, "the payload text must not appear in argv");
	assert.equal(built.stdin, payload);
});

test("an edit verb without payload text is refused, and an empty one is refused as a deletion", () => {
	for (const verb of ["replace_body", "insert_before", "insert_after"]) {
		const built = core.buildArgv({ path: "r", verb, args: { symbol: "g" } });
		assert.equal(built.ok, false, `${verb} must not build argv without a payload`);
		assert.match(built.reason, /needs "payload"/);
		const empty = core.buildArgv({ path: "r", verb, args: { symbol: "g", payload: "" } });
		assert.equal(empty.ok, false, `${verb} must not read an empty payload as a deletion`);
		assert.match(empty.reason, /never be read as deleting/);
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


test("an answer under the ceiling comes back untouched, and no notice is written", () => {
	const built = core.truncateAnswer({ text: "hello", ceilingBytes: 20 });
	assert.equal(built.ok, true);
	assert.equal(built.text, "hello");
	assert.equal(built.droppedBytes, 0);
	assert.equal(built.notice, null);
	assert.equal(built.bytes, 5);
	assert.equal(built.keptBytes, 5);
});

test("an answer exactly at the ceiling is kept whole - that is where the tool stops cutting", () => {
	const built = core.truncateAnswer({ text: "x".repeat(32), ceilingBytes: 32 });
	assert.equal(built.ok, true);
	assert.equal(Buffer.byteLength(built.text, "utf8"), 32);
	assert.equal(built.notice, null);
	assert.equal(built.droppedBytes, 0);
});

test("an answer over the ceiling is cut, and the line names what was dropped", () => {
	const text = "abcdefghij".repeat(30); // 300 bytes
	const built = core.truncateAnswer({ text, ceilingBytes: 120 });
	assert.equal(built.ok, true);
	assert.ok(built.droppedBytes > 0, "the dropped part must be counted");
	assert.match(built.notice, /^\u2026 \d+ B dropped of 300 B, \d+ B kept/);
	assert.match(built.notice, /the tail is missing/);
	assert.match(built.notice, /--limit/);
	assert.ok(Buffer.byteLength(built.text, "utf8") <= 120, "the result respects the ceiling it was given");
	assert.ok(text.startsWith(built.text.split("\n")[0]), "what is kept is the head of the answer, not a slice from the middle");
});

test("the cut never splits a character: every byte of the result decodes", () => {
	const text = "\u0430".repeat(200); // 800 bytes of two-byte Cyrillic letters
	for (const ceiling of [170, 200, 261, 400, 799, 801]) {
		const built = core.truncateAnswer({ text, ceilingBytes: ceiling });
		assert.equal(built.ok, true, "ceiling " + ceiling + " refused: " + built.reason);
		assert.equal(built.text.includes("\ufffd"), false, "ceiling " + ceiling + " cut a character in half");
		assert.ok(Buffer.byteLength(built.text, "utf8") <= ceiling, "ceiling " + ceiling + " overflowed");
	}
	// A ceiling smaller than the line of its own accord is refused, not answered with crumbs.
	for (const ceiling of [1, 3, 5, 7, 61]) {
		const built = core.truncateAnswer({ text, ceilingBytes: ceiling });
		assert.equal(built.ok, false, "ceiling " + ceiling + " must be refused outright");
		assert.match(built.reason, /cannot hold both an answer/);
	}
});

test("a ceiling too small to hold the notice is refused, not answered with an empty string", () => {
	const built = core.truncateAnswer({ text: "x".repeat(400), ceilingBytes: 12 });
	assert.equal(built.ok, false);
	assert.match(built.reason, /cannot hold both an answer and the line/);
});

test("the ceiling is a number the caller hands in, never a guess of the module's own", () => {
	for (const bad of [0, -5, 1.5, "20000", undefined, null, NaN]) {
		const built = core.truncateAnswer({ text: "abc", ceilingBytes: bad });
		assert.equal(built.ok, false, "ceiling " + String(bad) + " must be refused");
		assert.match(built.reason, /positive whole number of bytes/);
	}
});

test("the notice lives inside the budget at every ceiling tried", () => {
	for (const ceiling of [240, 4096, 20000]) {
		const built = core.truncateAnswer({ text: "\u0430".repeat(20000), ceilingBytes: ceiling });
		assert.equal(built.ok, true, "ceiling " + ceiling + " refused: " + built.reason);
		assert.ok(Buffer.byteLength(built.text, "utf8") <= ceiling, "ceiling " + ceiling + " overflowed");
		const full = Buffer.byteLength("\u0430".repeat(20000), "utf8");
		assert.ok(built.droppedBytes > 0, "a 40 KB answer must report a dropped part at ceiling " + ceiling);
		assert.equal(built.keptBytes + built.droppedBytes, full, "kept plus dropped must be the whole answer");
		assert.ok(built.bytes >= built.keptBytes, "bytes counts the notice line, keptBytes does not");
		assert.ok(built.text.endsWith(built.notice), "the notice is the last thing in the answer");
		assert.equal(built.text.split(built.notice).length, 2, "the notice appears exactly once");
		assert.equal(Buffer.byteLength(built.text, "utf8"), built.bytes, "bytes is the byte length of exactly what is handed back");
	}
});
test("the table is not silently growing flags the tests never saw", () => {
	const known = new Set([
		...Object.values(core.READ_VERBS).map((s) => s.flag),
		...Object.values(core.EDIT_VERBS).map((s) => s.flag),
		...Object.values(core.SHAPE_FLAGS).map((k) => k.flag),
		"--cache", // the module adds it to every call, keyed by the repository (D1)
		"--no-post-check",
		...Object.values(core.EDIT_VERBS).flatMap((s) => Object.values(s.args).filter((a) => typeof a === "object").map((a) => a.flag)),
		...Object.values(core.READ_VERBS).flatMap((s) => Object.values(s.args).filter((a) => typeof a === "object").map((a) => a.flag)),
	]);
	assert.deepEqual(core.allFlags().sort(), [...known].sort());
});

// The measured 0.6.10 contract (tools/measure/ripwire-0610-contract.mjs, ripwire 0.6.10
// built_from=fc0e35967, 2026-11-08): --json is answered by six verbs, --limit/--offset by the set
// ripwire itself names. Where a verb does not read a knob, the CLI does not politely ignore it -
// it exits 1 and the answer is lost - so the knob is dropped here and the drop is reported.
test("machine is dropped where ripwire answers in text, and the drop is named", () => {
	const built = core.buildArgv({ path: "/repo", verb: "symbol", args: { symbol: "Manager" }, shape: { machine: true } });
	assert.equal(built.ok, true, built.reason);
	assert.equal(built.argv.includes("--json"), false, `--json went out anyway: ${JSON.stringify(built.argv)}`);
	assert.equal(built.dropped.length, 1, `the drop must be reported: ${JSON.stringify(built.dropped)}`);
	assert.match(built.dropped[0], /^machine: --around answers in text/);
});

test("machine stays for every verb ripwire answers in JSON", () => {
	for (const verb of core.JSON_ANSWERED) {
		const built = core.buildArgv({ path: "/repo", verb, args: ARGS_BY_VERB[verb], shape: { machine: true } });
		assert.equal(built.ok, true, `${verb}: ${built.reason}`);
		assert.equal(built.argv.includes("--json"), true, `${verb} must keep --json`);
		assert.deepEqual(built.dropped, [], `${verb} must drop nothing`);
	}
});

test("--limit and --offset go out only for the verbs ripwire pages", () => {
	const paged = core.buildArgv({ path: "/repo", verb: "search", args: { pattern: "x" }, shape: { limit: 5, offset: 2 } });
	assert.ok(paged.argv.includes("--limit=5"), JSON.stringify(paged.argv));
	assert.ok(paged.argv.includes("--offset=2"), JSON.stringify(paged.argv));
	assert.deepEqual(paged.dropped, [], "a pageable verb drops nothing");
	for (const verb of ["symbol", "fetch_body", "outline", "call_path"]) {
		const built = core.buildArgv({ path: "/repo", verb, args: ARGS_BY_VERB[verb], shape: { limit: 5, offset: 2 } });
		assert.equal(built.ok, true, `${verb}: ${built.reason}`);
		for (const knob of ["--limit", "--offset"]) {
			assert.equal(built.argv.some((t) => t.startsWith(knob)), false, `${knob} went to ${verb}: ${JSON.stringify(built.argv)}`);
		}
		assert.equal(built.dropped.length, 2, `${verb} must name both drops: ${JSON.stringify(built.dropped)}`);
		assert.match(built.dropped[0], /limit: --\S+ has no page/);
	}
});

test("no verb carries --batch: since 0.6.10 it reads a file, and a list of lookups goes through calls", () => {
	assert.equal(core.verbNames("read").includes("sweep"), false, "the batch verb is not ours to offer");
	assert.equal(core.allFlags().includes("--batch"), false, "the flag must not be reachable from the table");
	assert.equal(core.stripsLegend("sweep"), false);
});
 
// ---------------------------------------------------------------------------
// The cache path (D1), the cold-parse bound (D3) and the warming line (D2). Row 1.1-1.3 of
// openspec/changes/the-index-is-warmed-and-the-agent-is-told.
// ---------------------------------------------------------------------------

test("the cache is keyed by the repository root: two roots two paths, one root one path", () => {
	const a = core.cachePathFor("/repo/alpha", { home: "/home/x" });
	const b = core.cachePathFor("/repo/beta", { home: "/home/x" });
	assert.equal(a.ok && b.ok, true, (a.reason || b.reason) + "");
	assert.notEqual(a.path, b.path, "two roots must not read each other's artifact");
	assert.equal(a.path, core.cachePathFor("/repo/alpha", { home: "/home/x" }).path, "one root, one path, over and over");
	assert.equal(a.path, core.cachePathFor("/repo/alpha/", { home: "/home/x" }).path, "a trailing slash is the same root");
	assert.equal(a.path.indexOf("/repo"), -1, "the root is hashed, never spelled into the file name");
});

test("the default cache path is outside a temp tree and outside the ripwire checkout", () => {
	const made = core.cachePathFor("/repo/alpha", { home: "/home/x", mustNotContain: ["/opt/ripwire"] });
	assert.equal(made.ok, true, made.reason);
	assert.equal(made.path.startsWith("/home/x/" + core.CACHE_HOME_SUBDIR + "/"), true, "where the artifact lives: " + made.path);
	assert.equal(/(^|\/)tmp(\/|$)/.test(made.path), false, "an index under a temp tree dies with it: " + made.path);
	const inside = core.cachePathFor("/repo/alpha", { home: "/opt/ripwire", mustNotContain: ["/opt/ripwire"] });
	assert.equal(inside.ok, false, "the cache must not land in a tree this tool does not own");
	assert.match(inside.reason, /does not write into/);
});

test("a home under a temp tree is refused, not answered with a cache that dies with it", () => {
	const refused = core.cachePathFor("/repo/alpha", { home: "/tmp/home" });
	assert.equal(refused.ok, false);
	assert.match(refused.reason, /dies with it/);
	// A caller who names a directory out loud is taken at their word: refusing here would leave the
	// tool with no cache at all, which is the defect D1 exists to remove.
	assert.equal(core.cachePathFor("/repo/alpha", { cacheDir: "/tmp/scratch/idx" }).ok, true);
});

test("a root that is not absolute is refused: the key must mean one repository", () => {
	for (const bad of ["repo/alpha", "", "   ", null, undefined, 42]) {
		const made = core.cachePathFor(bad, { home: "/home/x" });
		assert.equal(made.ok, false, JSON.stringify(bad) + " must not key a cache");
		assert.match(made.reason, /absolute repository root|repository root is the key/);
	}
	assert.equal(core.cachePathFor("/repo/alpha", { home: "" }).ok, false, "no home, no directory, no guess");
});

test("--cache goes out on a read verb and on an edit verb, right behind the repository", () => {
	const cache = "/home/x/" + core.CACHE_HOME_SUBDIR + "/e9602a6bd7fe194.idx";
	const read = core.buildArgv({ path: "/repo", verb: "callers", args: { symbol: "X" }, cache });
	assert.equal(read.ok, true, read.reason);
	assert.deepEqual(read.argv, ["/repo", "--cache=" + cache, "--callers=X"]);
	const edit = core.buildArgv({ path: "/repo", verb: "replace_body", args: { symbol: "g", payload: "x" }, cache: "/c.idx" });
	assert.equal(edit.ok, true, edit.reason);
	assert.equal(edit.argv[0], "/repo", "the repository still comes first");
	assert.equal(edit.argv[1], "--cache=/c.idx", "and the cache is named before any verb flag");
	// The flag is not invented: the --help guard above reads it off the CLI, and a call without a
	// cache is still legal, so the shape tests keep their exact argv.
	assert.equal(core.buildArgv({ path: "/repo", verb: "callers", args: { symbol: "X" } }).argv.includes("--cache"), false);
});

test("a cache path that is not absolute is refused before anything is started", () => {
	const built = core.buildArgv({ path: "/repo", verb: "callers", args: { symbol: "X" }, cache: "relative/x.idx" });
	assert.equal(built.ok, false);
	assert.match(built.reason, /absolute path/);
});

test("a call past its bound names the wait; a call inside it says nothing", () => {
	const cold = core.coldParseNotice({ elapsedMs: 12400, boundMs: 10000, cachePath: "/home/x/.cache/pibot-ripwire/a.idx" });
	assert.match(cold, /^note: this answer took 12\.4 s, past the 10\.0 s bound/);
	assert.match(cold, /cache path is what to look at/);
	assert.ok(cold.includes("/home/x/.cache/pibot-ripwire/a.idx"), "the line names the cache it means");
	assert.equal(cold.split("\n").length, 1, "one line, whatever it says");
	for (const within of [0, 1, 9999, 10000]) {
		assert.equal(core.coldParseNotice({ elapsedMs: within, boundMs: 10000 }), "", within + " ms is inside the bound it was given");
	}
});

test("the bound is crossed on milliseconds too, because a test does not sit through a parse", () => {
	// D3 in one line: the bound is an argument, so the test that crosses it costs milliseconds.
	const crossed = core.coldParseNotice({ elapsedMs: 3, boundMs: 1 });
	assert.match(crossed, /^note: this answer took 3 ms, past the 1 ms bound/);
	for (const junk of [undefined, null, NaN, "10000", {}]) {
		assert.equal(core.coldParseNotice({ elapsedMs: junk, boundMs: 10000 }), "", String(junk) + " is not a measurement");
	}
});

test("the warming line is one line, states the bound the first call honours, and is silent when nothing was done", () => {
	const started = core.warmNotice({ state: "started", pid: 4242, cachePath: "/home/x/.cache/pibot-ripwire/a.idx", boundMs: 12000 });
	assert.match(started, /^note: this process started warming/);
	assert.ok(started.includes("pid 4242"), "the reader can look the process up: " + started);
	// Row 1.6 of first-index-call-waits-for-warm: the line states the bound the first call honours
	// instead of promising that no call waits. A reader watching a slow first call has to know what is
	// being waited for and when to stop watching.
	assert.match(started, /waits for it up to 12\.0 s/, "the bound is in the sentence: " + started);
	assert.ok(!/no call waits/.test(started), "the old promise is gone: " + started);
	assert.equal(started.split("\n").length, 1);
	assert.ok(Buffer.byteLength(started, "utf8") < 400, "the line stays one line: " + Buffer.byteLength(started, "utf8") + " B");
	// The bound arrives as an argument, so a test that passes Milliseconds(1) reads 1 ms here and not
	// the production twelve seconds - the repository rule about a bound the test has to outrun.
	assert.match(core.warmNotice({ state: "started", pid: 1, boundMs: 1 }), /up to 1 ms/);
	assert.match(core.warmNotice({ state: "off" }), /PIBOT_RIPWIRE_WARM=0/);
	assert.equal(core.warmNotice({ state: "" }), "", "nothing said when nothing happened");
	assert.equal(core.warmNotice(undefined), "");
});

test("a wait that did not deliver names the five parts the caller can act on", () => {
	// Row 1.3 of first-index-call-waits-for-warm: the action, the cache path, the warming pid, the time
	// waited, and that no parse was started. Missing any of them, the caller cannot decide whether to
	// retry, to lower the bound, or to go back to grep - which is the whole point of the refusal.
	const five = (text) => {
		assert.ok(/verb outline/.test(text), "the action: " + text);
		assert.ok(/\/x\/i\.idx/.test(text), "the cache path: " + text);
		assert.ok(/pid 4242/.test(text), "the warming pid: " + text);
		assert.ok(/waited 12\.0 s/.test(text), "the time waited: " + text);
		assert.match(text, /no parse was started/i, "that nothing was parsed: " + text);
	};
	five(core.warmWaitNotice({ action: "verb outline", outcome: "timeout", pid: 4242, cachePath: "/x/i.idx", waitedMs: 12000 }));
	five(core.warmWaitNotice({ action: "verb outline", outcome: "refuse-after-death", pid: 4242, cachePath: "/x/i.idx", waitedMs: 12000 }));
	// A death is told, never hidden (row 1.5), and the recovery run is described as what it did.
	const died = core.warmWaitNotice({ action: "verb outline", outcome: "died", pid: 4242, cachePath: "/x/i.idx", waitedMs: 3000, exitCode: 1 });
	assert.match(died, /^note: the background warming .*died with exit 1/, died);
	assert.match(died, /ran the index itself/, "the recovery is stated: " + died);
	assert.ok(Buffer.byteLength(died, "utf8") < 500, "a note stays short: " + Buffer.byteLength(died, "utf8") + " B");
});

