// The census reads a transcript and counts what the agent asked. This file holds the two halves together:
// a transcript whose calls are known in advance, and the counts the script must print for it. A change to
// the buckets or to the needle shapes that is not a change to a rule the repository names goes red here.
//
//   node --test tools/measure/bash-census.test.mjs

import test from "node:test";
import assert from "node:assert/strict";
import { mkdtempSync, mkdirSync, writeFileSync, rmSync, readFileSync, existsSync, utimesSync } from "node:fs";
import { spawnSync } from "node:child_process";
import { tmpdir } from "node:os";
import { join } from "node:path";

import { record } from "./effect-journal.mjs";
import { surfaceOwner } from "./bash-census.mjs";
import { BUCKET, GIT_READ_ROW, bucketOf, heads, historyRow, needleOf, questionOf, shapeOf, segments, words, callsInLine, countLines, countSessions, tally, report, makeGrouper, defaultGrouper, parseGuidanceTable, installedTablePath, resolveInstant, UNROUTED, ledgerRow, ledgerDelta, readLedger, countRoutable } from "./bash-census.mjs";

/** One pi transcript record holding a single tool call, in the shape pi writes it.
 *
 * `at` is the stamp pi gives the record. A window is asked of calls, not of files, and pi writes the stamp on every
 * message - so a fixture without one is not a transcript, it is a shape that only the census's own shortcut would
 * read.
 */
function callRecord(tool, input, at = "") {
	const rec = { type: "message", message: { role: "assistant", content: [{ type: "toolCall", name: tool, input }] } };
	if (at) rec.timestamp = at;
	return JSON.stringify(rec);
}

