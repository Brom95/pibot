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

/**
 * The questions one call asks, as the shell separates them.
 *
 * Two things the naive split got wrong, both measured on this machine rather than argued about.
 *
 * A here-document's body is data, not a sequence of commands: `python3 - <<PY` followed by forty lines of Python
 * is one question asked of one program, while splitting on newlines made forty segments whose first words -
 * `import`, `const`, `assert` - are the heads of nothing, and they were counted as calls no row of the table
 * covers. Measured 2026-11-12: in a window of 15 bash calls, 105 `unrouted` segments appeared, and almost all of
 * them were the bodies of here-documents written by the very session doing the counting. The instrument was
 * measuring its own handwriting. So the body is dropped first, from the line after a `<<WORD` marker up to the
 * line that is that marker again; whatever the caller wrote after the marker on its own line stays part of the
 * question, because that is where the caller wrote it.
 *
 * A pipe inside quotes is not a pipe. `rg -n "a|b" .` is one search with an alternation in it; the split cut it in
 * half, the second half began with the word `b" .`, and the call fell out of the table's rows altogether. Measured
 * on the same morning: every search of the shape `rg "this|that"` - the shape a session writes when it looks for
 * two spellings of one thing - was invisible both to the count and to the guard, because after the cut its head
 * was no longer a command anyone recognises.
 *
 * A comment line is dropped before all of it, for the same reason: `# pibot-ignore: read - the file is a binary`
 * above a `cat` is one question with a sentence over it, not two questions, and a machine that counted the comment
 * as a segment would both misread the call and call the caller's explanation unrouted. A `#` that begins a line
 * inside a quoted string is dropped too, and that is a misreading of one thing only - which row the call belongs
 * to - since nothing here rewrites a command the caller wrote; the bytes a substituted search runs on come from
 * the caller's own text, not from this reading of it.
 *
 * So the split walks the text and cuts only where an operator sits outside every quote, with the double-quoted
 * backslash honoured and the two-character operators tried before their one-character prefixes, since `||` and
 * `&&` mean something else than two of the same character. An unbalanced quote makes the rest of the text part of
 * one question, which is the safe direction: over-merging costs the guard a chance to speak, over-splitting makes
 * it speak about a call that was never written.
 */
const SHELL_OPERATORS = ["||", "&&", "\n", ";", "|"];

/** The text a question is asked in: a here-document's body is data, so it is removed before anything reads the
 * command. `segments` cuts what is left into questions; `ignoreNote` reads a sentence out of it. Both have to look
 * at the same text, or a session that writes about the guard - a commit message, a test, this very rule - declares
 * passes it never made, which is what one reading of this machine found on 2026-11-12 morning. */
