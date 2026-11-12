/**
 * Two checks that would have caught the two ways this repository broke itself on 2026-11-12.
 *
 * Both mistakes were made while writing tests, and neither was caught by a test. The first: a `cat >>` into a
 * fixture path that did not exist created a file with no imports at all, and it sat green-looking until a full run
 * failed on `test is not defined`. The second: a table fixture written as one template literal, whose cells are full
 * of backticks - the literal ended at the first of them, and the file stopped parsing. A file that cannot be parsed
 * still shows up as a "test file", which is how both reached a run.
 *
 * These are not style rules. They are the two cheapest ways to learn that a file is not what its name claims,
 * learned the expensive way once.
 */
import test from "node:test";
import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { readdirSync, readFileSync, statSync } from "node:fs";
import { join, relative } from "node:path";

const TOOLS = new URL("../../tools", import.meta.url).pathname;

function walk(dir, out = []) {
	for (const name of readdirSync(dir)) {
		if (name === "node_modules" || name.startsWith(".")) continue;
		const where = join(dir, name);
		if (statSync(where).isDirectory()) walk(where, out);
		else if (where.endsWith(".mjs") || where.endsWith(".js")) out.push(where);
	}
	return out;
}

const files = walk(TOOLS);

test("every script under tools/ parses on its own, whatever its name says it is", () => {
	const broken = files
		.map((f) => ({ file: relative(TOOLS, f), r: spawnSync(process.execPath, ["--check", f], { encoding: "utf8" }) }))
		.filter((x) => x.r.status !== 0)
		.map((x) => `${x.file}: ${(x.r.stderr || "").split("\n").slice(0, 3).join(" ")}`);
	assert.deepEqual(broken, [], `a file the test runner will load cannot be parsed:\n${broken.join("\n")}`);
});

test("a test file says where its test function comes from", () => {
	// A file named *.test.* that never names its runner is a file the runner will load and then fail to run, which
	// is what happened when a heredoc appended to a path nobody had checked existed. Both ways of naming it count -
	// the core files under the extensions are CommonJS and `require` it; the newer ones `import` it.
	const offenders = files
		.filter((f) => f.includes(".test."))
		.filter((f) => !/from\s*["']node:test["']|require\(\s*["']node:test["']\s*\)/.test(readFileSync(f, "utf8")))
		.map((f) => relative(TOOLS, f));
	assert.deepEqual(offenders, [], `a *.test.* file must import its runner: ${offenders.join(", ")}`);
});

test("the two rules above are not vacuous: the tree really holds scripts and tests", () => {
	const tests = files.filter((f) => f.includes(".test."));
	assert.ok(files.length > 40, `${files.length} scripts under tools/ - the walk found too few to trust`);
	assert.ok(tests.length > 8, `${tests.length} test files - the walk found too few to trust`);
});
