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
import { mkdtempSync, mkdirSync, readFileSync, writeFileSync, existsSync, statSync, readdirSync, rmSync, copyFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { fileURLToPath } from "node:url";

const HERE = fileURLToPath(new URL(".", import.meta.url));
const SKILL_INSTALL = join(HERE, "install.sh");
// The one skill this repository writes is the question door of the bridge: the bridge's own door for asking the
// reader. The OpenSpec and review skills travel with the workbench unit (pi-workbench) and hold their own suite there.
const SKILL = "ask-the-master";

function run(args, opts) {
	return spawnSync("bash", [SKILL_INSTALL].concat(args), Object.assign({ encoding: "utf8" }, opts || {}));
}

// Row 4.1 of drop-the-speaking-guidance, the reader's word of 2026-11-20: the rule of this repository is that
// code and documentation are written in English, and a summary line that mixes languages is harder to read out of
// a count. The guard is over the installer's whole answer - help, result lines and errors - because the mixed text
// was not only in the help block.
const CYRILLIC = /[\u0400-\u04FF]/;

test("the skills installer answers in English, help and error alike (4.1)", () => {
	const help = run(["--help"]);
	const mixed = String(help.stdout) + String(help.stderr);
	assert(!CYRILLIC.test(mixed), "the help text carries " + (mixed.match(/.{0,80}[\u0400-\u04FF].{0,80}/g) || []).slice(0, 3).join(" | "));
	const bogus = run(["--no-such-flag"]);
	const refused = String(bogus.stdout) + String(bogus.stderr);
	assert(bogus.status !== 0, "an unknown argument still has to be refused");
	assert(!CYRILLIC.test(refused), "the refusal carries " + (refused.match(/.{0,80}[\u0400-\u04FF].{0,80}/g) || []).slice(0, 3).join(" | "));
});

// Row 1.1 of drop-the-speaking-guidance. The reader's word of 2026-11-20: the skill about writing for him is
// no longer needed, and nothing the machine installs should speak about how to write - except that a question
// goes through the skill that asks it. The guard is over the installed set rather than over one name, because the
// name is the accident and the subject is the thing that must not come back.
const SPEECH_SKILL_TELLS = [
	/what the reader actually reads/i,
	/report longer than a few lines/i,
	/prose in his language/i,
	/how to talk with the reader/i,
	/how to write to the reader/i,
];

test("no skill the repository installs speaks about how to write to the reader (1.1)", () => {
	const spoken = [];
	for (const entry of readdirSync(HERE)) {
		const head = join(HERE, entry, "SKILL.md");
		if (!existsSync(head)) continue;
		const front = readFileSync(head, "utf8").split("---")[1] || "";
		for (const tell of SPEECH_SKILL_TELLS) {
			if (tell.test(front)) spoken.push(entry + " carries " + tell);
		}
	}
	assert.deepEqual(spoken, [], "a skill in this repository tells the agent how to write for the reader: " + spoken.join("; "));
});

function scratch() {
	return mkdtempSync(join(tmpdir(), "pibot-skill-dest-"));
}

// Files under `dir`, relative, sorted - the tree the reader's pi will actually read.
//
// Dot-prefixed entries are left out for the same reason the extension suite leaves them out: the installer keeps
// its own bookkeeping of the bytes it wrote in `.pibot-installed`, and the question this suite holds is about the
// files pi reads, not about the record the installer needs in order to tell its own older bytes from an edit.
function tree(dir) {
	if (!existsSync(dir)) return [];
	return readdirSync(dir, { recursive: true })
		.filter((rel) => !rel.startsWith(".") && !rel.includes("/.") && statSync(join(dir, rel)).isFile())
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

test("a skill installs as a directory whose head is SKILL.md, with the files that hang off it", () => {
	const dest = join(scratch(), "skills");
	const ran = run(["--dest", dest]);
	assert.equal(ran.status, 0, ran.stderr);
	assert.deepEqual(tree(dest), INSTALLED, "the installed tree is the skill's files, no more and no less");
	const head = readFileSync(join(dest, SKILL, "SKILL.md"), "utf8");
	assert.match(head, /^---\nname: ask-the-master\n/, "the head of a skill is what pi reads to decide when to load it");
	assert.match(head, /description: /, "and the head says when: " + head.slice(0, 200));
	// The headings a skill's pointer points at are guarded by the suite of the repository that writes the skill.
	// The three headings this case used to quote belong to the OpenSpec artifact-writing skill, which travels with
	// the workbench unit; pi-workbench/measure/skill-structure.test.mjs holds them there.
	assert.ok(ran.stdout.includes(join(dest, SKILL, "SKILL.md")), "the report names what it wrote: " + ran.stdout);
});

test("run twice, the same installer reports unchanged and changes nothing", () => {
	const dest = join(scratch(), "skills");
	assert.equal(run(["--dest", dest]).status, 0);
	const before = INSTALLED.map((rel) => readFileSync(join(dest, rel)));
	const dirMtime = statSync(dest).mtimeMs;
	const again = run(["--dest", dest]);
	assert.equal(again.status, 0, again.stderr);
	assert.match(
		again.stdout,
		new RegExp(`0 file\\(s\\) installed, 0 updated, ${INSTALLED.length} unchanged`),
		"an unchanged run says so in all three words it now keeps - installed, updated, unchanged - and rewrites nothing",
	);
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
	const victim = join(dest, SKILL, "SKILL.md");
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
	assert.equal(readFileSync(victim, "utf8"), readFileSync(join(HERE, SKILL, "SKILL.md"), "utf8"), "his word replaces it");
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

// A re-run over an installed machine is an update. The record of the bytes this installer left is what tells an
// older copy of our own file from somebody else's, and without it every machine that was installed once could
// only be brought up to date by force. Measured on the morning this was missing: the installer met its own
// review skill, grown by a line since the install, and answered "the reader's edit is not overwritten".
function mirrorOf(where, skill) {
	const mirror = join(where, "tools", "agent-skills");
	mkdirSync(join(mirror, skill), { recursive: true });
	for (const rel of tree(join(HERE, skill))) copyFileSync(join(HERE, skill, rel), join(mirror, skill, rel));
	copyFileSync(SKILL_INSTALL, join(mirror, "install.sh"));
	return mirror;
}

test("a source that moved on is installed over the copy this installer wrote, with no --force", () => {
	const where = scratch();
	const mirror = mirrorOf(where, SKILL);
	const dest = join(where, "skills");
	assert.equal(spawnSync("bash", [join(mirror, "install.sh"), "--dest", dest], { encoding: "utf8" }).status, 0);

	const head = join(mirror, SKILL, "SKILL.md");
	writeFileSync(head, readFileSync(head, "utf8") + "\nA section the repository added later.\n");
	const again = spawnSync("bash", [join(mirror, "install.sh"), "--dest", dest], { encoding: "utf8" });
	assert.equal(again.status, 0, `a re-run over an installed machine must succeed: ${again.stderr}`);
	assert.match(again.stdout, /0 file\(s\) installed, 1 updated, \d+ unchanged/, again.stdout);
	assert.match(again.stdout, new RegExp(`updated .*${SKILL}/SKILL\\.md - the bytes here were the ones this installer left`), again.stdout);
	assert.equal(readFileSync(join(dest, SKILL, "SKILL.md"), "utf8"), readFileSync(head, "utf8"));
});

test("bytes that are not the installer's are refused, named by both hashes, and kept", () => {
	const where = scratch();
	const mirror = mirrorOf(where, SKILL);
	const dest = join(where, "skills");
	assert.equal(spawnSync("bash", [join(mirror, "install.sh"), "--dest", dest], { encoding: "utf8" }).status, 0);

	const installed = join(dest, SKILL, "SKILL.md");
	writeFileSync(installed, readFileSync(installed, "utf8") + "\nThe reader wrote this by hand.\n");
	const refused = spawnSync("bash", [join(mirror, "install.sh"), "--dest", dest], { encoding: "utf8" });
	assert.notEqual(refused.status, 0, "a file whose bytes are not the record's must still stop the run");
	assert.match(refused.stderr, /its bytes are not the bytes this installer wrote/, refused.stderr);
	assert.match(refused.stderr, /the record says it left [0-9a-f]{12} here, and the file now reads [0-9a-f]{12}/, refused.stderr);
	assert.match(readFileSync(installed, "utf8"), /The reader wrote this by hand/, "refused means kept, in this repository");
});

// Portability has a second half: a machine prepared by copying files, which this installer never wrote, must be
// updatable too - otherwise "deploy pibot somewhere else" works only on the first day there.
test("files that were already here with our bytes are recorded, so the next update needs no --force", () => {
	const where = scratch();
	const mirror = mirrorOf(where, SKILL);
	const dest = join(where, "skills");
	for (const rel of tree(join(HERE, SKILL))) {
		mkdirSync(join(dest, SKILL), { recursive: true });
		copyFileSync(join(mirror, SKILL, rel), join(dest, SKILL, rel));
	}
	const first = spawnSync("bash", [join(mirror, "install.sh"), "--dest", dest], { encoding: "utf8" });
	assert.equal(first.status, 0, first.stderr);
	assert.match(first.stdout, /0 file\(s\) installed, 0 updated, \d+ unchanged/, first.stdout);
	assert.match(readFileSync(join(dest, ".pibot-installed"), "utf8"), new RegExp(`${SKILL}/SKILL\\.md\\t[0-9a-f]{64}\\t`), "the copy that was already here is recorded as ours");

	const head = join(mirror, SKILL, "SKILL.md");
	writeFileSync(head, readFileSync(head, "utf8") + "\nA later section again.\n");
	const again = spawnSync("bash", [join(mirror, "install.sh"), "--dest", dest], { encoding: "utf8" });
	assert.equal(again.status, 0, `a machine copied by hand must still be updatable: ${again.stderr}`);
	assert.match(again.stdout, /0 file\(s\) installed, 1 updated, \d+ unchanged/, again.stdout);
});
