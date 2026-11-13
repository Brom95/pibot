// The reading of the dispatcher's own journal (row 5.1 of universal-triggers-and-rows-with-owners): a row with an
// owner is judged by two numbers side by side - how often the hint fired, and how often the call that followed went
// to the owner instead of back to the shell. A count of firings alone is a claim about the mechanism; the second
// number is the claim about behaviour, and it is the one that says whether the row is earning its place.
//
// The fixture below is the journal as the dispatcher writes it: one line per decision, the claim carried in `detail`
// as `row -> owner`, the answer to it one line later with the same pair. Nothing here invents a shape the writer
// does not produce - the dispatcher's own wiring test (skill-dispatch.wiring.test.mjs, "5.1 the hint carries a
// second number") writes these very decisions through the real handler, and the two files are kept in step by the
// pair they share.
import test from "node:test";
import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { mkdtempSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { fileURLToPath } from "node:url";
import { readLines, pairOf, hintOutcome, render, repairList, dispatchJournalPath } from "./dispatch-journal.mjs";

const HERE = fileURLToPath(new URL(".", import.meta.url));
const SCRIPT = join(HERE, "dispatch-journal.mjs");

/** A journal line as the dispatcher writes it. The fields that are not counted are still here, because a reading of
 * a journal is a reading of lines and not of the four fields it happens to want. */
const obj = (o) => ({ at: "2026-11-13T04:00:00.000Z", effect: "E40", session: "s1", trigger: "direct-call", skill: "own-the-tool", mode: "hint", from: "machine", chars: 0, ...o });
const text = (lines) => lines.map((l) => (typeof l === "string" ? l : JSON.stringify(l))).join("\n");

const fired = (row, tool) => obj({ decision: "delivered", detail: `${row} -> ${tool}` });
const followed = (row, tool) => obj({ decision: "hint-followed", detail: `${row} -> ${tool}, and the next call went there (hint at 2026-11-13T04:00:00.000Z)` });
const unmoved = (row, tool, was = "bash") => obj({ decision: "hint-unmoved", detail: `${row} -> ${tool}, the next call was ${was} (hint at 2026-11-13T04:00:00.000Z)` });

test("the pair a hint carries is read back out of both halves of it", () => {
	assert.deepEqual(pairOf(fired("history-questions", "git_history")), { row: "history-questions", tool: "git_history" }, "the claim itself");
	assert.deepEqual(pairOf(followed("history-questions", "git_history")), { row: "history-questions", tool: "git_history" }, "and the answer to it, which carries the same pair in front of the sentence");
	assert.deepEqual(pairOf(unmoved("read-a-file", "read", "bash")), { row: "read-a-file", tool: "read" }, "a row answered by another tool keeps naming the row it was about");
	assert.equal(pairOf(obj({ decision: "hint-followed" })), null, "a line with no pair is nobody's number");
	assert.equal(pairOf(obj({ decision: "delivered", detail: "openspec/changes/x/tasks.md - the moment of the first product file" })), null, "and a delivery about a moment, not a row, is nobody's number either");
});

test("five hits, three of them to the owner: the row's two numbers, printed side by side", () => {
	// The fixture the Verify line of row 5.1 asked for, and the sentence it expects out of it.
	const lines = [fired("history-questions", "git_history"), fired("history-questions", "git_history"), fired("history-questions", "git_history"), fired("history-questions", "git_history"), fired("history-questions", "git_history"), followed("history-questions", "git_history"), followed("history-questions", "git_history"), followed("history-questions", "git_history"), unmoved("history-questions", "git_history"), unmoved("history-questions", "git_history")];
	const { lines: read, broken } = readLines(text(lines) + "\n");
	assert.equal(broken, 0, "a whole journal reads whole");
	assert.equal(read.length, 10);
	const outcome = hintOutcome(read);
	assert.equal(outcome.length, 1, "one row, one entry - the numbers are the row's, not the rule's");
	assert.equal(outcome[0].fired, 5, "five hints fired at the row");
	assert.equal(outcome[0].moved, 3, "three of them were followed by a call of the owner");
	assert.equal(outcome[0].stayed, 2, "two were followed by a call back at the shell");
	assert.equal(outcome[0].unanswered, 0, "and every claim got its answer in this window");
	const printed = render(outcome).join("\n");
	assert.ok(printed.includes("3 of 5"), `the reading prints the pair as «3 of 5»: ${printed}`);
	assert.ok(printed.includes("history-questions") && printed.includes("git_history"), "it names the row and the owner it counted: " + printed);
	assert.ok(!printed.includes("TO REPAIR"), "three moves out of five is not a row to repair: " + printed);
});

test("a hint that fired and left the next call in the shell is listed as a row to repair", () => {
	// Row 5.2's mechanism lives here: the reading names the rows whose hint changed nothing, and closing such a row
	// is then a change of the tool, of the wording, or of the table's row - not a line saying it was done.
	const outcome = hintOutcome([fired("search-symbol-or-literal", "symbol_search"), fired("search-symbol-or-literal", "symbol_search"), unmoved("search-symbol-or-literal", "symbol_search"), unmoved("search-symbol-or-literal", "symbol_search", "grep")]);
	assert.equal(outcome[0].fired, 2);
	assert.equal(outcome[0].moved, 0);
	const printed = render(outcome).join("\n");
	assert.ok(printed.includes("0 of 2"), `both numbers are printed even when the second one is zero, because hiding it is how the row survives: ${printed}`);
	assert.ok(printed.includes("ROW TO REPAIR"), "and the row is marked where it stands: " + printed);
	assert.ok(printed.includes("to repair:"), "and in the list the reading closes with: " + printed);
	assert.deepEqual(
		repairList(outcome).map((r) => r.row),
		["search-symbol-or-literal"],
		"the list is a value the report is built from, not a sentence a caller has to parse back",
	);
});

test("a hint whose call has not come yet is neither a move nor a miss", () => {
	// The last hint of a session has no answer in the window. Counting it as a failure would let the reading accuse
	// the mechanism of a thing it has not been shown; counting it as nothing would hide a hint that never lands.
	const outcome = hintOutcome([fired("list-what-is-there", "project_report")]);
	assert.equal(outcome[0].fired, 1);
	assert.equal(outcome[0].moved, 0);
	assert.equal(outcome[0].stayed, 0);
	assert.equal(outcome[0].unanswered, 1, "it waits in its own number");
	const printed = render(outcome).join("\n");
	assert.ok(printed.includes("1 still await their call"), `and it is said in words: ${printed}`);
	assert.deepEqual(repairList(outcome), [], "a row that has not been answered is not a row shown to have failed");
});

test("two rows are two pairs of numbers, and a hint with no owner in it is nobody's number", () => {
	const outcome = hintOutcome([fired("history-questions", "git_history"), followed("history-questions", "git_history"), fired("read-a-file", "read"), unmoved("read-a-file", "read"), obj({ decision: "delivered", detail: "count-something ->" }), obj({ decision: "delivered", detail: "openspec/changes/x/tasks.md - the moment of the first product file" })]);
	assert.equal(outcome.length, 2, "the two rows with owners, and nothing else");
	assert.deepEqual(
		outcome.map((r) => [r.row, r.moved, r.fired]),
		[
			["history-questions", 1, 1],
			["read-a-file", 0, 1],
		],
		"each row carries its own pair, and equal firings are ordered by the name so the report reads the same twice",
	);
	assert.ok(!outcome.some((r) => r.row === "count-something"), "a hint that named no owner has no owner to follow, so it is not counted");
});

test("a torn last line is skipped and said, and the rest of the journal still counts", () => {
	const { lines, broken } = readLines(text([fired("history-questions", "git_history"), followed("history-questions", "git_history")]) + '\n{"at":"2026-11-13T04:0');
	assert.equal(broken, 1, "the torn line is counted, not swallowed");
	assert.equal(lines.length, 2, "and the whole lines are kept");
	assert.equal(hintOutcome(lines)[0].moved, 1, "the numbers survive the torn tail");
});

test("the window is cut at the deploy, and two sessions stay apart", () => {
	const before = obj({ at: "2026-11-11T04:00:00.000Z", ...{ detail: "history-questions -> git_history", decision: "delivered" } });
	const inside = obj({ at: "2026-11-13T05:00:00.000Z", detail: "history-questions -> git_history", decision: "hint-followed" });
	const other = obj({ at: "2026-11-13T05:00:01.000Z", session: "s2", detail: "read-a-file -> read", decision: "hint-unmoved" });
	const all = hintOutcome([before, inside, other]);
	assert.equal(all.length, 2, "the window of a reading does not split rows, and both sessions are visible when nobody asked to split them");
	const one = hintOutcome([before, inside, other], { session: "s1" });
	assert.deepEqual(
		one.map((r) => [r.row, r.fired, r.moved]),
		[["history-questions", 1, 1]],
		"a session asked for is the session read: the other run's hint does not borrow these numbers",
	);
});

test("the reading refuses a flag it does not read, and its exit code carries the finding", () => {
	const dir = mkdtempSync(join(tmpdir(), "dispatch-journal-"));
	const clean = join(dir, "clean.jsonl");
	const repairing = join(dir, "repair.jsonl");
	writeFileSync(clean, text([fired("history-questions", "git_history"), followed("history-questions", "git_history")]) + "\n");
	writeFileSync(repairing, text([fired("history-questions", "git_history"), unmoved("history-questions", "git_history")]) + "\n");

	const quiet = spawnSync("node", [SCRIPT, "--journal", clean, "--quiet"], { encoding: "utf8" });
	assert.equal(quiet.status, 0, `a row that moved exits clean: ${quiet.stderr}`);

	const found = spawnSync("node", [SCRIPT, "--journal", repairing], { encoding: "utf8" });
	assert.equal(found.status, 3, "a row whose hint changed nothing makes the reading loud: " + found.stdout + found.stderr);
	assert.match(found.stdout, /ROW TO REPAIR/, "and says which row in words, not only in a code: " + found.stdout);

	const spaced = spawnSync("node", [SCRIPT, "--journal", clean, "--json"], { encoding: "utf8" });
	assert.equal(spaced.status, 0, `the value may be given with a space and not only with a sign: ${spaced.stderr}`);
	assert.equal(JSON.parse(spaced.stdout).journal, clean, "and the reading then reads the file it was pointed at, not a file named \"true\": " + spaced.stdout);

	const dangling = spawnSync("node", [SCRIPT, "--journal"], { encoding: "utf8" });
	assert.equal(dangling.status, 2, "a value asked for and not given is refused, not read as the flag's own name: " + dangling.stderr);

	const wrong = spawnSync("node", [SCRIPT, "--since-days", "1"], { encoding: "utf8" });
	assert.equal(wrong.status, 2, "a flag this reading does not read is refused before anything is printed: " + wrong.stderr);
	assert.match(wrong.stderr, /not a flag this reading reads/, "and the refusal names the vocabulary it does have: " + wrong.stderr);

	const missing = spawnSync("node", [SCRIPT, "--journal", join(dir, "nope.jsonl")], { encoding: "utf8" });
	assert.equal(missing.status, 0, "a journal the machine has not written yet is an empty reading, not a failed one: " + missing.stderr + missing.stdout);
	assert.match(missing.stdout, /no hint with a named owner/, "and it is said in words: " + missing.stdout);

	const shaped = spawnSync("node", [SCRIPT, "--journal", clean, "--json"], { encoding: "utf8" });
	assert.equal(shaped.status, 0, shaped.stderr);
	const json = JSON.parse(shaped.stdout);
	assert.deepEqual(
		json.rows.map((r) => [r.row, r.moved, r.fired]),
		[["history-questions", 1, 1]],
		"--json carries the same two numbers, so the ledger can hold them without parsing prose",
	);
});

test("the journal the reading asks for is the journal the machine runs with", () => {
	// The path is one expression for the writer and the reader; a reader pointed at the wrong file reports a silent
	// mechanism, which is the most misleading thing a reading can do.
	assert.equal(dispatchJournalPath({ PIBOT_DISPATCH_JOURNAL: "/tmp/our-journal.jsonl" }, "/home/u"), "/tmp/our-journal.jsonl", "an explicit path is honoured, so a test or a second machine can be read");
	assert.equal(dispatchJournalPath({}, "/home/u"), join("/home/u", ".pibot", "journal", "dispatch.jsonl"), "and the default is the machine's own place");
});
