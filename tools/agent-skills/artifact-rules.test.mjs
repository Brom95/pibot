// Holds the one home of the artifact rules: the skill in this directory owns them, the project's own
// pipeline skill and the pointer extension are allowed to name that home and are not allowed to restate it.
//
// Why this is a test rather than a paragraph in a skill: a duplicated rule is invisible in review - both
// copies read correctly on the day - and it drifts only later, when someone edits one of them. The
// repository's own knowledge-hygiene capability says an observation has one home; this file turns that
// sentence into a red test for the rules this change ships.
//   node --test tools/agent-skills/

import test from "node:test";
import assert from "node:assert/strict";
import { existsSync, readFileSync } from "node:fs";
import { join } from "node:path";
import { fileURLToPath } from "node:url";

import core from "../agent-extensions/artifact-hints-core.js";

const HERE = fileURLToPath(new URL(".", import.meta.url));
const REPO = join(HERE, "..", "..");
const SHAPE_SKILL = join(HERE, "openspec-artifact-writing", "SKILL.md");
const PIPELINE_SKILL = join(REPO, ".pi", "skills", "openspec-pipeline", "SKILL.md");

function read(path) {
	assert.ok(existsSync(path), path + " should be where this repository keeps it: the rules would be pointed at and not found");
	return readFileSync(path, "utf8");
}

// The three rules, each by a phrase the home is the only one allowed to use. A second copy of any of these
// reads correctly in review the day it is written and says something different the first time one of the
// two copies is edited - which is why the guard is on the phrase and not on a summary of it.
const RULES = [
	{ name: "the copy rule", fingerprint: /whole\*\* requirement - heading, body/i },
	{ name: "the Verify rule", fingerprint: /thing that \*\*fails\*\* when the requirement does not hold/i },
	{ name: "the naming rule", fingerprint: /named by what changes and by the effect the\s+reader can see/i },
];

test("the shape skill carries all three rules under headings of its own", () => {
	const skill = read(SHAPE_SKILL);
	for (const heading of [
		"## Name what changes, not the mechanism",
		"## The Verify line has to be able to fail",
		"## MODIFIED means copied",
	]) {
		assert.ok(skill.includes(heading), "the home lost its section " + heading + ", and the pointer now points at nothing");
	}
	for (const rule of RULES) {
		assert.ok(rule.fingerprint.test(skill), "the home no longer states " + rule.name + ", so nothing is left to point at");
	}
});

test("the project's pipeline skill names the home and states no rule of its own", (t) => {
	if (!existsSync(PIPELINE_SKILL)) {
		t.skip("this repository has no .pi/skills/openspec-pipeline/SKILL.md to hold to one home");
		return;
	}
	const pipeline = read(PIPELINE_SKILL);
	assert.ok(
		pipeline.includes(core.SKILL_NAME),
		"the pipeline skill must name " + core.SKILL_NAME + ", so the agent is sent to the home instead of re-deriving the shape",
	);
	for (const rule of RULES) {
		assert.ok(
			!rule.fingerprint.test(pipeline),
			"the pipeline skill restates " + rule.name + " (" + rule.fingerprint + ") instead of pointing at the home",
		);
	}
});

test("the two skills share no paragraph of prose, only the name of the home", (t) => {
	if (!existsSync(PIPELINE_SKILL)) {
		t.skip("this repository has no pipeline skill to compare with");
		return;
	}
	// Deliberately blunt, because the failure mode is invisible in review: two documents quoting the same
	// sentence read correctly until one of them is edited. Headings, table rows and short reusable phrases
	// are not rules, so they are not what this looks for.
	const shape = new Set(read(SHAPE_SKILL).split("\n").map((line) => line.trim()));
	const shared = read(PIPELINE_SKILL)
		.split("\n")
		.map((line) => line.trim())
		.filter((line) => line.length > 40 && !line.startsWith("#") && !line.startsWith("|") && shape.has(line));
	assert.deepEqual(
		shared,
		[],
		"written down in both skills: " + shared.map((line) => "«" + line.slice(0, 60) + "»").join(" | "),
	);
});

test("the pointer extension names the home and carries no rule of its own", () => {
	for (const group of core.GROUPS_ORDER) {
		const line = core.reminderFor(group, "/pi");
		assert.ok(line.includes(core.skillDir("/pi")), group + " must point at the home, not speak for it");
		assert.ok(line.length < 400, group + " grew to " + line.length + " characters, which is a rule restated by accumulation");
	}
	assert.equal(core.reminderFor("design", "/pi"), "", "an artifact with no rule of its own earns no line");
});
