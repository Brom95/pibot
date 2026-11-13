// The bound over the skill listing, and the names of what makes it heavy.
//
//   node tools/measure/skill-catalog.mjs                       # the machine's listing, against the bound named below
//   node tools/measure/skill-catalog.mjs --cwd=DIR             # another project's skill locations
//   node tools/measure/skill-catalog.mjs --agent-dir=DIR       # another agent directory, so a fixture can be closed
//   node tools/measure/skill-catalog.mjs --bound=12000         # a different bound, for a rehearsal
//   node tools/measure/skill-catalog.mjs --quiet               # the verdict line only, without the heavy names
//
// Without --quiet a failure also names the ten most expensive entries; a pass never names anyone, because a
// pass is not a thing to trim. --quiet keeps the verdict line alone, so the check can be run from another
// script that only wants the exit code and one line to log.
//
// The exit code is the gate, and the three codes are three different answers:
//   0 - the listing is under the bound;
//   1 - the listing is over it, and the names of what to trim are printed;
//   2 - nothing was measured: the bound was not a byte figure, or the listing could not be read.
// A crash and a heavy listing must not share a code, or a silent break looks like a working gate.
//
// The byte count is NOT recomputed here. The rule of what a listing costs lives in `prompt-surface.mjs` -
// `blockOf`, `listingOf`, `listingCost`, each pinned against pi's own `formatSkillsForPrompt` by
// prompt-surface.test.mjs - and this file only asks the bound question of the number that rule produces.
// A second byte counter here would be the second copy this change exists to refuse.
//
// The bound covers the section the model is sent, wrapper included: a wrapper is paid for once, and taking
// it out of the account would let the section grow in its own shadow. Entries are printed on top of that,
// so a heavy listing can be read down to the ten names worth trimming.
//
// The bound below is the measured one, set 2026-11-13 by the row 5.2 of `the-tool-surface-pays-for-itself`.
// The measurement is the row 5.1's, read that day by `tools/measure/prompt-surface.mjs` on this machine:
// 13 386 B listed over 28 skills. The bound is that figure plus the room of one more entry of the average
// weight the measurement implies - (13 386 - 305 of wrapper) / 28 = 467 B - rounded up: 13 853 becomes 13 900.
// So the gate means something specific: it trips when the listing gains an entry beyond the 29 the machine
// read the day the bound was set (13 670 B then, 230 B of spare). Nothing here subtracts the upstream
// catalogs from that account - rows 5.3 and 5.7 of the same change own what is done about them.

import { mkdirSync, realpathSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { fileURLToPath } from "node:url";

import { blockOf, collectSkills, listingCost } from "./prompt-surface.mjs";
/** The bound this machine is held to, in bytes of the listed section. See the header for how it was derived. */
export const SKILLS_LISTING_BOUND = 13_900;

/** How many heavy entries a failing report names. */
export const HEAVIEST_NAMED = 10;

const bytes = (s) => Buffer.byteLength(String(s ?? ""), "utf8");

/**
 * Ask the bound question of one catalog. `entries` are the listed skills - what `collectSkills` puts in
 * `listed`, which is what the model is sent. `bound` is the byte figure held to: the exported one is the
 * machine's, a fixture may pass its own.
 */
export function checkCatalog(entries, bound = SKILLS_LISTING_BOUND) {
	const cost = listingCost(entries);
	// Each entry's own block, the same bytes pi joins into the section - not the file on disk, which is the
	// body's account and belongs to the instrument that reads bodies.
	const heaviest = entries
		.map((e) => ({ name: e.name, bytes: bytes(blockOf(e.name, e.description, e.filePath)), filePath: e.filePath }))
		.sort((a, b) => b.bytes - a.bytes || a.name.localeCompare(b.name))
		.slice(0, HEAVIEST_NAMED);
	return {
		bound: Number(bound),
		bytes: cost.total,
		entriesBytes: cost.entries,
		wrapperBytes: cost.total - cost.entries,
		count: entries.length,
		over: Math.max(0, cost.total - Number(bound)),
		heaviest,
	};
}

/** The lines a person reads. A pass says less than a fail, and that is the point of a bound. */
export function renderCatalog(v) {
	const head =
		v.over === 0
			? `skill listing: ${v.count} entries at ${v.bytes} bytes (entries ${v.entriesBytes} + wrapper ${v.wrapperBytes}) - under the bound of ${v.bound}, with ${v.bound - v.bytes} bytes to spare`
			: `skill listing: ${v.count} entries at ${v.bytes} bytes (entries ${v.entriesBytes} + wrapper ${v.wrapperBytes}) - OVER the bound of ${v.bound} by ${v.over} bytes`;
	const lines = [head];
	if (v.over > 0) {
		lines.push(`the ${v.heaviest.length} most expensive entries, each its own block as pi joins them:`);
		for (const h of v.heaviest) lines.push(`  ${String(h.bytes).padStart(5)}  ${h.name}  ${h.filePath}`);
	}
	return lines;
}

/**
 * Write a rehearsal catalog: a directory of `name/SKILL.md` files, so a test can watch the script's exit code
 * over a real listing walk rather than over an array. The directory belongs to the caller.
 */
export function writeRehearsalCatalog(dir, entries) {
	for (const e of entries) {
		mkdirSync(join(dir, e.name), { recursive: true });
		writeFileSync(join(dir, e.name, "SKILL.md"), `---\nname: ${e.name}\ndescription: ${e.description}\n---\nbody\n`);
	}
	return dir;
}

const invokedDirectly = (() => {
	try {
		return Boolean(process.argv[1]) && realpathSync(process.argv[1]) === fileURLToPath(import.meta.url);
	} catch {
		return false;
	}
})();

if (invokedDirectly) {
	const argv = process.argv.slice(2);
	const flag = (name) => (argv.find((a) => a.startsWith(`--${name}=`)) || "").split("=").slice(1).join("=");
	const bound = Number(flag("bound") || SKILLS_LISTING_BOUND);
	// A bound that is not a byte figure is a different kind of failure from a listing that is over it, and it must
	// not borrow that code: 1 means "the listing is heavy", 2 means "this run did not measure anything".
	if (!Number.isFinite(bound) || bound <= 0) {
		process.stderr.write(`skill-catalog: --bound wants a byte figure above zero, got ${JSON.stringify(flag("bound"))}\n`);
		process.exit(2);
	}
	let v;
	try {
		v = checkCatalog(collectSkills(flag("cwd") || process.cwd(), flag("agent-dir") || undefined).listed, bound);
	} catch (e) {
		process.stderr.write(`skill-catalog: the listing could not be read, so nothing is asserted - ${e && e.message ? e.message : e}\n`);
		process.exit(2);
	}
	const lines = renderCatalog(v);
	// --quiet keeps the verdict line alone; the names of the heavy entries are for the person who has to trim, and
	// a script that only logs the exit code has no use for a screen of file names.
	if (argv.includes("--quiet")) process.stdout.write(`${lines[0]}\n`);
	else process.stdout.write(`${lines.join("\n")}\n`);
	process.exit(v.over === 0 ? 0 : 1);
}
