// Guidance may name only a tool a session of this machine can actually be given.
//
// A routing table, a skill description or a rule file that tells an agent to call something it cannot call is
// worse than silence: the agent spends a turn finding that out, and the guidance keeps its authority for the
// next run. This checks the names, and says where each one came from.
//
// The universe of names a file may use is three named sources, printed with the answer:
//
//   * the tools a session of this machine was declared - the `toolsAdded` records of recent transcripts, which
//     is also where a situational tool that was activated later in a run shows up;
//   * the tools this repository's own extensions register (a copy in the tree counts, since the installer
//     brings it to the machine);
//   * the tools a declared pi package ships - what a session may be given later in the run, since a package's
//     own registration is where pi reads them from.
//
// Only the files this repository writes are judged. The catalogs of ripwire and of pi-lens are named in the
// report and left alone: a verdict on another installer's prose is not this repository's to give (decision 7
// of the design), and a check that shouts about 250 upstream words stops being a check.
//
// What counts as a tool name is narrow on purpose: an identifier with an underscore, or an `mcp__` name. A
// single backticked word in prose (`main`, `deep`, `path`) is not a tool name and is not judged - the shape
// that reaches the tool surface of this machine is the snake_case one, and a rule wider than that reads every
// English noun in every skill as an accusation.
//
// Two passes, because two different mistakes are made:
//
//   * a file that says `pibot:backtick-names-are-tools` in it is read as naming tools in its backticks, and
//     every such name must be one this machine can give. The machine-wide rules table says this, since naming
//     the tool that answers is its whole job.
//   * every file is read for a name close to a declared one and not equal to it (within two edits, of a name
//     long enough to mean something). That is the shape a stale or mistyped tool name arrives in - and it is
//     caught in a file that never claimed to be a list of tools, which is where the mistake actually lives.
//
//   node tools/measure/guidance-tool-names.mjs                     # this repository and this machine
//   node tools/measure/guidance-tool-names.mjs --files=A.md,B.md   # only those files
//   node tools/measure/guidance-tool-names.mjs --agent-dir=DIR     # the machine's copies to read from

import { existsSync, readFileSync, readdirSync, statSync } from "node:fs";
import { homedir } from "node:os";
import { basename, dirname, join, relative } from "node:path";

import { BUCKET } from "./bash-census.mjs";

const REPO = join(import.meta.dirname, "..", "..");
const AGENT = process.env.PI_CODING_AGENT_DIR || join(homedir(), ".pi/agent");

const say = (t) => process.stdout.write(t + "\n");

/** The tool names of every recent session, newest first, stopping at a bound so the read stays cheap. */
function declaredNames(agentDir, limit = 400) {
	const dir = join(agentDir, "sessions");
	const names = new Map();
	if (!existsSync(dir)) return names;
	const files = [];
	for (const slug of readdirSync(dir)) {
		const d = join(dir, slug);
		let entries;
		try {
			entries = readdirSync(d);
		} catch {
			continue;
		}
		for (const n of entries) {
			if (n.endsWith(".jsonl")) files.push(join(d, n));
		}
	}
	files.sort((a, b) => statSync(b).mtimeMs - statSync(a).mtimeMs);
	for (const f of files.slice(0, limit)) {
		for (const line of readFileSync(f, "utf8").split("\n")) {
			if (!line.includes('"toolsAdded"')) continue;
			let rec;
			try {
				rec = JSON.parse(line);
			} catch {
				continue;
			}
			for (const t of rec.message?.toolsAdded || []) if (t.name) names.set(t.name, f);
		}
	}
	return names;
}

/** The names the extensions of this repository register, read out of the TypeScript source. */
function extensionNames(repo = REPO) {
	const dir = join(repo, "tools", "agent-extensions");
	const out = new Map();
	if (!existsSync(dir)) return out;
	for (const f of readdirSync(dir).filter((n) => n.endsWith(".ts"))) {
		for (const m of readFileSync(join(dir, f), "utf8").matchAll(/name:\s*"([a-z][a-z0-9_]+)"/g)) out.set(m[1], `tools/agent-extensions/${f}`);
	}
	return out;
}

