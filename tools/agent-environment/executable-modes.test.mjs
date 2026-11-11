// What a clone runs, and how it runs it.
//
// The deploy reaches its own parts by path - `install.sh` runs `tools/agent-environment/agent-env.sh`,
// `tools/agent-extensions/install.sh` and `tools/agent-skills/install.sh`, and `agent-env.sh` in turn runs the two
// commands its declarative table names - and a path only runs if something makes it a program. There are two ways
// to make that happen and they are not equally reliable here.
//
// The bit is the unreliable one, and this measured it twice from opposite ends. On 2026-11-11 the rehearsal of a
// second machine cloned this repository into a temporary directory and died at exit 126, permission denied, on the
// first script the installer reached for: every tracked `.sh` sat at 100644 in the index while the same files were
// 755 in the working tree, because `core.fileMode` was `false` in this checkout and git had been told to look away
// from the bit. Flipping that setting to `true` then showed the other end of the same trap: the working tree of
// this repository lives on a `fuseblk` mount, which reports every file - `.go`, `.md`, `.json`, `.gitignore` among
// them, several hundred files - as executable whatever the index says, so `git status` filled with mode-only
// changes across the whole tree and the setting went back to `false` in the same breath it was changed. A bit on
// this mount is a thing the mount says, not a thing the repository holds.
//
// So the invariant this test holds is the interpreter, not the bit: a deploy that names the program on the front of
// a script runs on a clone at any mode, on a FUSE mount, and on a machine whose checkout was built by a tool that
// does not do modes at all. The `command` verb of `agent-env.sh` used to refuse a script the index did not mark
// executable - a check that could only ever be answered by the mount, never by the repository - and that
// precondition is gone with this test, replaced by "run it through bash".
import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { execFileSync } from "node:child_process";
import { join } from "node:path";

const REPO = join(import.meta.dirname, "..", "..");
const read = (rel) => readFileSync(join(REPO, rel), "utf8");

/** A line that puts a repository script in the command position: `"${SOMETHING}/path/to/thing.sh"`. */
const scriptInCommandPosition = (line) => /(^|[\s(&|(])"\$\{?[A-Za-z_]+\}?\/[A-Za-z0-9_./-]+\.sh"/.test(line);
/** ... and the interpreters that make running it not depend on the mode it was checked out at. */
const namesAnInterpreter = (line) => /(^|[\s;|&(])((bash|sh|python3?|node|env)\s+)("[^"]*\.sh"|"\$\{?[A-Za-z_]+\}?\/[A-Za-z0-9_./-]+\.sh")/.test(line);

test("the deploy names the interpreter in front of every repository script it runs", () => {
	const files = ["install.sh", "tools/agent-environment/agent-env.sh", "tools/agent-extensions/install.sh", "tools/agent-skills/install.sh"];
	const bare = [];
	for (const rel of files) {
		for (const [n, line] of read(rel).split("\n").entries()) {
			const code = line.replace(/#.*$/, "");
			if (scriptInCommandPosition(code) && !namesAnInterpreter(code)) bare.push(`${rel}:${n + 1}: ${line.trim()}`);
		}
	}
	assert.deepEqual(
		bare,
		[],
		`these run a repository script by its mode alone, and a clone or a FUSE checkout can leave that mode unset: ${bare.join(" | ")}. ` +
			`Put the interpreter in front of the path - bash "${'"'}${'"'}{SCRIPT_DIR}/tools/...${'"'}" - and the same line works at any mode.`,
	);
});

test("no part of the deploy refuses a script for the bit it was checked out with", () => {
	// `[[ -x file ]]` on this mount is a question about the mount, and in a clone it is a question about what the
	// index happened to record. Neither is a fact the repository controls, so neither may decide whether a declared
	// part runs: the rehearsal of 2026-11-11 proved the second reading, and the fuseblk tree proves the first.
	const offenders = [];
	for (const rel of ["install.sh", "tools/agent-environment/agent-env.sh"]) {
		for (const [n, line] of read(rel).split("\n").entries()) {
			const code = line.replace(/#.*$/, "");
			if (/(!\s*)?\[\[?\s+-x\s+"?\$\{?[A-Za-z_]+\}?\/[A-Za-z0-9_./-]+\.sh/.test(code)) offenders.push(`${rel}:${n + 1}: ${line.trim()}`);
		}
	}
	assert.deepEqual(offenders, [], `a declared part is being gated on a mode: ${offenders.join(" | ")}. Existence is the test the repository can answer - use -f.`);
});

test("the scripts of this repository are recorded executable in the index, which is what a clone gets on a normal filesystem", () => {
	// Not load-bearing for the deploy since the interpreter rule above, and still worth holding: a person who
	// clones this repository onto ext4 and types `./install.sh` should not need the interpreter spelled out. On
	// this machine the working tree cannot say - fuseblk says 755 for everything - which is why the check reads the
	// index. `core.fileMode` is false here on purpose, so a bit set by hand on one file does not silently become a
	// repository-wide claim; record the bit where the repository can see it, with `git update-index --chmod=+x`.
	const listing = execFileSync("git", ["ls-files", "-s", "--", "*.sh"], { cwd: REPO, encoding: "utf8" });
	const rows = listing.split("\n").filter(Boolean).map((line) => ({ mode: line.split(" ")[0], file: line.split("\t")[1] }));
	assert.ok(rows.length >= 10, `only ${rows.length} shell scripts are tracked, so the pattern itself is suspect`);
	const flat = rows.filter((row) => row.mode !== "100755").map((row) => `${row.file} (${row.mode})`);
	assert.deepEqual(flat, [], `a clone on a filesystem that honours modes would not be able to run these: ${flat.join(", ")}`);
});
