// route-guard-core.js - the routing table's machine-readable half, in one place.
//
// The same map answers two questions that used to be answered twice. tools/measure/bash-census.mjs counts the
// shell calls a session already made by these rows; the extension beside this file uses them at the moment of
// the call, which is the only moment a habit can still be moved. Keeping one copy is not tidiness: a rule that
// counts and a rule that interrupts are allowed to disagree exactly as often as a report is allowed to lie.
//
// The names of the rows are the rows of the table this repository installs into <agent-dir>/AGENTS.md, and
// tools/measure/bash-census.test.mjs refuses a row name that table does not carry.
//
// Pure module: no file system, no process, no clock - every number it reads comes in as an argument, so the
// guard's decision is a value a test can hold (tools/agent-rules/AGENTS.md, "the core files hold no file-system
// calls").

/**
 * Which question a command answers, by the first word of each of its segments.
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

/**
 * The one question a bash call answers: the first thing in it that is not glue the shell had to do on the way.
 */
export function questionOf(command) {
	const asked = segments(command)
		.map((s) => heads(s)[0])
		.filter(Boolean)
		.map(bucketOf);
	if (asked.length === 0) return "nothing a head names";
	return asked.find((b) => b !== "shell-glue") || "shell-glue";
}

/**
 * The rows a tool answers, and the name a session of this machine is given for them. These are the rows the
 * guard may speak about; every other row is the shell's own and the guard has nothing to say there.
 *
 * The names are held to the same test as the row names below: `node tools/measure/guidance-tool-names.mjs`
 * answers 0 for a name no session can be given, and route-guard.wiring.test.mjs holds this set against it.
 */
export const ROUTE = new Map([
	["read-a-file", { tool: "read", alt: "read_symbol / read_enclosing for the body of a named symbol" }],
	["search-symbol-or-literal", { tool: "symbol_search", alt: "ast_grep_search for a code shape" }],
	["list-what-is-there", { tool: "project_report", alt: "module_report for one file" }],
]);

// "the-index-tool" is a row of the table and deliberately not a row of this map: the answer to that row is
// ripwire, which is a program the shell runs. A guard that lectured a caller for typing `ripwire --grep=foo` -
// the thing the table tells it to do - would be punishing the right answer, and a substituted call reads back
// through this same map as a fresh ripwire call, so the loop would close on itself.

/** The policies the guard can run under. `escalate` is the default, and it is a sequence rather than a stance:
 * refuse the row once, so the model makes the call itself and the transcript carries the choice; if the same
 * row comes back, answer the same question better in place, because by then the lesson is read and what is left
 * to give is the answer; after that, say nothing further. `block`, `note` and `off` stay, because the reading
 * the repository wants to prove may be either of the two weaker stances, and a knob that cannot be turned back
 * is not a measurement. */
export const MODES = ["off", "note", "block", "escalate"];

/** Quote one word for the substituted command the way a person would type it in single quotes. */
const quote = (word) => `'${String(word).replace(/'/g, `'"'"'`)}'`;

/**
 * The one row the guard is willing to answer in place, and the shape of needle it will answer for.
 *
 * A search for a name is the call whose answer the shell gives short: `rg -n resolveCachePath .` returns three
 * lines and says nothing about where they sit, and the measured index answer of the same question -
 * `ripwire . --grep=resolveCachePath`, 1 935 B against the 395 B of the shell, 0.76 s against 12.75 s - carries
 * `tier="string"` over two files, which is the fact that tells the caller there is no code here by that name at
 * all and saves the read it would otherwise do next. A phrase is different: the table itself says a literal
 * string in a source file is the ordinary grep's job, and an answer of five times the bytes to say what three
 * lines already said is a worse answer, not a better one. So the shape decides, and `shapeOf` is the same
 * classifier the census reports by.
 *
 * The fallback is the caller's own command, whole. A substitution that could not be made is allowed to fail back
 * into exactly what was asked, never into a reconstruction of it.
 */
const SUBSTITUTABLE_SHAPES = new Set(["one identifier", "identifier with call parens", "pattern of code words"]);