/** The names a declared pi package registers: the tool declarations in what it ships. */
function packageNames(agentDir = AGENT) {
	const out = new Map();
	let settings;
	try {
		settings = JSON.parse(readFileSync(join(agentDir, "settings.json"), "utf8"));
	} catch {
		return out;
	}
	const npmRoot = join(agentDir, "npm", "node_modules");
	const pkgs = (settings.packages || []).map((s) => s.replace(/^npm:/, "").replace(/@[^/]*$/, ""));
	for (const name of pkgs) {
		const dist = join(npmRoot, name, "dist");
		if (!existsSync(dist)) continue;
		const walk = (d, depth) => {
			if (depth > 4) return;
			for (const e of readdirSync(d, { withFileTypes: true })) {
				const full = join(d, e.name);
				if (e.isDirectory()) walk(full, depth + 1);
				else if (/\.(js|mjs|cjs)$/.test(e.name)) {
					for (const m of readFileSync(full, "utf8").matchAll(/name:\s*"([a-z][a-z0-9_]+)"/g)) out.set(m[1], name);
				}
			}
		};
		walk(dist, 0);
	}
	return out;
}

/**
 * The guidance this repository writes, and the copies of exactly those files this machine holds. Another
 * installer's catalog is named in the report and not judged: a verdict on ripwire's or pi-lens's prose is not
 * this repository's to give, and it would shout where the repository has no hand.
 */
function guidanceFiles(argv, agentDir = AGENT, repo = REPO) {
	const only = argv.find((a) => a.startsWith("--files="));
	if (only) return only.slice(8).split(",").map((p) => ({ path: p, source: "given" }));
	const found = [];
	const ours = [];
	const addOurs = (path, source) => {
		if (existsSync(path) && statSync(path).isFile()) {
			ours.push(path);
			found.push({ path, source });
		}
	};
	addOurs(join(repo, "tools/agent-rules/AGENTS.md"), "repository");
	for (const dir of [join(repo, ".pi/skills"), join(repo, "tools/agent-skills")]) {
		if (!existsSync(dir)) continue;
		for (const skill of readdirSync(dir)) {
			addOurs(join(dir, skill, "SKILL.md"), "repository");
		}
	}
	// The installed halves: the same names under the machine's own directories, so a stale copy left behind
	// by a hand edit is caught as what it is - guidance the machine reads and the repository did not write.
	const machineSkills = join(agentDir, "skills");
	if (existsSync(machineSkills)) {
		for (const skill of readdirSync(machineSkills)) {
			const copy = join(machineSkills, skill, "SKILL.md");
			if (ours.some((p) => basename(dirname(p)) === skill) && existsSync(copy)) found.push({ path: copy, source: "machine copy" });
		}
	}
	addOurs(join(agentDir, "AGENTS.md"), "machine copy of the rules table");
	const upstream = [];
	for (const dir of [join(agentDir, "skills"), join(agentDir, "npm", "node_modules")]) {
		if (!existsSync(dir)) continue;
		for (const path of readdirSync(dir)) if (!ours.some((p) => basename(dirname(p)) === basename(path))) upstream.push(basename(path));
	}
	if (upstream.length) found.push({ path: "", source: `not judged, another installer wrote them: ${[...new Set(upstream)].length} catalog entries` });
	return found.filter((f) => f.path);
}

/**
 * Backticked names with the shape of a tool identifier of this machine: an underscore inside, or an `mcp__`
 * name. A single word in backticks is prose or a shell command, and reading it as a tool accusation is how a
 * check loses the right to be read.
 */
