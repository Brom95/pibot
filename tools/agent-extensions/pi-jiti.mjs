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
//
// The releases directory is not the only way pi gets onto a machine. Row 1.3 of
// the-agent-home-rules-file-has-no-source-in-any-repository measured this machine: `command -v pi` answers
// /home/brom/.bun/bin/pi, whose package is /home/brom/.bun/install/global/node_modules/@earendil-works/pi-coding-agent,
// and the loader it runs is hoisted to /home/brom/.bun/install/global/node_modules/jiti/lib/jiti.mjs - a package
// directory the releases search could never name. So the lookup asks the machine where its `pi` resolves and
// walks that package's own tree, instead of assuming how pi was installed.

import { spawnSync } from "node:child_process";
import { existsSync, readdirSync, realpathSync } from "node:fs";
import { dirname, join } from "node:path";

/** pi's own directory: the one pi honours through PI_CONFIG_DIR, ~/.pi/agent when he says nothing. */
export function agentDir() {
	const fromEnv = process.env.PI_CONFIG_DIR;
	if (fromEnv && fromEnv.trim() !== "") return fromEnv;
	return join(process.env.HOME || process.env.USERPROFILE || "~", ".pi", "agent");
}

/** Where the machine's `pi` command resolves, following the symlink a package manager leaves behind. */
export function piCommandPaths() {
	const found = [];
	for (const shell of ["/bin/sh", "/usr/bin/bash"]) {
		if (!existsSync(shell)) continue;
		const ran = spawnSync(shell, ["-c", "command -v pi"], { encoding: "utf8" });
		const line = String(ran.stdout || "").trim();
		if (ran.status !== 0 || line === "") continue;
		found.push(line);
		try {
			const real = realpathSync(line);
			if (real !== line) found.push(real);
		} catch { /* a broken symlink is a fact about the machine, not a reason to stop */ }
	}
	return [...new Set(found)];
}

/** The jiti entry point the installed pi ships: newest release first, then the package the `pi` command resolves to. */
export function jitiEntryOfPi(dir = agentDir()) {
	const looked = [];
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
		looked.push(candidate);
		if (existsSync(candidate)) return candidate;
	}
	// The package the `pi` command resolves to, and every node_modules directory above it: a package manager
	// that hoists dependencies puts the loader several levels above the package that needs it.
	for (const path of piCommandPaths()) {
		let at = dirname(path);
		for (let depth = 0; depth < 8 && at !== dirname(at); depth++) {
			const candidate = join(at, "node_modules", "jiti", "lib", "jiti.mjs");
			looked.push(candidate);
			if (existsSync(candidate)) return candidate;
			at = dirname(at);
		}
	}
	throw new Error(
		"no pi on this machine carries node_modules/jiti/lib/jiti.mjs. Releases searched under " + releasesDir +
		" (newest found: " + (names[0] ?? "none") + ", PI_CONFIG_DIR " + (process.env.PI_CONFIG_DIR || "unset") + "); " +
		"command -v pi answered " + (piCommandPaths().join(", ") || "nothing") + "; looked at:\n" + looked.map((p) => "  " + p).join("\n"),
	);
}
