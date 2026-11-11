// What a clone carries is part of what the repository says. The installer runs its own parts by path -
// `install.sh` calls `tools/agent-extensions/install.sh` and `tools/agent-skills/install.sh` as programs, and
// `agent-env.sh` sources nothing and executes the rest - so a script without the executable bit is a repository
// that cannot install itself somewhere else while installing itself here without a hitch.
//
// This was measured, not guessed. On 2026-11-11 the rehearsal row of `the-tool-surface-pays-for-itself` cloned
// this repository into a temporary directory with a temporary HOME as its own, ran `./install.sh --rehearse`, and
// the run died with exit 126 - permission denied - on the first script the installer reached for. Every tracked
// `.sh` in the repository was mode 100644, including `install.sh` itself, while all of them sat at 755 on the one
// machine that had them: `core.fileMode` was `false` in this checkout, so git read the bit off the working tree and
// wrote nothing about it into the tree it hands to a clone. The bit was a habit of one machine, which is exactly
// the class of thing this repository claims not to keep.
import { test } from "node:test";
import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";
import { join } from "node:path";

const REPO = join(import.meta.dirname, "..", "..");

/** The index's own lines for the scripts of this repository: `<mode> <sha> <stage>\t<path>`. */
function indexModes(pattern) {
	const out = execFileSync("git", ["ls-files", "-s", "--", pattern], { cwd: REPO, encoding: "utf8" });
	return out
		.split("\n")
		.filter(Boolean)
		.map((line) => {
			const [mode, , , ...rest] = line.split(/[\t]/);
			return { mode: mode.split(" ")[0], file: rest.join("\t").replace(/^\.\//, "") };
		});
}

test("every shell script the repository tracks is recorded executable, so a clone can run what it is given", () => {
	const scripts = indexModes("*.sh");
	assert.ok(scripts.length >= 10, `this repository declares more shell than ${scripts.length} files, so the pattern itself is suspect`);
	const unexecutable = scripts.filter((row) => row.mode !== "100755");
	assert.deepEqual(
		unexecutable,
		[],
		`a clone checks these out without the bit and cannot run them: ${unexecutable.map((r) => `${r.file} (${r.mode})`).join(", ")}. ` +
			`Fix the tree and the index together: chmod +x the file and run git update-index --chmod=+x on it; if the fix does not stick, ` +
			`look at core.fileMode in this checkout, which is the setting that lets a bit exist on one machine and not in the repository.`,
	);
});

test("the installer and the parts it runs by path are the ones the bit is load-bearing for", () => {
	// Named rather than derived, because these are the paths a deploy reaches for without going through a shell
	// interpreter: `install.sh` execs them, and a missing bit on one of them is a deploy that stops halfway.
	const runByPath = ["install.sh", "tools/agent-extensions/install.sh", "tools/agent-skills/install.sh", "tools/agent-environment/agent-env.sh", "tools/agent-environment/pi-packages.sh"];
	for (const file of runByPath) {
		const rows = indexModes(file);
		assert.equal(rows.length, 1, `${file} is not tracked, so no clone gets it at all`);
		assert.equal(rows[0].mode, "100755", `${file} is exec'd by path during a deploy; a clone that checks it out ${rows[0].mode} stops with exit 126`);
	}
});