test("the calls that own a tool of ours are counted, not only the shell's (row 7.3)", () => {
	// The four shapes measured 2026-11-12 over three transcripts, in the proportions they came in: the shell naming
	// the CLI (110 calls), a tasks.md read to ask what is open (45 reads of the tree), a row ticked by hand (16 of
	// 42 edits), and an artifact body written (21 writes). The first of them already had an owner and a guard; the
	// middle two are what the census could not see at all.
	const lines = [
		callRecord("bash", { command: "openspec validate some-change --strict" }, "2026-11-12T05:00:00.000Z"),
		callRecord("read", { path: "openspec/changes/some-change/tasks.md" }, "2026-11-12T05:00:01.000Z"),
		callRecord("edit", { path: "openspec/changes/some-change/tasks.md", edits: [{ oldText: "- [ ] 1.1 A row.", newText: "- [x] 1.1 A row." }] }, "2026-11-12T05:00:02.000Z"),
		callRecord("edit", { path: "openspec/changes/some-change/tasks.md", edits: [{ oldText: "Verify: a number.", newText: "Verify: the number measured." }] }, "2026-11-12T05:00:03.000Z"),
		callRecord("write", { path: "openspec/changes/some-change/proposal.md", content: "# Why\n" }, "2026-11-12T05:00:04.000Z"),
		callRecord("read", { path: "tools/measure/bash-census.mjs" }, "2026-11-12T05:00:05.000Z"),
	];

	// The pure half first: what each call owns, and what the census deliberately keeps out of the table.
	assert.equal(surfaceOwner({ tool: "bash", input: { command: "openspec validate x" } }), null, "the shell is the first table's business, not this one's");
	assert.equal(surfaceOwner({ tool: "read", input: { path: "tools/measure/bash-census.mjs" } }), null, "a file outside the tree is nobody's finding");
	assert.deepEqual(surfaceOwner({ tool: "read", input: { path: "openspec/changes/c/tasks.md" } }), { row: "a tasks.md read to ask what is still open", owner: "openspec_query (rows, changes)" });
	assert.deepEqual(surfaceOwner({ tool: "edit", input: { path: "openspec/changes/c/tasks.md", edits: [{ oldText: "- [ ] 2.1 x", newText: "- [x] 2.1 x" }] } }), { row: "a row of tasks.md ticked by hand", owner: "openspec_row_close" });
	assert.deepEqual(surfaceOwner({ tool: "edit", input: { path: "openspec/changes/c/tasks.md", edits: [{ oldText: "- [ ] 2.1 x", newText: "- [ ] 2.1 x, reworded" }] } }), { row: "a tasks.md edited in prose, or a new row added", owner: "" }, "a retitle is not a tick");
	assert.deepEqual(surfaceOwner({ tool: "write", input: { path: "openspec/changes/c/specs/x/spec.md", content: "## ADDED\n" } }), { row: "an artifact body written (proposal, design, a spec delta)", owner: "" }, "the surface has no verb for this, and the row says so instead of inventing an owner");

	const t = tally();
	countLines(lines, t, defaultGrouper({}));
	assert.equal(t.surface.get("a row of tasks.md ticked by hand\topenspec_row_close"), 1);
	assert.equal(t.surface.get("a tasks.md read to ask what is still open\topenspec_query (rows, changes)"), 1);
	assert.equal(t.surface.get("a tasks.md edited in prose, or a new row added\t"), 1);
	assert.equal(t.surface.get("an artifact body written (proposal, design, a spec delta)\t"), 1);
	assert.equal(t.surface.size, 4, "and the ordinary read of a source file is not in this table at all: " + [...t.surface.keys()].join(" | "));

	const out = [];
	const real = process.stdout.write.bind(process.stdout);
	process.stdout.write = (chunk) => { out.push(String(chunk)); return true; };
	try {
		report(t, ["--surface"]);
	} finally {
		process.stdout.write = real;
	}
	const body = out.join("");
	assert.match(body, /the calls outside the shell whose target is the OpenSpec tree[\s\S]*1 +a row of tasks\.md ticked by hand -> openspec_row_close/);
	assert.match(body, /a tasks\.md read to ask what is still open -> openspec_query \(rows, changes\)/);
	assert.match(body, /an artifact body written \(proposal, design, a spec delta\) -> no tool of ours owns this/);
	assert.match(body, /4 of 6 direct call\(s\)/, "the denominator is stated, so the number is a share of something: " + body.slice(0, 200));
});

	test("a reading kept is a reading a later change can be judged by: the ledger row, the delta, the file", () => {
	// Four numbers carry every claim this repository makes about its own surface: how much of what was asked the
	// shell answered, how much the tools this installer puts in front of a session answered, how much of that was
	// pibot's own, and how often a caller said out loud that it was passing on a tool. A change that cannot be said
	// in those four is a change nothing measured, so the row keeps them and the delta says which way they moved.
	const lines = [
		callRecord("bash", { command: "cat internal/pi/manager.go" }, "2026-11-12T04:00:00.000Z"),
		callRecord("bash", { command: 'rg -n "a|b" .' }, "2026-11-12T04:00:10.000Z"),
		callRecord("bash", { command: "# pibot-ignore: repo_read - the file is not indexed yet\ngrep -rn phrase ." }, "2026-11-12T04:00:20.000Z"),
		callRecord("repo_read", { verb: "search" }, "2026-11-12T04:00:30.000Z"),
		callRecord("openspec_query", { action: "rows" }, "2026-11-12T04:00:40.000Z"),
		callRecord("symbol_search", { query: "ledger" }, "2026-11-12T04:00:50.000Z"),
		callRecord("read", { path: "a.go" }, "2026-11-12T04:01:00.000Z"),
	];
	const t = countLines(lines, undefined, makeGrouper({}));
	const row = ledgerRow(t, "2026-11-12T04:01:00.000Z");

	assert.equal(row.asked, 7, "seven asks, and every share below is out of that seven");
	assert.equal(row.bash, 3);
	assert.equal(row.own, 2, "repo_read and openspec_query are this repository's own extensions");
	assert.equal(row.installed, 1, "symbol_search came in with pi-lens, which the installer installs and does not write");
	assert.equal(row.piOwn, 4, "pi's own covers its built-in tools, and three of the four are the shell itself");
	assert.equal(row.passes, 1, "one caller wrote the line the refusal hands out, and that is kept as its own number");
	assert.deepEqual(row.bashRow, { "read-a-file": 1, "search-symbol-or-literal": 2 }, "the two rows the table exists to move - and a search stays that row whether or not its caller declared a pass");
	assert.equal(row.from, "2026-11-12T04:00:00.000Z");
	assert.equal(row.to, "2026-11-12T04:01:00.000Z", "a reading without its two ends is an opinion about habits");

	// Better: the shell gives ground to the installed surface, and the two rows the table was written to move give
	// way inside bash. Worse is said as worse - a report that cannot say "worse" is not a measurement.
	const better = ledgerDelta(row, { ...row, bash: 1, bashDirect: 1, own: 3, installed: 2, bashRow: { "read-a-file": 0, "search-symbol-or-literal": 0 } });
	const text = better.join("\n");
	assert.match(text, /shell as a share of everything asked: 43% -> 14% \(-29 pp, better\)/, text);
	assert.match(text, /this installer's tools as a share: 43% -> 71% \(\+28 pp, better\)/, text);
	assert.match(text, /read-a-file as a share of direct bash: 33% -> 0% \(-33 pp, better\)/, text);
	assert.match(text, /declared 1 pass\(es\) then and 1 now/, text);

	const worse = ledgerDelta(row, { ...row, own: 0, installed: 0 });
	assert.match(worse.join("\n"), /this installer's tools as a share: 43% -> 0% \(-43 pp, worse\)/, worse.join("\n"));

	// The file itself: no earlier reading is the baseline and says so; a ledger with something unreadable in it is
	// refused by name, because a ledger two tools write has to be readable by both or it is decoration.
	const where = join(mkdtempSync(join(tmpdir(), "census-ledger-")), "readings.jsonl");
	assert.deepEqual(readLedger(where), [], "a machine read for the first time has a baseline, not a history");
	writeFileSync(where, `${JSON.stringify(row)}\n`);
	assert.equal(readLedger(where).length, 1);
	writeFileSync(where, `${JSON.stringify(row)}\nnot json\n`, { mode: 0o644 });
	assert.throws(() => readLedger(where), /line 2 of .* is not JSON/, "a corrupt row is named, not skipped quietly");
});

test("a tool the three lists do not name is counted as unclaimed and says so", () => {
	// A list that quietly absorbs an unknown tool into a bucket is a list that stops being true the day an
	// extension is added, and the share a report quotes becomes a share of something else without saying when.
	const t = countLines([callRecord("brand_new_tool", {}, "2026-11-12T04:00:00.000Z")], undefined, makeGrouper({}));
	assert.equal(t.origin.get("unclaimed"), 1);
	const printed = ledgerRow(t).unclaimed;
	assert.equal(printed, 1, "and it survives into the row a later reading is compared against");
});

test("the history row is counted twice, in the two columns that decide its fate", () => {
	// Row 2.4 of universal-triggers-and-rows-with-owners, and the referee of the whole thing. A row that gains an
	// owner has to be read by two numbers and not by one: how much of it the shell still answers, and how much the
	// owner answers. Printed together, they let the next reading say the sentence the reader asked for - that a row
	// which does not thin goes back to the shell with a number in the justification.
	const asked = [
		JSON.stringify({ type: "session", version: 3 }),
		callRecord("bash", { command: "git status -s" }),
		callRecord("bash", { command: "git log --oneline -20" }),
		callRecord("bash", { command: "git diff HEAD~3 -- internal/pi/manager.go" }),
	];
	const still = countLines(asked, undefined, makeGrouper({}));
	assert.equal(still.callBuckets.get(GIT_READ_ROW), 3, "three calls at the row, all of them the shell's");
	assert.equal(historyRow(still).shell, 3);
	assert.equal(historyRow(still).tool, 0, "and the owner answered nothing, which is the case the row is kept in the report to catch");
	// Writing history is still the shell's row, unchanged, with the owner installed beside it.
	const written = countLines([JSON.stringify({ type: "session", version: 3 }), callRecord("bash", { command: "git commit -m 'x: y'" }), callRecord("bash", { command: "git push" })], undefined, makeGrouper({}));
	assert.equal(written.callBuckets.get("version-history"), 2, "the writing verbs stay where the reader put them");
	assert.equal(historyRow(written).shell, 0, "and the history row is not their row");
	// The fixture the Verify line asked for: the same four questions, asked of the owner instead. The shell's
	// column at this row is zero, and the tool's is four - the ledger prints both so a run of readings can be read
	// as a trend instead of as four separate anecdotes.
	const gone = countLines([
		JSON.stringify({ type: "session", version: 3 }),
		callRecord("git_history", { what: "status" }),
		callRecord("git_history", { what: "diff", at: "HEAD~3", path: "internal/pi/manager.go" }),
		callRecord("git_history", { what: "log", limit: 20 }),
		callRecord("git_history", { what: "show", at: "a7f3c21" }),
		callRecord("bash", { command: "git commit -m 'measure: the row'" }),
	], undefined, makeGrouper({}));
	const moved = historyRow(gone);
	assert.equal(moved.shell, 0, "the shell's column of the row is empty");
	assert.equal(moved.tool, 4, "and all four questions are standing in the owner's column");
	assert.equal(ledgerRow(gone).history_shell, 0, "both numbers ride into the ledger row, or the next reading has nothing to compare against");
	assert.equal(ledgerRow(gone).history_tool, 4);
	// A question asked from inside a codemode script is the owner's answer too: counting only the outer tool names
	// would leave the row looking thin whenever the habit moved into a script.
	const inside = countLines([JSON.stringify({ type: "session", version: 3 }), callRecord("codemode", { code: 'const a = await tools.git_history({ what: "log", limit: 5 });' })], undefined, makeGrouper({}));
	assert.equal(historyRow(inside).tool, 1, "an answer reached from inside a script still counts as the owner's");
	// The unit of the shell's number is the question asked, not the process that was started. This is the case the
	// first live reading caught on the machine: one compound call was filed under the service manager by the
	// per-call map, its history question disappeared from the row's number, and the report showed a question in the
	// table of questions that its own row of owners did not see. A number that disagrees with the table printed
	// beside it is not a measurement, it is an argument the reader has to resolve himself.
	const compound = countLines(
		[JSON.stringify({ type: "session", version: 3 }), callRecord("bash", { command: "systemctl --user is-active pibot.service; git log --oneline -1" })],
		undefined,
		makeGrouper({}),
	);
	assert.equal(historyRow(compound).shell, 1, "the second half asked a question of the shell, and it is counted although the call was filed under the service manager");
	assert.equal(historyRow(compound).shell, compound.buckets.get(GIT_READ_ROW), "and the row's number is the very number the table of questions prints");
	// And the row is routable: the table's answer cell names a tool, which is how the census knows the row is one
	// the mechanism can reach at all.
	const r = countRoutable(still);
	assert.equal(r.inRoutable, 3, "without a table read the census calls every counted row reachable, and says so in its own source line");
	assert.equal(r.known, false, "it also says it did not read a table, rather than pretending the number came from one");
});

test("a pipeline is counted as the questions it answers, not as one bash call", () => {
	const lines = [
		JSON.stringify({ type: "session", version: 3 }),
		callRecord("bash", { command: `cd /repo && grep -rn "RichMessage(" --include='*.go' internal | head -5` }),
		callRecord("bash", { command: `grep -rn "context compaction in flight" internal/pi | head -3` }),
		callRecord("edit", { path: "internal/pi/manager.go", edits: [] }),
		callRecord("bash", { command: `sed -n '1,20p' internal/config/config.go && git log --oneline -3` }),
		callRecord("bash", { command: `docker ps -q` }),
		callRecord("codemode", { code: `const a = await tools.bash({ command: "go vet ./..." });\nawait tools.read({ path: "x.go" });` }),
	];
	const t = countLines(lines);

	assert.equal(t.files, 1);
	assert.equal(t.outer.get("bash"), 4, "four bash calls were asked");
	assert.equal(t.outer.get("edit"), 1);
	assert.equal(t.inner.get("bash"), 1, "the call made from inside the codemode script is counted");
	assert.equal(t.inner.get("read"), 1);

	// cd and head are glue and reading; the grep is the search; git is history; docker is unrouted.
	assert.ok(t.buckets.get("shell-glue") >= 1, `cd is glue; the tally named: ${[...t.buckets.keys()]}`);
	assert.ok(t.buckets.get("read-a-file") >= 2, "head and sed are both reading a file");
	assert.equal(t.buckets.get("search-symbol-or-literal"), 2, "two greps");
	// `git log --oneline -3` used to be counted under `version-history`, the row of every git verb. On 2026-11-13
	// the four asking verbs of git moved to a row of their own with an owner of their own (change
	// universal-triggers-and-rows-with-owners), and a tally that went on counting an asking verb as a writing verb
	// would be reporting a habit that had already moved as though it had not - in the same report that says the
	// owner answering it is the change being measured.
	assert.equal(t.buckets.get(GIT_READ_ROW), 1, "git log asks a question, so the tally puts it in the row of asking - and names that row by the constant the guard routes by, not by a string this file invented");
	assert.equal(t.buckets.get("version-history"), undefined, "and nothing in this fixture writes history");
	assert.equal(t.buckets.get("unrouted"), 1, `docker is no row of the table; the tally named: ${[...t.buckets.keys()]}`);

	// One call, one row: the first thing in it that is not glue. These four rows add up to the four calls.
	assert.equal(questionOf(`cd /repo && grep -rn "RichMessage(" --include='*.go' internal | head -5`), "search-symbol-or-literal", "the grep is the question; the cd and the head are the way to it");
	assert.equal(questionOf(`sed -n '1,20p' internal/config/config.go && git log --oneline -3`), "read-a-file", "the reading comes first, so the call reads");
	assert.equal(questionOf("mkdir -p out && cp a b"), "shell-glue", "a call that is only glue is called that, and nothing else");
	assert.equal(questionOf("")  , "nothing a head names");
	assert.equal(t.callBuckets.get("search-symbol-or-literal"), 2);
	assert.equal(t.callBuckets.get("read-a-file"), 1);
	assert.equal(t.callBuckets.get("unrouted"), 1);
	const perCall = [...t.callBuckets.values()].reduce((a, b) => a + b, 0);
	assert.equal(perCall, t.outer.get("bash"), "the one-row-per-call table sums to the bash calls, which is what makes it readable");

	// The two greps differ in what they searched for, and that difference is the whole measurement.
	assert.equal(t.shapes.get("identifier with call parens"), 1);
	assert.equal(t.shapes.get("prose or phrase"), 1);

	assert.equal(t.unrouted.length, 1, "the one call no row covers is stated, with the command quoted");
	assert.match(t.unrouted[0], /docker ps -q/);
});

test("the needle shapes tell a name a tool resolves from a phrase only grep reads", () => {
	assert.equal(shapeOf(needleOf(`grep -rn "worthJournaling" --include="*.go" internal/`)), "one identifier");
	assert.equal(shapeOf(needleOf(`grep -rn "piCommand(" internal`)), "identifier with call parens");
	assert.equal(shapeOf(needleOf(`rg -n 'NewCentre\\(' internal`)), "pattern of code words");
	assert.equal(shapeOf(needleOf(`grep -rn "the agent reported a compaction" internal`)), "prose or phrase");
	assert.equal(shapeOf(needleOf(`grep -rn`)), "no pattern read");
	assert.equal(needleOf(`ls -la`), "", "a command that is not a search gives no needle");
});

test("a segment's head is the command, and a FOO=bar prefix is not", () => {
	assert.deepEqual(segments(`a | b && c; d`), ["a", "b", "c", "d"]);
	assert.deepEqual(words(`grep -rn "two words" x.go`), ["grep", "-rn", "two words", "x.go"]);
	assert.deepEqual(heads(`PIBOT=1 go test ./...`), ["go"]);
	assert.deepEqual(heads(`/usr/bin/rg -n pat .`), ["rg"]);
	assert.deepEqual(heads(`if test -f x; then echo y; fi`), ["if", "then", "fi"], "every segment contributes its command head, and `then` is one");
	assert.deepEqual(heads(`echo one && grep -c x f | wc -l`), ["echo", "grep", "wc"]);
});

test("the tool calls are read out of the transcript shape pi writes", () => {
	const [one] = callsInLine(callRecord("read", { path: "x.go" }));
	assert.equal(one.tool, "read");
	assert.equal(one.input.path, "x.go");
	assert.deepEqual(callsInLine(JSON.stringify({ type: "model_change" })), []);
	assert.deepEqual(callsInLine("not json"), []);
});

test("countSessions walks a machine's own transcript layout", () => {
	const root = mkdtempSync(join(tmpdir(), "census-sessions-"));
	try {
		mkdirSync(join(root, "--repo--"), { recursive: true });
		writeFileSync(
			join(root, "--repo--", "2026-11-11T00-00-00-000Z_a.jsonl"),
			`${[callRecord("bash", { command: "grep -rn OneName ." }), callRecord("bash", { command: "cat x.go" })].join("\n")}\n`,
		);
		mkdirSync(join(root, "--other--"), { recursive: true });
		writeFileSync(join(root, "--other--", "2026-11-11T00-00-00-000Z_b.jsonl"), `${callRecord("bash", { command: "git status" })}\n`);

		const all = countSessions({ root, perProject: 0 });
		assert.equal(all.files, 2);
		assert.equal(all.outer.get("bash"), 3);

		const only = countSessions({ root, filter: "repo", perProject: 0 });
		assert.equal(only.files, 1);
		assert.equal(only.shapes.get("one identifier"), 1);
		assert.equal(only.shapes.get("prose or phrase") || 0, 0, "the filtered window holds no prose search");
	} finally {
		rmSync(root, { recursive: true, force: true });
	}
});

test("every bucket the census prints is a row of the routing table it claims to group by", (t) => {
	const table = join(import.meta.dirname, "..", "agent-rules", "AGENTS.md");
	if (!existsSync(table)) {
		t.skip("the routing table lands with row 2.1 of the-tool-surface-pays-for-itself; until it exists this assertion has no table to read");
		return;
	}
	const text = readFileSync(table, "utf8");
	for (const bucket of new Set([...BUCKET.values(), "unrouted"])) {
		assert.ok(text.includes(bucket), `the census groups calls by "${bucket}", which the installed table does not name`);
	}
	assert.equal(bucketOf("docker"), "unrouted", "an unknown command is a measurement, not a bucket someone invented");
});

// Row 6.1's claim is that a number in the report and a row of the table are the same name - and the sentence above
// it, held for months by a comparison against the table's source copy, did not say that. The machine runs the
// installed copy, and grouping that reads neither copy is grouping by a map somebody typed.
const FIXTURE_TABLE = `# A machine's table, cut to three rows

| The question | Answer it with | The shell keeps |
| --- | --- | --- |
| \`read-a-file\` | \`read\` for a file | a socket, a stream |
| \`count-something\` | nothing: this is the shell's | \`wc\`, \`sort\`, \`uniq\` |
| \`unrouted\` | stop and decide which row it belongs to | - |
`;

test("the table the machine runs with is read, and its own words route", () => {
	const parsed = parseGuidanceTable(FIXTURE_TABLE);
	assert.deepEqual(parsed.rows.map((r) => r.bucket), ["read-a-file", "count-something", "unrouted"], "the header row and the `---` row are not rows");
	assert.deepEqual(parsed.keeps.get("wc"), "count-something", "a command word the table puts in a row routes by itself, with no line of code about it");
	assert.equal(parsed.keeps.has("a socket"), false, "prose in the column is prose, not a head to route by");
	assert.equal(parsed.keeps.has("for"), false, "a row whose last column is a dash contributes no command word");

	// The table's rows are the only names the grouping may print. A head the code routes to a row the installed
	// table does not carry is not quietly grouped under that name: it falls to `unrouted` and the disagreement is
	// printed, because a bucket the machine's rules do not name is a bucket the report may not claim.
	const group = makeGrouper({ table: { path: "fixture", parsed, read: true }, coreMap: new Map([["rg", "search-symbol-or-literal"], ["wc", "count-something"]]) });
	assert.equal(group.bucketOf("wc"), "count-something");
	assert.equal(group.bucketOf("rg"), UNROUTED, "a name the table does not carry is not printable");
	assert.deepEqual(group.drift.codeOnly, ["rg -> search-symbol-or-literal"], "and the disagreement is named, not swallowed");
	assert.deepEqual(group.drift.tableOnly, ["read-a-file"], "a row no command head leads to is the quiet half of the same drift");
	assert.match(group.source, /fixture \(3 rows read\)/, group.source);
});

test("counting with a table in hand prints no bucket the table does not have", () => {
	const parsed = parseGuidanceTable(FIXTURE_TABLE);
	const group = makeGrouper({ table: { path: "fixture", parsed, read: true }, coreMap: new Map([["cat", "read-a-file"], ["wc", "count-something"]]) });
	const lines = [
		callRecord("bash", { command: "cat one.go" }),
		callRecord("bash", { command: "wc -l one.go" }),
		callRecord("bash", { command: "docker ps -q" }),
		callRecord("bash", { command: "> /tmp/x" }),
	];
	const t = countLines(lines, undefined, group);
	for (const name of [...t.buckets.keys(), ...t.callBuckets.keys()]) {
		assert.ok(parsed.buckets.has(name), `the report would print "${name}", which is no row of the table it read: ${[...parsed.buckets]}`);
	}
	assert.equal(t.callBuckets.get("unrouted"), 2, "a command no head names and a head no row covers both land in the table's own last row");
	// The segment tally counts heads, and `> /tmp/x` has no head the table or the code knows: the token the shell
	// was handed as a target is the thing that ends up unnamed. Counting it is the honest reading of a segment whose
	// head nothing routes, and the number is written here so the reading cannot drift unnoticed.
	assert.equal(t.buckets.get("unrouted"), 2, "the same name the call tally uses, for the same two reasons");
	assert.match(t.unrouted[0], /docker :: docker ps -q/, "the call that made it is quoted beside the row");
	assert.match(t.table.source, /fixture \(3 rows read\)/, "the tally carries the table it was counted with, so the report can say so");
});

test("the installed table is what a run groups by, and it has no drift on this machine", (t) => {
	const where = installedTablePath();
	if (!existsSync(where)) {
		t.skip(`no routing table at ${where}; the run falls back to the guard's map and says so in its own header`);
		return;
	}
	const group = defaultGrouper({});
	assert.equal(group.table, where);
	assert.deepEqual(group.drift, { codeOnly: [], tableOnly: [] }, `the map in the guard's core and the table the machine runs have parted: ${JSON.stringify(group.drift)}`);
	// A word the table itself assigns is enough to route by, with no help from the code map. `du` is in the
	// `list-what-is-there` row's shell column of this repository's table today.
	const parsed = parseGuidanceTable(readFileSync(where, "utf8"));
	assert.ok(parsed.rows.length >= 9, `the installed table read as a table holds ${parsed.rows.length} rows, which is fewer than the source copy carries`);
	for (const row of parsed.rows) {
		if (row.bucket === UNROUTED) continue;
		assert.ok(row.answer.length > 0, `the row ${row.bucket} answers with nothing at all`);
	}
});

// A session is long-lived, and pi writes the call's own instant into every message line. A file's last write says
// nothing about when the calls inside it were asked, and the old cut by last write therefore put a session that
// spans the instant wholly on one side: the window "before the routing table landed" lost the calls that afternoon
// had already made after it, and "after" inherited the morning's. The stamp on the line is the only honest cut.
test("a session that spans the window is cut by the stamp on each call, not by the file's last write", () => {
	const root = mkdtempSync(join(tmpdir(), "census-span-"));
	try {
		mkdirSync(join(root, "--repo--"), { recursive: true });
		const one = join(root, "--repo--", "2026-11-11T10-00-00-000Z_span.jsonl");
		const stamped = [
			callRecord("bash", { command: "cat morning.go" }, "2026-11-11T10:00:00.000Z"),
			callRecord("bash", { command: "cat afternoon.go" }, "2026-11-11T14:00:00.000Z"),
		].join("\n");
		// One call the transcript never stamped, which a window cannot place anywhere.
		writeFileSync(one, `${stamped}\n${callRecord("bash", { command: "cat undated.go" })}\n`);
		utimesSync(one, new Date("2026-11-11T18:00:00Z"), new Date("2026-11-11T18:00:00Z"));

		const before = countSessions({ root, perProject: 0, until: "2026-11-11T12:00:00Z" });
		assert.equal(before.outer.get("bash"), 1, `the morning call is before the cut and belongs to this window alone: ${before.outer.get("bash")}`);
		assert.deepEqual([before.window.from, before.window.to], ["2026-11-11T10:00:00.000Z", "2026-11-11T10:00:00.000Z"], "the window a reading covers is the first and last call counted, not the file's write");

		const after = countSessions({ root, perProject: 0, since: "2026-11-11T12:00:00Z" });
		assert.equal(after.outer.get("bash"), 1, "the afternoon half of the same session is the other window's");
		assert.deepEqual([after.window.from, after.window.to], ["2026-11-11T14:00:00.000Z", "2026-11-11T14:00:00.000Z"]);

		// A call with no stamp is neither window's, and the reading says how many it could not place.
		assert.equal(after.undated, 1, "unstamped calls are counted as unstamped, not dropped in silence");
		const whole = countSessions({ root, perProject: 0 });
		assert.equal(whole.outer.get("bash"), 3, "with no window asked, everything counts");
		assert.equal(whole.filesWithCalls, 1, "the report names the files that actually held a counted call");
	} finally {
		rmSync(root, { recursive: true, force: true });
	}
});

test("a window is an instant or a number of days, and a bare number means days back from the clock", () => {
	const now = Date.parse("2026-11-11T12:00:00.000Z");
	assert.equal(resolveInstant("2", now), now - 2 * 86400000, "`--since 2` means the last two days, which is what a person typing it means");
	assert.equal(resolveInstant("2.5", now), now - 2.5 * 86400000, "half a day is a day like any other");
	assert.equal(resolveInstant("2026-11-01T00:00:00Z", now), Date.parse("2026-11-01T00:00:00Z"), "an instant the clock can read is read as it stands");
	assert.ok(Number.isNaN(resolveInstant("the day the table landed", now)), "and a phrase is not an instant");
});

// Row 6.1's other half: a call no row covers is not dropped. It is printed with the command that made it, so
// the decision - gain a row, or keep the shell on purpose - is made on a call a person can read.
test("a call no row of the table covers is kept as unrouted, with the command that made it", () => {
	const root = mkdtempSync(join(tmpdir(), "census-unrouted-"));
	try {
		mkdirSync(join(root, "--repo--"), { recursive: true });
		writeFileSync(
			join(root, "--repo--", "2026-11-11T00-00-00-000Z_u.jsonl"),
			`${[callRecord("bash", { command: "docker ps -q" }), callRecord("bash", { command: "grep -rn OneName ." })].join("\n")}\n`,
		);
		const t = countSessions({ root, perProject: 0 });
		assert.equal(t.callBuckets.get("unrouted"), 1, `one of the two calls answers a question no row names: ${[...t.callBuckets]}`);
		assert.equal(t.unrouted.length, 1, JSON.stringify(t.unrouted));
		assert.match(t.unrouted[0], /docker :: docker ps -q/, t.unrouted[0]);

		const printed = [];
		// The report is written to stdout directly (that is what makes the report the product), so this is the
		// stream a person reads and the stream the assertion has to watch - not console.log, which the script
		// does not use.
		const original = process.stdout.write.bind(process.stdout);
		process.stdout.write = (chunk) => {
			printed.push(String(chunk));
			return true;
		};
		try {
			report(t, []);
		} finally {
			process.stdout.write = original;
		}
		assert.ok(
			printed.some((line) => line.includes("docker ps -q")),
			`the printed report carries the command itself, not only the bucket: ${printed.join(" | ")}`,
		);
	} finally {
		rmSync(root, { recursive: true, force: true });
	}
});

// Row 6.2: a delta between two readings of one machine is only a number if each reading names the two instants
// it was cut at. The window the report prints is what the transcripts show, so a quoted window never claims
// more than the machine holds.
test("a window cut at two instants reads the sessions between them and names what it read", () => {
	const root = mkdtempSync(join(tmpdir(), "census-window-"));
	const at = (iso) => ({ at: new Date(iso), mtime: new Date(iso) });
	try {
		mkdirSync(join(root, "--repo--"), { recursive: true });
		const before = join(root, "--repo--", "2026-11-01T00-00-00-000Z_before.jsonl");
		const after = join(root, "--repo--", "2026-11-10T00-00-00-000Z_after.jsonl");
		writeFileSync(before, `${callRecord("bash", { command: "cat old.go" }, "2026-11-01T00:00:00.000Z")}\n`);
		writeFileSync(after, `${callRecord("bash", { command: "cat new.go" }, "2026-11-10T00:00:00.000Z")}\n`);
		for (const [file, when] of [[before, at("2026-11-01T00:00:00Z")], [after, at("2026-11-10T00:00:00Z")]]) {
			utimesSync(file, when.at, when.mtime);
		}

		const later = countSessions({ root, perProject: 0, since: "2026-11-05T00:00:00Z" });
		assert.equal(later.files, 1, "the window named by --since holds the session written after it");
		assert.deepEqual([later.window.from, later.window.to], ["2026-11-10T00:00:00.000Z", "2026-11-10T00:00:00.000Z"]);

		const earlier = countSessions({ root, perProject: 0, until: "2026-11-05T00:00:00Z" });
		// Both files are read, because a file whose last write is after the cut can still hold calls made before
		// it; what the cut removes is the calls, not the file. The old claim here was `files === 1`, which was the
		// mtime shortcut talking, and the shortcut is what lost the spanning session.
		assert.equal(earlier.files, 2, "--until reads both sessions, because only a last write before the start is safe to skip");
		assert.equal(earlier.filesWithCalls, 1, "and the report says how many of them held a call inside the window");
		assert.deepEqual([earlier.window.from, earlier.window.to], ["2026-11-01T00:00:00.000Z", "2026-11-01T00:00:00.000Z"]);

		const whole = countSessions({ root, perProject: 0 });
		assert.equal(whole.files, 2);
		assert.deepEqual([whole.window.from, whole.window.to], ["2026-11-01T00:00:00.000Z", "2026-11-10T00:00:00.000Z"], "the window a reading covers is printed even when nothing was asked for");

		assert.throws(() => countSessions({ root, perProject: 0, since: "the day the table landed" }), /neither an instant the clock can read nor a number of days/);
	} finally {
		rmSync(root, { recursive: true, force: true });
	}
});


// --------------------------------------------------------------------------- the cohort a change actually reached

/** The first line of a transcript, with a stamp and nothing else: the session's birthday. */
const bornRecord = (iso) => JSON.stringify({ type: "session_info", timestamp: iso, name: "a session" });

test("a transcript's birthday is the stamp on its first line, and no stamp at all is not a late birthday", async () => {
	const { birthOf } = await import("./bash-census.mjs");
	assert.equal(birthOf(`${bornRecord("2026-11-11T07:00:00Z")}\n`), Date.parse("2026-11-11T07:00:00Z"));
	assert.equal(
		birthOf(`{ not json at all\n${bornRecord("2026-11-11T09:00:00Z")}\n`),
		Date.parse("2026-11-11T09:00:00Z"),
		"a first line the parser cannot read is skipped, not taken as an unknown birthday",
	);
	assert.equal(birthOf(`${JSON.stringify({ type: "session_info", name: "no stamp anywhere" })}\n`), null);
});

test("a change reaches the sessions that booted after it, and not the ones that booted before it", () => {
	// The cut is 08:30. The old session keeps writing after the cut; those calls still belong to the surface the
	// session booted with, so counting them as "after the change" measures a change in a window it never touched.
	const root = mkdtempSync(join(tmpdir(), "census-cohort-"));
	try {
		mkdirSync(join(root, "--repo--"), { recursive: true });
		writeFileSync(
			join(root, "--repo--", "old.jsonl"),
			[
				bornRecord("2026-11-11T07:00:00Z"),
				callRecord("bash", { command: "cat morning.go" }, "2026-11-11T07:30:00Z"),
				callRecord("read", { path: "x.go" }, "2026-11-11T09:00:00Z"),
				callRecord("bash", { command: "grep -rn OneName ." }, "2026-11-11T09:30:00Z"),
			].join("\n") + "\n",
		);
		writeFileSync(
			join(root, "--repo--", "new.jsonl"),
			[bornRecord("2026-11-11T08:40:00Z"), callRecord("read", { path: "y.go" }, "2026-11-11T08:50:00Z"), callRecord("read", { path: "z.go" }, "2026-11-11T09:10:00Z")].join("\n") + "\n",
		);
		writeFileSync(join(root, "--repo--", "undated.jsonl"), `${callRecord("bash", { command: "ls" })}\n`);

		const effect = { id: "E9", what: "the guard answers the second search instead of refusing", live_from: "2026-11-11T08:30:00.000Z", effect: "new-session" };
		const after = countSessions({ root, perProject: 0, bornSince: effect.live_from, effect });
		assert.equal(after.filesWithCalls, 1, "only the session born after the cut");
		assert.equal(after.outer.get("read"), 2, "its own two reads - the old session's late read is not this cohort's");
		assert.deepEqual(ledgerRow(after).effect, effect, "a reading says which change its window was cut at, or the next reading cannot call itself its after");

		const before = countSessions({ root, perProject: 0, bornBefore: effect.live_from });
		assert.equal(before.filesWithCalls, 1);
		assert.equal(before.outer.get("bash"), 2, "the old session's calls, whenever they happened");

		// The transcript with no birthday belongs to neither cohort, and the reading says how many were lost that
		// way: a cohort that quietly dropped files is a cohort whose share is a guess with a decimal point.
		assert.equal(after.birthUnknown, 1);
		assert.equal(before.birthUnknown, 1);
	} finally {
		rmSync(root, { recursive: true, force: true });
	}
});

test("a ledger row cut at no change says so, and one cut at a change carries it whole", () => {
	const lines = [callRecord("bash", { command: "ls" }, "2026-11-11T08:00:00Z"), callRecord("read", { path: "a.go" }, "2026-11-11T08:01:00Z")];
	const plain = ledgerRow(countLines(lines, undefined, makeGrouper({})), "2026-11-11T09:00:00Z");
	assert.equal(plain.effect, null, "a window cut at no change is attached to none, and the row says so rather than guessing");

	// Two windows cut at two different changes are two different questions; the census prints that before the
	// arrows, which it can only do if the field survives the trip through the ledger file.
	const t = countLines(lines, undefined, makeGrouper({}));
	t.effect = { id: "E4", what: "the guard answers the second search", live_from: "2026-11-11T08:20:00.000Z", effect: "new-session", meaning: "" };
	const cut = ledgerRow(t, "2026-11-11T09:00:00Z");
	assert.deepEqual(cut.effect, { id: "E4", what: "the guard answers the second search", live_from: "2026-11-11T08:20:00.000Z", effect: "new-session" });
	assert.equal(JSON.parse(JSON.stringify(cut)).effect.id, "E4", "and a row read back from the ledger still knows its own cut");
});

// ------------------------------------------------------------- a call the guard answered through the index

// Measured on this machine the morning the stamp went in: the reading counted 320 shell calls and said the
// installer's tools answered 8,7%. The transcripts of the same window held the stamp of calls the guard had
// answered with the index in place of the shell - answers the reading was charging to the shell because the
// transcript keeps the call the caller asked for, not the tool that produced the bytes.
/** The words `report` puts on the stream a person reads. The report prints rather than returns, because the report
 * is the product, and this is how a test reads it without inventing a second way out of the tool. */
function printedBy(tallyArg) {
	const printed = [];
	const original = process.stdout.write.bind(process.stdout);
	process.stdout.write = (chunk) => {
		printed.push(String(chunk));
		return true;
	};
	try {
		report(tallyArg, []);
	} finally {
		process.stdout.write = original;
	}
	return printed.join("");
}

const guardedSearch = (id) =>
	JSON.stringify({
		type: "message",
		timestamp: "2026-11-12T04:00:06.000Z",
		message: {
			role: "toolResult",
			toolCallId: id,
			toolName: "bash",
			content: [{ type: "text", text: `the index answered\n\n<!-- pibot:route-guard action=substitute row=search-symbol-or-literal call=${id} -->` }],
		},
	});

test("a call the guard answered in place is counted as our tool and stops being the shell's", () => {
	const lines = [
		callRecord("bash", { command: "grep -rn OneName ." }, "2026-11-12T04:00:00.000Z"),
		guardedSearch("c1"),
		callRecord("bash", { command: "grep -rn TwoName ." }, "2026-11-12T04:00:10.000Z"),
	];
	const t = countLines(lines, undefined, makeGrouper({}));
	const total = [...t.outer.values()].reduce((a, b) => a + b, 0);
	assert.equal(t.outer.get("bash"), 1, `two searches were asked and one was answered by the index: ${t.outer.get("bash")}`);
	assert.equal(total, 2, "the answered call is not dropped: the reading still knows two calls were asked for");
	assert.equal(t.outer.get("route-guard"), 1, "and it names what answered the other one");
	assert.equal(t.origin.get("pi's own"), 1, "one call answered by pi's own tool");
	assert.equal(t.origin.get("pibot's own"), 1, "and one answered by the tool this repository installs");
	assert.equal(t.substituted, 1);
	assert.deepEqual([...t.guardAnswered.entries()], [["search-symbol-or-literal", 1]], "the row the call belonged to is named by the stamp, not guessed");
	assert.equal(t.callBuckets.get("search-symbol-or-literal"), 1, "one search call still stands in the shell's column");
});

test("the same answer quoted again by a compaction is one call, not two", () => {
	const quoted = JSON.stringify({ type: "message", message: { role: "user", content: [{ type: "text", text: "the summary repeats: <!-- pibot:route-guard action=substitute row=search-symbol-or-literal call=c1 -->" }] } });
	const t = countLines([callRecord("bash", { command: "grep -rn OneName ." }, "2026-11-12T04:00:00.000Z"), guardedSearch("c1"), quoted], undefined, makeGrouper({}));
	assert.equal(t.substituted, 1, "the call's id is in the stamp precisely so a repeated text is not a second answer");
});

test("an answer whose call is outside the window moves nothing, because the window never counted it", () => {
	const stampLine = guardedSearch("c1");
	const inside = countLines([callRecord("bash", { command: "grep -rn OneName ." }, "2026-11-12T04:00:00.000Z"), stampLine], undefined, makeGrouper({}));
	assert.equal(inside.substituted, 1, "the same pair read with no window counts it, and the stamp's own instant is what places it");
	assert.equal(inside.outer.get("bash"), 0);

	const outside = countLines([callRecord("bash", { command: "grep -rn OneName ." }, "2026-11-12T04:00:00.000Z"), stampLine], undefined, makeGrouper({}), { from: null, to: Date.parse("2026-11-12T04:00:01.000Z") });
	assert.equal(outside.substituted, 0, "the answer is stamped 04:00:06, past the cut, so this window cannot know what answered the call");
	assert.equal(outside.outer.get("bash"), 1, "and the call stands as the shell's: a window that cannot see the answer does not guess one");
});

// A reading that does not say how it got its numbers is a number with a story attached, so the ledger row keeps
// the substitution whole: the count, and the rows the guard's index answered instead of the shell.
test("the ledger row says how many of the shell's calls the guard answered, and at which rows", () => {
	const counted = countLines([callRecord("bash", { command: "grep -rn OneName ." }, "2026-11-12T04:00:00.000Z"), guardedSearch("c1")], undefined, makeGrouper({}));
	const row = ledgerRow(counted);
	assert.equal(row.substituted, 1, "a reading says how many of its shell calls were answered by our tool");
	assert.deepEqual(row.guardRow, { "search-symbol-or-literal": 1 }, "and it says at which rows");
	assert.equal(ledgerRow(countLines([callRecord("read", { path: "a.go" }, "2026-11-12T04:00:00.000Z")], undefined, makeGrouper({}))).substituted, 0, "a reading with nothing answered in place says zero, not nothing");
});

// A build that had not yet learned to name the row stamped the answer with an empty row. Those answers exist in the
// transcripts of sessions that ran across the deploy, and dropping them would report a smaller share of our own
// tools than the machine actually answered.
test("an answer whose stamp names no row still counts as answered, in a row of its own", () => {
	const bare = guardedSearch("c9").replace("row=search-symbol-or-literal", "row=");
	const t = countLines([callRecord("bash", { command: "grep -rn OneName ." }, "2026-11-12T04:00:00.000Z"), bare], undefined, makeGrouper({}));
	assert.equal(t.substituted, 1, "the answer is not thrown away because the row is missing");
	assert.equal(t.guardAnswered.get("row not stamped"), 1, "and it is not quietly attributed to a row nobody named");
	assert.equal(t.outer.get("bash"), 0, "it still leaves the shell's column");
});

// The finding that a bare "0 from pibot's own" hides: the answers are there, the window simply cannot use them.
test("a window that read answers but could not use one of them says so instead of printing nothing", () => {
	const counted = countLines(
		[callRecord("bash", { command: "grep -rn OneName ." }, "2026-11-12T04:00:00.000Z"), guardedSearch("c2")],
		undefined,
		makeGrouper({}),
		{ from: null, to: Date.parse("2026-11-12T04:00:01.000Z") },
	);
	assert.equal(counted.substituted, 0);
	assert.equal(counted.stampsSeen, 1);
	const text = printedBy(counted);
	assert.match(text, /the guard answered 1 call in place, but no answer could be moved/);
	assert.match(text, /1 is stamped outside the window/);
	assert.equal(ledgerRow(counted).stamps_seen, 1, "and the ledger keeps the difference between nothing answered and nothing usable");
});

// The share a change to the mechanism is meant to move, read out of the table rather than from a list of row names
// kept beside the counting - so a row added to the table becomes reachable by the reading the moment it is written.
// The rows are assembled from lines rather than written as one template literal, because the table's own cells are
// full of backticks and a template literal would end at the first of them.
const ROUTED_TABLE = [
	"| The question | Answer it with | The shell keeps |",
	"| --- | --- | --- |",
	"| `read-a-file` | `read` for a file | `cat`, a socket |",
	"| `build-or-test` | nothing: this is the shell's | `make`, `npm` |",
	"| `a-long-build` | nothing: this is the shell's. A build expected to outlive a minute goes through `bg_run` | `make` |",
	"| `unrouted` | stop and decide which row it belongs to | - |",
].join("\n");

test("the rows a tool answers are known from the table, by its own convention about backticks", () => {
	const parsed = parseGuidanceTable(ROUTED_TABLE);
	assert.deepEqual([...parsed.routable].sort(), ["a-long-build", "read-a-file"], "the rows whose answer cell names a tool, and only those");
	assert.ok(!parsed.routable.has("build-or-test"), "a row the table gives wholly to the shell is not reachable by a tool");
	assert.ok(!parsed.routable.has("unrouted"), "a row nobody has decided is not a tool's row either");
	// A row can be mostly the shell's and still name a tool, the way `a-long-build` hands a long build to `bg_run`.
	// Reachability is a property of the row, so such a row is reachable: hiding it would flatter the shell.
});

const REACH_TABLE = `| The question | Answer it with | The shell keeps |
| --- | --- | --- |
| \`read-a-file\` | \`read\` for a file | \`cat\`, a socket |
| \`build-or-test\` | nothing: this is the shell's | \`make\`, \`npm\` |
| \`unrouted\` | stop and decide which row it belongs to | - |
`;

test("the reading separates the shell's calls a tool could answer from the ones the table gives it on purpose", () => {
	const group = makeGrouper({ table: { read: true, path: "table.md", why: "", parsed: parseGuidanceTable(REACH_TABLE) } });
	const t = countLines(
		[
			callRecord("bash", { command: "cat notes.txt" }, "2026-11-12T04:00:00.000Z"),
			callRecord("bash", { command: "npm test" }, "2026-11-12T04:00:01.000Z"),
			callRecord("bash", { command: "docker ps" }, "2026-11-12T04:00:02.000Z"),
		],
		undefined,
		group,
	);
	const reach = countRoutable(t);
	assert.deepEqual(
		{ inRoutable: reach.inRoutable, inShellRows: reach.inShellRows, unroutedCalls: reach.unroutedCalls, known: reach.known },
		{ inRoutable: 1, inShellRows: 1, unroutedCalls: 1, known: true },
		"one call in a row a tool answers, one the shell keeps, one nobody decided",
	);
	const text = printedBy(t);
	assert.match(text, /asked a question this table answers with a tool/);
	assert.match(text, /gives to the shell on purpose/);
	const row = ledgerRow(t);
	assert.equal(row.shell_calls_in_tool_rows, 1, "the ledger keeps the reachable number, because that is the one a change moves");
	assert.equal(row.shell_calls_in_shell_rows, 1);

	const blind = countLines([callRecord("bash", { command: "npm test" }, "2026-11-12T04:00:00.000Z")], undefined, makeGrouper({}));
	assert.equal(countRoutable(blind).known, false, "without a table read, the reading does not claim a reachability it cannot know");
	assert.doesNotMatch(printedBy(blind), /answers with a tool/);
});

test("a cut read on both sides of itself is judged in the same words the book of readings uses", () => {
	const before = { asked: 100, bash: 48, own: 3, installed: 9, at: "2026-11-12T06:34:15.351Z" };
	const after = { asked: 60, bash: 30, own: 6, installed: 4, at: "2026-11-12T08:00:00Z" };
	const led = ledgerDelta(before, after).join("\n");
	const cut = ledgerDelta(before, after, "the same cut read on both sides of it - E8, live from 2026-11-12T06:34:15.351Z").join("\n");
	assert.match(cut, /^the same cut read on both sides of it/, "the lead line says whose window this is, so the arrows cannot be read as a verdict about another change");
	assert.match(cut, /shell as a share of everything asked: 48% -> 50% \(\+2 pp, worse\)/);
	assert.match(cut, /pibot's own extensions as a share: 3% -> 10% \(\+7 pp, better\)/);
	assert.match(cut, /this installer's tools as a share: 12% -> 17% \(\+5 pp, better\)/);
	assert.equal(cut.split("\n").length, led.split("\n").length, "the same three numbers, whichever lead they are read under");
});

// The cut block - the part that says what a change did - is only reachable through the command line, and it got
// written tonight without a test on it because the only sessions it could read were the machine's own. `--sessions`
// exists so this file can hand it a transcript written by hand.
test("the command line, given a transcript and a journal of its own, judges a change end to end", () => {
	const root = mkdtempSync(join(tmpdir(), "pibot-census-cli-"));
	const sessions = join(root, "sessions", "--media-fake-project--");
	mkdirSync(sessions, { recursive: true });
	const before = [
		callRecord("bash", { command: "cat internal/pi/manager.go" }, "2026-11-12T03:59:00.000Z"),
		callRecord("bash", { command: "go test ./..." }, "2026-11-12T04:30:00.000Z"),
		callRecord("symbol_search", { query: "manager reload" }, "2026-11-12T04:31:00.000Z"),
	].join("\n") + "\n";
	writeFileSync(join(sessions, "2026-11-12T03-00-00-000Z_session-a.jsonl"), before);
	const journal = join(root, "journal.jsonl");
	const ledger = join(root, "readings.jsonl");
	record({ what: "the guard that answers prose searches by silence", effect: "restart", commit: "abc1234", at: "2026-11-12T04:00:00Z", restartIso: "2026-11-12T04:00:00.000Z", note: "written by the deploy itself", path: journal });

	const cli = join(import.meta.dirname, "bash-census.mjs");
	const ran = spawnSync(process.execPath, [cli, "--sessions", join(root, "sessions"), "--effect=E1", `--ledger=${ledger}`], {
		encoding: "utf8",
		env: { ...process.env, PIBOT_JOURNAL: journal },
	});
	const out = `${ran.stdout}\n${ran.stderr}`;
	assert.equal(ran.status, 0, `the reading should end quietly, and it did not:\n${out}`);
	assert.match(out, /cut at E1, live from 2026-11-12T04:00:00\.000Z/, "the cut names the moment it was made at");
	assert.match(out, /before the cut:\s+\d+ session\(s\),\s+\d+ direct calls - shell \d+(\.\d)?%/);
	assert.match(out, /the same cut read on both sides of it - E1/);
	assert.match(out, /shell as a share of everything asked: \d+% -> \d+% \([+-]?\d+ pp, (better|worse)\)/);
	assert.match(out, /a window is only as wide as the sessions that ran in it/);
	assert.ok(existsSync(ledger), "a run asked to write the book writes it, and the reading survives its own process");

	// The guard's own account, wired into the same reading. Two shapes are asserted, not numbers: what is said when
	// a window was never asked for, and that the unit named on the command line is the unit the reading answers for.
	const noWindow = spawnSync(process.execPath, [cli, "--sessions", join(root, "sessions"), "--guard"], {
		encoding: "utf8",
		env: { ...process.env, PIBOT_JOURNAL: journal },
	});
	assert.equal(noWindow.status, 0, noWindow.stderr);
	assert.match(noWindow.stdout, /--guard was asked with no window/, "a count over a whole unit's journal is not a rate of anything, and the tool says that instead of printing a number");

	const otherUnit = "definitely-not-a-unit.service";
	const withWindow = spawnSync(process.execPath, [cli, "--sessions", join(root, "sessions"), "--since=2026-11-12T03:00:00Z", "--until=2026-11-12T05:00:00Z", `--guard=${otherUnit}`], {
		encoding: "utf8",
		env: { ...process.env, PIBOT_JOURNAL: journal },
	});
	assert.equal(withWindow.status, 0, withWindow.stderr);
	assert.match(withWindow.stdout, new RegExp(`the guard's own account of this same window, from the journal of ${otherUnit}`), "the reading answers for the unit it was told to read");
	assert.match(withWindow.stdout, /lines in this window: 0 about calls|was not read/);
	assert.equal(JSON.parse(readFileSync(ledger, "utf8").trim()).effect.id, "E1", "and the row says which change it is a reading of");
	rmSync(root, { recursive: true, force: true });
});
