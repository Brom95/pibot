// skill-triggers.test.mjs - the skills the dispatcher hands over, and the table they speak from.
//
// Rows 4.1, 4.2 and 4.3 of openspec/changes/skills-declare-their-own-triggers are decided here. The first of them is
// the one that pays for years: the skill that names the owning tool repeats the machine's routing table, and a copy
// of a table is a copy that drifts. The test is the drift alarm - it reads both and fails when one holds a row the
// other does not.
//   node --test tools/agent-skills/skill-triggers.test.mjs

import test from "node:test";
import assert from "node:assert/strict";
import { readFileSync, existsSync, readdirSync } from "node:fs";
import { homedir } from "node:os";
import { join, dirname } from "node:path";
import { fileURLToPath } from "node:url";

import core from "../agent-extensions/skill-dispatch-core.js";

const HERE = dirname(fileURLToPath(import.meta.url));
const REPO = join(HERE, "..", "..");
const TABLE = join(REPO, "tools/agent-rules/AGENTS.md");
const RULES = join(REPO, "tools/agent-rules/skill-triggers.json");

const skillFile = (name) => join(REPO, "tools/agent-skills", name, "SKILL.md");
const read = (path) => {
	assert.ok(existsSync(path), `the test reads a file that is not here: ${path}`);
	return readFileSync(path, "utf8");
};

/** The first cell of every table row, when it is a backticked name. Both files hold one such table, and the row
 * names are the thing the two must agree about. */
function rowNames(text, what) {
	const names = [];
	for (const line of text.split(/\r?\n/)) {
		const hit = /^\|\s*`([^`]+)`\s*\|/.exec(line);
		if (hit) names.push(hit[1]);
	}
	assert.ok(names.length >= 5, `${what}: a table of at least five rows was expected, found ${names.length}`);
	return [...new Set(names)];
}

/** Row 4.1: the skill that names the owning tool stays true to the table it quotes. */
test("4.1 the skill that names the owning tool says the same rows as the machine's table, and says them as its trigger", () => {
	const machine = rowNames(read(TABLE), "the machine's routing table");
	const skill = read(skillFile("own-the-tool"));
	const fromSkill = rowNames(skill, "the skill's own table");

	assert.deepEqual(fromSkill.slice().sort(), machine.slice().sort(), "a row in one table and not the other: the skill and the machine have drifted apart");
	assert.ok(machine.includes("read-a-file") && machine.includes("the-index-tool") && machine.includes("unrouted"), "the table read is the routing table, not some other table in the file");
	assert.ok(machine.length >= 10, `the machine's table holds ${machine.length} rows - the two files must agree about all of them`);

	const decl = core.parseDeclarations(skill);
	assert.deepEqual(decl.triggers, ["direct-call", "row:unrouted"], "the skill is wanted where the guard catches a direct call and where a call belongs to no row at all");
	assert.equal(decl.maxChars, 700, "and it says what its own nudge is allowed to cost");
	assert.ok(decl.remind, "and it carries a short line for the standing reminder, not only a body");
	assert.ok(decl.remind.length <= 400, `the reminder line costs ${decl.remind.length} characters of every request - it has to stay short`);
	assert.match(skill, /pibot-ignore/, "and it says how to pass a row on purpose, which is the other half of the table");
});

/** Row 4.2: the skill that shapes the answer says what the reader asked for, in his words, and refuses the machinery
 * he refused. */
