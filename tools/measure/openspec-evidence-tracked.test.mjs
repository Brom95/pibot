// Nothing under `openspec/` may be invisible to git.
//
// A change's evidence is its artifact: the row says a reading was taken, a transcript was kept, a number was
// measured, and a later reader - or the reader who archives the change - goes to the file named there and reads it.
// If git is told to ignore that path, the file sits in the working tree of the one machine that produced it, every
// `git add openspec/` walks past it without a word, `git status` says clean, and the commit message is left
// describing a file the repository does not hold.
//
// This happened on 2026-11-11 while closing the rehearsal row of `the-tool-surface-pays-for-itself`. The row's
// Verify says the rehearsal transcript is kept under the change's directory, and it was: 185 lines of it, written
// into `rehearsal-deploy-2026-11-11.log`. The line `*.log` in the repository's `.gitignore` - which is there for
// run logs, and belongs there - swallowed the file whole. Two commits claimed to carry the transcript and carried
// the tasks file instead, `git status` reported a clean tree over an untracked artifact, and the change was heading
// for an archive with a promise in its evidence and no file behind the promise. `git log --oneline -1 -- <the file>`
// was the only thing that said so, and nothing but looking would have caught it.
//
// The guard is the whole directory, not the one filename: a future row that keeps a reading as a log, a transcript
// as a text file, or a measurement as a json is the same trap with a different extension, and the assertion is one
// line of `git` either way.
import { test } from "node:test";
import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";
import { existsSync, readFileSync } from "node:fs";
import { join } from "node:path";

const REPO = join(import.meta.dirname, "..", "..");

/** The files under a path that git would refuse to add because some ignore rule covers them. */
function ignoredUnder(prefix) {
	const out = execFileSync("git", ["ls-files", "--others", "--ignored", "--exclude-standard", "-z", "--", prefix], { cwd: REPO, encoding: "utf8" });
	return out.split("\0").filter(Boolean);
}

test("nothing under openspec/ is ignored, because that is where a change keeps the evidence it cites", () => {
	const ignored = ignoredUnder("openspec/");
	assert.deepEqual(
		ignored,
		[],
		`these files sit in a change's directory and git will not carry them: ${ignored.join(", ")}. ` +
			`A global ignore - the repository's own ` + "`*.log`" + ` - is a rule about run logs, and a change's evidence is not a run log: ` +
			`negate the pattern for the evidence path in .gitignore rather than force-adding a file nobody will add again.`,
	);
});

test("the rehearsal transcript the rehearsal row cites is in the repository, not only in this working tree", () => {
	const rel = "openspec/changes/the-tool-surface-pays-for-itself/rehearsal-deploy-2026-11-11.log";
	assert.ok(existsSync(join(REPO, rel)), `${rel} is not on disk, so the row cites a reading that was never kept`);
	const lines = readFileSync(join(REPO, rel), "utf8").split("\n").length;
	assert.ok(lines > 100, `${rel} is ${lines} lines, which is shorter than the six attempts it claims to carry`);
	const tracked = execFileSync("git", ["ls-files", "--", rel], { cwd: REPO, encoding: "utf8" }).trim();
	assert.equal(tracked, rel, `${rel} exists but is not tracked: some ignore rule is walking over the evidence`);
});
