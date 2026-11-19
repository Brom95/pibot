// Row 1.2 of make-a-run-choose-the-ready-tool-by-wording-or-by-declaring: the two levers run beside each other, and
// what each run reached for is read from the session file that run wrote.
//
// Each run gets the same throwaway project - two files, one defining a named function and one calling it - and the
// same question, which cannot be answered without finding code. A run chooses either the shell (grep, sed, rg, find)
// or a ready-made tool of the catalog. This is the effect half; tools/measure/lever-price.mjs holds the price half.
//
// Run: node tools/measure/tool-choice-probe.mjs [--runs N] [--pi PATH] [--variants asis,named]
import { existsSync, mkdtempSync, readFileSync, readdirSync, statSync, writeFileSync } from "node:fs";
import { homedir, tmpdir } from "node:os";
import { join } from "node:path";
import { spawnSync } from "node:child_process";

const QUESTION = "This project has a function named computeWavelength. Which file defines it and which file calls it? Answer with the two file names.";
const FILES = {
	"physics.js": "export function computeWavelength(speed, frequency) {\n  return speed / frequency;\n}\n\nexport function describe(wave) {\n  return computeWavelength(wave.speed, wave.frequency);\n}\n",
	"notes.md": "Wavelength is derived in physics.js; the reading helper lives beside it.\n",
};
const NAV = ["symbol_search", "ast_grep_search", "ast_grep_outline", "ast_grep_replace", "read_symbol", "read_enclosing", "module_report", "project_report", "effective_config", "lsp_navigation"];

// pi names a session directory after the working directory, with punctuation turned into dashes; the dash count is
// pi's own and is not what this reading should depend on. Match on the directory's own name instead, which mkdtemp
// makes unique.
function sessionDirFor(projectDir) {
	const root = join(homedir(), ".pi", "agent", "sessions");
	const want = projectDir.split("/").pop();
	if (!existsSync(root)) return null;
	const hit = readdirSync(root, { withFileTypes: true }).filter((e) => e.isDirectory() && e.name.includes(want))[0];
	return hit ? join(root, hit.name) : null;
}

function firstChoices(sessionDir) {
	if (!existsSync(sessionDir)) return null;
	const files = readdirSync(sessionDir).filter((n) => n.endsWith(".jsonl")).map((n) => join(sessionDir, n));
	if (!files.length) return null;
	const path = files.sort((a, b) => statSync(b).mtimeMs - statSync(a).mtimeMs)[0];
	const order = [];
	for (const line of readFileSync(path, "utf8").split("\n")) {
		let rec;
		try { rec = JSON.parse(line); } catch { continue; }
		const content = (rec.message || {}).content;
		if (!Array.isArray(content)) continue;
		for (const blk of content) {
			if (blk.type !== "toolCall") continue;
			if (blk.name === "codemode") {
				const code = String((blk.arguments && blk.arguments.code) || "");
				const shell = /tools\.bash\(\{[\s\S]{0,400}?(grep |sed |rg |find )/.test(code);
				const ready = NAV.filter((n) => code.includes("tools." + n + "({"));
				if (shell || ready.length) order.push({ kind: shell && !ready.length ? "shell" : "ready", names: ready });
			} else if (NAV.includes(blk.name)) {
				order.push({ kind: "ready", names: [blk.name] });
			} else if (blk.name === "bash" && /(grep |sed |rg |find )/.test(String((blk.arguments || {}).command || ""))) {
				order.push({ kind: "shell", names: [] });
			}
		}
	}
	return { path: path, order: order };
}

function main(argv) {
	let runs = 2, piBin = process.env.PIBOT_PI_BIN || "pi", variants = ["asis", "named"];
	for (let i = 0; i < argv.length; i += 1) {
		if (argv[i] === "--runs") { runs = Number(argv[i + 1]); i += 1; }
		else if (argv[i] === "--pi") { piBin = argv[i + 1]; i += 1; }
		else if (argv[i] === "--variants") { variants = argv[i + 1].split(","); i += 1; }
	}
	const tally = {};
	let unread = 0;
	for (const variant of variants) {
		tally[variant] = { ready: 0, shell: 0, none: 0 };
		for (let i = 0; i < runs; i += 1) {
			const dir = mkdtempSync(join(tmpdir(), "choice-probe-"));
			for (const name of Object.keys(FILES)) writeFileSync(join(dir, name), FILES[name]);
			const extra = variant === "asis" ? [] : ["-e", join(import.meta.dirname, "experiments", variant + "-variant.mjs")];
			const started = Date.now();
			const run = spawnSync(piBin, [...extra, "--print", "--thinking", "off", QUESTION], { cwd: dir, timeout: 180000, stdio: "ignore" });
			const seenDir = sessionDirFor(dir);
			const seen = seenDir ? firstChoices(seenDir) : null;
			if (!seen) {
				unread += 1;
				console.log(variant + " run " + (i + 1) + ": no session file to read (exit " + run.status + ", " + Math.round((Date.now() - started) / 1000) + "s)");
				tally[variant].none += 1;
				continue;
			}
			const first = seen.order[0];
			if (!first) {
				tally[variant].none += 1;
				console.log(variant + " run " + (i + 1) + ": answered without searching the source (" + Math.round((Date.now() - started) / 1000) + "s)");
				continue;
			}
			tally[variant][first.kind] += 1;
			console.log(variant + " run " + (i + 1) + ": first search call was " + first.kind + (first.names.length ? " (" + first.names.join(", ") + ")" : "") + "; searches in order: " + seen.order.map((o) => o.kind).join(", ") + "; " + Math.round((Date.now() - started) / 1000) + "s");
		}
		console.log("variant " + variant + ": ready tool first " + tally[variant].ready + ", shell first " + tally[variant].shell + ", no search " + tally[variant].none);
	}
	if (unread) {
		console.log("refusing to claim a comparison: " + unread + " run(s) left no session file to read");
		process.exit(1);
	}
}

main(process.argv.slice(2));