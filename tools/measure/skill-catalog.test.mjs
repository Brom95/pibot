// The paired test of the bound check, held by a fixture rather than by the machine's live listing (the row
// `5.1` of `the-tool-surface-pays-for-itself`).
//
// The row's Verify line is the shape of this file: a catalog one byte over the bound falls and names the ten
// most expensive entries, and the same catalog trimmed by one entry passes. Both halves are asked of the same
// bytes the report prints - `listingCost` of prompt-surface.mjs, the rule pinned against pi's own renderer by
// prompt-surface.test.mjs - so the check cannot be a second arithmetic that quietly disagrees with the report.
//
//   node --test tools/measure/skill-catalog.test.mjs

import test from "node:test";
import assert from "node:assert/strict";
import { mkdtempSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { dirname, join } from "node:path";
import { spawnSync } from "node:child_process";
import { fileURLToPath } from "node:url";

import { listingCost, listingOf, collectSkills } from "./prompt-surface.mjs";
import { checkCatalog, renderCatalog, writeRehearsalCatalog, HEAVIEST_NAMED, SKILLS_LISTING_BOUND } from "./skill-catalog.mjs";

const HERE = dirname(fileURLToPath(import.meta.url));
const SCRIPT = join(HERE, "skill-catalog.mjs");

/** Thirteen entries with distinct weights, so "the ten most expensive" is a cap and not the whole list. */
const CATALOG = Array.from({ length: 13 }, (_, i) => {
	const name = `skill-${String(i + 1).padStart(2, "0")}`;
	return { name, description: "d".repeat(60 + i * 40), filePath: `/machine/skills/${name}/SKILL.md` };
});

/** The catalog's own weight, by the instrument's rule and not by this test's arithmetic. */
const TOTAL = listingCost(CATALOG).total;

test("the check asks the bound question of the report's own number, not of its own arithmetic", () => {
	const v = checkCatalog(CATALOG, TOTAL);
	assert.equal(v.bytes, TOTAL, "the section's bytes are what listingCost says, to the byte");
	assert.equal(v.bytes, Buffer.byteLength(listingOf(CATALOG), "utf8"), "...which is what listingOf renders, to the byte");
	assert.equal(v.entriesBytes + v.wrapperBytes, v.bytes, "entries and wrapper make the section, and the wrapper is in the account");
	assert.equal(v.over, 0, "a catalog asked of its own weight is not over it");
});

test("one byte over the bound falls, and the ten most expensive entries are named with their weights", () => {
	const v = checkCatalog(CATALOG, TOTAL - 1);
	assert.equal(v.over, 1, "one byte over is a fall, and it is reported as exactly one byte over");

	// The ten heaviest are the ten longest descriptions, heaviest first - and the eleventh is left out, which
	// is the only thing that makes "the ten most expensive" a named list rather than the whole catalog.
	const heaviestTen = [...CATALOG]
		.sort((a, b) => b.description.length - a.description.length)
		.slice(0, HEAVIEST_NAMED)
		.map((e) => e.name);
	assert.deepEqual(v.heaviest.map((h) => h.name), heaviestTen);
	assert.equal(v.heaviest.length, HEAVIEST_NAMED, "the list is capped at ten, however many entries the catalog holds");

	const report = renderCatalog(v).join("\n");
	assert.match(report, new RegExp(`OVER the bound of ${TOTAL - 1} by 1 bytes`));
	for (const name of heaviestTen) assert.match(report, new RegExp(`\\b${name}\\b`), `the report names ${name}`);
	assert.equal(report.includes(CATALOG[2].name), false, "the eleaviest of the heavy entries past the cap is not named");
	// A name without a weight would be a list to re-measure by hand, so the weight travels with the name.
	for (const h of v.heaviest) assert.match(report, new RegExp(`\\b${h.bytes}\\b +${h.name}\\b`), `the report carries ${h.name}'s own bytes`);
});

test("the same catalog, trimmed by one entry, passes - the bound is reachable, not a wall", () => {
	const trimmed = CATALOG.filter((e) => e.name !== "skill-13");
	const v = checkCatalog(trimmed, TOTAL - 1);
	assert.equal(v.over, 0, `removing one entry lifts ${TOTAL} bytes clear of ${TOTAL - 1}: ${v.bytes} bytes left`);
	assert.ok(v.bytes < TOTAL - 1);
	assert.equal(renderCatalog(v).join("\n").includes("most expensive"), false, "a pass does not list anyone: the list is for whoever has to trim");
});

test("the bound in the file is a byte figure a person set, and the pass says how much room is left", () => {
	assert.ok(Number.isInteger(SKILLS_LISTING_BOUND) && SKILLS_LISTING_BOUND > 0, "the bound is a byte figure, not a placeholder");
	// The number itself belongs to the row 5.2, which sets it after its own trims; what this test holds is that
	// a pass is not a bare "ok" - it says the room left, so a listing that creeps up to the bound is visible.
	const near = checkCatalog(CATALOG, TOTAL + 1);
	assert.match(renderCatalog(near).join("\n"), new RegExp(`under the bound of ${TOTAL + 1}, with 1 bytes? to spare`));
});

test("the script's exit code is the verdict, over a catalog written as files rather than as an array", () => {
	const root = mkdtempSync(join(tmpdir(), "catalog-bound-"));
	try {
		const project = join(root, "project");
		const agentDir = join(root, "agent-empty"); // closed: the machine's own skills must not decide a fixture's verdict
		writeRehearsalCatalog(join(project, ".pi", "skills"), CATALOG);
		const listed = collectSkills(project, agentDir).listed;
		assert.equal(listed.length, CATALOG.length, "the rehearsal really walked the files it was given");
		// The same thirteen entries weigh otherwise here: the block carries the skill's path, and a rehearsal path
		// is not /machine/skills. So each half is asked of its own figure, and that difference is asserted rather
		// than papered over - it is the reason a bound is quoted on one catalog and not on "the skills".
		const diskTotal = listingCost(listed).total;
		assert.notEqual(diskTotal, TOTAL, "paths cost bytes, so the rehearsal's weight is its own: " + diskTotal + " against " + TOTAL);

		const run = (bound, ...extra) =>
			spawnSync(process.execPath, [SCRIPT, `--cwd=${project}`, `--agent-dir=${agentDir}`, `--bound=${bound}`, ...extra], { encoding: "utf8" });
		const over = run(diskTotal - 1, "--quiet");
		assert.equal(over.status, 1, `a catalog one byte over leaves the check failing: ${over.stdout}`);
		assert.match(over.stdout, /OVER the bound/);
		assert.equal(over.stdout.trim().split("\n").length, 1, "--quiet keeps the verdict to one line");
		assert.doesNotMatch(over.stdout, /skill-/, "the names are for whoever has to trim, and --quiet is the mode that is not that person");
		const loud = run(diskTotal - 1);
		assert.equal(loud.status, 1);
		assert.match(loud.stdout, /most expensive entries/);
		assert.match(loud.stdout, /skill-13/, "a failing listing read out loud names the heaviest entry");
		const under = run(diskTotal, "--quiet");
		assert.equal(under.status, 0, `the same catalog at its own weight leaves it passing: ${under.stdout}`);
		assert.doesNotMatch(under.stdout, /most expensive/);
		for (const r of [over, loud, under]) assert.equal(r.stderr, "", "a run that measured something says nothing on stderr: " + r.stderr);
		// The third code belongs to a run that measured nothing. Without it, a broken check and a heavy listing
		// would answer with the same number, and the gate would pass its own silence as a working machine.
		const broken = run("not-a-number", "--quiet");
		assert.equal(broken.status, 2, `a bound that is not a byte figure exits 2, and its output was: ${JSON.stringify(broken.stdout)}`);
		assert.match(broken.stderr, /wants a byte figure/);
		assert.equal(broken.stdout, "", "and it prints no verdict it did not measure");
	} finally {
		rmSync(root, { recursive: true, force: true });
	}
});

// The live half asks no threshold of today's machine - that is row 5.2's account - and prints what the bound
// named above says about the listing this machine actually sends. It asserts agreement with the report, so the
// number the check prints and the number the report prints stay one number.
test("on this machine the check and the report print one and the same figure", () => {
	const live = collectSkills().listed;
	const v = checkCatalog(live, SKILLS_LISTING_BOUND);
	assert.equal(v.bytes, listingCost(live).total);
	console.log(`live listing: ${v.count} entries at ${v.bytes} bytes against the bound of ${v.bound} - ${v.over === 0 ? `under by ${v.bound - v.bytes}` : `over by ${v.over}`}`);
});
