// Holds tools/agent-skills/install.sh: what it writes into a pi skills directory, what it refuses to
// touch, and what it says when it is told to skip. The daemon installer is never run here; the skills
// installer is run into a scratch destination of the test.
//
// Why this suite is small and strict: a skill is read by an agent that cannot see the repository, so the
// only fact that matters is whether the installed directory carries the head of the skill (SKILL.md, whose
// front matter says when to load it) and the files that hang off it. Everything below is about that tree,
// about the reader's own edits being his, and about the skip switch being real.
//   node --test tools/agent-skills/

import test from "node:test";
import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { mkdtempSync, readFileSync, writeFileSync, existsSync, statSync, readdirSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { fileURLToPath } from "node:url";

const HERE = fileURLToPath(new URL(".", import.meta.url));
const SKILL_INSTALL = join(HERE, "install.sh");
const SKILL = "openspec-artifact-writing";

function run(args, opts) {
	return spawnSync("bash", [SKILL_INSTALL].concat(args), Object.assign({ encoding: "utf8" }, opts || {}));
}

function scratch() {
	return mkdtempSync(join(tmpdir(), "pibot-skill-dest-"));
}

// Files under `dir`, relative, sorted - the tree the reader's pi will actually read.
function tree(dir) {
	if (!existsSync(dir)) return [];
	return readdirSync(dir, { recursive: true })
		.filter((rel) => statSync(join(dir, rel)).isFile())
		.sort();
}

// The tree the installer owes, derived from this repository rather than written out. A list naming the skills
// known when the test was written fails the day the next one is added - which is what it did on 2026-11-12
// morning, over `self-review`: the installer carries every directory under this one, and the test was holding a
// count of three. The rule is "the installed tree is the source tree's directories, file for file".
const INSTALLED = (() => {
	const out = [];
	for (const entry of readdirSync(HERE, { withFileTypes: true })) {
		if (!entry.isDirectory()) continue;
		for (const rel of tree(join(HERE, entry.name))) out.push(join(entry.name, rel));
	}
	return out.sort();
})();

/** The same tree narrowed to the named skills: what a run limited by `--skill` or a scratch source holding one
 * skill owes, held against the source rather than against a list written beside the test. */
const installedFor = (...names) => names.flatMap((name) => tree(join(HERE, name)).map((rel) => join(name, rel))).sort();

test("the installer knows the skill it carries, and lists it", () => {
	const listed = run(["--list"]);
	assert.equal(listed.status, 0, listed.stderr);
	assert.ok(listed.stdout.split("\n").includes(SKILL), "the new skill must be known: " + listed.stdout);
});

test("a skill installs as a directory whose head is SKILL.md, with its examples beside it", () => {
	const dest = join(scratch(), "skills");
	const ran = run(["--dest", dest]);
	assert.equal(ran.status, 0, ran.stderr);
	assert.deepEqual(tree(dest), INSTALLED, "the installed tree is the skill's files, no more and no less");
	const head = readFileSync(join(dest, SKILL, "SKILL.md"), "utf8");
	assert.match(head, /^---\nname: openspec-artifact-writing\n/, "the head of a skill is what pi reads to decide when to load it");
	assert.match(head, /description: /, "and the head says when: " + head.slice(0, 200));
	// The rules the pointer points at, by the headings it sends a reader to - a pointer without these
	// behind it points at nothing, so this is the one place where quoting the skill's own headings is right.
	for (const heading of [/## Name what changes, not the mechanism/, /## The Verify line has to be able to fail/, /## MODIFIED means copied/]) {
		assert.ok(heading.test(head), "the skill must carry the section " + heading + ": " + head);
	}
	assert.ok(ran.stdout.includes(join(dest, SKILL, "SKILL.md")), "the report names what it wrote: " + ran.stdout);
});

test("run twice, the same installer reports unchanged and changes nothing", () => {
	const dest = join(scratch(), "skills");
	assert.equal(run(["--dest", dest]).status, 0);
	const before = INSTALLED.map((rel) => readFileSync(join(dest, rel)));
	const dirMtime = statSync(dest).mtimeMs;
	const again = run(["--dest", dest]);
	assert.equal(again.status, 0, again.stderr);
	assert.match(again.stdout, new RegExp(`0 file\\(s\\) installed, ${INSTALLED.length} unchanged`), again.stdout);
	assert.deepEqual(INSTALLED.map((rel) => readFileSync(join(dest, rel))), before);
	assert.equal(statSync(dest).mtimeMs, dirMtime, "an unchanged run rewrites nothing, so the directory is not touched");
});

test("one named skill alone installs that skill and nothing else in the directory", () => {
	const dest = join(scratch(), "skills");
	const ran = run(["--dest", dest, "--skill=" + SKILL]);
	assert.equal(ran.status, 0, ran.stderr);
	assert.deepEqual(tree(dest), installedFor(SKILL), "one named skill is that skill's directory and nothing else the source holds");
	const bad = run(["--dest", dest, "--skill=such-skill"]);
	assert.notEqual(bad.status, 0, "an unknown skill name must not pass");
	assert.match(bad.stderr, /unknown skill: such-skill/);
	assert.ok(bad.stderr.includes(SKILL), "the refusal names what is known: " + bad.stderr);
});

test("a skill without its head is not a skill, and is not installed", () => {
	// A half-written skill directory next to a real one must not reach pi: a body whose head the reader
	// never sees is a rule nobody loads. The installer takes its sources from the directory it is written
	// in, so the scratch tree below is built the same way: the installer copied next to two skill
	// directories, one of them without SKILL.md.
	const root = scratch();
	const tools = join(root, "agent-skills");
	const dest = join(root, "skills");
	spawnSync("mkdir", ["-p", tools], { encoding: "utf8" });
	assert.equal(spawnSync("cp", [join(HERE, "install.sh"), tools], { encoding: "utf8" }).status, 0);
	assert.equal(spawnSync("cp", ["-r", join(HERE, SKILL), tools], { encoding: "utf8" }).status, 0);
	const headless = join(tools, "half-a-skill");
	spawnSync("mkdir", ["-p", headless], { encoding: "utf8" });
	writeFileSync(join(headless, "BODY.md"), "the body of a rule whose head was never written\n");

	const listed = spawnSync("bash", [join(tools, "install.sh"), "--list"], { encoding: "utf8" });
	assert.equal(listed.status, 0, listed.stderr);
	assert.ok(listed.stdout.split("\n").includes(SKILL), "the real skill is known: " + listed.stdout);
	assert.ok(!listed.stdout.includes("half-a-skill"), "a directory without SKILL.md is not offered as a skill: " + listed.stdout);

	const ran = spawnSync("bash", [join(tools, "install.sh"), "--dest", dest], { encoding: "utf8" });
	assert.equal(ran.status, 0, ran.stderr);
	assert.deepEqual(tree(dest), installedFor(SKILL), "and nothing of the headless directory is written: " + tree(dest).join(", "));
	rmSync(root, { recursive: true, force: true });
});

test("a file the reader edited in his own skills directory stops the installer and keeps his bytes", () => {
	const dest = join(scratch(), "skills");
	assert.equal(run(["--dest", dest]).status, 0);
	const victim = join(dest, SKILL, "examples.md");
	const his = "the reader's own example, written by hand\n";
	writeFileSync(victim, his);
	const ran = run(["--dest", dest]);
	assert.notEqual(ran.status, 0, "a file this installer is about to differ from must stop it");
	assert.match(ran.stderr, /differs from/);
	assert.ok(ran.stderr.includes("the reader's own example"), "the refusal shows the difference: " + ran.stderr);
	assert.equal(readFileSync(victim, "utf8"), his, "a refused overwrite leaves his bytes alone");
	const forced = run(["--dest", dest, "--force"]);
	assert.equal(forced.status, 0, forced.stderr);
	assert.match(forced.stdout, /replaced/);
	assert.equal(readFileSync(victim, "utf8"), readFileSync(join(HERE, SKILL, "examples.md"), "utf8"), "his word replaces it");
});

test("the skip switch writes nothing and does not even create the directory", () => {
	const skipped = run(["--dest", join(scratch(), "never-created")], {
		env: Object.assign({}, process.env, { PIBOT_AGENT_SKILLS: "0" }),
	});
	assert.equal(skipped.status, 0, skipped.stderr);
	assert.match(skipped.stdout, /skipped \(PIBOT_AGENT_SKILLS=0\)/);
	assert.ok(skipped.stdout.includes("untouched"), "the skip names the directory it left alone: " + skipped.stdout);
	const fresh = join(scratch(), "also-never-created");
	run(["--dest", fresh], { env: Object.assign({}, process.env, { PIBOT_AGENT_SKILLS: "0" }) });
	assert.equal(existsSync(fresh), false, "a skipped step must not create anything");
});

test("a foreign file that happens to live in the skill's way is left where it is", () => {
	const dest = join(scratch(), "skills");
	assert.equal(run(["--dest", dest]).status, 0);
	const foreign = join(dest, SKILL, "the-reader-own-note.md");
	writeFileSync(foreign, "not this installer's file\n");
	const again = run(["--dest", dest]);
	assert.equal(again.status, 0, again.stderr);
	assert.equal(readFileSync(foreign, "utf8"), "not this installer's file\n", "the installer writes its own files and nobody else's");
	assert.ok(tree(dest).includes(join(SKILL, "the-reader-own-note.md")), "and does not clean what it did not write: " + tree(dest).join(", "));
	rmSync(dest, { recursive: true, force: true });
});
