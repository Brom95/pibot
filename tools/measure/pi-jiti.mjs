// Where the installed pi lives, and the loader it ships - asked of the machine, never written down.
//
// Two files of this repository need pi's own jiti to load an extension the way pi loads one (so a measure
// and a wiring test read the same bytes the daemon will), and one of them also wants pi's settings paths.
// The first version of this hardcoded a release directory and a home directory; on 2026-11-10 pi updated
// itself, the release named in the code stopped existing, and `node --test tools/agent-extensions/` went
// red with ERR_MODULE_NOT_FOUND on a file no change of ours had touched. A pinned machine address is a
// date of death; the lookup below is the same fact, asked when it is needed.
//
// The newest installed release is the one pi runs, so it is the one whose loader answers. PI_CONFIG_DIR is
// what pi itself honours, so a reader who keeps his agent directory elsewhere is not an exception here.

import { existsSync, readdirSync } from "node:fs";
import { join } from "node:path";

/** pi's own directory: the one pi honours through PI_CONFIG_DIR, ~/.pi/agent when he says nothing. */
export function agentDir() {
	const fromEnv = process.env.PI_CONFIG_DIR;
	if (fromEnv && fromEnv.trim() !== "") return fromEnv;
	return join(process.env.HOME || process.env.USERPROFILE || "~", ".pi", "agent");
}

/** The jiti entry point the installed pi ships, newest release first. Throws when none carries it. */
export function jitiEntryOfPi(dir = agentDir()) {
	const releasesDir = join(dir, "install", "releases");
	const names = existsSync(releasesDir)
		? readdirSync(releasesDir, { withFileTypes: true })
			.filter((entry) => entry.isDirectory())
			.map((entry) => entry.name)
			// Newest first, and numerically: a release named 1.5.10 is newer than 1.5.9, which a plain
			// string sort gets backwards.
			.sort((a, b) => b.localeCompare(a, undefined, { numeric: true }))
		: [];
	for (const name of names) {
		const candidate = join(releasesDir, name, "node_modules", "jiti", "lib", "jiti.mjs");
		if (existsSync(candidate)) return candidate;
	}
	throw new Error(
		"no installed pi release under " + releasesDir + " carries node_modules/jiti/lib/jiti.mjs; " +
		"the newest one found was " + (names[0] ?? "none") +
		" (PI_CONFIG_DIR is " + (process.env.PI_CONFIG_DIR || "unset") + ")",
	);
}
