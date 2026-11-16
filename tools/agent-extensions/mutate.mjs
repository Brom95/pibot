// mutate.mjs - a measurement that changes code in order to show what a test would catch.
//
// It exists because a hand-written version of this measurement wasted six runs on 2026-11-16: the text it meant
// to replace was written down from memory of the file rather than read from it, the file on disk had been rewritten
// in the meantime (string concatenation turned into template literals, helpers renamed), and every run reported
// "the test did not go red" - which reads like a result and says nothing. So the rule this harness holds is narrow
// and mechanical: the text it will change is read from files given as arguments, it must be present in the subject
// or nothing is touched, and the refusal names the file, the text it looked for, and what the file holds where the
// anchor used to be.
//
// Usage:
//   node tools/agent-extensions/mutate.mjs --file <path> --anchor-file <path> --patch-file <path> \
//        --test '<command>' [--keep]
//
// The anchor and the patch are files, never quoted into this script's own source: a longer text carried as part of
// a script is ended by the script's own quoting (three calls were refused that way in one run). One trailing
// newline in an anchor or patch file is ignored, so an editor's final newline cannot hide an anchor.

import { readFileSync, writeFileSync } from "node:fs";
import { spawnSync } from "node:child_process";
import { createHash } from "node:crypto";

function arg(name) {
	const i = process.argv.indexOf("--" + name);
	return i >= 0 ? process.argv[i + 1] : "";
}

const sha = (buf) => createHash("sha256").update(buf).digest("hex").slice(0, 16);
const oneLine = (s) => String(s).replace(/\s+/g, " ").trim();
const clip = (s, n) => (s.length > n ? s.slice(0, n) + "..." : s);

const file = arg("file");
const anchorFile = arg("anchor-file");
const patchFile = arg("patch-file");
const testCmd = arg("test");
const keep = process.argv.includes("--keep");

if (!file || !anchorFile || !testCmd) {
	console.log("usage: mutate.mjs --file <path> --anchor-file <path> [--patch-file <path>] --test <command> [--keep]");
	process.exit(2);
}

let subject;
try {
	subject = readFileSync(file);
} catch (e) {
	console.log("mutate: refused, no byte was written. the subject could not be read: " + file + " (" + e.message + ")");
	process.exit(3);
}

let anchor, patch;
try {
	anchor = readFileSync(anchorFile, "utf8").replace(/\n$/, "");
	patch = patchFile ? readFileSync(patchFile, "utf8").replace(/\n$/, "") : "";
} catch (e) {
	console.log("mutate: refused, no byte was written. the anchor or patch file could not be read: " + e.message);
	process.exit(3);
}

const sourceText = subject.toString("utf8");
if (anchor === "" || !sourceText.includes(anchor)) {
	const words = anchor.split(/[^A-Za-z_]{2,}/).filter((w) => w.length >= 5).sort((a, b) => b.length - a.length);
	const key = words[0] || "";
	const near = sourceText.split("\n").map((line, i) => [i + 1, line]).filter(([, line]) => key && line.includes(key)).slice(0, 3);
	console.log("mutate: refused, no byte was written.");
	console.log("  file: " + file + " (sha " + sha(subject) + ", " + sourceText.split("\n").length + " lines)");
	console.log("  looked for: " + anchor.length + " characters from " + anchorFile + ": " + clip(oneLine(anchor), 160));
	if (key) {
		if (!near.length) console.log("  near lines: none of the " + sourceText.split("\n").length + " lines carry the anchor's own word " + JSON.stringify(key) + " - the anchor is not in this file at all.");
		for (const [n, line] of near) console.log("  near line " + n + ": " + clip(line.trim(), 160));
	}
	console.log("  what this means: an earlier edit or an automated rewrite moved this text. read the current bytes (or the near lines above), write the anchor from them, and run the measurement again - the absence of an effect is not a result.");
	process.exit(3);
}

const before = sha(subject);
writeFileSync(file, sourceText.replace(anchor, patch));
console.log("mutate: applied. file " + file + " sha " + before + " -> " + sha(readFileSync(file)));
console.log("  anchor: " + anchor.length + " characters: " + clip(oneLine(anchor), 160));
console.log("  patch:  " + patch.length + " characters: " + clip(oneLine(patch), 160));

const ran = spawnSync("sh", ["-c", testCmd], { encoding: "utf8", maxBuffer: 32 * 1024 * 1024 });
const out = String(ran.stdout || "") + String(ran.stderr || "");
console.log("  test: " + oneLine(testCmd));
console.log("  test exit: " + (ran.error ? "failed to start: " + ran.error.message : ran.status));
const tailLines = out.trimEnd().split("\n").slice(-14);
console.log("  test output (last " + tailLines.length + " lines of " + out.trimEnd().split("\n").length + "):");
for (const l of tailLines) console.log("    " + l.slice(0, 300));

if (!keep) {
	writeFileSync(file, subject);
	const after = sha(readFileSync(file));
	console.log(after === before ? "  restored: sha " + after + ", same as before" : "  restored: MISMATCH sha " + after + " expected " + before + " - the file must be repaired by hand");
	process.exit(after === before ? 0 : 4);
}
console.log("  kept: the change is still in the file (sha " + sha(readFileSync(file)) + "), because --keep was given");