test("4.2 the skill that shapes the answer says: a draft, then a fix of it, and no checker of the prose", () => {
	const text = read(skillFile("answer-shape"));
	const decl = core.parseDeclarations(text);
	assert.deepEqual(decl.triggers, ["every-turn"], "the answer is shaped before it is written, so the rule is held in front of the run, not handed over after it");
	assert.ok(decl.remind, "and the short line the run carries is written in the file, where the skill's author wrote it");
	assert.ok(decl.remind.length <= 420, `the standing reminder costs ${decl.remind.length} characters per request, the rule's price is 420`);

	assert.match(text, /черновик/i, "the skill says a draft comes first");
	assert.match(text, /правка|править|править черновик|перечита/i, "and that the draft is then fixed");
	assert.match(text, /уходит правленый|правленый вариант/i, "and that the fixed pass is what the reader sees");
	// The three things to look for, in the reader's own words (his rule of 2026-11-12).
	assert.match(text, /иностранный термин/, "one: a foreign term where a Russian word exists");
	assert.match(text, /существительн/, "two: a thought hidden inside a noun");
	assert.match(text, /более чем одной мыслью|два утверждения|более чем одну мысль/i, "three: a sentence carrying more than one thought");
	// And the refusal he made explicit: «Правила, и валидации, которые ты записал, это фигня полная».
	assert.match(text, /не строят/, "the skill says plainly that no checker, counter or validation of prose is to be built");
	assert.match(text, /валидаци|счётчик/, "and names the things not to build, so the next agent does not rebuild them");
	assert.match(text, /plain-russian-prose/, "and points at the full vocabulary instead of copying it here");
});

/** Row 4.3: the skills that were already here say when they are wanted. */
test("4.3 the skills that were already here carry a trigger in the repository", () => {
	const wanted = {
		"plain-russian-prose": ["before-answer"],
		"openspec-artifact-writing": ["path:openspec/changes/**"],
		"self-review": ["phrase:(?:разбор|самоанализ)"],
	};
	for (const [name, triggers] of Object.entries(wanted)) {
		const decl = core.parseDeclarations(read(skillFile(name)));
		assert.ok(decl.declared, `${name} declares nothing about when it is wanted`);
		assert.deepEqual(decl.triggers, triggers, `${name} declares something other than what the change decided`);
		assert.equal(decl.off, false, `${name} is not switched off`);
	}
	// The project-local skill lives in .pi/skills, and the project is where pi reads it from.
	const logDiagnosis = read(join(REPO, ".pi/skills", "log-diagnosis", "SKILL.md"));
	const decl = core.parseDeclarations(logDiagnosis);
	assert.ok(decl.declared && decl.triggers.length === 1 && decl.triggers[0].startsWith("phrase:"), "the diagnosis skill fires on the reader's words about a failure");
	assert.doesNotThrow(() => new RegExp(decl.triggers[0].slice("phrase:".length), "i"), "and the words form a pattern that compiles");
});

/** Row 5.2: the reader's file of always-on rules. The file is gone from the machine and from the repository - the
 * reader named that, and deleted the copy himself - and its rules live in skills, each saying when it is wanted. This
 * test is the proof that nothing of the file was lost on the way: every rule it held is quoted back here by the skill
 * that took it over, with the trigger that moment made for it. */
