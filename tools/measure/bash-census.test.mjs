// The census reads a transcript and counts what the agent asked. This file holds the two halves together:
// a transcript whose calls are known in advance, and the counts the script must print for it. A change to
// the buckets or to the needle shapes that is not a change to a rule the repository names goes red here.
//
//   node --test tools/measure/bash-census.test.mjs

import test from "node:test";
import assert from "node:assert/strict";
import { mkdtempSync, mkdirSync, writeFileSync, rmSync, readFileSync, existsSync, utimesSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";

import { BUCKET, bucketOf, heads, needleOf, questionOf, shapeOf, segments, words, callsInLine, countLines, countSessions, report } from "./bash-census.mjs";

/** One pi transcript record holding a single tool call, in the shape pi writes it. */
function callRecord(tool, input) {
	return JSON.stringify({ type: "message", message: { role: "assistant", content: [{ type: "toolCall", name: tool, input }] } });
}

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
	assert.equal(t.buckets.get("version-history"), 1);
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
			[callRecord("bash", { command: "grep -rn OneName ." }), callRecord("bash", { command: "cat x.go" })].join("\n") + "\n",
		);
		mkdirSync(join(root, "--other--"), { recursive: true });
		writeFileSync(join(root, "--other--", "2026-11-11T00-00-00-000Z_b.jsonl"), callRecord("bash", { command: "git status" }) + "\n");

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

// Row 6.1's other half: a call no row covers is not dropped. It is printed with the command that made it, so
// the decision - gain a row, or keep the shell on purpose - is made on a call a person can read.
test("a call no row of the table covers is kept as unrouted, with the command that made it", () => {
	const root = mkdtempSync(join(tmpdir(), "census-unrouted-"));
	try {
		mkdirSync(join(root, "--repo--"), { recursive: true });
		writeFileSync(
			join(root, "--repo--", "2026-11-11T00-00-00-000Z_u.jsonl"),
			[callRecord("bash", { command: "docker ps -q" }), callRecord("bash", { command: "grep -rn OneName ." })].join("\n") + "\n",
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
		writeFileSync(before, callRecord("bash", { command: "cat old.go" }) + "\n");
		writeFileSync(after, callRecord("bash", { command: "cat new.go" }) + "\n");
		for (const [file, when] of [[before, at("2026-11-01T00:00:00Z")], [after, at("2026-11-10T00:00:00Z")]]) {
			utimesSync(file, when.at, when.mtime);
		}

		const later = countSessions({ root, perProject: 0, since: "2026-11-05T00:00:00Z" });
		assert.equal(later.files, 1, "the window named by --since holds the session written after it");
		assert.deepEqual([later.window.from, later.window.to], ["2026-11-10T00:00:00.000Z", "2026-11-10T00:00:00.000Z"]);

		const earlier = countSessions({ root, perProject: 0, until: "2026-11-05T00:00:00Z" });
		assert.equal(earlier.files, 1, "--until cuts the other way over the same fixture");
		assert.deepEqual([earlier.window.from, earlier.window.to], ["2026-11-01T00:00:00.000Z", "2026-11-01T00:00:00.000Z"]);

		const whole = countSessions({ root, perProject: 0 });
		assert.equal(whole.files, 2);
		assert.deepEqual([whole.window.from, whole.window.to], ["2026-11-01T00:00:00.000Z", "2026-11-10T00:00:00.000Z"], "the window a reading covers is printed even when nothing was asked for");

		assert.throws(() => countSessions({ root, perProject: 0, since: "the day the table landed" }), /not an instant/);
	} finally {
		rmSync(root, { recursive: true, force: true });
	}
});
