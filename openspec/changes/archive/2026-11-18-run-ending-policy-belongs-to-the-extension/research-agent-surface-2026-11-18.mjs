// Run it from the repository root:
//   node openspec/changes/archive/2026-11-18-run-ending-policy-belongs-to-the-extension/research-agent-surface-2026-11-18.mjs "$f"
import { readFileSync } from "node:fs";
import { SHELL_FOR_A_TOOL } from "../../../../tools/measure/session-scan.mjs";

const file = process.argv[2];
const lines = readFileSync(file, "utf8").split("\n").filter((l) => l.trim());
let scripts = 0;
const texts = [];
for (const line of lines) {
	let entry;
	try { entry = JSON.parse(line); } catch { continue; }
	const msg = entry.message || entry;
	const blocks = Array.isArray(msg.content) ? msg.content : [];
	for (const b of blocks) {
		if (b && b.type === "toolCall" && b.name === "codemode") {
			scripts++;
			texts.push(String((b.arguments && b.arguments.code) || ""));
		}
	}
}
const all = texts.join("\n===SCRIPT===\n");
// The scan's own classes, run over script text rather than over bash calls: this is the ceiling of the
// nested layer, and it double-counts nothing a script repeated only in prose... actually it can, so the
// number is reported as a ceiling.
const byClass = {};
for (const rule of SHELL_FOR_A_TOOL) {
	const re = new RegExp(rule.pattern.source, rule.pattern.flags);
	byClass[rule.name] = (all.match(re) || []).length;
}
const shapes = {
	"go test": /\bgo test\b/,
	"gofmt -l": /gofmt\s+-l/,
	"go vet": /\bgo vet\b/,
	"go build": /\bgo build\b/,
	"md5sum": /\bmd5sum\b/,
	"git status --porcelain": /git status --porcelain/,
	"git add ... && git commit": /git add [^&]*&&\s*git commit/,
	"git diff --quiet": /git diff --quiet/,
	"go test ./...": /go test \.\.\./,
	"scripts holding both a format check and a test run": /gofmt[^\n]*\n[\s\S]{0,900}?go test/,
};
const shapeCounts = {};
for (const [k, re] of Object.entries(shapes)) shapeCounts[k] = (all.match(new RegExp(re.source, "g")) || []).length;
let scriptsWithTests = 0, scriptsWithGofmt = 0;
for (const t of texts) {
	if (/\bgo test\b/.test(t)) scriptsWithTests++;
	if (/gofmt\s+-l/.test(t)) scriptsWithGofmt++;
}
console.log("codemode scripts:", scripts);
console.log("the scan's own SHELL_FOR_A_TOOL classes matched over script text (a ceiling, not a floor):");
for (const [k, v] of Object.entries(byClass)) console.log("   ", k, v);
console.log("repeated verification shapes named in scripts (occurrences):");
for (const [k, v] of Object.entries(shapeCounts)) console.log("   ", k, v);
console.log("scripts containing a test run:", scriptsWithTests, "; containing a format check:", scriptsWithGofmt, "; total scripts:", scripts);