export function namesIn(text) {
	const out = new Set();
	for (const m of text.matchAll(/`([a-z][a-z0-9_]*_[a-z0-9_]+)`/g)) out.add(m[1]);
	for (const m of text.matchAll(/\b(mcp__[a-zA-Z0-9_]+__[a-zA-Z0-9_]+)\b/g)) out.add(m[1]);
	return out;
}

/** A file says what its backticks hold with this line; the rules table of this repository says "tools". */
export const TOOLS_MARKER = "pibot:backtick-names-are-tools";

/** Two names within `bound` single-character edits of one another, on names long enough to mean something. */
export function closeTo(name, known, bound = 2) {
	if (name.length < 6) return "";
	const rows = Array.from({ length: name.length + 1 }, (_r, i) => [i]);
	for (let j = 1; j <= known.length; j++) rows[0][j] = j;
	for (let i = 1; i <= name.length; i++) {
		for (let j = 1; j <= known.length; j++) {
			const cost = name[i - 1] === known[j - 1] ? 0 : 1;
			rows[i][j] = Math.min(rows[i - 1][j] + 1, rows[i][j - 1] + 1, rows[i - 1][j - 1] + cost);
		}
	}
	return rows[name.length][known.length] <= bound && rows[name.length][known.length] > 0 ? known : "";
}

/** What a file says a name it used was close to, out of what this machine declares. */
export function nearMisses(text, allowed) {
	const out = [];
	for (const name of namesIn(text)) {
		if (allowed.has(name)) continue;
		const hit = [...allowed].map((k) => closeTo(name, k)).find(Boolean);
		if (hit) out.push({ name, close: hit });
	}
	return out;
}

/** Every name a guidance file uses that no session of this machine can be given. */
export function checkFiles(files, allowed, commands = new Set()) {
	const unknown = [];
	for (const { path, source } of files) {
		const text = readFileSync(path, "utf8");
		if (!text.includes(TOOLS_MARKER)) continue;
		for (const name of namesIn(text)) {
			if (commands.has(name) || allowed.has(name)) continue;
			unknown.push({ name, file: path, source });
		}
	}
	return unknown;
}

/* c8 ignore start - the command a person runs; the functions above are what the tests exercise. */
if (process.argv[1] && process.argv[1].endsWith("guidance-tool-names.mjs")) {
	const argv = process.argv.slice(2);
	const agentArg = argv.find((a) => a.startsWith("--agent-dir="));
	const agentDir = agentArg ? agentArg.slice("--agent-dir=".length) : AGENT;

	const declared = declaredNames(agentDir);
	const ext = extensionNames();
	const pkg = packageNames(agentDir);
	const allowed = new Set([...declared.keys(), ...ext.keys(), ...pkg.keys()]);
	const commands = new Set(BUCKET.keys());

	const files = guidanceFiles(argv, agentDir);
	say(`guidance files read: ${files.length} (this repository's own, and their copies on this machine)`);
	say(`names a session can be given: ${allowed.size} (${declared.size} declared in transcripts, ${ext.size} of this repository, ${pkg.size} shipped by the declared pi packages)`);

	const unknown = checkFiles(files, allowed, commands);
	const stale = [];
	for (const { path, source } of files) {
		for (const miss of nearMisses(readFileSync(path, "utf8"), allowed)) stale.push({ ...miss, file: path, source });
	}
	if (unknown.length === 0 && stale.length === 0) {
		say("undeclared names in guidance: 0, names close to a declared one: 0");
		process.exit(0);
	}
	if (unknown.length) {
		say(`names a file claims as a tool but no session can be given: ${unknown.length}`);
		for (const u of unknown) say(`  ${u.name}  ${relative(REPO, u.file) || u.file}  [${u.source}]`);
	}
	if (stale.length) {
		say(`names close to one this machine declares, and not it: ${stale.length}`);
		for (const s of stale) say(`  ${s.name} reads like ${s.close}  ${relative(REPO, s.file) || s.file}  [${s.source}]`);
	}
	process.exit(1);
}
/* c8 ignore stop */
