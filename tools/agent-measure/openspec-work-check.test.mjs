// Row 3.1 of the-backlog-travels-into-openspec-changes: the check over this repository's work files, now a measure
// with a test beside it (the reader's standing rule: such a check reads a change with all rows closed as finished
// work and fails naming the directory when the file is missing). The four shapes a change directory can be are
// built as fixtures here, so the check is exercised over a tree the test owns rather than over the repository's own
// history - which is what scripts/openspec-work-check.sh could not do: it had no root to be pointed at.
//
//   bun test tools/agent-measure/openspec-work-check.test.mjs

import test from "node:test";
import assert from "node:assert/strict";
import { mkdtempSync, mkdirSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { readWorkCheck, runWorkCheck } from "./openspec-work-check.mjs";

function fixtureTree() {
	const root = mkdtempSync(join(tmpdir(), "openspec-work-check-"));
	const changes = join(root, "openspec", "changes");
	const archive = join(changes, "archive");
	const write = (dir, name, body) => { mkdirSync(dir, { recursive: true }); writeFileSync(join(dir, name), body); };
	write(join(changes, "finished-today"), "tasks.md", "# Tasks\n\n## 1. Work\n\n- [x] 1.1 A row\n  Verify: a test.\n\n- [x] 1.2 Another row\n  Verify: a test.\n");
	write(join(changes, "in-progress"), "tasks.md", "# Tasks\n\n## 1. Work\n\n- [x] 1.1 Closed\n  Verify: a test.\n\n- [ ] 1.2 Open\n  Verify: a test.\n");
	write(join(changes, "queued-item"), "proposal.md", "# Proposal\n\n## Why\n\nAn item the project accepted and does not work today.\n");
	write(join(changes, "holds-nothing"), "README.md", "# holds-nothing\n");
	write(join(archive, "2026-11-25-archived-finished"), "tasks.md", "# Tasks\n\n## 1. Work\n\n- [x] 1.1 Closed\n  Verify: a test.\n");
	write(join(archive, "2026-11-25-archived-with-open-row"), "tasks.md", "# Tasks\n\n## 1. Work\n\n- [x] 1.1 Closed\n  Verify: a test.\n\n- [ ] 1.2 Left open\n  Verify: a test.\n");
	write(join(archive, "2026-11-25-archived-no-checklist"), "proposal.md", "# Proposal\n\n## Why\n\nMoved without a checklist.\n");
	write(join(archive, "2026-11-06-withdrawn-a-direction-left"), "tasks.md", "# Tasks\n\n## 1. Work\n\n- [x] 1.1 Started\n  Verify: a test.\n\n- [ ] 1.2 Left open by the withdrawal\n  Verify: a test.\n");
	return root;
}

test("the check reads each shape of change and names the ones that are not work", () => {
	const root = fixtureTree();
	const answer = runWorkCheck(root);
	const read = (name) => answer.lines.find((line) => line.change === name);
	assert(read("finished-today").state === "FINISHED", "a change with every row closed read " + read("finished-today").state);
	assert(read("in-progress").state === "WORK IN PROGRESS" && read("in-progress").open === 1, "an open row is not read as work: " + JSON.stringify(read("in-progress")));
	assert(read("queued-item").state === "BACKLOG", "a change with a proposal and no rows read " + read("queued-item").state + " - a queued item is not a failure");
	assert(read("holds-nothing").state === "FAIL", "a directory with no proposal and no checklist did not fail: " + JSON.stringify(read("holds-nothing")));
	assert(read("2026-11-25-archived-finished").state === "FINISHED", "archived closed work is finished work: " + JSON.stringify(read("2026-11-25-archived-finished")));
	assert(read("2026-11-25-archived-with-open-row").state === "FAIL", "archived work with an open row passed the check");
	assert(read("2026-11-25-archived-no-checklist").state === "FAIL", "a moved directory with no checklist passed for finished work");
	assert(read("2026-11-06-withdrawn-a-direction-left").state === "WITHDRAWN", "a withdrawn direction was read as unfinished work: " + JSON.stringify(read("2026-11-06-withdrawn-a-direction-left")));
	assert(answer.exit === 1, "a FAIL line did not move the exit: " + answer.exit);
	// Three fixtures are failures: a directory holding neither a proposal nor a checklist, archived work with a row
	// left open, and a move that carries no checklist. The withdrawn fixture is not one, and the totals say so.
	assert(answer.totals.failed === 3 && answer.totals.queued === 1 && answer.totals.finished === 2 && answer.totals.working === 1 && answer.totals.changes === 8, "the totals do not match the fixtures: " + JSON.stringify(answer.totals));
});

test("a tree with nothing failing reads as work and queues, and its exit is zero", () => {
	const root = fixtureTree();
	for (const name of ["holds-nothing", "2026-11-25-archived-with-open-row", "2026-11-25-archived-no-checklist"]) {
		const dir = join(root, "openspec", "changes", name.startsWith("2026") ? "archive" : "", name);
		writeFileSync(join(dir, "tasks.md"), "# Tasks\n\n## 1. Work\n\n- [x] 1.1 Closed\n  Verify: a test.\n");
	}
	const answer = runWorkCheck(root);
	assert(answer.exit === 0, "a tree without a failure exited " + answer.exit + ": " + answer.lines.filter((l) => l.state === "FAIL").map((l) => l.change).join(", "));
	assert(answer.totals.failed === 0, "FAIL lines remain: " + answer.lines.filter((l) => l.state === "FAIL").map((l) => l.change).join(", "));
	assert(readWorkCheck(root).queued === 1, "the backlog count of the same tree moved: " + JSON.stringify(readWorkCheck(root)));
});