export function commandText(command) {
	return String(command || "")
		.split("\n")
		.reduce((state, line) => {
			if (state.delimiter !== null) {
				if (line.trim() === state.delimiter) state.delimiter = null;
				return state;
			}
			const opener = line.match(/<<-?\s*['"]?([A-Za-z_][A-Za-z0-9_-]*)['"]?/);
			if (opener) {
				state.delimiter = opener[1];
				state.lines.push(line.slice(0, opener.index));
				return state;
			}
			state.lines.push(line);
			return state;
		}, { lines: [], delimiter: null })
		.lines.join("\n");
}

export function segments(command) {
	const withoutBodies = commandText(command)
		.split("\n")
		.filter((line) => !/^\s*#/.test(line)) // a comment line is not a question - see the paragraph above
		.join("\n");

	const out = [];
	let current = "";
	let quote = null;
	for (let i = 0; i < withoutBodies.length; i++) {
		const ch = withoutBodies[i];
		if (quote !== null) {
			current += ch;
			if (quote === '"' && ch === "\\") {
				current += withoutBodies[i + 1] ?? "";
				i += 1;
				continue;
			}
			if (ch === quote) quote = null;
			continue;
		}
		if (ch === "'" || ch === '"') {
			quote = ch;
			current += ch;
			continue;
		}
		const operator = SHELL_OPERATORS.find((candidate) => withoutBodies.startsWith(candidate, i));
		if (operator !== undefined) {
			out.push(current);
			current = "";
			i += operator.length - 1;
			continue;
		}
		current += ch;
	}
	out.push(current);
	return out.map((s) => s.trim()).filter(Boolean);
}

/** Rough shell words: quotes are honoured, escapes are not, which is enough to read a habit off a call. */
export function words(segment) {
	const out = [];
	const re = /"([^"]*)"|'([^']*)'|(\S+)/g;
	for (;;) {
		const m = re.exec(segment);
		if (m === null) break;
		out.push(m[1] ?? m[2] ?? m[3]);
	}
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
 * The row a `git` call belongs to is decided by its verb, not by its head.
 *
 * The head `git` answers two different questions and the table gives them to two different owners. `git add`,
 * `git commit`, `git push`, `git branch`, `git rebase` write history, and the reader's own row `version-history`
 * gives writing to the shell on purpose; `git status`, `git diff`, `git log`, `git show` ask what the history is,
 * and an asking verb has an owner of its own: `git_history`, whose answer arrives bounded and with a cursor.
 * The size is the whole argument for the owner (design §5 of universal-triggers-and-rows-with-owners): a shell
 * `git log` brings as many lines as the repository holds, and the reader's window pays for all of them. A tool
 * without a bound would be a rename, not an owner, so the bound and the cursor are the row, not garnish.
 *
 * The verb is the first word after `git` that is neither a flag nor the value of a flag that takes one. `git -C
 * /other/repo log` asks the same question as `git log`; `git -c core.pager=cat diff` asks it with the pager off.
 * A head that is not `git`, or a git verb no one has claimed, keeps the head's own row, which is what the old
 * map said and still says.
 */
export const GIT_READ_ROW = "history-questions";
export const GIT_READ_VERBS = new Set(["status", "diff", "log", "show"]);
/** The global flags git reads before its verb, and take the next word as their value. */
const GIT_VALUE_FLAGS = new Set(["-c", "-C", "--git-dir", "--work-tree", "--namespace", "--exec-path", "--super-prefix", "--output"]);

/** The verb a `git` call was given, or "" when the call never got past its flags. */
export function gitVerb(wordList) {
	const ws = Array.isArray(wordList) ? wordList : words(wordList);
	for (let i = 1; i < ws.length; i++) {
		const w = ws[i];
		if (GIT_VALUE_FLAGS.has(w)) { i++; continue; }
		if (w.startsWith("-")) continue;
		return w.toLowerCase();
	}
	return "";
}

/**
 * The row one segment of a command answers: the head's row, unless the head is `git` and the verb is a reading
 * one. The guard, the hint and the tally all ask this one function, which is the whole reason the map lives in a
 * core file at all: a rule that counts and a rule that interrupts may disagree exactly as often as a report is
 * allowed to lie.
 */
export function rowOfSegment(segment) {
	const head = heads(segment)[0] || "";
	if (head === "git") {
		const verb = gitVerb(words(segment));
		if (GIT_READ_VERBS.has(verb)) return GIT_READ_ROW;
		// A git verb the tool has no answer for stays where it was. Routing blame, shortlog or reflog to a row
		// whose owner cannot answer them would be a pointer into a wall, and a refusal that ends in "the tool
		// cannot do it" costs a turn and teaches the caller that the table lies.
		return bucketOf(head);
	}
	return bucketOf(head);
}

/**
 * The one question a bash call answers: the first thing in it that is not glue the shell had to do on the way.
 */
export function questionOf(command) {
	const asked = segments(command)
		.map(rowOfSegment)
		.filter(Boolean);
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
	[GIT_READ_ROW, { tool: "git_history", alt: "the writing verbs stay the shell's: add, commit, push, branch, rebase - and so is any history you are about to change" }],
	["read-a-file", { tool: "read", alt: "read_symbol / read_enclosing for the body of a named symbol" }],
	["search-symbol-or-literal", { tool: "symbol_search", alt: "ast_grep_search for a code shape" }],
	["list-what-is-there", { tool: "project_report", alt: "module_report for one file" }],
]);

// "the-index-tool" is a row of the table and deliberately not a row of this map: the answer to that row is
// ripwire, which is a program the shell runs. A guard that lectured a caller for typing `ripwire --grep=foo` -
// the thing the table tells it to do - would be punishing the right answer, and a substituted call reads back
// through this same map as a fresh ripwire call, so the loop would close on itself.

/**
 * How many refusals each row may buy in a session, and why it is not one number for the table.
 *
 * A refusal trades a turn of the model for an answer the guard believes is better, and the two sides of that
 * trade are measured per row, not per table:
 *
 * - `read-a-file`, 4. This is the largest single waste the thirty days showed: 998 of 4 163 direct bash calls
 *   printed a whole file, and the segments say those calls ran to 5 590 reads. `read` gives the same bytes when
 *   the whole file is wanted and fewer when a symbol is, and it is never the wrong road to a file. Refuse hardest.
 * - `search-symbol-or-literal`, 2. The index answer costs five times the shell's bytes for a name in this root -
 *   1 935 against 395 - and buys the tier, the enclosing file, and the read that would otherwise follow three
 *   lines that do not say where they sit. After two refusals the argument has been made, and the guard starts
 *   answering the row itself.
 * - `list-what-is-there`, 1. The tool's own answer is the dearest thing on this machine: `project_report` measured
 *   37 506 bytes back at 4,2 s warm, about 14 600 tokens, four times the whole skill listing, and it came with
 *   `confidence="low"` and `bodies="0"`. A row whose better answer can cost more than the caller's own is pointed
 *   at once and then left alone.
 *
 * A ceiling of zero asks the guard to refuse nothing at all. A row missing from this map is refused once.
 *
 * The stance this machine runs moved from `escalate` to `note` on 2026-11-13, and these numbers stayed, because the
 * reading that made the move named them as its instrument rather than as its subject: over the two days `escalate`
 * was live the guard touched four of 1 260 shell calls while 1 150 of those calls answered a question of the table,
 * and the session that landed the move reached refusal 8 of 12 on `read-a-file` without the shell's share moving.
 * A reading that wants both sides of it turns the old stance back with `PIBOT_ROUTE_GUARD=escalate`, and the block
 * paths of `decide` are what that reading will find waiting for it.
 */
export const CEILINGS = new Map([
	["read-a-file", 12],
	["search-symbol-or-literal", 6],
	// The history row's own number, and it is small on purpose. The row is new: nobody has measured a shell git
	// call thinning because of `git_history` yet, and the referee of this row is the tally (tasks 2.4 of
	// universal-triggers-and-rows-with-owners), not this file. Two refusals make the pointer, and after them the
	// caller works its own way with the number of its row printed in the next report - which is the sentence the
	// reader asked for from the beginning: a row that does not thin after its tool exists goes back to the shell
	// with a number in the justification, not with an argument.
	[GIT_READ_ROW, 2],
	["list-what-is-there", 2],
]);

/**
 * The number in force for one row: a number the machine set wins over the row's own; anything else is the row's.
 *
 * @param {string} bucket the row the call was sorted into
 * @param {number|null|undefined} given what the machine set - a finite number at or above zero, or null when unset
 *   for "each row decides" and anything unparseable falling back to the same
 * @returns {number}
 */
export function ceilingFor(bucket, given) {
	if (typeof given === "number" && Number.isFinite(given) && given >= 0) return given;
	return CEILINGS.get(bucket) ?? 1;
}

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

/**
 * The one question inside a search call, and the shape of what it looks for.
 *
 * Both the advice and the substitution ask this one question, so it is asked once: a second place that decides
 * what counts as a name would be free to disagree with the first, and the disagreement would arrive as a refusal
 * the table does not support. The front pieces of the command (`cd x && grep ...`) are kept, because where the
 * caller looked is a fact about the answer, not a second question.
 */
export function searchQuestion(command) {
	const segs = segments(command);
	const front = [];
	const rest = segs.slice();
	while (rest.length && bucketOf(heads(rest[0])[0]) === "shell-glue") front.push(rest.shift());
	const question = rest.join(" && ") || String(command || "").trim();
	const ws = words(question);
	const i = ws.findIndex((w) => SEARCH_TOOLS.has(w.replace(/^.*\//, "").toLowerCase()));
	if (i === -1) return null;
	const needle = needleOf(question);
	return { front, question, words: ws, at: i, needle, shape: shapeOf(needle) };
}

export function substituteFor(command, route) {
	if (!solo(command).solo) return null;
	// The one question of the call, and whatever the caller put in front of it to get somewhere. `cd` is not a
	// second question - see `solo` - and it is a fact about where the answer is to be found, so the substitution
	// has to keep it: an index search of the process's own directory when the caller asked inside another one is
	// a confident wrong answer, and the fallback behind it would be bound wrong besides (`a || cd x && rg` groups
	// as `(a || cd x) && rg`, which runs the caller's own search in a directory it never chose).
	const q = searchQuestion(command);
	if (!q) return null;
	const { front, question, words: ws, at: i, needle } = q;
	if (!SUBSTITUTABLE_SHAPES.has(q.shape)) return null;
	// Everything after the needle that is not a flag is a place to look; the default is the surrounding directory.
	const paths = ws.slice(i + 1).filter((w) => !w.startsWith("-") && w !== needle);
	const where = paths.length ? paths.map(quote).join(" ") : ".";
	const asked = `ripwire ${where} --grep=${quote(needle)}`;
	const body = `${asked} || ${question.trim()}`;
	const grouped = front.length ? `${front.join(" && ")} && ( ${body} )` : body;
	return { command: grouped, asked, tool: route.tool };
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
		// A call that redirects is a call that writes, and this is read off the raw segment because the word list
		// drops the very tokens that say it. Found on 2026-11-12 by the guard's own note: `cat >> notes.md` walked
		// past as a whole-file read, and the caller was advised to reach for `read` about a call whose whole purpose
		// was to add bytes to a file - a wrong answer delivered with confidence, which is the one thing this file
		// exists to avoid. `2>&1` is a duplicated descriptor, not a path, and `/dev/null` is where output goes to
		// disappear; a heredoc marker `<<` never matches, because only `>` marks an output redirect here.
		for (const redir of seg.matchAll(/(?:^|[\s;&|])\d*(?:>>|>|>\|)\s*(\S+)/g)) {
			const target = redir[1];
			if (!target || target.startsWith("&") || target === "/dev/null" || /^[{\d]/.test(target)) continue;
			return true;
		}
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
	// One question, not one segment. `cd /media/.../pibot && rg -n needle .` is the shape a caller writes when it
	// wants to be somewhere else while it searches, and counting it as two questions - which is what counting
	// segments did - hid the commonest calls of all from the guard: read live off this machine on 2026-11-12, a
	// night spent routing and measuring produced 15 bash calls after the guard was reloaded, of which exactly two
	// were refused, and the calls that walked past the refusal were the ones with a `cd` in front of them.
	// Glue is not a question. Neither is a redirect or a command substitution on its own - that is the next test.
	// The shape test comes first on purpose: a redirect or a command substitution can sit on a call whose segments
	// are all shell glue, and "it moves bytes" is the reason that matters more than "there is no question in it".
	if (/[<>]|\$\(|`/.test(text)) return { solo: false, why: "it moves bytes or builds a string from the shell" };
	const questions = segments(text).filter((seg) => bucketOf(heads(seg)[0]) !== "shell-glue");
	if (questions.length !== 1) return { solo: false, why: questions.length === 0 ? "nothing but shell glue in it" : "more than one question in it" };
	return { solo: true, why: "" };
}

/**
 * The line a caller writes when it is passing on the tool the table names: `# pibot-ignore: <tool> - <why>`.
 *
 * A refusal ends a conversation; this line continues it and leaves a record. Measured on this machine the morning
 * the guard went live: two calls in fifteen were refused, and the guard could say nothing about the other thirteen
 * at rows it had already spoken about - so the machine knew that bash was being used and did not know why. A
 * caller that must write the reason can be heard; a caller that silently re-sends the same command after one
 * refusal is only counted. And the reasons are the only honest source for the question the analysis exists to
 * answer - what is this user short of, which tool does the agent believe will not do the job, and how often.
 *
 * The line is read from the command text itself, because that is the one place a shell call carries the caller's
 * own words: `command` is the only field of the tool's input, and a field this repository invented would be a
 * second place where the same fact is written and can disagree with the first.
 */
const IGNORE_LINE = /(?:^|\s)#\s*pibot-ignore:\s*(\S[^\n]*)$/m;

/** @returns {{named: string, why: string} | null} the declared pass, or null when the command declares nothing. */
export function ignoreNote(command) {
	const found = commandText(command).match(IGNORE_LINE);
	if (!found) return null;
	const body = found[1].trim();
	if (!body) return null;
	// `tool - why`, `tool — why`, `tool: why`: whatever dash the caller's keyboard offers, the tool is the first
	// word and the reason is what follows it. A bare tool name with no reason still counts as a declaration, and
	// the analysis reads an empty reason as what it is - a tax paid without an answer.
	const split = body.split(/\s+(?:-|—|–|:)\s+/);
	const named = split[0].trim();
	// A name in angle brackets is a template somebody wrote about the rule, not a caller using it. The morning the
	// reading was first run, one such line was counted as a real pass: the sentence the refusal hands out, quoted
	// inside a commit message, declared a pass on a tool called `<tool>`.
	if (!named || named.startsWith("<")) return null;
	return { named, why: split.length > 1 ? split.slice(1).join(" - ").trim() : "" };
}

/**
 * The guard's decision for one bash call. `counts` is the session's tally of what this row has already been
 * answered with; in `escalate` the first of them is a refusal, the second a substitution, the third and after a
 * line of note. The ceiling on refusal - one per row per session, no matter the mode - is the whole reason a
 * wrong guess cannot deadlock a run: a caller that came back to the shell after being pointed at a tool has
 * read the pointer, and from there the guard is only allowed to be useful.
 *
 * A declared pass short-circuits all of it: the command runs as written, untouched, and the reason is logged.
 * That is the difference between a wall and a record, and it was the Master's own word on 2026-11-12 - bash must
 * stay, but a session that ignores a tool must say so at the moment it ignores it.
 */
/**
 * How many refusals this row is allowed, said in the words the refusal itself says.
 *
 * The ceiling is a machine setting, and the sentence a caller reads is the only place the caller learns it: a
 * refusal that promises "once per session" on a machine configured for four is a lie the caller acts on - it sends
 * the same command again expecting it through, and meets the same wall. So the number in the sentence is the
 * number in force, and which one of them this is.
 */
const refusalStanding = (ceiling, soFar) =>
	ceiling === 1
		? "a row is refused once per session"
		: `a row is refused ${ceiling} times per session and this is refusal ${soFar} of ${ceiling}`;

/**
 * What the caller is told will happen when it sends the command again, which differs by row and by stance.
 *
 * The first version of this sentence promised the same future to every row: that the guard would answer the call
 * itself "by the index, in place". That is true of one row under one stance - `search-symbol-or-literal` under
 * `escalate`, where the index search is substituted with the caller's own search kept behind it - and false of the
 * whole-file read, where the guard has nothing to put in the caller's place and the command simply runs once the
 * refusals are spent. A promise of an answer that will not come is the kind of sentence a caller organises its next
 * move around, and it was read live off this machine on 2026-11-11 when a refused `cat` was told the index would
 * answer it in place.
 */
const afterTheRefusals = (bucket, mode) =>
	mode === "escalate" && bucket === "search-symbol-or-literal"
		? "once the refusals are spent this row is answered in place, by the index, with the search you wrote kept behind it as the fallback"
		: "once the refusals are spent your own command runs as you wrote it, and the shell keeps its half of the table";

/**
 * The one decision, made once, over a command and what the session has already done at that row.
 *
 * @param {string} command the shell command as the caller wrote it
 * @param {{mode?: string, counts?: Map<string, number>, ceiling?: number|null}} [options] `mode` is the stance;
 *   `counts` is the session's tally of each row and is advanced by this call; `ceiling` is a number the machine
 *   set over every row, or null and undefined for "each row decides its own" - see `ceilingFor`.
 * @returns {{action: string, bucket: string, tool: string, text: string, command?: string, asked?: string,
 *   counted?: number, badMode?: string, ignored?: {named: string, why: string, rowTool: string}}}
 */
export function decide(command, { mode = "escalate", counts = new Map(), ceiling } = {}) {
	const asked = String(command || "");
	const bucket = questionOf(asked);
	const route = ROUTE.get(bucket);
	if (!route) return { action: "run", bucket, tool: "", text: "" };
	// A command that writes is the shell's own, before any row of a reading table is applied to it.
	if (writesToDisk(asked)) return { action: "run", bucket: "the-shell-edits-it", tool: "", text: "" };
	if (!MODES.includes(mode)) return { action: "run", bucket, tool: route.tool, text: "", badMode: mode };
	if (mode === "off") return { action: "run", bucket, tool: route.tool, text: "" };
	const cap = ceilingFor(bucket, ceiling);
	const already = counts.get(bucket) || 0;
	const declared = ignoreNote(asked);
	if (declared !== null) {
		// The caller said what it is passing on and why. The command is its own; the machine's part is to remember
		// the pass so the next analysis can ask whether the tool was really wrong here.
		const n = already + 1;
		counts.set(bucket, n);
		return {
			action: "record",
			bucket,
			tool: route.tool,
			text: "",
			ignored: { named: declared.named, why: declared.why, rowTool: route.tool },
			counted: n,
		};
	}
	const one = solo(asked);
	// A search for a phrase is the shell's own question, and the table says so in the same row that names the tool:
	// "a phrase in prose, a phrase in another language, a log line, a git diff" are listed under what the shell
	// keeps. Measured on this machine on 2026-11-12: of the searches the shell answered that day, the report names
	// 20 that looked for prose or a phrase, and the guard had been putting a sentence in front of each one telling
	// the caller to reach for a tool the row does not name for that question - bytes read again for nothing, and
	// refusals spent on a call the table gives to the shell. Shape decides, and `shapeOf` is the classifier the
	// census already reports by, so the advice and the count cannot drift apart. This spends none of the row's
	// ceiling: a day of prose must not eat the two refusals reserved for a call the tool really answers. The
	// observation stance `note` is exempt: its whole point is to say a sentence about every call at a row, and a
	// reading that silently drops prose from its notes is a reading that under-reads its own subject.
	if (bucket === "search-symbol-or-literal" && mode !== "note") {
		const q = searchQuestion(asked);
		if (q && !SUBSTITUTABLE_SHAPES.has(q.shape)) {
			return { action: "run", bucket, tool: route.tool, text: "", shape: q.shape };
		}
	}
	const refuseNow = one.solo && already < cap && mode !== "note";
	if (refuseNow && mode === "escalate") {
		counts.set(bucket, already + 1);
		return {
			action: "block",
			bucket,
			tool: route.tool,
			text:
				`the routing table of this machine puts "${bucket}" in another tool: ${route.tool} answers it (${route.alt}). ` +
				`Ask that instead, or write one line into this command - # pibot-ignore: ${route.tool} - <why that tool does not answer here> - ` +
				`and the call runs as you wrote it and the machine records that you passed. ${afterTheRefusals(bucket, mode)} - ${refusalStanding(cap, already + 1)}.`,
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
				`Ask that instead. If the tool is wrong here, write one line into this command - # pibot-ignore: ${route.tool} - <why that tool does not answer here> - ` +
				`and the call runs as you wrote it and the machine records that you passed; otherwise ${afterTheRefusals(bucket, mode)}. ` +
				refusalStanding(cap, already + 1) + "." +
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
						`the command behind it is the one you asked for. Ask ${route.tool} directly next time; ${refusalStanding(cap, cap)} is spent on this row and this is call ${n} at it.`,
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
		if (already >= cap) return { action: "run", bucket, tool: route.tool, text: "", counted: n };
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
 * The counts of an identical call at which the machine says a word, and the word it says. Read out of another
 * harness's source on 2026-11-13: three identical calls is a habit forming, five is a groove, eight is a wall.
 * Three numbers rather than one, because the first reminder that lands on a call going somewhere is read as noise
 * and the fourth is read too late.
 *
 * Nothing here can stop the call it speaks about: by the time the count is known the command has run, and what the
 * reminder can reach is its answer. That is the whole difference from the refusal this replaced - a refusal took the
 * call away and cost a round trip, and over two days it touched four of 1 260 shell calls.
 */
export const LOOP_AT = [3, 5, 8];

/**
 * How many identical calls this one is, in a row.
 *
 * The state is `{command, count}` and it is the session's, not the call's: a guard that counts from the transcript
 * counts compaction summaries quoting an old answer as fresh calls, which is how the row tally came to say four
 * where two calls had been made.
 *
 * @param {{command: string, count: number}} loop what the session sent last
 * @param {string} command the command as the caller wrote it; a here-document body is data and is taken out first
 * @returns {number} how many identical calls in a row this one is - 1 when it is the first of its own
 */
export function repeatOf(loop, command) {
	const said = commandText(String(command || "")).trim().replace(/\s+/g, " ");
	const before = String(loop.command || "").trim();
	loop.command = said;
	loop.count = said !== "" && said === before ? loop.count + 1 : 1;
	return loop.count;
}

/** The first line of an answer, shortened: what the reminder quotes is the earlier call's own words, not a
 * description of them, because a person recognises his own result and does not recognise a summary of it. */
export function answerExcerpt(answer, cap = 160) {
	const first = String(answer || "")
		.split("\n")
		.map((line) => line.trim())
		.find((line) => line !== "") || "";
	if (first.length <= cap) return first;
	return `${first.slice(0, cap).trimEnd()}...`;
}

/**
 * The line naming the repeat, or null when this count says nothing. Advisory in its own words: it says what the
 * earlier answer held and where the question belongs, and it asks for nothing - the call has already run.
 *
 * @param {number} count how many identical calls in a row the one being answered is
 * @param {{row?: string, tool?: string, excerpt?: string}} [held] the row of the machine's table this question
 *   answers and the tool it puts it in, when it answers one, and the first line of the answer before this one
 * @returns {string | null}
 */
export function loopLine(count, { row = "", tool = "", excerpt = "" } = {}) {
	if (!LOOP_AT.includes(count)) return null;
	const word = { 3: "third", 5: "fifth", 8: "eighth" }[count] || `${count}th`;
	const mine = row && tool ? ` This question is the table's row "${row}", which answers ${tool}.` : "";
	return (
		`[again] the ${word} identical call in a row (${count}). The answer before this one held: "${excerpt}". ` +
		`Nothing about it has changed and nothing is being stopped - if the answer was not what the question needed, ` +
		`the way to move is a different question, not the same one again.` +
		mine
	);
}

/**
 * The same module read two ways: named, by tools/measure/bash-census.mjs, which imports it from the source tree;
 * and as one object, by the extension beside it - the way every other `*-core.js` of this repository is read
 * (repo-index-core.js, artifact-hints-core.js), because the installed copy sits in its own directory and one
 * import there is the shape that survives being copied.
 */
export default { BUCKET, ROUTE, CEILINGS, ceilingFor, SEARCH_TOOLS, MODES, GIT_READ_ROW, GIT_READ_VERBS, gitVerb, rowOfSegment, bucketOf, segments, commandText, words, needleOf, shapeOf, heads, questionOf, solo, writesToDisk, searchQuestion, substituteFor, ignoreNote, decide, LOOP_AT, repeatOf, answerExcerpt, loopLine };
