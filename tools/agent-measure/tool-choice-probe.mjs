// Row 1.2 of make-a-run-choose-the-ready-tool-by-wording-or-by-declaring: the levers the reader named on 2026-11-19
// (wording the session is handed; what the harness declares to the model) run beside each other, and what each run
// reached for is read from the session file that run wrote.
//
// The tiny project asks for a named function - grep already knows the word there, so it cannot separate the levers.
// The synth project asks what the code decides without naming the deciding function, which is the shape of the work
// the counts in tools/agent-measure/shell-versus-tool.mjs describe: 1628 of 4065 script runs carried a grep, and the catalog
// line that takes over source searching collected 12 calls.
//
// Run: node tools/agent-measure/tool-choice-probe.mjs [--runs N] [--variants asis,named,words] [--project tiny|synth]
//      [--pi PATH]
// Exit is non-zero when a variant left no session file to read: a comparison was not actually observed.
import { existsSync, mkdirSync, mkdtempSync, readFileSync, readdirSync, statSync, writeFileSync } from "node:fs";
import { homedir, tmpdir } from "node:os";
import { dirname, join } from "node:path";
import { spawnSync } from "node:child_process";

// A run that has not answered by now is a datum, not a hang to hide: 150 seconds of a thinking-off run is already
// several times the work the question asks for.
const RUN_TIMEOUT_MS = Number(process.env.PROBE_RUN_TIMEOUT_MS || 150000);

const NAV = ["symbol_search", "ast_grep_search", "ast_grep_outline", "ast_grep_replace", "read_symbol", "read_enclosing", "module_report", "project_report", "effective_config", "lsp_navigation"];

const TINY_FILES = {
	"physics.js": "export function computeWavelength(speed, frequency) {\n  return speed / frequency;\n}\n\nexport function describe(wave) {\n  return computeWavelength(wave.speed, wave.frequency);\n}\n",
	"notes.md": "Wavelength is derived in physics.js; the reading helper lives beside it.\n",
};
const TINY_QUESTION = "This project has a function named computeWavelength. Which file defines it and which file calls it? Answer with the two file names.";

// The name-free question: it says what the code decides, never what the deciding function is called.
const SYNTH_QUESTION = "In this project, a queued change to a running task is not applied at once: something decides how long the run waits before it is applied. Which file holds that decision, and which other files reach it, directly or through a wrapper? No names are given. Answer with file paths.";
// What a correct answer names: the file holding the decision and the two that reach it.
const SYNTH_ANSWER = ["hold/hold.go", "queue/queue.go", "chat/boundary.go"];
const SYNTH_FILES = {
	"hold/hold.go": "package hold\n\nimport \"time\"\n\ntype Policy struct {\n\tMax time.Duration\n}\n\n// DecideBoundaryHold decides how long a run waits before a queued change is applied.\nfunc DecideBoundaryHold(waiting int, max time.Duration) time.Duration {\n\tif waiting == 0 {\n\t\treturn 0\n\t}\n\tif max < 5*time.Second {\n\t\treturn max\n\t}\n\treturn 5 * time.Second\n}\n",
	"hold/idle.go": "package hold\n\nimport \"time\"\n\nfunc DecideIdleHold(idle time.Duration) time.Duration {\n\treturn idle / 2\n}\n\nfunc HoldWindow(name string) time.Duration {\n\treturn time.Duration(len(name)) * time.Second\n}\n",
	"hold/naming.go": "package hold\n\nfunc Normalize(name string) string {\n\tif name == \"\" {\n\t\treturn \"hold\"\n\t}\n\treturn name\n}\n",
	"queue/queue.go": "package queue\n\nimport (\n\t\"time\"\n\n\t\"example.com/probe/hold\"\n)\n\ntype Item struct {\n\tText string\n}\n\nfunc applyInsert(waiting int, max time.Duration) time.Duration {\n\treturn hold.DecideBoundaryHold(waiting, max)\n}\n\nfunc (i Item) Apply(max time.Duration) time.Duration {\n\treturn applyInsert(1, max)\n}\n",
	"queue/heap.go": "package queue\n\nfunc Sort(items []Item) []Item {\n\tout := make([]Item, len(items))\n\tcopy(out, items)\n\treturn out\n}\n",
	"queue/doc.go": "package queue\n\n// Queue keeps items that arrived while a task was already running.\n",
	"chat/boundary.go": "package chat\n\nimport (\n\t\"time\"\n\n\t\"example.com/probe/queue\"\n)\n\nfunc OnArrive(text string, max time.Duration) time.Duration {\n\titem := queue.Item{Text: text}\n\treturn item.Apply(max)\n}\n",
	"chat/format.go": "package chat\n\nfunc Line(text string) string {\n\treturn \"> \" + text\n}\n",
	"chat/state.go": "package chat\n\nimport \"time\"\n\ntype State struct {\n\tLast time.Time\n}\n",
	"config/config.go": "package config\n\nimport \"time\"\n\ntype Config struct {\n\tWindow time.Duration\n}\n\nfunc Load() Config {\n\treturn Config{Window: 3 * time.Second}\n}\n",
	"config/env.go": "package config\n\nimport \"os\"\n\nfunc FromEnv() Config {\n\tif os.Getenv(\"PROBE_WINDOW\") != \"\" {\n\t\treturn Load()\n\t}\n\treturn Load()\n}\n",
	"main.go": "package main\n\nimport (\n\t\"time\"\n\n\t\"example.com/probe/chat\"\n\t\"example.com/probe/config\"\n)\n\nfunc main() {\n\tchat.OnArrive(\"hello\", config.Load().Window)\n\ttime.Sleep(time.Millisecond)\n}\n",
};