test("5.2 what the reader's file of always-on rules said is now said by skills, each with its own moment", () => {
	assert.ok(!existsSync(join(REPO, "tools/agent-rules/APPEND_SYSTEM.md")), "the retired file did not sneak back into the repository");
	assert.ok(!existsSync(join(homedir(), ".pi/agent/APPEND_SYSTEM.md")), "and it is not on the machine either");

	// What the file said, and the skill that answers for it now.
	const carries = [
		["how-to-work", ["every-turn"], [/самостоятельн/i, /токенов/i, /систем/i, /openspec/i, /вместо живых замеров|модульные тесты/i, /AGENTS\.md/]],
		["plan-before-code", ["source-touch"], [/област/i, /интернет/i, /применим/i, /читателя выбрать|попросить читателя/i, /openspec/i, /до конца/i, /раскладки он не знает/i]],
		["answer-shape", ["every-turn"], [/черновик/i, /правлен/i]],
		["own-the-tool", ["direct-call", "row:unrouted"], [/read/i, /шелл/, /pibot-ignore/]],
		["plain-russian-prose", ["before-answer"], [/кальк|иностранны/i]],
	];
	const declared = new Map();
	for (const [name, triggers, quotes] of carries) {
		const text = read(skillFile(name));
		const decl = core.parseDeclarations(text);
		assert.ok(decl.declared, `${name} declares nothing - a rule of the retired file would be carried by no moment`);
		assert.deepEqual(decl.triggers, triggers, `${name} does not declare the moment the rule now lives by`);
		for (const re of quotes) assert.match(text, re, `${name} does not carry «${re}», which the reader's file said`);
		declared.set(name, new Set(triggers));
	}
	// Standing reminders are the expensive ones: three sentences, not an essay, or every request pays for the essay.
	for (const name of ["how-to-work", "answer-shape"]) {
		const decl = core.parseDeclarations(read(skillFile(name)));
		assert.ok(decl.remind && decl.remind.length <= 480, `${name}'s standing reminder costs ${decl.remind ? decl.remind.length : 0} characters per request`);
		assert.equal(decl.maxChars, 420 + (name === "how-to-work" ? 60 : 0), `${name} states its own price in its own file`);
	}

	// The machine's file is for the skills this repository cannot edit. A rule here that repeats a moment our own
	// skill declares is the same thing said twice, and the second copy is the one people forget to keep true.
	const parsed = core.parseRules(read(RULES));
	assert.deepEqual(parsed.errors, [], `the shipped rules file must parse clean: ${parsed.errors.join("; ")}`);
	const installed = new Set(installedSkillNames());
	for (const rule of parsed.rules) {
		if (rule.skill.includes("*")) continue;
		assert.ok(installed.has(rule.skill), `a rule names "${rule.skill}", and no skill of this repository or of the machine holds that name - the rule would never fire`);
		assert.ok(core.MODES.has(rule.mode), `the rule for ${rule.skill} has mode ${rule.mode}`);
		assert.ok(Number.isFinite(rule.maxChars) && rule.maxChars >= 0, `the rule for ${rule.skill} has no price`);
		if (declared.get(rule.skill)?.has(rule.trigger)) {
			assert.ok(false, `the machine's file repeats "${rule.skill}" at "${rule.trigger}", which that skill declares itself - the file may change a mode or a price, but a copy of a moment is how two descriptions of one rule start to differ`);
		}
	}
	// And the one thing the loop above cannot say: a rule here is for a skill this repository does not install and so
	// cannot edit. When the registry claimed its first one - ripwire's quality gate, claimed at the moment the run
	// commits - the file was no longer empty by decree, and "empty" was never the rule: the rule is that a moment our
	// own skill declares is said in that skill's file once, and a copy of it here is the copy people forget to keep.
	const oursHere = new Set(repoSkillNames());
	for (const rule of parsed.rules) {
		if (rule.skill.includes("*")) continue;
		assert.ok(!oursHere.has(rule.skill), `the machine's file carries a rule for "${rule.skill}", a skill this repository installs and can edit - its own file is where its moment belongs`);
	}
});

/** 1.2 of `universal-triggers-and-rows-with-owners`: a trigger of ours says when, never where one project keeps
 * its files. A `path:` trigger is allowed only over ground the machine declares as its own - the paperwork, the
 * installed copies, what a build produced - because everything else is the product, and the product of another
 * machine has another layout. `source-touch` is the moment for that, and it names no directory at all. */
test("a skill of this machine does not name a project's own ground in its own trigger", () => {
	const owned = new Set((core.parseRules(read(RULES)).owned || core.DEFAULT_OWNED).map((a) => a.replace(/\/$/, "")));
	assert.ok(owned.size >= 3, "the machine declares its own areas somewhere the test can read");
	for (const dir of [join(REPO, "tools/agent-skills"), join(REPO, ".pi/skills")]) {
		if (!existsSync(dir)) continue;
		for (const name of readdirSync(dir, { withFileTypes: true }).filter((d) => d.isDirectory() && existsSync(join(dir, d.name, "SKILL.md"))).map((d) => d.name)) {
			for (const trigger of core.parseDeclarations(read(join(dir, name, "SKILL.md"))).triggers) {
				if (!trigger.startsWith("path:")) continue;
				const first = trigger.slice("path:".length).split("/")[0].replace(/^\*\*/, "");
				assert.ok(owned.has(first), `${name} declares "${trigger}" - a path inside the product. The moment that notices the product is source-touch, which knows no layout; a path here is a rule that stops existing on the next machine.`);
			}
		}
	}
});

