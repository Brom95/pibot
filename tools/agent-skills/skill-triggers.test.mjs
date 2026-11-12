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
	assert.deepEqual(decl.triggers, ["direct-call"], "the skill is wanted exactly where the guard catches a direct call");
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

/** The rules file is read by two readers at once - the dispatcher and the map - so a name in it that no skill holds
 * is a rule that will silently never fire. The test makes that a failed run instead. */
test("the machine's rules name skills that exist, and every rule has a price", () => {
	const parsed = core.parseRules(read(RULES));
	assert.deepEqual(parsed.errors, [], `the shipped rules file must parse clean: ${parsed.errors.join("; ")}`);
	assert.ok(parsed.rules.length >= 4, `the machine ships ${parsed.rules.length} rules`);
	const installed = new Set([...Object.keys({}), ...installedSkillNames()]);
	for (const rule of parsed.rules) {
		if (rule.skill.includes("*")) continue;
		assert.ok(installed.has(rule.skill), `a rule names "${rule.skill}", and no skill of this repository or of the machine holds that name - the rule would never fire`);
		assert.ok(core.MODES.has(rule.mode), `the rule for ${rule.skill} has mode ${rule.mode}`);
		assert.ok(Number.isFinite(rule.maxChars) && rule.maxChars >= 0, `the rule for ${rule.skill} has no price`);
	}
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

/** Skill names this repository installs, plus the ones already on the machine - the set the dispatcher can see.
 * Only names are asked here, not contents: the map reading does the content half (row 3.1). */
function installedSkillNames() {
	const names = [];
	for (const dir of [join(REPO, "tools/agent-skills"), join(REPO, ".pi/skills"), join(homedir(), ".pi/agent/skills")]) {
		if (!existsSync(dir)) continue;
		for (const name of readdirSync(dir, { withFileTypes: true }).filter((d) => d.isDirectory() && existsSync(join(dir, d.name, "SKILL.md"))).map((d) => d.name)) names.push(name);
	}
	return names;
}