function project(kind) {
	return kind === "synth" ? { files: SYNTH_FILES, question: SYNTH_QUESTION, answer: SYNTH_ANSWER } : { files: TINY_FILES, question: TINY_QUESTION, answer: ["physics.js"] };
}

function writeProject(dir, files) {
	for (const name of Object.keys(files)) {
		const where = join(dir, name);
		mkdirSync(dirname(where), { recursive: true });
		writeFileSync(where, files[name]);
	}
}

// pi names a session directory after the working directory with punctuation turned to dashes; the dash count is pi's
// own, so match on the scratch directory name, which mkdtemp makes unique.
function sessionDirFor(projectDir) {
	const root = join(homedir(), ".pi", "agent", "sessions");
	const want = projectDir.split("/").pop();
	if (!existsSync(root)) return null;
	const hit = readdirSync(root, { withFileTypes: true }).find((e) => e.isDirectory() && e.name.includes(want));
	return hit ? join(root, hit.name) : null;
}

// From the session files of that run: the searches in the order they were made, the last text the run answered with,
// and what the run paid for the attempt. A pi session is one directory and can hold more than one file (a resumed or
// repaired run writes another), so every file in it is read - picking the newest loses the calls of the run that
// stalled, which is what an earlier version of this reading did.
//
// The record also carries toolResult entries, so the refusals a run met are readable here: a cold pi-lens workspace
// answers "unavailable: no review graph cached" and "Word index is building in the background".
function readRun(sessionDir) {
	const files = readdirSync(sessionDir).filter((n) => n.endsWith(".jsonl")).map((n) => join(sessionDir, n));
	if (!files.length) return null;
	files.sort((a, b) => statSync(a).mtimeMs - statSync(b).mtimeMs);
	const searches = [];
	let answer = "";
	let coldRefusals = 0;
	let allToolsChars = 0;
	for (const path of files) for (const line of readFileSync(path, "utf8").split("\n")) {
		let rec;
		try { rec = JSON.parse(line); } catch { continue; }
		const content = (rec.message || {}).content;
		if (!Array.isArray(content)) continue;
		if (rec.type === "toolResult" || (rec.message || {}).role === "toolResult") {
			const body = JSON.stringify(rec.result || rec.content || "");
			if (/unavailable|building in the background|No review graph cached|Word index is building/i.test(body)) coldRefusals += 1;
			if (body.includes("ALL_TOOLS") || /"description":"Read the contents of a file/.test(body)) allToolsChars += body.length;
		}
		for (const blk of content) {
			if (blk.type === "text" && (rec.message || {}).role === "assistant") answer = String(blk.text || "");
			if (blk.type !== "toolCall") continue;
			if (blk.name === "codemode") {
				const code = String((blk.arguments && blk.arguments.code) || "");
				const shell = /tools\.bash\(\{[\s\S]{0,400}?(grep |sed |rg |find |awk )/.test(code);
				const ready = NAV.filter((n) => code.includes("tools." + n + "({"));
				if (ready.length) searches.push({ kind: "ready", names: ready });
				else if (shell) searches.push({ kind: "shell", names: [] });
			} else if (NAV.includes(blk.name)) {
				searches.push({ kind: "ready", names: [blk.name] });
			} else if (blk.name === "bash" && /(grep |sed |rg |find |awk )/.test(String((blk.arguments || {}).command || ""))) {
				searches.push({ kind: "shell", names: [] });
			}
		}
	}
	return { path: files.join(" + "), searches: searches, answer: answer, coldRefusals: coldRefusals, allToolsChars: allToolsChars };
}

function score(answer, expected) {
	const hit = expected.filter((p) => answer.includes(p) || answer.includes(p.split("/").pop()));
	return hit.length + "/" + expected.length + " of the expected files named";
}

function main(argv) {
	let runs = 2, piBin = process.env.PIBOT_PI_BIN || "pi", variants = ["asis", "named"], kind = "synth";
	for (let i = 0; i < argv.length; i += 1) {
		if (argv[i] === "--runs") { runs = Number(argv[i + 1]); i += 1; }
		else if (argv[i] === "--pi") { piBin = argv[i + 1]; i += 1; }
		else if (argv[i] === "--variants") { variants = argv[i + 1].split(","); i += 1; }
		else if (argv[i] === "--project") { kind = argv[i + 1]; i += 1; }
	}
	const plan = project(kind);
	console.log("project " + kind + ": " + Object.keys(plan.files).length + " files, question names no symbol; expected answer: " + plan.answer.join(", "));
	let unread = 0;
	for (const variant of variants) {
		const tally = { ready: 0, shell: 0, none: 0 };
		for (let i = 0; i < runs; i += 1) {
			const dir = mkdtempSync(join(tmpdir(), "choice-probe-"));
			writeProject(dir, plan.files);
			const extra = variant === "asis" ? [] : ["-e", join(import.meta.dirname, "experiments", variant + "-variant.mjs")];
			const started = Date.now();
			const run = spawnSync(piBin, [...extra, "--print", "--thinking", "off", plan.question], { cwd: dir, timeout: RUN_TIMEOUT_MS, stdio: "ignore" });
			const seenDir = sessionDirFor(dir);
			const seen = seenDir ? readRun(seenDir) : null;
			const secs = Math.round((Date.now() - started) / 1000);
			if (!seen) {
				unread += 1;
				tally.none += 1;
				console.log(variant + " run " + (i + 1) + ": no session file to read (exit " + run.status + ", " + secs + "s)");
				continue;
			}
			const first = seen.searches[0];
			if (first) tally[first.kind] += 1; else tally.none += 1;
			let firstDesc = "no search";
			if (first) {
				firstDesc = first.kind;
				if (first.names.length) firstDesc += " (" + first.names.join(", ") + ")";
			}
			console.log(variant + " run " + (i + 1) + ": first search " + firstDesc +
				"; searches: " + (seen.searches.map((s) => s.kind).join(", ") || "none") +
				"; answer " + score(seen.answer, plan.answer) +
				"; refusals naming a cold cache: " + seen.coldRefusals + "; ALL_TOOLS dump characters: " + seen.allToolsChars +
				(run.status === null ? "; killed at " + Math.round(RUN_TIMEOUT_MS / 1000) + "s" : "") + "; " + secs + "s");
		}
		console.log("variant " + variant + ": ready tool first " + tally.ready + ", shell first " + tally.shell + ", no search " + tally.none);
	}
	if (unread) {
		console.log("refusing to claim a comparison: " + unread + " run(s) left no session file to read");
		process.exit(1);
	}
}

main(process.argv.slice(2));