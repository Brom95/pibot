// The harness this test drives exists for one reason (measured 2026-11-16): six runs of a hand-written mutation
// check did nothing, because the text it was going to replace was held in the writer's memory of the file and the
// file on disk had been rewritten meanwhile. Each run reported "the test did not go red", which reads like a
// result and is not one. So the harness reads its anchor from the file, refuses when the anchor is not there, and
// says what it looked for and what is there instead.

import test from "node:test";
import assert from "node:assert";
import { spawnSync } from "node:child_process";
import { mkdtempSync, writeFileSync, readFileSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { createHash } from "node:crypto";

const HARNESS = new URL("./mutate.mjs", import.meta.url).pathname;

function fixture() {
	const dir = mkdtempSync(join(tmpdir(), "pibot-mutate-"));
	const source = join(dir, "subject.js");
	const text = "const head = `showing ${shown} of ${total}`;\nreturn lines;\n";
	writeFileSync(source, text);
	const sha = () => createHash("sha256").update(readFileSync(source)).digest("hex").slice(0, 16);
	return { dir, source, sha, cleanup: () => rmSync(dir, { recursive: true, force: true }) };
}

const run = (args) => spawnSync(process.execPath, [HARNESS, ...args], { encoding: "utf8" });

test("the mutation harness refuses when its anchor is not in the file", () => {
	const f = fixture();
	const anchor = join(f.dir, "anchor.txt");
	writeFileSync(anchor, "const head = \"showing \" + shown + \" of \" + total;\n");
	const res = run(["--file", f.source, "--anchor-file", anchor, "--patch-file", anchor, "--test", "true"]);
	assert.notStrictEqual(res.status, 0, "a missing anchor must not be taken silently: " + res.stdout + res.stderr);
	const out = res.stdout + res.stderr;
	assert(/refus/i.test(out), out);
	assert(out.includes(f.source), "the refusal does not name the file it was asked to change: " + out);
	assert(out.includes("showing"), "the refusal does not say what it looked for: " + out);
	// What is there instead: the harness prints the lines of the file that carry the anchor's own word, so the
	// next session re-finds the moved anchor without reading the whole file again.
	assert(/near line 1:/.test(out), "the refusal does not show what the file holds where the anchor was:\n" + out);
	assert.strictEqual(f.sha(), createHash("sha256").update("const head = `showing ${shown} of ${total}`;\nreturn lines;\n").digest("hex").slice(0, 16), "a refused run wrote to the file");
	f.cleanup();
});

test("the mutation harness applies an anchor read from the file and prints the result with it", () => {
	const f = fixture();
	const anchor = join(f.dir, "anchor.txt");
	const patch = join(f.dir, "patch.txt");
	writeFileSync(anchor, "const head = `showing ${shown} of ${total}`;");
	writeFileSync(patch, "const head = `showing ${shown} of ${shown}`;");
	const res = run(["--file", f.source, "--anchor-file", anchor, "--patch-file", patch, "--test", "printf 'seen by the test\\n'"]);
	const out = res.stdout + res.stderr;
	assert.strictEqual(res.status, 0, out);
	assert(/anchor:/.test(out), "the applied anchor is not printed with the result: " + out);
	assert(out.includes("seen by the test"), "the test's own words are not carried into the result: " + out);
	assert(/restored/.test(out), "the harness does not say it restored the file: " + out);
	assert(f.sha() === createHash("sha256").update("const head = `showing ${shown} of ${total}`;\nreturn lines;\n").digest("hex").slice(0, 16), "the file was left changed:\n" + readFileSync(f.source, "utf8"));
	f.cleanup();
});

test("the mutation harness carries a text with quotes as its own value, not as script quoting", () => {
	// The other half of the same rule: three calls were refused in one run because a longer text was folded into
	// the source of the script carrying it. Here the text has double quotes, a single quote and a backtick in it,
	// and it arrives unchanged because it is read from a file.
	const f = fixture();
	const anchor = join(f.dir, "anchor.txt");
	const patch = join(f.dir, "patch.txt");
	writeFileSync(anchor, "const head = `showing ${shown} of ${total}`;");
	const tricky = "const head = \"it's ${shown}\" + `\\``; // quotes of every kind";
	writeFileSync(patch, tricky);
	const res = run(["--file", f.source, "--anchor-file", anchor, "--patch-file", patch, "--test", "true", "--keep"]);
	assert.strictEqual(res.status, 0, res.stdout + res.stderr);
	assert(readFileSync(f.source, "utf8").includes(tricky), "the text arrived changed:\n" + readFileSync(f.source, "utf8"));
	f.cleanup();
});