/** The budget is read by the dispatcher at every decision, and the map quotes its numbers - so the numbers are
 * checked where they are written, not trusted. */
test("the machine's budget bounds each mode, and a reminder's bound is the length of a run", () => {
	const parsed = core.parseRules(read(RULES));
	for (const [key, cap] of Object.entries(parsed.budget)) {
		assert.ok(core.MODES.has(key), `the budget names ${key}, which is not a mode`);
		// A delivery happens a few times per run at most, so its ceiling is a small number. A standing reminder is not
		// a delivery: it is appended to every request, so its ceiling is the length of a long run, and a ceiling of six
		// would drop the reader's rule out of the window in the middle of the work that needs it. Different things,
		// different bounds - and both are said here rather than trusted.
		const top = key === "remind" ? 200 : 20;
		assert.ok(cap > 0 && cap <= top, `the ceiling of ${key} (${cap}) is outside 1..${top} - ${key === "remind" ? "a standing reminder should outlive a long run" : "that is not a number of deliveries a run could mean"}`);
	}
});

/** The skills this repository installs - the ones whose files it can edit, and therefore the ones whose moments
 * belong in those files rather than in the machine's registry. */
function repoSkillNames() {
	const names = [];
	for (const dir of [join(REPO, "tools/agent-skills"), join(REPO, ".pi/skills")]) {
		if (!existsSync(dir)) continue;
		for (const name of readdirSync(dir, { withFileTypes: true }).filter((d) => d.isDirectory() && existsSync(join(dir, d.name, "SKILL.md"))).map((d) => d.name)) names.push(name);
	}
	return names;
}

/** Skill names this repository installs, plus the ones already on the machine - the set the dispatcher can see.
 * Only names are asked here, not contents: the map reading does the content half (row 3.1). */
function installedSkillNames() {
	const names = repoSkillNames();
	const dir = join(homedir(), ".pi/agent/skills");
	if (existsSync(dir)) {
		for (const name of readdirSync(dir, { withFileTypes: true }).filter((d) => d.isDirectory() && existsSync(join(dir, d.name, "SKILL.md"))).map((d) => d.name)) names.push(name);
	}
	return names;
}

/** A skill the dispatcher owns does not pay for its description in every request of every session: the frontmatter
 * line `disable-model-invocation: true` keeps it out of the model's listing, and the skill's own `pibot-trigger` is
 * what brings it back when the situation calls. The pair must not drift either way, and this is the alarm - a flag
 * without a trigger hides a skill nobody can reach, a trigger without a flag keeps the model paying for a skill the
 * dispatcher would have handed over anyway. Measured 2026-11-13 by `tools/measure/prompt-surface.mjs`: 33 skills
 * listed at 15 690 bytes, 3 371 tokens, 27.7% of the context a session starts with, and not one of them hidden.
 */
test("a skill hidden from the model's listing is a skill the dispatcher can bring back", () => {
	const hidden = [];
	for (const dir of [join(REPO, "tools/agent-skills"), join(REPO, ".pi/skills")]) {
		if (!existsSync(dir)) continue;
		for (const name of readdirSync(dir, { withFileTypes: true }).filter((d) => d.isDirectory() && existsSync(join(dir, d.name, "SKILL.md"))).map((d) => d.name)) {
			const match = /^---\r?\n([\s\S]*?)\r?\n---/.exec(read(join(dir, name, "SKILL.md")));
			const fm = match ? match[1] : "";
			if (!/^disable-model-invocation:[ \t]*true[ \t]*$/m.test(fm)) continue;
			hidden.push(name);
			assert.ok(/pibot-trigger:[ \t]*\S/.test(fm) || /^pibot-trigger:[ \t]*$/m.test(fm), `${name}: hidden from the listing and no pibot-trigger to bring it back, so the model would never learn it exists`);
		}
	}
	assert.ok(hidden.length >= 3, `the mechanism should not be a test that proves nothing: ${hidden.length} hidden (${hidden.join(", ")})`);
});
