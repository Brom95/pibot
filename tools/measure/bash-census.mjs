// What the agent reached for, read off the session transcripts, with bash split by the question it answers.
//
// Three questions in one pass:
//   * which tools the model called by name (outer tool names, as pi records them);
//   * what a bash call actually did - the head of each pipeline stage, grouped by the question that head
//     answers, so `grep -rn ... | head` reads as one search rather than as two opaque "bash" calls;
//   * what a codemode script called from inside itself, since under codemode the inner calls never appear
//     as outer tool names (see the tool-choice-audit skill).
//
// A search is split further by what it searched for: an identifier a code-intelligence tool resolves, a
// pattern of code words, or a prose phrase only a text search finds. That split is the number that says how
// much of the shell's search share a tool could take, and how much stays the shell's own.
//
// The reading of a needle is a measurement of habits, not a shell parser: a flag that takes its value in the
// next token can be read as the pattern, and the shape it produces is still a shape, not a fact about the
// argument.
//
// Nothing is written, nothing is spawned.
//
//   node tools/measure/bash-census.mjs                 # every project, newest 40 sessions each
//   node tools/measure/bash-census.mjs pibot           # only cwd slugs containing "pibot"
//   node tools/measure/bash-census.mjs pibot --limit=0 # all sessions of that project
//   node tools/measure/bash-census.mjs --since-days=3  # every project, sessions modified in 3 days

import { readdirSync, readFileSync, statSync } from "node:fs";
import { homedir } from "node:os";
import { join } from "node:path";

export const SESSIONS = join(homedir(), ".pi/agent/sessions");

/** A report is printed, not returned; stdout is written directly so the report itself is the product. */
function say(text) {
	process.stdout.write(text + "\n");
}

/**
 * Which question a command answers. The names are the rows of the routing table this repository installs
 * (`tools/agent-rules/AGENTS.md`), so a number in this report and a row in that table name one thing;
 * bash-census.test.mjs refuses a bucket the table does not name.
 */
export const BUCKET = new Map([
	["grep", "search-symbol-or-literal"],
	["rg", "search-symbol-or-literal"],
	["fgrep", "search-symbol-or-literal"],
	["ag", "search-symbol-or-literal"],
	["ack", "search-symbol-or-literal"],
	["cat", "read-a-file"],
	["head", "read-a-file"],
	["tail", "read-a-file"],
	["less", "read-a-file"],
	["more", "read-a-file"],
	["sed", "read-a-file"],
	["awk", "read-a-file"],
	["jq", "read-a-file"],
	["ls", "list-what-is-there"],
	["find", "list-what-is-there"],
	["tree", "list-what-is-there"],
	["du", "list-what-is-there"],
	["stat", "list-what-is-there"],
	["realpath", "list-what-is-there"],
	["wc", "count-something"],
	["sort", "count-something"],
	["uniq", "count-something"],
	["cut", "count-something"],
	["tr", "count-something"],
	["go", "build-or-test"],
	["gofmt", "build-or-test"],
	["golangci-lint", "build-or-test"],
	["make", "build-or-test"],
	["npm", "build-or-test"],
	["node", "build-or-test"],
	["python3", "build-or-test"],
	["pytest", "build-or-test"],
	["cargo", "build-or-test"],
	["git", "version-history"],
	["systemctl", "the-machine-itself"],
	["journalctl", "the-machine-itself"],
	["ps", "the-machine-itself"],
	["kill", "the-machine-itself"],
	["pgrep", "the-machine-itself"],
	["sleep", "the-machine-itself"],
	["env", "the-machine-itself"],
	["which", "the-machine-itself"],
	["command", "the-machine-itself"],
	["type", "the-machine-itself"],
	["ripwire", "the-index-tool"],
	["echo", "shell-glue"],
	["printf", "shell-glue"],
	["cd", "shell-glue"],
	["mkdir", "shell-glue"],
	["touch", "shell-glue"],
	["cp", "shell-glue"],
	["mv", "shell-glue"],
	["rm", "shell-glue"],
	["true", "shell-glue"],
	["false", "shell-glue"],
	["for", "shell-glue"],
	["while", "shell-glue"],
	["if", "shell-glue"],
	["then", "shell-glue"],
	["else", "shell-glue"],
	["fi", "shell-glue"],
	["do", "shell-glue"],
	["done", "shell-glue"],
	["case", "shell-glue"],
	["esac", "shell-glue"],
	["}", "shell-glue"],
	["export", "shell-glue"],
	["set", "shell-glue"],
	["read", "shell-glue"],
	["source", "shell-glue"],
]);