export function substituteFor(command, route) {
	if (!solo(command).solo) return null;
	const ws = words(command);
	const i = ws.findIndex((w) => SEARCH_TOOLS.has(w.replace(/^.*\//, "").toLowerCase()));
	if (i === -1) return null;
	const needle = needleOf(command);
	if (!SUBSTITUTABLE_SHAPES.has(shapeOf(needle))) return null;
	// Everything after the needle that is not a flag is a place to look; the default is the surrounding directory.
	const paths = ws.slice(i + 1).filter((w) => !w.startsWith("-") && w !== needle);
	const where = paths.length ? paths.map(quote).join(" ") : ".";
	const asked = `ripwire ${where} --grep=${quote(needle)}`;
	return { command: `${asked} || ${String(command).trim()}`, asked, tool: route.tool };
}

/**
 * Does this command change something on disk? The routing table's rows are all about *reading* - read a file,
 * search a name, list what is there - and a command that writes is the shell's own business whatever its first
 * word looks like. Without this test `sed -n` and `sed -i` would land in one row, and the guard would refuse the
 * one command of the pair that the agent was right to run: `sed -i 's/old/new/' file` is an edit, not a read,
 * and telling someone to reach for `read` instead of it is a wrong answer delivered with confidence.
 *
 * The per-head rules are narrow on purpose. `-i` means "ignore case" to `rg` and "in place" to `sed`, and only
 * the second one writes.
 */
export function writesToDisk(command) {
	for (const seg of segments(command)) {
		const ws = words(seg);
		const head = heads(seg)[0] || "";
		if (head === "sed" || head === "perl") {
			if (ws.some((w) => w === "-i" || w === "--in-place" || (/^-i\S/.test(w) && !w.startsWith("-include")))) return true;
		}
		if (head === "awk" && ws.includes("inplace")) return true;
		if (head === "find" && ws.some((w) => ["-delete", "-exec", "-execdir", "-ok", "-okdir"].includes(w))) return true;
		if (["tee", "truncate", "dd", "patch", "xargs"].includes(head)) return true;
	}
	return false;
}

/**
 * Would blocking this call be safe? Only a call that is exactly one thing: one segment, no redirection, no
 * command substitution, no trailing background. A pipeline is two questions and the first one is not the
 * purpose - `rg x | wc -l` counts, and the table says the shell keeps counting.
 */
export function solo(command) {
	const text = String(command || "");
	if (segments(text).length !== 1) return { solo: false, why: "more than one question in it" };
	if (/[<>]|\$\(|`/.test(text)) return { solo: false, why: "it moves bytes or builds a string from the shell" };
	return { solo: true, why: "" };
}

/**
 * The guard's decision for one bash call. `counts` is the session's tally of what this row has already been
 * answered with; in `escalate` the first of them is a refusal, the second a substitution, the third and after a
 * line of note. The ceiling on refusal - one per row per session, no matter the mode - is the whole reason a
 * wrong guess cannot deadlock a run: a caller that came back to the shell after being pointed at a tool has
 * read the pointer, and from there the guard is only allowed to be useful.
 */
export function decide(command, { mode = "escalate", counts = new Map(), ceiling = 1 } = {}) {
	const asked = String(command || "");
	const bucket = questionOf(asked);
	const route = ROUTE.get(bucket);
	if (!route) return { action: "run", bucket, tool: "", text: "" };
	// A command that writes is the shell's own, before any row of a reading table is applied to it.
	if (writesToDisk(asked)) return { action: "run", bucket: "the-shell-edits-it", tool: "", text: "" };
	if (!MODES.includes(mode)) return { action: "run", bucket, tool: route.tool, text: "", badMode: mode };
	if (mode === "off") return { action: "run", bucket, tool: route.tool, text: "" };
	const already = counts.get(bucket) || 0;
	const one = solo(asked);
	const refuseNow = one.solo && already < ceiling && mode !== "note";
	if (refuseNow && mode === "escalate") {
		counts.set(bucket, already + 1);
		return {
			action: "block",
			bucket,
			tool: route.tool,
			text:
				`the routing table of this machine puts "${bucket}" in another tool: ${route.tool} answers it (${route.alt}). ` +
				`Ask that instead. Send the same command again and it will be answered where it can be - by the index, in place - because a row is refused once per session and the shell keeps its half of the table.`,
		};
	}
	if (refuseNow) {
		counts.set(bucket, already + 1);
		return {
			action: "block",
			bucket,
			tool: route.tool,
			text:
				`the routing table of this machine puts "${bucket}" in another tool: ${route.tool} answers it (${route.alt}). ` +
				`Ask that instead. If the tool is wrong here, send the same command again - this row is refused once per session, and the shell keeps its half of the table.` +
				(one.why ? ` (${one.why})` : ""),
		};
	}
	const n = already + 1;
	counts.set(bucket, n);
	if (mode === "escalate") {
		if (bucket === "search-symbol-or-literal") {
			const moved = substituteFor(asked, route);
			if (moved) {
				return {
					action: "substitute",
					bucket,
					tool: route.tool,
					command: moved.command,
					asked: moved.asked,
					text:
						`[route] this row belongs to ${route.tool}, so the search was answered by the index instead (${moved.asked}) - ` +
						`the command behind it is the one you asked for. Ask ${route.tool} directly next time; the row is refused once per session and this is the second time.`,
					counted: n,
				};
			}
		}
		// Escalate has given what it has to give: one refusal where a refusal is safe, one note where it is not, and
		// after that a better answer in place where one exists. Anything else is noise, and measured noise is not
		// free: live on this machine the evening this file was installed (2026-11-11), the guard appended a sentence
		// to every later call at a row it had already spoken about, so a pipeline it could neither refuse nor
		// rewrite - and whose answer it had never improved - carried the same line on its fortieth call as on its
		// first, and each line was bytes the model read again for nothing.
		if (already >= ceiling) return { action: "run", bucket, tool: route.tool, text: "", counted: n };
	}
	return {
		action: "note",
		bucket,
		tool: route.tool,
		text: `[route] this call answers "${bucket}", which the machine's table puts in ${route.tool}${n > 1 ? ` (${n} such calls this session)` : ""}.`,
		counted: n,
	};
}

/**
 * The same module read two ways: named, by tools/measure/bash-census.mjs, which imports it from the source tree;
 * and as one object, by the extension beside it - the way every other `*-core.js` of this repository is read
 * (repo-index-core.js, artifact-hints-core.js), because the installed copy sits in its own directory and one
 * import there is the shape that survives being copied.
 */
export default { BUCKET, ROUTE, SEARCH_TOOLS, MODES, bucketOf, segments, words, needleOf, shapeOf, heads, questionOf, solo, writesToDisk, substituteFor, decide };