export const SEARCH_TOOLS = new Set(["grep", "rg", "fgrep", "ag", "ack"]);

export const bucketOf = (head) => BUCKET.get(head) || "unrouted";

/** Split a shell string into segments the way a pipeline is run, one question per segment. */
export function segments(command) {
	return command
		.split(/\||&&|;|\n|\|\|/)
		.map((s) => s.trim())
		.filter(Boolean);
}

/** Rough shell words: quotes are honoured, escapes are not, which is enough to read a habit off a call. */
export function words(segment) {
	const out = [];
	const re = /"([^"]*)"|'([^']*)'|(\S+)/g;
	let m;
	while ((m = re.exec(segment))) out.push(m[1] ?? m[2] ?? m[3]);
	return out;
}

/**
 * The needle a search segment was given: the first word after the search command that is not a flag.
 * Returns "" when the segment holds no search command or nothing after it.
 */
export function needleOf(segment) {
	const ws = words(segment);
	const i = ws.findIndex((w) => SEARCH_TOOLS.has(w.replace(/^.*\//, "").toLowerCase()));
	if (i === -1) return "";
	for (let j = i + 1; j < ws.length; j++) {
		const w = ws[j];
		if (w.startsWith("-")) continue;
		if (/^[A-Za-z_][A-Za-z0-9_]*=/.test(w)) continue;
		return w;
	}
	return "";
}

/** What the needle looks like: an identifier a symbol tool resolves, code words, or prose. */
export function shapeOf(needle) {
	if (!needle) return "no pattern read";
	if (/^[A-Za-z_][A-Za-z0-9_]*\(\)?$/.test(needle)) return "identifier with call parens";
	if (/^[A-Za-z_][A-Za-z0-9_.]*$/.test(needle)) return "one identifier";
	// A needle of code words: only code-ish characters, and carrying a piece of regex or separator syntax.
	// Without the second half of the test a plain phrase would land here too, and the phrase is the case the
	// shell keeps.
	if (/^[A-Za-z0-9_.,()|&*^${}[\]#+\\/ -]+$/.test(needle) && /[\\()[\]{}*+|^$]/.test(needle)) return "pattern of code words";
	return "prose or phrase";
}

/** Command heads of a shell string: the first word of every segment, quotes and paths stripped. */
export function heads(command) {
	const out = [];
	for (const seg of segments(command)) {
		for (const w of words(seg)) {
			if (/^[A-Za-z_][A-Za-z0-9_]*=.*/.test(w)) continue; // a FOO=bar prefix is not a command
			if (/^[("'`]/.test(w)) continue;
			const head = w.replace(/^.*\//, "").replace(/[()"'`]/g, "").toLowerCase();
			if (head) {
				out.push(head);
				break;
			}
		}
	}
	return out;
}

/** The tool calls one transcript line carries, in the order the model asked them. */
export function callsInLine(line) {
	let rec;
	try {
		rec = JSON.parse(line);
	} catch {
		return [];
	}
	if (rec.type !== "message") return [];
	const content = rec.message?.content;
	if (!Array.isArray(content)) return [];
	const out = [];
	for (const block of content) {
		if (block.type !== "toolCall" && block.type !== "tool_use") continue;
		let input = block.input ?? block.arguments ?? {};
		if (typeof input === "string") {
			try {
				input = JSON.parse(input);
			} catch {
				input = {};
			}
		}
		out.push({ tool: block.name || "?", input });
	}
	return out;
}

/** An empty tally, ready to be filled by countLines. */
export function tally() {
	return { files: 0, outer: new Map(), inner: new Map(), heads: new Map(), buckets: new Map(), callBuckets: new Map(), shapes: new Map(), unrouted: [] };
}

const bump = (m, k) => m.set(k, (m.get(k) || 0) + 1);

/**
 * The one question a bash call answers: the first thing in it that is not glue the shell had to do on the
 * way. A call is counted once here, so these rows add up to the number of bash calls; the segment table
 * below counts the work inside them instead.
 */
export function questionOf(command) {
	const asked = segments(command)
		.map((s) => heads(s)[0])
		.filter(Boolean)
		.map(bucketOf);
	if (asked.length === 0) return "nothing a head names";
	return asked.find((b) => b !== "shell-glue") || "shell-glue";
}

/** Fill a tally from the transcript lines of one session file. */
export function countLines(lines, t = tally()) {
	t.files++;
	for (const line of lines) {
		for (const call of callsInLine(line)) {
			bump(t.outer, call.tool);
			if (call.tool === "bash" && typeof call.input.command === "string") {
				bump(t.callBuckets, questionOf(call.input.command));
				const segs = segments(call.input.command);
				for (const seg of segs) {
					const h = heads(seg)[0];
					if (!h) continue;
					bump(t.heads, h);
					bump(t.buckets, bucketOf(h));
					if (SEARCH_TOOLS.has(h)) bump(t.shapes, shapeOf(needleOf(seg)));
				}
				const un = segs.map((s) => heads(s)[0]).filter((h) => h && bucketOf(h) === "unrouted");
				if (un.length && t.unrouted.length < 20) t.unrouted.push(`${un.join(",")} :: ${call.input.command.replace(/\s+/g, " ").slice(0, 100)}`);
			}
			if (call.tool === "codemode" && typeof call.input.code === "string") {
				for (const m of call.input.code.matchAll(/tools\.([a-zA-Z_][a-zA-Z0-9_]*)\s*\(/g)) bump(t.inner, m[1]);
			}
		}
	}
	return t;
}

/** Fill a tally over the transcripts pi stores, newest `perProject` sessions per project directory. */
export function countSessions({ filter = "", perProject = 40, sinceDays = 0, root = SESSIONS } = {}) {
	const t = tally();
	let dirs;
	try {
		dirs = readdirSync(root).sort();
	} catch {
		return t;
	}
	for (const slug of dirs) {
		if (filter && !slug.includes(filter)) continue;
		const dir = join(root, slug);
		let names = [];
		try {
			names = readdirSync(dir).filter((n) => n.endsWith(".jsonl"));
		} catch {
			continue;
		}
		names.sort();
		if (sinceDays) {
			const cutoff = Date.now() - sinceDays * 86400000;
			names = names.filter((n) => statSync(join(dir, n)).mtimeMs >= cutoff);
		}
		if (perProject > 0) names = names.slice(-perProject);
		for (const name of names) {
			let raw;
			try {
				raw = readFileSync(join(dir, name), "utf8");
			} catch {
				continue;
			}
			countLines(raw.split("\n"), t);
		}
	}
	return t;
}

const printMap = (title, m, n = 40) => {
	say(`\n${title}`);
	for (const [k, v] of [...m.entries()].sort((a, b) => b[1] - a[1]).slice(0, n)) say(`${String(v).padStart(6)}  ${k}`);
};

/** The report a person reads. Kept separate from the counting so a test can count without printing. */
export function report(t, argv = []) {
	const filter = argv.find((a) => !a.startsWith("--")) || "";
	const days = argv.find((a) => a.startsWith("--since-days"));
	say(`session files read: ${t.files}${filter ? `  (filter: ${filter})` : ""}${days ? `  (window: ${days.slice(13)} days)` : ""}`);
	printMap("outer tool calls", t.outer);
	printMap("inside codemode scripts", t.inner);
	printMap("bash calls, one row per call, by the first thing in them that is not shell glue", t.callBuckets);
	printMap("what bash answered, by the question each segment answers (a row of the routing table)", t.buckets);
	printMap("what a search command searched for", t.shapes);
	const outerTotal = [...t.outer.values()].reduce((a, b) => a + b, 0);
	const direct = t.outer.get("bash") || 0;
	const indirect = t.inner.get("bash") || 0;
	const share = outerTotal ? Math.round(((direct + indirect) / outerTotal) * 100) : 0;
	say(`\nbash in short: ${direct} direct + ${indirect} from inside codemode = ${direct + indirect} of ${outerTotal} outer calls (${share}%)`);
	if (t.unrouted.length) {
		say("\ncalls no routing row covers (each one either gains a row or keeps the shell, on purpose):");
		for (const u of t.unrouted) say(`  ${u}`);
	}
	return t;
}

/* c8 ignore start - the CLI entry a person runs; the counting above is what the tests exercise. */
if (process.argv[1] && process.argv[1].endsWith("bash-census.mjs")) {
	const argv = process.argv.slice(2);
	const limitArg = argv.find((a) => a.startsWith("--limit="));
	const daysArg = argv.find((a) => a.startsWith("--since-days="));
	report(
		countSessions({
			filter: argv.find((a) => !a.startsWith("--")) || "",
			perProject: limitArg === undefined ? 40 : Number(limitArg.slice(8)),
			sinceDays: daysArg ? Number(daysArg.slice(13)) : 0,
		}),
		argv,
	);
}
/* c8 ignore stop */
