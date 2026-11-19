// The table behind the openspec tools: which OpenSpec question becomes which CLI arguments, how a
// task row is read and ticked, and how the CLI's own answer becomes the wrapper's answer. Pure on
// purpose - no pi types, no file writes, no child processes - so node --test holds all of it.
// The extension (workbench.ts) is glue over this.
//
//   node --test tools/agent-extensions/
//
// Three rules the tests hold:
//   * a question answers with argv built only from commands the CLI itself declares, and the
//     wrapper never creates an OpenSpec root it was not asked to create;
//   * a task row is the only file shape this module can produce, and a tick without evidence is
//     unwriteable by construction;
//   * a failing CLI, a missing root and an unknown row are answers with words in them, never
//     exceptions, and never a write.

"use strict";

// Every CLI question the wrapper knows. args names the parameters the agent may pass; want lists
// the ones without which the question cannot be answered; check rejects a value the CLI would only
// misread, and its sentence is the fix, not a code.
//
// The options an action may put on the command line come from the installed CLI, not from memory.
// Measured 2026-11-14 against openspec 1.16.1 and `openspec show --help`: `show` takes
// `[item-name]` with `--json`, `--type <kind>`, `--requirements` (JSON only: exclude scenarios),
// `-r, --requirement <n>` (JSON only: one requirement by number) and `--store <id>`. It has no
// `--spec` option, which is what the `spec` action used to put there: that argv answered
// `too many arguments for 'show'. Expected 1 argument but got 2`, and the tool passed the failure
// through as its whole answer. `openspec spec show <id>` still answers but prints
// `Warning: The "openspec spec ..." commands are deprecated`, so the wrapper asks with the verb the
// CLI declares rather than the one it used to have.
const ACTIONS = {
	// Every action below whose CLI verb accepts --store <id> declares it (measured 2026-11-09 against
	// `openspec <verb> --help` for all of them: status, list, show, context, instructions, schemas, doctor,
	// validate, archive, new change all take the flag; store list, templates and init do not). buildArgv
	// appends it, so the argv builders below stay about the question.
	changes: { argv: () => ["list", "--json"], args: { store: "value" }, want: [] },
	rows: { argv: (p) => ["instructions", "apply", "--change", p.change, "--json"], args: { change: "value", store: "value", limit: "local" }, want: ["change"], check: checkRowLimit },
	status: { argv: (p) => (p.change ? ["status", "--change", p.change, "--json"] : ["status", "--all", "--json"]), args: { change: "value", store: "value" }, want: [] },
	// One item validates alone and strictly (measured 2026-11-09: "--all" walks every change and spec in
	// the tree, which is not what a caller asking about one change wants).
	validate: {
		// One item validates alone and strictly (measured 2026-11-09: "--all" walks every change and spec in
		// the tree, and a whole-tree verdict answers a question nobody asked). The strict check is now askable by
		// word: set `strict` and the CLI's own flag rides the command, set it false and the CLI's default verdict
		// comes back, leave it out and the shape above stands. Measured 2026-11-15 at call #657 of one session: the
		// caller hunting for the strict verdict was answered "action \"validate\" does not take strict".
		// The flag belongs to the CLI's validate command in both shapes - its own command table declares
		// `--strict  Enable strict validation mode` beside `--all` (read off the installed binary).
		argv: (p) =>
			["validate"]
				.concat(p.item ? [p.item, "--type", "change"] : ["--all"])
				.concat(p.strict === undefined ? (p.item ? ["--strict"] : []) : p.strict ? ["--strict"] : [])
				.concat(["--json"]),
		args: { item: "value", store: "value", strict: "flag" },
		want: [],
	},
	// The two doors to one CLI question, and the CLI's own narrowing options sit on both: `--requirements`
	// asks the same spec with its scenarios left out, and `--requirement <n>` asks for one requirement by
	// number. Measured on this repository's biggest spec, telegram-bridge: 153,615 characters whole, 49,743
	// with the scenarios left out, 3,107 for its largest single requirement. Both options are JSON-only as
	// `show --help` says, and measured 2026-11-14 the plain answer ignores them: `show telegram-bridge --type
	// spec --requirement 1` printed the whole spec, all 122 requirements of it. So the answer for one
	// requirement is the CLI's JSON of that requirement, and a number above the count arrives as a failure -
	// `{"status":[{"code":"show_error","message":"Requirement 999 not found"}]}` with exit 1 - which the glue
	// turns into the count the spec holds. `check` refuses a number the CLI would only misread.
	show: {
		argv: (p) => narrowShow(["show", p.item], p).concat(["--json"]),
		args: { item: "value", store: "value", requirements: "flag", requirement: "value" },
		want: ["item"],
		check: checkRequirement,
	},
	spec: {
		argv: (p) => narrowShow(["show", p.item, "--type", "spec"], p).concat(["--json"]),
		args: { item: "value", store: "value", requirements: "flag", requirement: "value" },
		want: ["item"],
		check: checkRequirement,
	},
	list: { argv: (p) => withFlags(["list", "--json"], p), args: { specs: "flag", changes: "flag", sort: "value", store: "value" }, want: [] },
	context: { argv: () => ["context", "--json"], args: { store: "value" }, want: [] },
	// Measured 2026-11-09: without --change the CLI answers exit 1, "Missing required option --change",
	// whenever a second change is active - the normal case in this repository.
	instructions: {
		argv: (p) => ["instructions", p.kind].concat(p.change ? ["--change", p.change] : []).concat(["--json"]),
		args: { kind: "value", change: "value", store: "value" },
		want: ["kind"],
	},
	schemas: { argv: () => ["schemas", "--json"], args: { store: "value" }, want: [] },
	doctor: { argv: () => ["doctor", "--json"], args: { store: "value" }, want: [] },
	// The two writes this wrapper will do, in the same table as the reads so that the argv still comes
	// from what the CLI declares and a name that is not a name dies here. The glue still asks for the
	// change name to be repeated before it runs `archive`.
	new: {
		argv: (p) => ["new", "change", p.name].concat(p.schema ? ["--schema", p.schema] : []).concat(p.description ? ["--description", p.description] : []).concat(["--json"]),
		args: { name: "value", schema: "value", description: "value", store: "value" },
		want: ["name"],
	},
	archive: {
		// --json is what makes the CLI non-interactive (openspec archive --help); a prompt in a child
		// nobody is watching is a hang until the timeout. --yes is the confirmation itself: measured
		// 2026-11-09, without it the CLI exits 1 with archive_confirmation_required for any change whose
		// specs update, so the call could never archive anything. The confirmation this wrapper answers
		// to is the change name repeated (openspec_change asks for confirm before it builds this argv),
		// so --yes carries the reader's named word, not a default of ours.
		argv: (p) => ["archive", p.change, "--json", "--yes"],
		args: { change: "value", store: "value" },
		want: ["change"],
	},
	// The linked set - root, store, schema, git state - in one call: status --change answers it
	// (measured 2026-11-09: bare status --json exits 1 with "Missing required option --change").
	linked: { argv: (p) => ["status", "--change", p.change, "--json"], args: { change: "value", store: "value", limit: "local" }, want: ["change"], check: checkRowLimit },
	// The three answers a project needs that were the last steps left in the shell (the change that retired
	// the generated skills measured them). None of them takes a store: `openspec store list --help`,
	// `openspec templates --help` and `openspec init --help` show no such flag.
	stores: { argv: () => ["store", "list", "--json"], args: {}, want: [] },
	templates: { argv: (p) => ["templates", "--json"].concat(p.schema ? ["--schema", p.schema] : []), args: { schema: "value" }, want: [] },
	// --tools none is not a preference: an initialization through the tool must not hand the project a set of
	// generated agent instruction files again (measured in a scratch project: init --tools pi writes 6 skills
	// and 6 prompts; deleting them and running update answers "No configured tools found").
	init: { argv: (p) => ["init", p.project, "--tools", "none"], args: { project: "value" }, want: ["project"] },
};

// How many questions one openspec_query call may carry. Size is bounded by the answer clip (every
// answer keeps its own maxAnswerChars, and the composed answer is clipped at the same bound again); this
// bound is the one that refuses a runaway list before a single CLI run. Sixteen, measured 2026-11-10:
// the table holds fourteen read actions, so one batch can ask every question the tool has and still
// repeat one. Named here so the test asserts the number instead of reciting it.
const MAX_BATCH_CALLS = 16;

// The verbs in ACTIONS that write. They live in the same table because the argv must come from what the
// CLI declares, but openspec_query's promise is that it never writes a project: the write verbs are
// answered by openspec_change and openspec_project, which ask for the caller's named word first.
// Measured 2026-11-10: before this table existed, openspec_query({action:"archive"}) built the real
// argv - "archive <name> --json --yes" - and ran it, so a query answered with an archive and no
// confirmation. The CLI's own answer proved the run: "archive_change_not_found (error)".
const WRITE_ACTIONS = ["new", "archive", "init"];

function isReadOnlyAction(action) {
	return Boolean(ACTIONS[action]) && WRITE_ACTIONS.indexOf(action) === -1;
}

// The heading one answer in a batch carries. The label says which question this answer belongs to, in
// the order the caller gave them.
function batchLabel(action, args) {
	const a = args || {};
	const named = ["change", "item", "kind", "path"].filter((k) => a[k] !== undefined && a[k] !== null && String(a[k]) !== "");
	return named.length ? action + " " + named.map((k) => k + "=" + a[k]).join(" ") : action;
}

// Compose a batch: one heading per answer, in the order given, blank line between answers.
function composeBatch(answers) {
	const n = answers.length;
	return answers.map((a, i) => "=== " + (i + 1) + " of " + n + ": " + a.label + " ===\n" + a.text).join("\n\n");
}

// The CLI's narrowing options on a `show` question. `--requirements` and `--requirement` are JSON-only
// options (`openspec show --help`, and measured 2026-11-14: the plain answer ignores both of them), so they
// ride only on the argv that asks for JSON - and the answer the caller gets for one requirement is the
// CLI's own JSON of it, with its scenarios inside.
function narrowShow(argv, p) {
	const out = argv.slice();
	if (p.requirements) out.push("--requirements");
	if (p.requirement !== undefined && p.requirement !== null && String(p.requirement) !== "") {
		out.push("--requirement", String(p.requirement));
	}
	return out;
}

// A requirement number is an ordinal into the list this call prints, so a value that is not one is
// answered before anything runs, with the shape of a good one in the sentence (the guide's rule: an
// error names the specific fix, not a code).
function checkRequirement(p) {
	if (p.requirement === undefined || p.requirement === null || String(p.requirement) === "") return null;
	const s = String(p.requirement);
	if (!/^[1-9][0-9]*$/.test(s)) {
		return "args.requirement is the number of one requirement in the list this call prints: a whole number above 0, as in \"requirement\": 12. Got " + JSON.stringify(s) + ".";
	}
	return null;
}

// The other name this action would accept for the value it calls `name`: only when the action declares
// one of the pair and not the other, so an action that reads neither gets neither refused in.
function synonymOf(spec, name) {
	const other = name === "item" ? "change" : name === "change" ? "item" : null;
	if (!other || !spec.args[name] || spec.args[other]) return null;
	return other;
}

// True when a name the caller used is the tolerated synonym of one the action declares.
function readAsSynonym(spec, name) {
	const canonical = name === "item" ? "change" : name === "change" ? "item" : null;
	return Boolean(canonical && spec.args[canonical] && !spec.args[name]);
}

function withFlags(argv, p) {
	const out = argv.slice();
	if (p.specs) out.push("--specs");
	if (p.changes) out.push("--changes");
	if (p.sort) out.push("--sort", String(p.sort));
	return out;
}

// Build the argv for one question. A refusal comes back as an error and produces no argv at all.
function buildArgv(action, params) {
	const spec = ACTIONS[action];
	if (!spec) {
		const near = nearest(String(action), Object.keys(ACTIONS));
		return {
			error: "unknown action \"" + action + "\"; known actions: " + Object.keys(ACTIONS).join(", ") + (near.length ? " (nearest: " + near.join(", ") + ")" : ""),
		};
	}
	const p = Object.assign({}, params || {});
	// One value, asked by either name the CLI uses for it. `rows` and `linked` call a change `change`,
	// `validate` and `show` call the same string `item`, and the descriptions name one of them. Measured
	// 2026-11-14 in one session log: of 14 openspec_query calls, 4 were refused for an argument the action
	// does not read, 2 of them `validate` carrying `args.change` - the refusal named `item, store`, which
	// is the behaviour the spec asks for, and the call was still spent. So the synonym of a name the action
	// declares is accepted here, and the two names still cannot disagree: if both arrive with different
	// values, the answer says so and runs nothing.
	for (const name of Object.keys(spec.args)) {
		const syn = synonymOf(spec, name);
		if (!syn || p[syn] === undefined) continue;
		if (p[name] !== undefined && String(p[name]) !== String(p[syn])) {
			return { error: "action \"" + action + "\" was given both " + syn + "=" + JSON.stringify(String(p[syn])) + " and " + name + "=" + JSON.stringify(String(p[name])) + ", and they are not the same value - name one of them" };
		}
		if (p[name] === undefined) p[name] = p[syn];
	}
	// The reads sentence is what an agent learns the arguments from after a refusal, so it names the
	// tolerated synonym as well as the declared name.
	const tolerated = Object.keys(spec.args).map((name) => synonymOf(spec, name)).filter(Boolean);
	const reads = " - the arguments this action reads: " + Object.keys(spec.args).join(", ") + (tolerated.length ? " (or " + tolerated.join(", ") + " for the same value)" : "");
	const missing = spec.want.filter((k) => !p[k]);
	if (missing.length) return { error: "action \"" + action + "\" needs " + missing.join(", ") + reads };
	const extra = Object.keys(p).filter((k) => !spec.args[k] && !readAsSynonym(spec, k));
	if (extra.length) return { error: "action \"" + action + "\" does not take " + extra.join(", ") + reads };
	if (spec.check) {
		const said = spec.check(p);
		if (said) return { error: "action \"" + action + "\": " + said };
	}
	const argv = spec.argv(p);
	// The store rides last, where the CLI wants it: an agent that knows the store should not have to copy a
	// flag through twelve prose recipes.
	if (p.store && spec.args.store) return { argv: argv.concat(["--store", String(p.store)]) };
	return { argv: argv };
}

// Commands the wrapper knows never fill in a root (measured 2026-11-09: a bare "openspec list" in a
// directory without a root does create one, so the glue answers "no root" itself and never calls the
// CLI there). An action this wrapper does not know would be refused before it runs.
function fillsRoot(action) {
	// The tool's own init creates a root because that is the question being asked; the glue lets it through
	// where every other action would be refused before the CLI could fill one in on the side.
	if (action === "init") return false;
	return !ACTIONS[action];
}

// ---------- task rows ----------

const ROW = /^(\s*)- \[([ xX])\]\s+(.*)$/;

// Read a tasks.md into rows. A row carries its tick state, its address (the "2.1" prefix when the
// file numbers its rows, otherwise its title), its title, its Verify line and its note lines.
// A row's own note lines as prose: the Verify line is its criterion and comes back in the hand beside the
// note, so it is not pasted twice; a bullet marker and the indentation of the checklist are not part of the
// sentence. A row with nothing written beside it has no note, and nothing is invented for it.
function rowNote(row) {
	const r = row || {};
	const lines = Array.isArray(r.noteLines) ? r.noteLines : [];
	const kept = [];
	for (const line of lines) {
		const t = String(line).trim().replace(/^[-*+]\s*/, "").trim();
		if (t === "" || VERIFY_LABEL.test(t)) continue;
		kept.push(t);
	}
	return kept.join(" ");
}

function parseTasks(text) {
	const lines = String(text).split("\n");
	const rows = [];
	for (let i = 0; i < lines.length; i++) {
		const m = ROW.exec(lines[i]);
		if (!m) continue;
		const row = {
			line: i,
			indent: m[1],
			done: m[2].toLowerCase() === "x",
			title: m[3].trim(),
			id: (/^(\d+(?:\.\d+)?)[.)\s]/.exec(m[3].trim()) || [])[1] || m[3].trim(),
			body: [lines[i]],
			noteLines: [],
			verify: "",
		};
		let j = i + 1;
		let verifyIndent = -1;
		const inlineVerify = INLINE_VERIFY.exec(row.title);
		if (inlineVerify) {
			// The criterion begins on the row's own line: the title stops at the label, and the lines indented
			// below the row continue the sentence, deeper than the row's own indent, exactly as they do when the
			// label stands on a note line of its own.
			row.verify = row.title.slice(inlineVerify.index + inlineVerify[0].length).trim();
			row.title = row.title.slice(0, inlineVerify.index).trim();
			verifyIndent = indentOf(lines[i]);
		}
		while (j < lines.length) {
			const next = lines[j];
			if (ROW.test(next)) break;
			if (next.trim() === "") {
				// A blank line belongs to the row only when the next non-blank line is indented too.
				let k = j + 1;
				while (k < lines.length && lines[k].trim() === "") k++;
				if (k >= lines.length || !/^\s/.test(lines[k])) break;
				row.noteLines.push(next);
				row.body.push(next);
				j++;
				continue;
			}
			if (!/^\s/.test(next)) break;
			row.noteLines.push(next);
			row.body.push(next);
			if (verifyIndent < 0 && !VERIFY_LABEL.test(next) && INLINE_VERIFY.test(next)) {
				// The row's own sentence runs past the row line, and the label lands part-way down it - the
				// shape this repository writes when a row title wraps: "... with the context of the rows still
				// open\n  attached to them. Verify: the criterion,\n  still wrapping". The words before the label
				// belong to the title, the words after it are the criterion, and lines at the same indent
				// continue that sentence, because this repository does not indent a wrapped tail deeper.
				const at = INLINE_VERIFY.exec(next);
				row.title = (row.title + " " + next.slice(0, at.index)).trim();
				row.verify = next.slice(at.index + at[0].length).trim();
				verifyIndent = indentOf(next) - 1;
			} else if (VERIFY_LABEL.test(next)) {
				// The old strip pattern ate the spaces after the colon; the shared label pattern stops at the colon,
				// so the text is trimmed after the strip rather than by the pattern - the criterion must not gain a
				// leading space on its way to the answer, where it is quoted after a label.
				row.verify = next.trim().replace(VERIFY_LABEL, "").trim();
				verifyIndent = indentOf(next);
			} else if (verifyIndent >= 0 && verifyTail(next, verifyIndent)) {
				row.verify += " " + next.trim();
			} else {
				verifyIndent = -1;
			}
			j++;
		}
		rows.push(row);
		i = j - 1;
	}
	return rows;
}

// The open and closed counts the same grep -c over the file would give.
function countRows(text) {
	const rows = parseTasks(text);
	const open = rows.filter((r) => !r.done).length;
	return { open: open, done: rows.length - open, total: rows.length };
}

// Address one row by its number, its exact title, or a substring of a title.
function findRow(rows, ref) {
	const want = String(ref == null ? "" : ref).trim();
	if (!want) return { error: "a row address is required: its number (2.1), its title, or a substring of a title" };
	const byId = rows.filter((r) => r.id === want);
	if (byId.length === 1) return { row: byId[0] };
	const byTitle = rows.filter((r) => r.title === want);
	if (byTitle.length === 1) return { row: byTitle[0] };
	const byPart = rows.filter((r) => r.title.toLowerCase().includes(want.toLowerCase()));
	if (byPart.length === 1) return { row: byPart[0] };
	if (byPart.length > 1 || byId.length > 1) {
		const many = (byId.length > 1 ? byId : byPart).map((r) => r.id + " (" + r.title + ")");
		return { error: "row \"" + want + "\" is ambiguous: " + many.join("; ") };
	}
	return { error: "no row \"" + want + "\"", nearest: nearest(want, rows.map((r) => (r.title.indexOf(r.id + " ") === 0 ? r.title : r.id + " " + r.title))).slice(0, 5) };
}

// The repository's own note shape, read from its archived tasks.md files: the measured line follows
// the ticked row as an indented line, its label naming what was measured and when.
const NOTE_LABEL = "Measured";

// A Verify sentence that wraps is written on the label line and on lines indented deeper below it. The tail
// belongs to the criterion: an agent handed only the label line closes the row on half a sentence, and goes to
// the shell for the rest. Measured in the session of 2026-11-13: 6 of 28 wasted calls were a read of a
// tasks.md that began exactly where such a quote had stopped.
const VERIFY_LABEL = /^\s*(?:[-*+]\s+)?(?:\*\*)?\s*verify\s*(?:\*\*)?\s*:/i;

// The same label where it sits inside a row's own line, which is the shape this repository writes: "the row's
// words. Verify: the criterion", the sentence then wrapping onto indented lines below. Measured 2026-11-16 on
// this repository's own tasks.md: a reader that recognised only the label standing on its own indented line
// answered "this row carries no Verify line" for all eight open rows of the change being worked, and the door
// went on to tell the agent that no measurement could close them.
const INLINE_VERIFY = /\s(?:\*\*)?verify\s*(?:\*\*)?\s*:/i;
const MEASURED_LABEL = /^\s*(?:[-*+]\s+)?\s*measured\b/i;

function indentOf(line) {
	return line.length - line.replace(/^\s+/, "").length;
}

// The lines that continue a Verify: indented deeper than the label line, and not a note of its own - a bullet
// or a "Measured" line at any indent is a new note, not the end of a sentence. A "Measured" note at the same
// indent as the label is the evidence of a closed row, and joining it would put last run's proof into the
// criterion the next run has to satisfy.
function verifyTail(line, verifyIndent) {
	return indentOf(line) > verifyIndent && !MEASURED_LABEL.test(line) && !/^\s*[-*+]\s/.test(line) && !VERIFY_LABEL.test(line);
}

// The note a row should carry: the same marker the row already uses; failing that, the marker
// the file uses; failing that, a plain indented line. Archived changes write "  - Verify: ...".
function noteFor(text, row) {
	const measure = row.noteLines.filter((l) => /^\s*(?:[-*+]\s+)?\s*measured\b/i.test(l))[0];
	if (measure) return { bullet: /^\s*[-*+]\s/.test(measure) };
	if (row.noteLines.some((l) => /^\s*[-*+]\s/.test(l))) return { bullet: true };
	const fileUsesBullets = String(text).split("\n").some((l) => /^\s+[-*+]\s+(Verify|Measured)\b/i.test(l));
	return { bullet: fileUsesBullets };
}

// Tick one row and write its evidence as the note the repository uses. Returns the new text plus the
// before/after lines, the note and the new counts; refuses without evidence, and refuses a row that
// is already closed. Writes nothing itself - the caller persists text (only ever a tasks.md).
/** A marker of the shape a template literal needs to write a dollar sign, left standing inside text meant for a
 *  file. Sighting: three closed rows of the archived change counters-name-what-they-count had their evidence
 *  repaired afterwards - two in commit ffde67f, one in commit 638ac26 - each carrying `${'$'}` where a measured
 *  path or number should have stood. The list is narrow on purpose: a rule over any dollar-brace would refuse
 *  shell substitutions, code samples and this guard's own documentation, so it grows only from a named sighting,
 *  the way VERBAL_NOUN_STOPS grows in tools/agent-measure/prose-shape.mjs.
 */
const SUBSTITUTION_MARKERS = [
	{ shape: "${'$'}", sighted: "2026-11-18, mended by hand in commits ffde67f and 638ac26" },
];

/** Where the first marker stands in the text, with its line and character, or null when the text carries none.
 *  Text inside backticks quotes the shape instead of leaking it - the archived session analysis writes the
 *  marker that way to describe it - so inline code and fenced blocks are blanked out before the scan, at their
 *  own length, so the reported offsets still count the text as the call sent it.
 */
function substitutionMarker(text) {
	const value = String(text || "");
	const blanked = value
		.replace(/```[\s\S]*?```/g, (span) => " ".repeat(span.length))
		.replace(/`[^`\n]*`/g, (span) => " ".repeat(span.length));
	for (const one of SUBSTITUTION_MARKERS) {
		const at = blanked.indexOf(one.shape);
		if (at === -1) continue;
		const before = value.slice(0, at).split("\n");
		return { shape: one.shape, at: at, line: before.length, character: before[before.length - 1].length + 1, sighted: one.sighted };
	}
	return null;
}

// What the guard says when it finds one: the shape, where it stands, what to send instead, and the fact that
// nothing was written - the answer a caller can act on without reading the file back.
function markerRefusal(what, where) {
	return (
		"a substitution marker stands in the " + what + " this call carries: " + where.shape + " at line " + where.line +
		", character " + where.character + " of the text. That shape is the escape a template literal needs around a" +
		" dollar sign, left inside a plain string: the text was assembled as code, and the escape reached the file in" +
		" place of the value. Send the value the marker was standing for - the number measured, the path read - or keep" +
		" the shape inside backticks when you mean to document it. Nothing was written. Sighted " + where.sighted + "."
	);
}

function renderClose(text, ref, evidence, opts) {
	const when = (opts && opts.now) || new Date().toISOString().slice(0, 10);
	const rows = parseTasks(text);
	const found = findRow(rows, ref);
	if (found.error) {
		return { error: found.error + (found.nearest && found.nearest.length ? "; nearest rows: " + found.nearest.join(" | ") : "") };
	}
	const row = found.row;
	if (row.done) return { error: "row \"" + row.id + "\" is already closed" + (row.noteLines.length ? ", with its note" : "") + ": a close needs an open row" };
	const ev = String(evidence == null ? "" : evidence).trim();
	const markedEvidence = substitutionMarker(ev);
	if (markedEvidence) {
		return { error: markerRefusal("evidence for", markedEvidence) + (row.verify ? "\nThe row's Verify line, which this call did bring: " + row.verify : "") };
	}
	if (!ev) {
		return {
			error:
				"refusing to tick \"" + row.id + "\" without evidence: a row closes when its Verify line is satisfied, and the tick alone is not evidence." +
				(row.verify ? "\nThe row's Verify line: " + row.verify : ""),
			verify: row.verify,
		};
	}
	const note = noteFor(text, row);
	const notePad = (row.indent || "") + "  ";
	const noteText = notePad + (note.bullet ? "- " : "") + NOTE_LABEL + " " + when + ": " + ev.replace(/\s+/g, " ");
	const lines = String(text).split("\n");
	const before = lines[row.line];
	lines[row.line] = before.replace(/- \[ \]/, "- [x]");
	const after = lines[row.line];
	const insertAt = row.line + row.body.length; // after the row's whole block, so Verify stays with its row
	lines.splice(insertAt, 0, noteText);
	const newText = lines.join("\n");
	return {
		text: newText,
		rowId: row.id,
		title: row.title,
		before: before,
		after: after,
		note: noteText,
		// The whole edit is these three lines; everything else in the file is untouched, and a test
		// asserts exactly that by comparing the two texts line by line.
		diff: "- " + before + "\n" + "+ " + after + "\n" + "+ " + noteText,
		changedLines: [row.line, insertAt],
		counts: countRows(newText),
	};
}

// ---------- reading a repository's own checklists (row 4.1 of the-machine-names-its-own-moves) ----------

/** The rows a check over a repository's own checklists should read.
 *
 *  The shape being checked - every row carries its criterion, unlabelled - belongs to the file, not to the state
 *  of the work. Measured again 2026-11-18 in a worktree of commit 53469a6^: on the day this repository's own
 *  change closed its last row, the live check printed 'OPEN ROWS READ 0 across 2 open change(s)' and failed,
 *  because it asked only for open rows and the only open change had none. So an open change with nothing left
 *  open is read whole, and finished work is never a missing checklist.
 */
function checkRows(all, where) {
	const open = all.filter((r) => !r.done);
	return where === "open" && open.length ? open : all;
}

/** The reading such a check answers, with its failure wording beside it.
 *
 *  `entries` is what the caller read from disk: one {name, path, text} per change directory, with text null when
 *  tasks.md was not there. The file reads stay with the caller, so this stays a pure function. An empty directory
 *  is not finished work, and it is named in the failure: a moved or misnamed directory would otherwise look just
 *  like a change that had nothing left to do (measured 2026-11-18, this change's row 4.1, where the old check
 *  skipped such a directory in silence and then failed with a sentence that named nothing).
 */
function checklistReading(where, entries) {
	const looked = [];
	const rows = [];
	for (const one of entries || []) {
		looked.push(String(one.path));
		if (one.text === null || one.text === undefined) continue;
		for (const row of checkRows(parseTasks(one.text), where)) rows.push({ change: one.name, row: row });
	}
	if (!rows.length) {
		return {
			rows: rows,
			looked: looked,
			error: "no row was read out of this checkout's own checklists, which looked in: " + looked.join(", ") +
				" - a directory with no tasks.md is not finished work, so check the name and whether the directory moved",
		};
	}
	return { rows: rows, looked: looked, error: null };
}

// ---------- adding a row to a checklist ----------

// The numbered groups a checklist holds, in the order they appear: `## 2. A row is created with its context`.
function parseGroups(text) {
	const groups = [];
	String(text).split("\n").forEach((line, i) => {
		const m = /^##\s+(\d+)\.\s*(.*)$/.exec(line);
		if (m) groups.push({ n: Number(m[1]), name: m[2].trim(), line: i });
	});
	return groups;
}

// Add a row to a checklist, and refuse one that arrives with no context attached. The omission this refuses is the
// one the reader named on 2026-11-16: a task created without the files it touches and without what the explore step
// learned, which every later session then pays to rediscover. The refusal quotes the criterion the call offered -
// the row is not in the file yet, so that line can only come from the call - and names the two arguments that carry
// context. Like renderClose, this writes nothing itself: the caller persists text, and the same call writes the
// record entry the returned context describes.
// The pieces of a row, in the order the call carries them: the checklist line, then the record beside it.
// The first piece of text, out of a list of [what, text] pairs, that carries the shape.
function firstMarker(pairs) {
	for (const pair of pairs) {
		const where = substitutionMarker(pair[1]);
		if (where) return { piece: pair[0], where: where };
	}
	return null;
}

// The pieces of a row, in the order the call carries them: the checklist line, then the record beside it.
function rowPieces(title, verify, files, notes) {
	return [["title", title], ["verify", verify]]
		.concat((files || []).map((one, i) => ["files[" + i + "]", one]))
		.concat((notes || []).map((one, i) => ["notes[" + i + "]", one]));
}

/** Which argument of a writing door carries the shape, read the way the doors themselves read it. The guard in the
 *  extension, the door's own refusal and the tests all ask this one table, so the three cannot name different
 *  arguments: `openspec_write` carries an artifact's content, or a row's title, Verify line, files and notes;
 *  `openspec_row_close` carries the evidence. A shell line is not read here at all - the extension's markerGuard
 *  says why.
 */
function markerInParams(toolName, params) {
	const name = String(toolName || "");
	const p = params || {};
	let hit = null;
	if (name === "openspec_write") {
		if (String(p.action || "") === "row") {
			hit = firstMarker(rowPieces(p.title, p.verify, p.files, p.notes));
		} else {
			const where = substitutionMarker(typeof p.content === "string" ? p.content : "");
			hit = where ? { piece: "content", where: where } : null;
		}
	} else if (name === "openspec_row_close") {
		const where = substitutionMarker(String(p.evidence == null ? "" : p.evidence));
		hit = where ? { piece: "evidence", where: where } : null;
	}
	if (!hit) return null;
	return { piece: hit.piece, where: hit.where, text: markerRefusal(hit.piece === "content" ? "artifact content" : hit.piece + " of " + name, hit.where) };
}

function firstRowMarker(title, verify, files, notes) {
	const hit = firstMarker(rowPieces(title, verify, files, notes));
	if (!hit) return null;
	return { error: markerRefusal(hit.piece + " of the row being added", hit.where), verify: verify };
}

function renderAddRow(text, spec, _opts) {
	const rows = parseTasks(text);
	const title = String((spec && spec.title) || "").trim().replace(/\s+/g, " ");
	const verify = String((spec && spec.verify) || "").trim().replace(/\s+/g, " ");
	if (!title) return { error: "a row needs its title: the number comes from the group and the criterion from the Verify line, and this call brings neither to write from" };
	if (!verify) return { error: "refusing to add \"" + title + "\": a row enters a checklist with the criterion that says when it is closed - its Verify line - and this call brings none" };
	const files = ((spec && spec.files) || []).map((f) => String(f).trim()).filter(Boolean);
	const notes = ((spec && spec.notes) || []).map((n) => String(n).trim()).filter(Boolean);
	// A row enters the checklist and the record beside it in one act, so every piece of text the call carries is
	// read before either file is touched.
	const markedRow = firstRowMarker(title, verify, files, notes);
	if (markedRow) return markedRow;
	if (!files.length && !notes.length) {
		return {
			error:
			"refusing to add \"" + title +
			"\": a task row is created with the context found while exploring it - carry the files the row touches in `files`, or what the next session needs to know in `notes`, or both." +
			"\nThe row's criterion, which this call did bring: " + verify,
			verify: verify,
			missing: ["files", "notes"],
		};
	}
	const groups = parseGroups(text);
	if (!groups.length) return { error: "this checklist holds no numbered group (`## N. Name`), so there is no group to add a row to and no number to give it" };
	const placed = placeRow(groups, spec, title);
	if (placed.error) return placed;
	const wanted = placed.wanted;
	const group = placed.group;
	const rowTitle = placed.title;
	const inGroup = rows.filter((r) => String(r.id).split(".")[0] === String(wanted));
	const lastTail = inGroup.reduce((best, r) => {
		const tail = Number(String(r.id).split(".")[1]);
		return Number.isFinite(tail) && tail > best ? tail : best;
	}, 0);
	const id = wanted + "." + (lastTail + 1);
	// The shape belongs to the file: the row's own indent and the indent its Verify continuation carries are read
	// from the rows already in this group, and a group with no rows yet borrows them from the file's first row. A
	// constant indent here is what would put every written row out of place in a repository that wraps differently.
	const sample = inGroup[inGroup.length - 1] || rows[0] || null;
	const indent = sample ? sample.indent : "";
	let verifyIndent = indent + "  ";
	if (sample) {
		const deeper = (sample.noteLines || []).map((l) => indentOf(l)).filter((i) => i > indent.length)[0];
		if (deeper) verifyIndent = " ".repeat(deeper);
	}
	const lines = String(text).split("\n");
	const body = [indent + "- [ ] " + id + " " + rowTitle, verifyIndent + "Verify: " + verify];
	let at = group.line + 1;
	if (inGroup.length) at = inGroup[inGroup.length - 1].line + inGroup[inGroup.length - 1].body.length + 1;
	else while (at < lines.length && lines[at].trim() === "") at++;
	// The new row goes at the end of the block of the group the call named: after its last row and that row's
	// deeper-indented continuation lines, and before the next heading. Two things the first version got wrong,
	// both sighted on 2026-11-18: the insert took the blank line away from the heading that follows a middle
	// group, gluing «## 3.» to a Verify line; and a group named in the middle of the file was written at the end
	// of it. The blank line the heading had is put back after the written block, and the lines around the insert
	// stay where the parser looks for them.
	const headingAt = lines.findIndex((line, i) => i >= at && /^#{1,6}\s/.test(line));
	const insertAt = headingAt >= 0 ? headingAt : at;
	const block = headingAt >= 0 ? body.concat("") : body;
	lines.splice(insertAt, 0, ...block);
	const newText = lines.join("\n");
	return { text: newText, rowId: id, title: rowTitle, verify: verify, context: { files: files, notes: notes }, addedLines: [insertAt, insertAt + block.length - 1], counts: countRows(newText), group: group.name };
}

/** Which group takes the row, and what is left of the title once a leading row number has been read out of it.
 *  A title that begins with a row number says which group it belongs to. Measured 2026-11-18 in this
 *  repository's own checklists, twice: a call that named no group put the row in the last one and glued both
 *  numbers into one line («3.2 1.2 ...»), and the checklist had to be rewritten whole by hand. The number a row
 *  is written with comes from the group heading it lands under, never from the title, so a number that names a
 *  different group than the call does is refused rather than guessed.
 */
function placeRow(groups, spec, title) {
	const numberInTitle = title.match(/^(\d+)\.(\d+)\s+/);
	const numberGroup = numberInTitle ? Number(numberInTitle[1]) : null;
	const rest = numberInTitle ? title.slice(numberInTitle[0].length) : title;
	let wanted = spec && spec.group != null ? Number(spec.group) : null;
	if (wanted == null) wanted = numberGroup != null && groups.some((g) => g.n === numberGroup) ? numberGroup : groups[groups.length - 1].n;
	const group = groups.find((g) => g.n === wanted);
	if (!group) return { error: "group " + wanted + " is not in this checklist; the groups it holds: " + groups.map((g) => g.n + ". " + g.name).join(" | ") };
	if (numberGroup != null && numberGroup !== wanted) {
		const belongs = groups.find((g) => g.n === numberGroup);
		return {
			error:
			"refusing to write \"" + title + "\": the call names group " + wanted + " (" + group.name + "),"
			+ " while the title carries the row number " + numberInTitle[1] + "." + numberInTitle[2] + ","
			+ " which belongs to group " + numberGroup + (belongs ? " (" + belongs.name + ")" : "") + "."
			+ "\nThe number a row is written with comes from the group heading it lands under, not from the title:"
			+ " name the group the title's number names, or drop the number from the title and let the group give it.",
		};
	}
	return { wanted: wanted, group: group, title: rest };
}

// One act for both halves of a new row: the checklist gains the row and the record beside it gains the context
// that row was created with. The record is written by renderWork, the only writer of that file, and the entry lands
// under the number the checklist actually gave the row rather than a number the caller guessed. A refusal in either
// half returns an error and no text at all, so the caller either writes both files or writes neither: a checklist row
// with no record entry is the failure this door exists to make impossible.
function composeRowWrites(tasksText, workText, spec, _opts) {
	const added = renderAddRow(tasksText, spec, _opts);
	if (added.error) return added;
	const work = renderWork(workText, { kind: "note", row: added.rowId, files: added.context.files, notes: added.context.notes }, parseTasks(added.text));
	if (work.error) return { error: "the row was refused at the record it belongs to, and no checklist line was written: " + work.error, rowId: added.rowId };
	return { tasksText: added.text, workText: work.text, rowId: added.rowId, title: added.title, verify: added.verify, context: added.context, counts: added.counts, group: added.group, goal: work.goal };
}

// ---------- writing an artifact whole (row 1.1 of artifacts-are-written-through-the-tool) ----------

// The four kinds the writing door writes, and the file each one names inside a change directory. The door itself
// lives in workbench.ts: this stays a pure function so the rules - the layout's path, the capability that must
// already exist, the counts that come back with the answer - hold without a disk and without a CLI call. A writing
// door that shelled out to the CLI would be a second implementation of the CLI's surface, which this project's own
// spec forbids.
const ARTIFACT_KINDS = ["proposal", "design", "tasks", "specs"];
const ARTIFACT_FILES = { proposal: "proposal.md", design: "design.md", tasks: "tasks.md" };

// `facts` is what the door read from disk before asking: the capabilities the project holds (the directory names
// under openspec/specs/) and the checklist text of this change, whose counts the answer carries. A refused call
// returns an error and no text, so the door writes nothing.
// The `specs` branch on its own: a delta names one capability, that capability already has a directory under
// openspec/specs/, and this call never creates one. Split out because the rule for the capability is a rule of its
// own, and a caller reading the writer should see the four kinds before the path rules.
function specsDeltaFile(args, facts) {
	const cap = String((args && args.capability) || "").trim();
	if (!cap) {
		return { error: "a specs delta names the capability it changes: the `capability` argument is missing. It is one"
			+ " directory name under openspec/specs/, and the delta goes to specs/<capability>/spec.md." };
	}
	if (/[/\\]/.test(cap) || cap === "." || cap === "..") {
		return { error: "the capability " + JSON.stringify(cap) + " is not one directory name: it holds no path separator"
			+ " and no dot-dot, because it becomes a path under openspec/specs/." };
	}
	const caps = (facts && facts.capabilities) || [];
	if (caps.indexOf(cap) === -1) {
		return {
			error: "the project holds no capability named " + JSON.stringify(cap) + ": a delta is written for a capability"
				+ " that already has a directory under openspec/specs/, and no directory is created by this call. The"
				+ " capabilities this project holds: " + (caps.length ? caps.join(", ") : "(none - the project has no spec yet)") +
				+ ". Ask the project door what a capability holds: openspec_query { action: \"spec\", args: { item: \"<capability>\" } }.",
		};
	}
	return { file: "specs/" + cap + "/spec.md" };
}

function renderArtifactWrite(args, facts) {
	const kind = String((args && args.kind) || "").trim();
	if (ARTIFACT_KINDS.indexOf(kind) === -1) {
		return {
			error: "the writing door knows no artifact kind " + (kind ? JSON.stringify(kind) : "(none was given)") +
				". It writes these kinds, each to the file the project's layout names: " + ARTIFACT_KINDS.join(", ") +
				" (`specs` is the delta under specs/<capability>/spec.md). The sections a kind keeps are answered by"
				+ " openspec_query { action: \"instructions\", args: { kind: \"proposal | specs | design | tasks | apply\" } }.",
		};
	}
	const content = args && args.content;
	const markedContent = substitutionMarker(typeof content === "string" ? content : "");
	if (markedContent) return { error: markerRefusal("artifact content", markedContent) };
	if (typeof content !== "string" || content.trim() === "") {
		return {
			error: "an artifact of kind " + kind + " is written whole from the content the call carries, and the `content`"
				+ " argument came empty. Ask the project door for the shape first: openspec_query { action: \"instructions\","
				+ " args: { kind: \"" + (kind === "specs" ? "specs" : kind) + "\" } }, then write the artifact with its sections.",
		};
	}
	let file = ARTIFACT_FILES[kind];
	if (kind === "specs") {
		const delta = specsDeltaFile(args, facts);
		if (delta.error) return delta;
		file = delta.file;
	}
	return { kind: kind, file: file, text: content, counts: countRows(String((facts && facts.tasksText) || "")) };
}

// ---------- the three doors name each other (row 1.2 of artifacts-are-written-through-the-tool) ----------

// One table of which question belongs to which door. The text every door carries is generated from it, so a
// question cannot be offered at two doors, and the sentence an agent reads is the sentence this module can check
// without loading pi. workbench.ts appends doorNote(door) to the registered description of each door.
const THREE_DOORS = ["openspec_query", "openspec_work", "openspec_write"];

// Adjacent entries sharing a door render as one clause, so the sentence stays readable.
const DOOR_QUESTIONS = [
	{ q: "what the project asks its CLI - changes and their counts, a change's open rows, status, instructions, a spec, doctor, and strict validation", door: "openspec_query" },
	{ q: "the guidance an artifact kind keeps - what to write and in which sections", door: "openspec_query" },
	{ q: "where the work stands - the next row to work with its context and its blockers, and the goal with the session that holds it", door: "openspec_work" },
	{ q: "writing an artifact whole, and a checklist row with the context it was created with", door: "openspec_write" },
	{ q: "closing a row with the evidence its Verify line asks for", door: "openspec_row_close" },
	{ q: "opening a change, and archiving one the reader has named", door: "openspec_change" },
];

// The call an agent makes instead, spelled out where the agent is reading.
const DOOR_CALLS = {
	openspec_query: "openspec_query { action: \"changes\" }",
	openspec_work: "openspec_work { action: \"next\", change: \"<change>\" }",
	openspec_write: "openspec_write { action: \"artifact\" | \"row\", change }",
	openspec_row_close: "openspec_row_close { change, row, evidence }",
	openspec_change: "openspec_change { action: \"new\" | \"archive\", change }",
};

function doorCall(door) { return DOOR_CALLS[door] || ""; }

// What this door never does, and where each of those questions is asked instead.
function doorNote(door) {
	const parts = [];
	let lastDoor = "";
	for (const x of DOOR_QUESTIONS) {
		if (x.door === door) continue;
		if (x.door === lastDoor) { parts[parts.length - 1] += "; " + x.q; lastDoor = x.door; continue; }
		lastDoor = x.door;
		parts.push(x.q + " - " + doorCall(x.door));
	}
	return "What this door never does: " + parts.join("; ") + ".";
}

// The check the requirement asks for: every one of the three doors names the other two, and no question is
// offered at two doors. An empty answer is what the test asserts.
function doorCrossProblems() {
	const problems = [];
	const seen = {};
	for (const x of DOOR_QUESTIONS) {
		if (seen[x.q]) problems.push("the question " + JSON.stringify(x.q) + " is offered at two doors: " + seen[x.q] + " and " + x.door);
		seen[x.q] = x.door;
	}
	for (const d of THREE_DOORS) {
		const note = doorNote(d);
		for (const other of THREE_DOORS) {
			if (other === d) continue;
			if (note.indexOf(other) < 0) problems.push(d + " carries no word about " + other);
		}
	}
	return problems;
}

// ---------- the wrapper's own version ----------

// Compare a dotted version with an upstream release tag (a leading v is allowed).
function compareVersions(installed, upstream) {
	const norm = (v) => String(v || "").replace(/^[vV]/, "").split(/[.+-]/).map((x) => (/^\d+$/.test(x) ? Number(x) : x));
	if (!upstream) return { installed: installed || null, upstream: null, behind: null, note: "upstream release channel unreachable; the version pair was not compared" };
	if (!installed) return { installed: null, upstream: upstream, behind: null, note: "no openspec binary found; nothing to compare" };
	const a = norm(installed), b = norm(upstream);
	for (let i = 0; i < Math.max(a.length, b.length); i++) {
		const x = a[i] === undefined ? 0 : a[i];
		const y = b[i] === undefined ? 0 : b[i];
		if (typeof x === "number" && typeof y === "number" && x !== y) return { installed: installed, upstream: upstream, behind: x < y };
		if (typeof x !== typeof y) continue;
		if (x !== y) return { installed: installed, upstream: upstream, behind: String(x) < String(y) };
	}
	return { installed: installed, upstream: upstream, behind: false };
}

// The state answer over facts already gathered. cachedAt and now are milliseconds, so a test crosses
// the cache bound on numbers instead of sleeping (project rule: no real time in tests).
function stateAnswer(facts) {
	const f = facts || {};
	const cmp = compareVersions(f.installed, f.upstream);
	const ageMs = f.cachedAt != null && f.now != null ? f.now - f.cachedAt : null;
	const fresh = ageMs != null && f.ttlMs != null ? ageMs <= f.ttlMs : null;
	const lines = [
		"installed: " + (f.installed || "not installed (no openspec in PATH and no ~/.local/bin/openspec)"),
		f.binaryDate ? "binary dated: " + f.binaryDate : null,
		"upstream release: " + (f.upstream || "unknown") + (f.upstreamDate ? " (" + f.upstreamDate + ")" : ""),
		"behind upstream: " + (cmp.behind === null ? "unknown - " + cmp.note : cmp.behind ? "yes" : "no"),
		"upstream data age: " + (ageMs == null ? "not cached in this call" : Math.round(ageMs / 1000) + " s" + (fresh === null ? "" : fresh ? ", fresh (within " + f.ttlMs / 1000 + " s)" : ", stale (older than " + f.ttlMs / 1000 + " s)")),
		"update path: openspec install " + (f.upstream ? String(f.upstream).replace(/^[vV]/, "") : "<version>") + " (the CLI's own updater; it replaces ~/.local/bin/openspec)",
	];
	return { text: lines.filter((l) => l !== null).join("\n"), behind: cmp.behind, fresh: fresh };
}

// ---------- a change's work record ----------

// One file per change, in the change's own directory: openspec/changes/<change>/work.json. It is the record
// of the work, not the checklist: tasks.md keeps the row, its Verify line, its tick and its Measured evidence,
// and this file keeps only what hangs around a row and what the change's goal is. No fact lives in both.
//
//   {
//     "goal":  {"state": "active" | "blocked" | "paused", "reason": "...", "at": "ISO date",
//               "holder": "the session that took the change"},
//     "tasks": {"<row number>": {"files": ["path", ...], "notes": ["...", ...],
//                                "block": {"reason": "...", "whose": "whose hands it is in"}}}
//   }
//
// JSON rather than notes inside the checklist, because the checklist is the file the CLI parses and the
// archive syncs, and a model left to rewrite a Markdown checklist rewrites the rows (the article's finding:
// a structured file is less likely to be inappropriately edited). A row's own text already carries two blocks
// - its Verify line and its Measured evidence - and a third of prose would make the checklist hard to read.
//
// A read never creates the file. An entry naming a row the checklist does not hold is reported as stale and
// left where it is: deleting the reader's writing is the worse mistake of the two.
const WORK_FILE = "work.json";
const GOAL_STATES = ["active", "blocked", "paused", "interrupted"];

// An absent file is a state, not a failure: a change written before this record existed has no record, and
// every question about it is answered from the checklist alone.
// The row an interruption leaves open: the first row of the checklist still unticked. The interruption names it, so
// the next run is not left guessing which row the agent stopped on, and so the reader's own message can put that
// row back in front of the work.
function firstOpenRowId(rows) {
	const open = (rows || []).filter((r) => !r.done);
	return open.length ? String(open[0].id) : "";
}

// One goal state as the record writes it. The same shape serves the state now held and the states cleared
// before it, because a cleared state is the same fact one step older: its state, its reason, the day the
// entry was written, the moment the state was set to the second, the hand that set it, and the session that
// holds it. A hand no one named stays empty, so the answer says the hand is not recorded rather than
// guessing that the agent set it.
function goalEntryOf(h) {
	return {
		state: String(h.state || ""), reason: String(h.reason || ""), at: String(h.at || ""),
		set_at: String(h.set_at || ""), set_by: String(h.set_by || ""),
		left_row: String(h.left_row || ""), holder: String(h.holder || ""),
	};
}

// The trail of goal states the record has already cleared. A trail that is not a list, or an entry of it that
// is not an object, is reported as a problem: a record the reader cannot make sense of is told to him, not
// answered with an empty trail that reads like a goal that has never moved.
function readGoalTrail(history, problems) {
	if (history === undefined || history === null) return [];
	if (!Array.isArray(history)) {
		problems.push("the record's goal trail is not a list, so no cleared state was read");
		return [];
	}
	const kept = [];
	for (const h of history) {
		if (!h || typeof h !== "object" || Array.isArray(h)) {
			problems.push("an entry of the record's goal trail is not an object, so that cleared state was not read");
			continue;
		}
		kept.push(goalEntryOf(h));
	}
	return kept;
}

// The goal the record keeps, or null when it keeps none. A goal that is not an object, a state the machine
// does not hold, and a trail that is not a list are each told as a problem: the record is written by a
// program, and a record this reader cannot make sense of is reported to him rather than answered with
// something that looks like a state.
function readGoal(entry, problems) {
	if (entry === undefined || entry === null) return null;
	if (typeof entry !== "object" || Array.isArray(entry)) {
		problems.push("the record's goal is not an object, so the goal state is read as unset");
		return null;
	}
	const state = String(entry.state || "");
	if (GOAL_STATES.indexOf(state) === -1) problems.push('the record names a goal state "' + state + '" that is not one of ' + GOAL_STATES.join(", ") + ", so the goal is read as unset");
	return {
		state: GOAL_STATES.indexOf(state) >= 0 ? state : "",
		reason: String(entry.reason || ""), at: String(entry.at || ""),
		set_at: String(entry.set_at || ""), set_by: String(entry.set_by || ""),
		left_row: String(entry.left_row || ""),
		unfinished_at: String(entry.unfinished_at || ""), unfinished_row: String(entry.unfinished_row || ""),
		holder: String(entry.holder || ""),
		history: readGoalTrail(entry.history, problems),
	};
}

function parseWork(text) {
	if (text === null || text === undefined || String(text).trim() === "") {
		return { present: false, goal: null, tasks: {}, stale: [], problems: [] };
	}
	let raw = null;
	try {
		raw = JSON.parse(String(text));
	} catch (e) {
		return { present: true, goal: null, tasks: {}, stale: [], problems: ["the work record is not readable JSON: " + (e && e.message ? e.message : "unparseable") + "; the checklist is untouched and the row answers come from it alone"] };
	}
	if (!raw || typeof raw !== "object" || Array.isArray(raw)) {
		return { present: true, goal: null, tasks: {}, stale: [], problems: ["the work record holds no object to read; the checklist answers alone"] };
	}
	const problems = [];
	const goal = readGoal(raw.goal, problems);
	const tasks = {};
	if (raw.tasks !== undefined && raw.tasks !== null) {
		if (typeof raw.tasks !== "object" || Array.isArray(raw.tasks)) problems.push('the record\'s "tasks" is not an object of row entries, so no row context was read');
		else {
			for (const id of Object.keys(raw.tasks)) {
				const e = raw.tasks[id];
				if (!e || typeof e !== "object" || Array.isArray(e)) {
					problems.push('the record\'s entry for row "' + id + '" is not an object, so nothing is read for that row');
					continue;
				}
				const entry = { files: Array.isArray(e.files) ? e.files.map(String) : [], notes: Array.isArray(e.notes) ? e.notes.map(String) : [], block: null };
				if (e.block && typeof e.block === "object" && !Array.isArray(e.block)) {
					entry.block = { reason: String(e.block.reason || ""), whose: String(e.block.whose || "") };
					if (!entry.block.reason) problems.push('the record blocks row "' + id + '" with no reason, so the answer says the row is blocked without saying why');
				} else if (e.block !== undefined && e.block !== null) problems.push('the record blocks row "' + id + '" with something that is not {reason, whose}');
				tasks[id] = entry;
			}
		}
	}
	return { present: true, goal: goal, tasks: tasks, stale: [], problems: problems };
}

// The entries of the record that name no row of the checklist, in the record's own order. Reported and kept:
// a row retitled or renumbered by hand shows up here rather than vanishing.
function staleWorkEntries(work, rows) {
	if (!work || !work.present) return [];
	const held = {};
	for (const r of rows) held[r.id] = true;
	return Object.keys(work.tasks).filter((id) => !held[id]);
}

// One write to the record: attach context to a row, block a row, lift a block, or set the goal. It returns the
// whole new text; the glue writes the file. A row the checklist does not hold is refused with the row numbers
// the checklist does hold, and no write ever touches the checklist.
// The moment a goal state was set, to the second. A day alone cannot say how long a goal has stood, and the
// reminder that a goal has been active for hours reads its age from this stamp. A caller that hands its own
// stamp keeps it, which is what makes a test and a back-dated record possible.
// The goal line an answer speaks: the state, the reason the record gives with it, the hand that set the state and
// the moment it was set, and the session that holds the change. The hand and the moment are quoted whatever the
// state is, because the question a reader asks of a goal that is not moving is whose state this is and how long
// ago it began: a block the agent set is one his next message lifts, a pause he chose himself is one his words
// leave alone. A record written before those fields were kept says the hand and the moment are not named, rather
// than inventing an agent and an hour.
// How long a goal state has stood, in the words an answer speaks it. Read from the moment the record carries -
// the second-precision one when it has it, the day otherwise - and only when the answer also knows the moment it
// is speaking from. A stamp lying in the future claims no age.
function goalAgeText(goal, now) {
	const g = goal || {};
	const stamp = String(g.set_at || g.at || "");
	if (stamp === "" || now === undefined || now === null) return "";
	const at = Date.parse(stamp);
	if (Number.isNaN(at)) return "";
	const ms = typeof now === "number" ? now : Date.parse(String(now));
	if (Number.isNaN(ms)) return "";
	const mins = Math.floor((ms - at) / 60000);
	if (mins < 0) return "";
	if (mins < 60) return mins + (mins === 1 ? " minute ago" : " min ago");
	const hours = Math.floor(mins / 60);
	if (hours < 24) return hours + (hours === 1 ? " hour ago" : " hours ago");
	const days = Math.floor(hours / 24);
	return days + (days === 1 ? " day ago" : " days ago");
}

// The moment a goal state was set, as the answer says it: the second-precision stamp when the record carries one,
// the day otherwise and marked as the day it is, and a plain statement when it carries neither.
function momentText(g) {
	const when = String(g.set_at || "");
	if (when !== "") return when;
	const day = String(g.at || "");
	if (day !== "") return day + " (the day the record holds, no second)";
	return "a moment this record does not name";
}

function goalLine(goal, now) {
	const g = goal || {};
	const state = String(g.state || "");
	if (state === "") return "goal: none recorded for this change";
	const reason = flat(g.reason);
	const who = String(g.set_by || "");
	const moment = momentText(g);
	const holder = String(g.holder || "");
	const age = goalAgeText(g, now);
	return "goal: " + state + (reason !== "" ? " - " + reason : "")
		+ " (set by " + (who !== "" ? who : "a hand this record does not name")
		+ " on " + moment + (age !== "" ? ", " + age : "") + ")"
		+ (holder !== "" ? ", held by session " + holder : "")
		+ (String(g.left_row || "") !== "" ? ", leaving row " + String(g.left_row) + " open" : "");
}

function goalStamp(o) {
	if (typeof o.setAt === "string" && o.setAt.trim()) return o.setAt.trim();
	return new Date().toISOString().replace(/\.\d{3}Z$/, "Z");
}

// The trail of goal states the record has already cleared: the entry the record held, plus whatever trail that
// entry carried, oldest first and kept to the last eight. The record is read by a program and quoted by an
// answer, and a goal set a hundred times must not make either one carry a hundred entries.
function goalTrailOf(prev) {
	if (!prev) return [];
	const older = (Array.isArray(prev.history) ? prev.history : []).map(function (h) { return goalEntryOf(h); });
	older.push({ state: prev.state, reason: prev.reason, at: prev.at, set_at: prev.set_at || "", set_by: prev.set_by || "", left_row: prev.left_row || "", holder: prev.holder || "" });
	return older.slice(-8);
}

// The goal entry a call that advances the work writes when it brings the goal back to active: the state, why
// it moved, the day, the moment to the second, the hand that moved it, the session that holds it, and the
// trail of the state it replaces. The trail is read from the entry as it stands before the write, so the
// state being cleared is the trail's last entry rather than a fact that vanishes.
function goalReturned(prev, o, reason, holderFallback) {
	return {
		state: "active", reason: reason, at: (o.at || new Date().toISOString().slice(0, 10)),
		set_at: goalStamp(o), set_by: String(o.setBy || "").trim(),
		holder: String(o.holder || holderFallback || ""),
		history: goalTrailOf(prev),
	};
}

// Row 3.1 of work-resumes-on-the-readers-word: the rest an agent declared on his own judgement is the one the
// reader's word lifts, and the hand the record names is the whole criterion. A state the record says the reader
// himself set, or one it cannot name a hand for, is kept: lifting it would speak over him. Answers with the state
// that was cleared and the goal to write, or with the sentence that says why nothing moved.
function readersWordClears(goal, o) {
	if (!goal) return { cleared: null, kept: "the record holds no goal state", goal: goal };
	if (String(goal.state || "") === "active") return { cleared: null, kept: "the goal is already active", goal: goal };
	const hand = String(goal.set_by || "");
	const hands = ["agent"].concat((Array.isArray(o.agentHands) ? o.agentHands : []).map(function (x) { return String(x); }));
	if (hand === "") return { cleared: null, kept: "the record names no hand for that " + goal.state + ", so his word does not speak over it", goal: goal };
	if (hands.indexOf(hand) === -1) return { cleared: null, kept: "that state was set by " + hand + ", which is not an agent's hand", goal: goal };
	const cleared = { state: goal.state, reason: String(goal.reason || ""), set_by: hand, at: String(goal.at || ""), set_at: String(goal.set_at || ""), left_row: String(goal.left_row || "") };
	return { cleared: cleared, kept: "", goal: goalReturned(goal, o, "returned to active by the reader's word: the record held " + goal.state
		+ (cleared.reason ? " (" + cleared.reason + ")" : "") + " set by " + hand, goal.holder || "") };
}

function renderWork(current, op, rows) {
	const o = op || {};
	const kind = String(o.kind || "");
	const work = parseWork(current);
	if (work.problems.length && kind !== "goal") return { error: "refusing to rewrite a work record this reader cannot make sense of: " + work.problems.join("; ") + ". Fix the file by hand or say so in the report; nothing was written." };
	const doc = { goal: work.goal ? { state: work.goal.state, reason: work.goal.reason, at: work.goal.at, set_at: work.goal.set_at, set_by: work.goal.set_by, holder: work.goal.holder, left_row: work.goal.left_row, unfinished_at: work.goal.unfinished_at, unfinished_row: work.goal.unfinished_row, history: work.goal.history.map(function (h) { return goalEntryOf(h); }) } : null, tasks: {} };
	for (const id of Object.keys(work.tasks)) doc.tasks[id] = Object.assign({}, work.tasks[id], { files: work.tasks[id].files.slice(), notes: work.tasks[id].notes.slice() }, work.tasks[id].block ? { block: Object.assign({}, work.tasks[id].block) } : {});
	let touched = "";
	// Row 3.1 of work-resumes-on-the-readers-word: the rest an agent declared on his own judgement is the one the
	// reader's word lifts, and the hand is the whole criterion for the difference.
	let goalCleared = null, goalKept = "";
	// Row 7.3 of work-resumes-on-the-readers-word: the mark a settled run leaves when it named no stop, and the
	// reading that spends it.
	let goalMarked = null;
	if (kind === "goal") {
		const state = String(o.state || "");
		if (GOAL_STATES.indexOf(state) === -1) {
			return { error: 'the goal state is one of ' + GOAL_STATES.join(", ") + ": got " + JSON.stringify(state) + '. Try { action: "goal", change: "' + (o.change || "<change>") + '", state: "' + GOAL_STATES[0] + '", reason: "..." }.' };
		}
		const reason = String(o.reason || "").replace(/\s+/g, " ").trim();
		if (state !== "active" && reason === "") return { error: 'a goal set to "' + state + '" owes the reason it was set, because that reason is what the reader and the next session read. Pass reason: "...".' };
		doc.goal = {
			state: state, reason: reason, at: (o.at || new Date().toISOString().slice(0, 10)),
			set_at: goalStamp(o), set_by: String(o.setBy || "").trim(),
			left_row: state === "interrupted" ? firstOpenRowId(rows) : "",
			holder: String(o.holder || work.goal && work.goal.holder || ""),
			history: goalTrailOf(work.goal),
		};
		// An active goal with no holder is written, not refused (the-goal-keeps-up-with-the-work, row 1.1). The
		// holder used to be a precondition, and the name it wanted came from a variable pi hands a tool's
		// subprocess - so every process that resumed a session after a restart was told its own work was not
		// active. The state is a fact about the work; the name is a detail the answer says is missing.
	} else if (kind === "readers_word") {
		const moved = readersWordClears(doc.goal, o);
		goalCleared = moved.cleared; goalKept = moved.kept; doc.goal = moved.goal;
	} else if (kind === "unfinished_run") {
		// A run that settled without naming a stop leaves this mark, and the goal it was working stays active. The
		// prose itself is never refused - the harness cannot censor an answer - only the pretence that the work came
		// to rest by itself.
		if (!doc.goal) return { error: 'the record holds no goal to mark: openspec_work { action: "goal", change: "' + (o.change || "<change>") + '", state: "...", reason: "..." } names the state first. Nothing was written.' };
		doc.goal.unfinished_at = goalStamp(o);
		doc.goal.unfinished_row = String(o.leftRow || "").trim();
		goalMarked = { at: doc.goal.unfinished_at, row: doc.goal.unfinished_row };
	} else if (kind === "unfinished_read") {
		// The mark is spent by the run it was written for: one unannounced end buys one meeting at the start of a
		// run, not a notice repeated for the rest of the session.
		goalMarked = { at: String(doc.goal && doc.goal.unfinished_at || ""), row: String(doc.goal && doc.goal.unfinished_row || "") };
		if (doc.goal) { doc.goal.unfinished_at = ""; doc.goal.unfinished_row = ""; }
	} else {
		const rowId = String(o.row || "").trim();
		if (!rowId) return { error: 'a "' + kind + '" write names the row it belongs to: its number (2.1), its title, or a part of a title.' };
		const found = findRow(rows || [], rowId);
		if (found.error) {
			// The nearest titles when there are any, and the row numbers the change holds when the address is
			// not close to any title at all: a caller who typed 9.9 wants the numbers that exist, not silence.
			const nearTitles = found.nearest && found.nearest.length ? found.nearest.join(" | ") : "";
			const nearIds = (rows || []).filter((r) => !r.done).map((r) => r.id).slice(0, 10).join(", ");
			if (nearTitles) return { error: found.error + "; the rows this change does hold, nearest first: " + nearTitles };
			return { error: found.error + (nearIds ? "; the row numbers this change holds: " + nearIds : "; this change holds no rows at all") };
		}
		const row = found.row;
		touched = row.id;
		const entry = doc.tasks[row.id] || { files: [], notes: [], block: null };
		if (kind === "note") {
			const files = Array.isArray(o.files) ? o.files.map((f) => String(f).trim()).filter(String) : [];
			const notes = Array.isArray(o.notes) ? o.notes.map((n) => String(n).replace(/\s+/g, " ").trim()).filter(String) : [];
			if (!files.length && !notes.length) return { error: "attaching context needs something to attach: files: [\"path\", ...] or notes: [\"...\"], one sentence each. Nothing was written." };
			if (files.length) entry.files = files;
			if (notes.length) entry.notes = entry.notes.concat(notes);
			doc.tasks[row.id] = entry;
		} else if (kind === "block") {
			const reason = String(o.reason || "").replace(/\s+/g, " ").trim();
			const whose = String(o.whose || "").replace(/\s+/g, " ").trim();
			if (!reason || !whose) return { error: 'a blocked row names the reason it cannot be worked and the hands it is in: block { change: "<change>", row: "' + row.id + '", reason: "...", whose: "the reader | another change | another row" }.' };
			entry.block = { reason: reason, whose: whose };
			doc.tasks[row.id] = entry;
		} else if (kind === "unblock") {
			if (!entry.block) return { error: 'row "' + row.id + '" is not blocked, so there is nothing to lift.' };
			entry.block = null;
			doc.tasks[row.id] = entry;
		} else if (kind === "close") {
			// The checklist already carries the tick and its evidence; this call only says which row closed, so the
			// goal rule below can answer whether the work is being carried on. A closed row is not an open row held
			// down by a block, so whatever block sat beside it goes with it.
			entry.block = null;
			if (entry.files.length || entry.notes.length) doc.tasks[row.id] = entry;
		} else {
			const near = nearest(kind, ["note", "block", "unblock", "goal", "close"]);
			return { error: 'unknown write "' + kind + '"; the record is written by note, block, unblock, goal and close' + (near.length ? " (nearest: " + near.join(", ") + ")" : "") + "." };
		}
	}
	for (const id of Object.keys(doc.tasks)) {
		const e = doc.tasks[id];
		if (!e.files.length && !e.notes.length && !e.block) delete doc.tasks[id];
	}
	// Row 2.1-2.3: the calls that advance the work own the goal's return to active. A row closed or a block
	// lifted says the work is being carried on, so a goal that was paused or blocked comes back by itself;
	// open rows still declared blocked are the exception, because a row nobody can work from this side is a
	// real end, and the answer names those rows rather than letting the caller guess why nothing moved.
	let goalMoved = null, goalHeld = null;
	if (kind === "close" || kind === "unblock") {
		const held = [];
		for (const r of rows || []) {
			if (r.done) continue;
			const e = doc.tasks[r.id];
			if (e && e.block) held.push({ id: r.id, reason: e.block.reason || "", whose: e.block.whose || "" });
		}
		if (held.length) {
			goalMoved = false;
			goalHeld = held;
		} else {
			const by = kind === "close" ? "the closing of row " + touched : "the lifting of the block on row " + touched;
			if (!doc.goal) {
				doc.goal = goalReturned(doc.goal, o, "the work is carried on: " + by, "");
				goalMoved = true;
			} else if (doc.goal.state !== "active") {
				doc.goal = goalReturned(doc.goal, o, "returned to active by " + by, doc.goal.holder || "");
				goalMoved = true;
			} else {
				goalMoved = false;
			}
		}
	}
	const out = { goal: null, tasks: doc.tasks };
	if (doc.goal) out.goal = doc.goal;
	for (const id of Object.keys(out.tasks)) {
		if (!out.tasks[id].block) delete out.tasks[id].block;
	}
	const answer = { text: JSON.stringify(out, null, 2) + "\n", goal: out.goal, tasks: out.tasks };
	if (goalMoved !== null) answer.goalMoved = goalMoved;
	if (goalHeld) answer.goalHeld = goalHeld;
	if (kind === "readers_word") { answer.cleared = goalCleared; answer.kept = goalKept; }
	if (kind === "unfinished_run" || kind === "unfinished_read") answer.unfinished = goalMarked;
	return answer;
}

// The share the checklist's own numbers answer with. No total, no share: a change with no checklist is not
// answered with a percentage of nothing.
function shareOf(counts) {
	const c = counts || { open: 0, done: 0, total: 0 };
	if (!c.total) return { done: c.done || 0, open: c.open || 0, total: c.total || 0, percent: null, text: "" };
	return { done: c.done, open: c.open, total: c.total, percent: Math.round((c.done / c.total) * 100), text: c.done + "/" + c.total + " (" + Math.round((c.done / c.total) * 100) + "%)" };
}

// The row that is next, in the checklist's own order, with the record read beside it. A blocked row is not
// offered and is named with its reason and its hands, so nothing is silently skipped.
function nextTask(tasksText, workText) {
	const rows = parseTasks(tasksText || "");
	const work = parseWork(workText);
	const stale = staleWorkEntries(work, rows);
	const open = rows.filter((r) => !r.done);
	const blocked = [];
	for (const r of open) {
		const e = work.tasks[r.id];
		if (e && e.block) blocked.push({ id: r.id, title: r.title, reason: e.block.reason, whose: e.block.whose });
	}
	const blockedIds = {};
	for (const b of blocked) blockedIds[b.id] = true;
	const actionable = open.filter((r) => !blockedIds[r.id]);
	const row = actionable.length ? actionable[0] : null;
	const counts = countRows(tasksText || "");
	return {
		row: row,
		counts: counts,
		share: shareOf(counts),
		blocked: blocked,
		noOpen: open.length === 0,
		noneActionable: open.length > 0 && actionable.length === 0,
		context: row ? work.tasks[row.id] || null : null,
		record: work,
		stale: stale,
		follow: actionable.slice(1, 6).map((r) => r.id),
	};
}

// What the preflight reads out of the checklist: rows no one can close, rows that wait on a still-open row of
// the same change, and rows carrying no attached context. The row's own number is not a reference to another
// row, and a number that is not a row of this change is no reference either - that keeps the reading honest
// about rows that name a decision, a date or a bound.
function rowRefs(text, rows, selfId) {
	const ids = {};
	for (const r of rows) ids[r.id] = true;
	const body = String(text || "");
	const own = new RegExp("^\\s*" + String(selfId || "").replace(/[.*+?^${}()|[\]\\]/g, "\\$&") + "[.)\\s]", "i");
	const rest = body.replace(own, " ");
	const hits = [];
	for (const m of rest.matchAll(/\b(\d+\.\d+)\b/g)) {
		const id = m[1];
		if (id === selfId || !ids[id]) continue;
		if (hits.indexOf(id) === -1) hits.push(id);
	}
	return hits;
}

function preflightRows(tasksText, workText) {
	const rows = parseTasks(tasksText || "");
	const work = parseWork(workText);
	const open = rows.filter((r) => !r.done);
	const noVerify = [];
	const waiting = [];
	const noContext = [];
	for (const r of open) {
		if (!r.verify) noVerify.push({ id: r.id, title: r.title });
		const e = work.tasks[r.id];
		if (!e || (!e.files.length && !e.notes.length)) noContext.push({ id: r.id, title: r.title });
		const blocked = e && e.block;
		if (blocked) continue;
		for (const ref of rowRefs(r.title + " " + (r.body || []).join(" "), rows, r.id)) {
			const target = rows.filter((x) => x.id === ref)[0];
			if (target && !target.done) waiting.push({ id: r.id, title: r.title, waitsOn: ref });
		}
	}
	return { open: open.length, total: rows.length, noVerify: noVerify, noContext: noContext, waiting: waiting, problems: work.problems, stale: staleWorkEntries(work, rows) };
}

// Which change the work stands on: the change this session named for itself first, then the project's one
// open change, then the change whose record holds an active goal. Two open changes and no held goal is an
// ambiguity the machine does not guess between.
// A row listing cut to a size, with the counts kept whole: the bound is about the answer's size, never about
// how much of the work the answer admits to. A `limit` of 0, or one past the open count, lists everything.
function cutRowList(openRows, limit) {
	const open = Array.isArray(openRows) ? openRows : [];
	const want = typeof limit === "number" && Number.isFinite(limit) && limit > 0 ? Math.floor(limit) : 0;
	const listed = want === 0 ? open.slice() : open.slice(0, want);
	return { listed: listed, shown: listed.length, omitted: open.length - listed.length, open: open.length };
}

// The sentence that names what was left out, with the call that lists the rest spelled out. Kept pure so the
// shape of that call is a fact a test holds: an agent reading the answer should be able to copy it.
function rowListOmission(facts) {
	const f = facts || {};
	const open = Number(f.open) || 0;
	const shown = Number(f.shown) || 0;
	if (open - shown <= 0) return "";
	return (
		open - shown +
		" open rows are not listed here - openspec_query { action: \"rows\", args: { change: " +
		JSON.stringify(String(f.change || "")) +
		", limit: " +
		open +
		" } } lists them all, and openspec_work { action: \"next\" } hands them one at a time"
	);
}

// A limit on the rows listed is the wrapper's own filter, so it is checked here rather than left for the CLI
// to misread: the number says how many open rows the answer lists, and the whole counts travel beside it.
function checkRowLimit(p) {
	if (p.limit === undefined || p.limit === null || String(p.limit) === "") return "";
	const n = Number(p.limit);
	if (!Number.isFinite(n) || Math.floor(n) !== n || n <= 0) return 'limit must be a whole number of rows above zero - { args: { limit: 5 } } lists the first five open rows and names the rest as left out, and leaving limit out lists them all; got ' + JSON.stringify(String(p.limit));
	return "";
}

// Is a question to the reader still standing unanswered in the conversation this boundary is about? The
// question tool answers a wait that ran out, a refusal with no word, and a bridge refusal with their own
// sentences, and none of those is an answer: the reader still has the floor. A user message after the
// unanswered call is the reader speaking, which closes it.
const NO_ANSWER = [
	/the answer never came/,
	/the reader refused this question/,
	/the wait simply ran out/,
	/ask_the_master\(open_question\)/,
];

function questionOutstanding(messages) {
	const list = Array.isArray(messages) ? messages : [];
	const asks = [];
	const spoken = [];
	const answered = new Map();
	list.forEach((m, i) => {
		if (!m || typeof m !== "object") return;
		const blocks = Array.isArray(m.content) ? m.content : [];
		for (const b of blocks) {
			if (b && b.type === "toolCall" && b.name === "ask_user_question") asks.push({ id: String(b.id), at: i });
			if (b && b.type === "text" && m.role === "user") spoken.push(i);
		}
		if (m.role === "user" && typeof m.content === "string") spoken.push(i);
		if (m.role === "toolResult") {
			const t = blocks.filter((b) => b && b.type === "text").map((b) => String(b.text || "")).join("\n");
			answered.set(String(m.toolCallId || ""), { text: t, at: i });
		}
	});
	const spokeAfter = (at) => spoken.some((i) => i > at);
	for (const a of asks) {
		const got = answered.get(a.id);
		if (!got) {
			if (spokeAfter(a.at)) continue;
			return { open: true, id: a.id, reason: "the question this conversation asked has no answer in it yet" };
		}
		if (NO_ANSWER.some((re) => re.test(got.text)) && !spokeAfter(got.at)) {
			return { open: true, id: a.id, reason: got.text };
		}
	}
	return { open: false, id: "", reason: "" };
}

// The entry the pushing appends at the settle boundary. Its words live in the pure module so that a test holds
// them before a session reads them, and they carry the three things the row's criterion needs: the row whole,
// what is attached to it, and the one call that ends the pushing. The first line names who wrote the entry -
// a machine entry that reads like the reader's own words is the failure the guide warns about.
const VOICE = "The agent harness of this repository added this entry, not the reader and not the model:";

function flat(text) {
	return String(text === undefined || text === null ? "" : text).replace(/\s+/g, " ").trim();
}

function pushHand(facts) {
	const f = facts || {};
	const next = f.next || {};
	const counts = f.counts || {};
	const note = flat(f.note !== undefined ? f.note : next.note);
	const files = (Array.isArray(f.files) ? f.files : Array.isArray(next.files) ? next.files : []).map(String).filter(Boolean);
	const blocked = Array.isArray(f.blocked) ? f.blocked : [];
	const lines = [VOICE];
	lines.push("The run at this boundary stopped while the change it works in still holds open rows: the change is " + String(f.change || "") + ".");
	lines.push("The task to work now is row " + String(next.id || "") + ": " + flat(next.title || next.id));
	if (flat(next.verify) !== "") lines.push("Verify: " + flat(next.verify));
	if (note !== "") lines.push("work attached: " + note);
	if (files.length) lines.push("files: " + files.join(", "));
	lines.push("The checklist of " + String(f.change || "") + ": " + Number(counts.done || 0) + "/" + Number(counts.total || 0) + " (" + Number(counts.share || 0) + "%) closed, " + Number(counts.open || 0) + " open.");
	if (blocked.length) {
		lines.push("rows stepped over as blocked: " + blocked.map((b) => String(b.id) + " " + flat(b.reason) + " (" + flat(b.whose) + ")").join("; "));
	}
	const goal = f.goal;
	if (goal && goal.state) lines.push(goalLine(goal));
	lines.push("To close a row: openspec_row_close { change: " + JSON.stringify(String(f.change || "")) + ", row: " + JSON.stringify(String(next.id || "")) + ", evidence: \"<the measurement this Verify line asks for>\" }.");
	lines.push("To end this pushing while rows stay open: openspec_work { action: \"goal\", change: " + JSON.stringify(String(f.change || "")) + ", state: \"paused\", reason: \"<why>\" } - the reason is what the reader and the next session read. Every further turn brings the same row back; no count of turns ends it.");
	return lines.join("\n");
}

// The case the loop refuses to guess: the project holds more than one open change and this session has taken
// none. The entry names the changes and hands the choice up, rather than picking a row from one of them.
function pushChoose(facts) {
	const f = facts || {};
	const open = (Array.isArray(f.open) ? f.open : []).map(String).filter(Boolean);
	const lines = [VOICE];
	lines.push(String(f.source || "the change this run works in is not settled") + ". The loop will not guess which one a run is working on.");
	lines.push("ask the reader which change this session works, then record the answer with openspec_work { action: \"next\", change: \"<one of them>\" } - from that turn on the loop knows which change a run concerns.");
	lines.push("the open changes: " + open.join(", "));
	return lines.join("\n");
}

// The briefing a session's first run is handed, so a fresh context window starts from the state of the work
// instead of rediscovering it. One line each: the change, the counts with their share, the goal, the row next.
// The sentence a run is met with when the reader's word lifted a rest the agent had declared (row 3.1 of
// work-resumes-on-the-readers-word): the state, the reason that hand wrote, and the hand itself. A silent return
// to active would leave him unable to see that his message moved the work. Answers "" when nothing was lifted.
function clearedGoalLine(lifted) {
	if (!lifted || String(lifted.state || "") === "") return "";
	const whose = String(lifted.set_by || "") !== "" ? String(lifted.set_by) : "a hand this record does not name";
	const reason = String(lifted.reason || "") !== "" ? ": " + flat(lifted.reason) : "";
	const back = String(lifted.left_row || "") !== "" ? ", and the row it was left on comes back below" : "";
	return "the goal was resting (" + String(lifted.state) + reason + ") set by " + whose + "; his word returned it to active" + back + ".";
}

// The lines a run is met with when the run before it settled without naming a stop (row 7.3 of
// work-resumes-on-the-readers-word): the stamp of that end, the row it left open, and every row the change still
// holds open with the criterion each is measured by. Answers an empty list when there is nothing to say.
function unfinishedRowsLines(left, openRows) {
	if (!left || String(left.at || "") === "") return [];
	const lines = ["the run before this one ended without saying it stopped (at " + String(left.at) + ")"
		+ (String(left.row || "") !== "" ? ", leaving row " + String(left.row) + " open" : "")
		+ ". The rows this change holds open, each with what it is measured by:"];
	for (const r of (Array.isArray(openRows) ? openRows : [])) {
		lines.push("row " + String(r.id) + ": " + flat(r.title));
		if (flat(r.verify) !== "") lines.push("Verify: " + flat(r.verify));
	}
	return lines;
}

function briefingText(facts) {
	const f = facts || {};
	const counts = f.counts || {};
	const goal = f.goal;
	const next = f.next || {};
	const lines = [VOICE];
	lines.push(f.metBefore
		? "The work this session is carrying on, restated because the last run read none of the OpenSpec doors: " + String(f.change || "") + "."
		: "This session has not been told about the open change in this project, so here it is: " + String(f.change || "") + ".");
	lines.push("tasks: " + Number(counts.done || 0) + "/" + Number(counts.total || 0) + " (" + Number(counts.share || 0) + "%) closed, " + Number(counts.open || 0) + " open of " + Number(counts.total || 0) + ".");
	lines.push(goalLine(goal, f.now) + ".");
	// Row 3.1 of work-resumes-on-the-readers-word: when the reader's word lifted a rest the agent had declared, the
	// run is met with what was overridden.
	const liftedLine = clearedGoalLine(f.cleared);
	if (liftedLine !== "") lines.push(liftedLine);
	lines.push((f.leftOnRow ? "the row the goal was left on, " : "next row ") + String(next.id || "") + ": " + flat(next.title || next.id));
	if (flat(next.verify) !== "") lines.push("Verify: " + flat(next.verify));
	if (Array.isArray(next.files) && next.files.length) lines.push("files: " + next.files.map((x) => String(x)).join(", "));
	if (Array.isArray(next.notes) && next.notes.length) lines.push("notes: " + next.notes.map((x) => flat(x)).join(" | "));
	// An age without a way out is a complaint the agent can only read. The two controls the record answers to are
	// quoted in full, change name included, so the run does not have to remember how the call is spelled.
	// Row 3.2 of work-resumes-on-the-readers-word: a row nobody can work from this side is named where the run is
	// met with, together with the hands it is in. The record carries the block; the answer owes the reason and the
	// hands, so the run does not have to read the file to learn whose word a row waits on.
	const blocked = Array.isArray(f.blocked) ? f.blocked : [];
	if (blocked.length) {
		lines.push("rows stepped over as blocked, with the hands they are in: " + blocked.map(function (b) {
			return String(b.id || "") + ": " + flat(b.reason) + " (" + (String(b.whose || "") !== "" ? flat(b.whose) : "hands the record does not name") + ")";
		}).join("; ") + ".");
	}
	// Row 7.3 of work-resumes-on-the-readers-word: a run that settled without naming a stop is answered at the start
	// of the next one with every row the change still holds open and the criterion each of them is measured by.
	lines.push.apply(lines, unfinishedRowsLines(f.unfinished, f.openRows));
	if (goal && String(goal.state || "") === "active") {
		const named = JSON.stringify(String(f.change || ""));
		lines.push("To rest this work: openspec_work { action: \"goal\", change: " + named + ", state: \"paused\", reason: \"<why it rests>\" }. To take it back up: openspec_work { action: \"goal\", change: " + named + ", state: \"active\", reason: \"<why it is carried on>\" }.");
	}
	lines.push("Asks openspec_work { action: \"next\", change: " + JSON.stringify(String(f.change || "")) + " } for the row with its context, and { action: \"state\", change: ... } for the record of what is attached to it.");
	return lines.join("\n");
}

// The first run of a session in a project where the work is over: an archive where the changes went, or a
// checklist with every row ticked. Silence is what this used to answer, and a session pays for it by reading the
// planning tree with ls and cat (design D1). The state is short, and it names the doors the questions belong to.
function quietBriefingText(facts) {
	const f = facts || {};
	const num = (v) => String(Number(v) || 0);
	const lines = [VOICE];
	lines.push("This session has not been told about the work in this project, so here it is: nothing is open.");
	const active = f.active || null;
	const recent = f.recent || null;
	if (active) {
		const c = active.counts || {};
		lines.push("an active change sits in openspec/changes: " + String(active.change || "") + " - tasks: " + num(c.done) + "/" + num(c.total) + " (" + num(c.share) + "%) closed, " + num(c.open) + " open of " + num(c.total) + "; its checklist hands no row.");
	} else {
		lines.push("openspec/changes holds no active change at all: the work that was here has been archived.");
	}
	if (recent) {
		const c = recent.counts || {};
		lines.push("the most recent change the archive holds: " + String(recent.change || "") + " - tasks: " + num(c.done) + "/" + num(c.total) + " (" + num(c.share) + "%) closed, " + num(c.open) + " open of " + num(c.total) + ".");
	} else {
		lines.push("the archive holds no change either: this project keeps no finished work yet.");
	}
	lines.push("Do not read openspec/ with ls, cat or grep. Asks openspec_query { action: \"changes\" } for what is open, { action: \"list\", args: { specs: true } } for the specs, and openspec_work { action: \"next\", change: \"<name>\" } once a change is open.");
	return lines.join("\n");
}

function chooseChange(facts) {
	const f = facts || {};
	const held = String(f.sessionChange || "").trim();
	const list = Array.isArray(f.activeChanges) ? f.activeChanges.filter(String) : [];
	if (held && list.indexOf(held) === -1) {
		return { change: held, source: "this session named it, and it is no longer an open change", ambiguous: false, open: list };
	}
	if (held) return { change: held, source: "this session took it", ambiguous: false, open: list };
	if (list.length === 1) return { change: list[0], source: "the project holds exactly one open change", ambiguous: false, open: list };
	const activeGoal = (Array.isArray(f.goals) ? f.goals : []).filter((g) => g && g.state === "active").map((g) => g.change);
	if (list.length === 0) return { change: "", source: "the project holds no open change", ambiguous: false, open: [] };
	if (activeGoal.length === 1) return { change: activeGoal[0], source: "its record is the one holding an active goal", ambiguous: false, open: list };
	if (activeGoal.length > 1) return { change: "", source: "more than one change holds an active goal, which the tools refuse", ambiguous: true, open: list };
	const named = list.join(" and ");
	if (list.length === 2) return { change: "", source: "two changes are open and neither has been taken: " + named, ambiguous: true, open: list };
	return { change: "", source: list.length + " changes are open and none of them has been taken: " + named, ambiguous: true, open: list };
}

// ---------- what the wrapper may write ----------

// The one file shape the wrapper produces. Proposal, spec delta, design and config stay the agent's
// writing (design D3): the planning boundary means nothing if a tool dissolves it.
const WRITE_ALLOW = ["tasks.md"];

// True only for a tasks.md - at the OpenSpec root or under a change directory. Refuses ".." and
// refuses every other file name, so the write surface cannot be talked into a spec or a proposal.
function isWritablePath(relPath) {
	const rel = String(relPath || "").replace(/\\/g, "/").replace(/^\.\//, "");
	if (rel === "" || rel.charAt(0) === "/" || rel.indexOf("\0") >= 0) return false;
	const parts = rel.split("/").filter((p) => p !== "" && p !== ".");
	if (parts.indexOf("..") >= 0) return false;
	return parts[parts.length - 1] === "tasks.md";
}

// The artifact paths the writing door may write: the four artifacts of one change directory, and a delta under that
// change's own specs/<capability>/spec.md. The project's live specs under openspec/specs/ belong to the CLI's own
// sync (archive updates them), so a write aimed there is refused: the door never rewrites what the archive owns.
const WRITE_ARTIFACT_ALLOW = ["proposal.md", "design.md", "tasks.md"];

function isArtifactPath(relPath) {
	const rel = String(relPath || "").replace(/\\/g, "/").replace(/^\.\//, "");
	if (rel === "" || rel.charAt(0) === "/" || rel.indexOf("\0") >= 0) return false;
	const parts = rel.split("/").filter((p) => p !== "" && p !== ".");
	if (parts.indexOf("..") >= 0) return false;
	if (parts[0] !== "changes") return false;
	const name = parts[parts.length - 1];
	// changes/<change>/specs/<capability>/spec.md: exactly five parts, and the third of them is the word specs.
	if (name === "spec.md") return parts.length === 5 && parts[2] === "specs" && parts[3] !== "";
	return parts.length === 3 && WRITE_ARTIFACT_ALLOW.indexOf(name) >= 0;
}

// Where a question is refused before any CLI runs: no root, and no root is created.
function rootState(hasOpenspecDir, action) {
	if (hasOpenspecDir) return { ok: true };
	return {
		ok: false,
		message:
			"No OpenSpec root here: this directory has no openspec directory and no store is configured. " +
			(fillsRoot(action) ? "That command would have created one; nothing was created." : "Nothing was created."),
	};
}

// Interpret one CLI run. A non-zero exit is an answer with the CLI's own words in it, not a crash.
// Those words are sometimes in a JSON envelope, whose first line is a brace: quoting only that line
// throws the reason away (measured 2026-11-09, an archive refusal arrived as "openspec exited 1: {").
// The envelope's status entries hold the code, the reason and the fix, so those get quoted instead.
function envelopeWords(text) {
	const raw = String(text || "").trim();
	if (raw === "" || raw[0] !== "{") return "";
	let parsed = null;
	try {
		parsed = JSON.parse(raw);
	} catch {
		return "";
	}
	const status = parsed && Array.isArray(parsed.status) ? parsed.status.filter((s) => s && (s.message || s.code)) : [];
	if (status.length) return status.map((s) => (s.code ? s.code + " (" + (s.severity || "note") + ")" : s.severity || "note") + ": " + (s.message || "") + (s.fix ? " - fix: " + s.fix : "")).join("; ").slice(0, 700);
	// The other envelope a non-zero exit answers with is the validator's: items[].issues[], one issue per
	// requirement and file. Measured 2026-11-09: asked through the wrapper, that answer came back as
	// "openspec exited 1: {" - the first line of pretty-printed JSON - because this function read only
	// status[]. The sentence the CLI wrote is what the agent needs in order to fix the delta.
	const issues = [];
	for (const item of (parsed && Array.isArray(parsed.items) ? parsed.items : [])) {
		for (const issue of item && Array.isArray(item.issues) ? item.issues : []) {
			if (issue && issue.message) issues.push((issue.level ? issue.level + " " : "") + (issue.path ? issue.path + ": " : "") + issue.message);
		}
	}
	return issues.join(" | ").slice(0, 700);
}

function interpretRun(run) {
	if (!run) return { ok: false, message: "no answer from the CLI" };
	if (run.failedToStart) return { ok: false, message: "could not run the openspec CLI: " + run.failedToStart };
	const stdout = run.stdout || "";
	const stderr = run.stderr || "";
	if (run.killed) return { ok: false, exit: null, message: "the openspec CLI did not answer before the bound; nothing was written" };
	if (run.code !== 0) {
		// Three non-empty lines, not one: a CLI sentence usually runs over a line or two, and pretty-printed
		// JSON makes the first line of the dump a brace. The 400-character bound below is unchanged.
		const three = (raw) => raw.trim().split("\n").map((l) => l.trim()).filter((l) => l !== "").slice(0, 3).join(" ");
		const first = three(stdout) || three(stderr);
		const said = envelopeWords(stdout) || envelopeWords(stderr) || first;
		return { ok: false, exit: run.code, message: "openspec exited " + run.code + (said ? ": " + said.slice(0, 400) : ""), stderr: stderr };
	}
	return { ok: true, stdout: stdout, stderr: stderr };
}

// What a `--requirements --json` answer says about a spec: the count the CLI reports, and the titles in
// the CLI's own order - the same order `-r <n>` numbers, measured 2026-11-14: the answer carries
// `requirementCount` and a `requirements` array whose `name` is the requirement's title. Nothing here
// re-derives a number the CLI gave: the count is read, and the titles are only asked for when the array
// is there to read them from.
function specTitles(jsonText) {
	let json = null;
	try {
		json = JSON.parse(String(jsonText || ""));
	} catch {
		return { ok: false, error: "the narrowed CLI answer was not JSON" };
	}
	if (!json || !Array.isArray(json.requirements)) {
		return { ok: false, error: "the narrowed CLI answer named no requirements" };
	}
	const count = typeof json.requirementCount === "number" ? json.requirementCount : json.requirements.length;
	return { ok: true, count: count, titles: json.requirements.map((r, i) => ({ n: i + 1, title: String((r && r.name) || "(untitled)") })) };
}

// The answer this tool gives when a spec will not fit the bound it keeps: every title numbered by the
// number that reads it, the count, and the call that reads one whole. Titles are dropped whole rather
// than cut in the middle, because a stopped title is the defect this replaces: measured 2026-11-14, the
// clipped JSON of telegram-bridge carried 88 of 122 requirement names, stopped mid-string, and the
// requirement the session had just archived was in the part it stopped short of. Returns the composed
// text and how much of the list it holds.
function titleListAnswer(item, facts, wholeChars, limit, askLine, fileHint) {
	const head =
		item + ": " + facts.count + " requirements. The whole answer is " + wholeChars + " characters and this call keeps " + limit +
		", so the same item was asked again in the CLI's narrowed shape (its scenarios left out) and its requirements are listed here. The number before a title is the number that reads that requirement whole, with its scenarios: " +
		(askLine || ('args: { item: "' + item + '", requirement: 12 }')) + ".";
	const ask = askLine || ('args: { item: "' + item + '", requirement: <n> }');
	const titleLines = facts.titles.map((t) => "  " + t.n + ". " + t.title);
	const tail = (leftOut) =>
		"  " + leftOut + " of " + facts.count + " titles left out to keep the bound. Any one of them is one call away: " + ask + " with the number you want" +
		(fileHint ? ", and the whole spec lives in " + fileHint : "") + ".";
	// Whole titles are dropped from the end until the answer fits, because a stopped title is the defect
	// this replaces. If even the two sentences do not fit, both are still answered and the glue's own clip
	// marks what it cut: an answer that says "122 requirements, 8 left out, ask this" is worth more than a
	// number the caller cannot read.
	for (let shown = titleLines.length; shown >= 0; shown--) {
		const body = titleLines.slice(0, shown);
		const text = shown === titleLines.length ? [head].concat(body).join("\n") : [head, ""].concat(body).concat([tail(titleLines.length - shown)]).join("\n");
		if (shown === 0 || text.length <= limit) {
			return { text: text, shown: shown, leftOut: titleLines.length - shown, count: facts.count, overBound: text.length > limit };
		}
	}
	return { text: head, shown: 0, leftOut: titleLines.length, count: facts.count, overBound: true };
}

// Did the CLI's answer to a `--requirement <n>` question actually carry a requirement? Measured 2026-11-14:
// a number the spec holds answers the same envelope with a one-element `requirements` array (3,107
// characters for the largest requirement of telegram-bridge, 1,148 for its first); a number above the count
// answers exit 1 with {"status":[{"code":"show_error","message":"Requirement 999 not found"}]}.
function requirementAnswered(jsonText) {
	let json = null;
	try {
		json = JSON.parse(String(jsonText || ""));
	} catch {
		return { ok: false, error: "the answer was not JSON" };
	}
	if (!json) return { ok: false, error: "the answer carried nothing" };
	if (Array.isArray(json.requirements) && json.requirements.length > 0) {
		return { ok: true, name: String((json.requirements[0] && json.requirements[0].name) || "(untitled)") };
	}
	return { ok: false, error: envelopeWords(jsonText) || "the answer named no requirement" };
}

// The words a change uses about itself, which is what the answer listing the active changes was missing
// (measured 2026-11-14 in one session: one `changes` call gave names and counts, and the question "what is
// each of them about" still went to a shell loop over three proposal.md files). Two doors, both inside the
// change's own files. The first is the one-line note `openspec new change --description` writes into the
// change's README.md - measured against the installed 1.16.1 binary, whose own text for that option reads
// `--description <text>` "Description to add to README.md". The second is the first paragraph under `## Why`
// in proposal.md, needed because one of this repository's three active changes has no README.md at all (the
// one created 2026-11-01, before this repository's own write tool carried a description argument). The CLI
// answers neither question: `openspec list --json` carries name, task counts, lastModified and status and no
// description of any change, and `openspec show <change> --json` answers 21,171 characters for one change of
// this repository, against the 24,000 one whole answer keeps here.
const CHANGE_ABOUT_MAX = 220;

/** Cut to whole words and count what the cut left out, so a bound never stops in the middle of a word. */
function cutWords(value, limit) {
	const text = String(value === undefined || value === null ? "" : value).replace(/\s+/g, " ").trim();
	if (text.length <= limit) return { text: text, leftOut: 0 };
	const window = text.slice(0, limit);
	const space = window.lastIndexOf(" ");
	const kept = (space > 0 ? window.slice(0, space) : window).replace(/[\s,;:.!?\u2013\u2014-]+$/, "");
	return { text: kept, leftOut: text.length - kept.length };
}

// The note a change's README.md keeps: the first line that is not blank, not the file's title, and not a
// comment. A README that holds only its title has no note, and that is answered as having none rather than
// as an empty sentence.
function readmeNote(text) {
	if (!text) return "";
	for (const line of String(text).split(/\r?\n/)) {
		const t = line.trim();
		if (t === "" || t.startsWith("#") || t.startsWith("<!--")) continue;
		return t;
	}
	return "";
}

// The first paragraph of the block a heading opens - blank-line separated, with the paragraph's wrapped
// lines joined, because a proposal paragraph is written over three physical lines and quoting one of them
// would read as a mistake. Falls back to the first paragraph of the file when the heading is not there.
function firstParagraph(text, heading) {
	if (!text) return "";
	const lines = String(text).split(/\r?\n/);
	let i = 0;
	let inside = false;
	if (heading) {
		const re = new RegExp("^#{2,3}\\s+" + heading + "\\s*$", "i");
		const at = lines.findIndex((l) => re.test(l.trim()));
		if (at < 0) return "";
		i = at + 1;
		inside = true;
	}
	const para = [];
	for (; i < lines.length; i++) {
		const t = lines[i].trim();
		if (t === "") {
			if (para.length) break;
			continue;
		}
		if (t.startsWith("#")) {
			// Inside a named block a sibling heading closes it: an empty `## Why` is answered as having
			// nothing to say, not as the paragraph of the section that follows it.
			if (inside || para.length) break;
			continue;
		}
		if (t.startsWith("<!--")) continue;
		para.push(t);
	}
	return para.join(" ");
}

/**
 * What one change says about itself, for the answer that lists the active changes.
 * Reads the change's own files; runs no command. `source` names where the words came from, so the answer
 * can say so: a proposal is written before the work, and its opening is the plan, not a summary.
 */
function changeAbout(readmeText, proposalText) {
	const note = readmeNote(readmeText);
	if (note !== "") {
		const cut = cutWords(note, CHANGE_ABOUT_MAX);
		return { present: true, source: "README.md", text: cut.text, wholeChars: note.length, leftOut: cut.leftOut, truncated: cut.leftOut > 0 };
	}
	const para = firstParagraph(proposalText, "why");
	if (para !== "") {
		const cut = cutWords(para, CHANGE_ABOUT_MAX);
		return { present: true, source: "proposal.md", text: cut.text, wholeChars: para.length, leftOut: cut.leftOut, truncated: cut.leftOut > 0 };
	}
	return { present: false, source: "none", text: "", wholeChars: 0, leftOut: 0, truncated: false };
}

// Nearest-name helper, for refusals that have to say what was probably meant. A row title is long,
// so an edit distance alone drowns in its tail: a candidate also counts as close when it shares most
// of the needle's words. The score is a similarity, higher is better, and 0.5 or above is offered.
function nearest(needle, candidates) {
	const n = String(needle).toLowerCase();
	const words = (s) => String(s).toLowerCase().split(/[^a-z0-9]+/).filter((w) => w.length > 2);
	const nWords = words(n);
	const distance = (a, b) => {
		let prev = [];
		for (let i = 0; i <= b.length; i++) prev.push(i);
		for (let i = 1; i <= a.length; i++) {
			const cur = [i];
			for (let j = 1; j <= b.length; j++) cur[j] = Math.min(prev[j] + 1, cur[j - 1] + 1, prev[j - 1] + (a[i - 1] === b[j - 1] ? 0 : 1));
			prev = cur;
		}
		return prev[b.length];
	};
	const score = (s) => {
		const t = String(s).toLowerCase();
		if (t === n) return 1;
		if (t.indexOf(n) >= 0 || n.indexOf(t) >= 0) return 0.95;
		const cWords = words(t);
		const shared = nWords.length ? nWords.filter((w) => cWords.indexOf(w) >= 0).length / nWords.length : 0;
		const sim = n.length && t.length ? 1 - distance(n, t) / Math.max(n.length, t.length) : 0;
		return Math.max(shared, sim);
	};
	return candidates.map((c) => [c, score(c)]).filter((x) => x[1] >= 0.5).sort((x, y) => y[1] - x[1]).map((x) => x[0]);
}

/**
 * Why a string is not a change name, or null when it is: one kebab-case word, at most 64 characters.
 * A name with a slash or a dot-dot is a path; a name with a space or an underscore is the CLI
 * guessing later. The glue asks this before it touches the filesystem.
 */
function changeNameProblem(name) {
	if (typeof name !== "string" || name === "") return "a change name is one kebab-case word (lowercase letters, digits and hyphens)";
	if (name.length > 64) return "a change name is at most 64 characters, this one is " + name.length;
	if (!/^[a-z0-9]+([-][a-z0-9]+)*$/.test(name)) return "a change name is one kebab-case word (lowercase letters, digits and hyphens), not " + JSON.stringify(name);
	return null;
}

// Which shell OpenSpec runs the tools already answer, and the call that asks the same question.
// Measured 2026-11-09, the window 08:39 to 20:10 MSK: 130 calls to the openspec_* tools over 10 changes
// against 6 shell runs of questions those tools answer (four of them "openspec validate <x> --type change
// --strict", which the table above builds word for word). The verbs below are exactly the ones ACTIONS
// answers. What the tools do not own stays the shell's: init, update, install, store, view, config,
// workset, templates, completion, feedback, help, version - and bare "new", covered only as "new change".
const LEAK_COVERED = {
	status: { tool: "openspec_query", action: "status", positional: "change" },
	list: { tool: "openspec_query", action: "list", flagsInto: { specs: "flag", changes: "flag", sort: "value" } },
	show: { tool: "openspec_query", action: "show", positional: "item" },
	context: { tool: "openspec_query", action: "context" },
	instructions: { tool: "openspec_query", action: "instructions", positional: "kind" },
	schemas: { tool: "openspec_query", action: "schemas" },
	doctor: { tool: "openspec_query", action: "doctor" },
	validate: { tool: "openspec_query", action: "validate", positional: "item" },
	archive: { tool: "openspec_change", action: "archive", positional: "change" },
	// Covered since the same evening they became tool answers (the change that retired the generated skills
	// could not say "no step is left in the shell" while these three verbs were the escape hatch).
	templates: { tool: "openspec_project", action: "templates" },
	init: { tool: "openspec_project", action: "init" },
};
const LEAK_WRAPPERS = { sudo: 1, command: 1, env: 1, time: 1, npx: 1, bunx: 1, pnpx: 1 };
const LEAK_SPLIT = /&&|\|\||[;|\n]|\$\(/;
const HEREDOC = /<<-?[ 	]*["']?([A-Za-z_][A-Za-z0-9_]*)["']?[ 	]*/g;
const LEAK_TRIM = /^["'`]+|["'`),;]+$/g;

/** Tokenize one command segment and pull its flags out; null when the segment is not an openspec run. */
function splitCommandSegment(seg) {
	let tokens = seg.split(/\s+/).filter(Boolean).map((t) => t.replace(LEAK_TRIM, "")).filter(Boolean);
	while (tokens.length > 0) {
		const head = tokens[0];
		if (/^[A-Za-z_][A-Za-z0-9_]*=/.test(head) || LEAK_WRAPPERS[head]) { tokens = tokens.slice(1); continue; }
		break;
	}
	if (tokens.length < 2 || tokens[0] !== "openspec") return null;
	const rest = tokens.slice(1);
	if (rest.indexOf("--help") >= 0 || rest.indexOf("-h") >= 0) return null;
	const out = { verb: rest[0], flags: {}, positional: [] };
	for (let i = 1; i < rest.length; i++) {
		const t = rest[i];
		if (t.indexOf("--") === 0) {
			const eq = t.indexOf("=");
			if (eq > 2) { out.flags[t.slice(2, eq)] = t.slice(eq + 1); continue; }
			const key = t.slice(2);
			const next = rest[i + 1];
			if (next !== undefined && next.indexOf("-") !== 0) { out.flags[key] = next; i++; } else { out.flags[key] = true; }
			continue;
		}
		if (t.indexOf("-") === 0 && t.length > 1) continue;
		out.positional.push(t);
	}
	return out;
}

/** The call to make instead, written the way the tool's own declaration asks for it. */
function leakCallText(toolName, action, args) {
	const parts = ['action: "' + action + '"'];
	if (toolName === "openspec_change") {
		if (args.change !== undefined) parts.push('change: "' + args.change + '"');
		if (action === "archive") parts.push('confirm: "' + (args.change || "<change name>") + '"');
	} else {
		const keys = Object.keys(args);
		if (keys.length > 0) parts.push("args: { " + keys.map((k) => k + ": " + JSON.stringify(args[k])).join(", ") + " }");
	}
	return toolName + "({ " + parts.join(", ") + " })";
}

/**
 * Cut every here-document body out of a command. A body is data the agent wrote - a note, a commit message,
 * a python program - and every line of it that starts with the CLI otherwise reads as a run. The measurement
 * script hit this the same evening the classifier shipped (appending a test file whose cases quote the CLI
 * counted as runs), and the classifier hit it minutes later, blocking a NOTES.md append whose text quoted the
 * CLI. The closing delimiter must start its own line; a body with no closing line is cut to the end.
 */
function cutHereDocs(command) {
	let out = "";
	let i = 0;
	let m;
	HEREDOC.lastIndex = 0;
	while ((m = HEREDOC.exec(command)) !== null && m.index >= i) {
		out += command.slice(i, m.index);
		const end = command.indexOf("\n" + m[1], m.index + m[0].length);
		i = end < 0 ? command.length : end + m[1].length + 1;
		HEREDOC.lastIndex = i;
	}
	return out + command.slice(i);
}

/**
 * A shell run of an OpenSpec question the tools already answer, or null when the run is not one of them.
 *
 * Three things in a shell line look like a run and are not one: a quoted pattern quoting the CLI inside a
 * grep (that cost 9 false positives in the measurement this table came from), a here-document body whose
 * lines start with the CLI, and a run that only wants the CLI's own help or version. Only a segment whose
 * command position holds "openspec" is looked at, after the bodies are cut. The answer names the verb, the
 * tool, the action, the arguments read out of the shell line and the call text to use instead. Nothing here
 * runs a process; the tool_call hook in workbench.ts decides to block.
 */
function shellLeak(command) {
	if (typeof command !== "string" || command.indexOf("openspec") < 0) return null;
	const segments = cutHereDocs(command).split(LEAK_SPLIT);
	for (let s = 0; s < segments.length; s++) {
		const seg = splitCommandSegment(segments[s]);
		if (!seg) continue;
		if (seg.verb === "new") {
			if (seg.positional[0] !== "change" || !seg.positional[1]) continue;
			const a1 = { change: seg.positional[1] };
			return { verb: "new change", tool: "openspec_change", action: "new", args: a1, callText: leakCallText("openspec_change", "new", a1), segment: segments[s].trim() };
		}
		if (seg.verb === "spec") {
			if (seg.positional[0] !== "show") continue;
			const a2 = {};
			if (seg.positional[1]) a2.item = seg.positional[1];
			return { verb: "spec show", tool: "openspec_query", action: "spec", args: a2, callText: leakCallText("openspec_query", "spec", a2), segment: segments[s].trim() };
		}
		if (seg.verb === "store") {
			if (seg.positional[0] !== "list") continue;
			return { verb: "store list", tool: "openspec_project", action: "stores", args: {}, callText: leakCallText("openspec_project", "stores", {}), segment: segments[s].trim() };
		}
		if (seg.verb === "init") {
			const a3 = { project: seg.positional[0] || "." };
			return { verb: "init", tool: "openspec_project", action: "init", args: a3, callText: 'openspec_project({ action: "init", project: "' + a3.project + '", confirm: "' + a3.project + '" })', segment: segments[s].trim() };
		}
		const cover = LEAK_COVERED[seg.verb];
		if (!cover) continue;
		const args = {};
		if (cover.positional && seg.positional.length > 0) args[cover.positional] = seg.positional[0];
		if (seg.verb === "status" && seg.flags.change) args.change = seg.flags.change;
		if (seg.verb === "instructions" && seg.flags.change) args.change = seg.flags.change;
		if (cover.flagsInto) {
			Object.keys(cover.flagsInto).forEach((k) => {
				if (seg.flags[k] === undefined) return;
				args[k] = cover.flagsInto[k] === "flag" ? true : String(seg.flags[k]);
			});
		}
		return { verb: seg.verb, tool: cover.tool, action: cover.action, args: args, callText: leakCallText(cover.tool, cover.action, args), segment: segments[s].trim() };
	}
	return null;
}

// ---------------------------------------------------------------------------
// A row ticked by hand (the guard the reader asked for on 2026-11-12)
// ---------------------------------------------------------------------------

// Measured over the three newest transcripts that day: 42 `edit` calls named openspec, 16 of them in `tasks.md`,
// while the tool that closes a row with its evidence was called 9 times. A hand tick is not a smaller version of
// the tool's work - it is the same act with the evidence left out, which is the one defect `openspec_row_close`
// was built to refuse. So the shape is recognised here, purely: the file says whether the row was open, the
// call says whether it is being closed, and the refusal quotes the row's own Verify line.
const TICKED_LINE = /^\s*[-*+]\s+\[[xX]\]\s+(\S.*?)\s*$/;
const OPEN_LINE = /^\s*[-*+]\s+\[\s\]\s+(\S.*?)\s*$/;
const ACTIVE_TASKS = /(?:^|\/)openspec\/changes\/([^/]+)\/tasks\.md$/;

/** The change whose task file a path names, or null: archived changes and other files are nobody's to guard. */
function activeTasksChange(path) {
	const m = ACTIVE_TASKS.exec(String(path || "").replace(/\\/g, "/"));
	return m ? m[1] : null;
}

/** The row identity of a task line: its number when it has one, its title when it does not. */
function rowKey(title) {
	const m = /^(\d+(?:\.\d+)?)[.)\s]/.exec(title);
	return m ? m[1] : title;
}

function tickedByLine(text) {
	const found = new Map();
	for (const line of String(text === undefined || text === null ? "" : text).split("\n")) {
		const m = TICKED_LINE.exec(line);
		if (m) found.set(rowKey(m[1]), m[1]);
	}
	return found;
}

function openByLine(text) {
	const found = new Map();
	for (const line of String(text === undefined || text === null ? "" : text).split("\n")) {
		const m = OPEN_LINE.exec(line);
		if (m) found.set(rowKey(m[1]), m[1]);
	}
	return found;
}

/**
 * Does this tool call tick a row of an active change's `tasks.md` by hand?
 * `event` is pi's `tool_call` (toolName + input); `diskText` is what the file holds now, or null when it cannot
 * be read - and an unreadable file is never treated as a hand tick, because a guess here blocks a real edit.
 * Returns { change, path, ticks: [{id, title, verify}] } or null. An edit that only changes prose passes.
 */
function handTickedRows(event, diskText) {
	const input = (event && event.input) || {};
	const name = String((event && event.toolName) || "").toLowerCase();
	const path = String(input.path || input.file_path || input.filePath || "");
	const change = activeTasksChange(path);
	if (change === null) return null;

	const closing = new Map();
	if (name === "write" || name === "create_file" || name === "write_file") {
		for (const [key, title] of tickedByLine(input.content || "")) closing.set(key, title);
	} else if (name === "edit" || name === "multiedit" || name === "multi_edit" || name === "str_replace_editor") {
		const edits = Array.isArray(input.edits) ? input.edits : [input];
		for (const one of edits) {
			const oldText = (one && one.oldText) || (one && one.old_string) || "";
			const newText = (one && one.newText) || (one && one.new_string) || "";
			const wasOpen = openByLine(oldText);
			for (const [key, title] of tickedByLine(newText)) {
				if (wasOpen.has(key)) closing.set(key, title);
				else if (wasOpen.size === 0 && oldText === "") closing.set(key, title);
			}
		}
	} else {
		return null;
	}
	if (closing.size === 0) return null;
	if (diskText === null || diskText === undefined) return null;

	const rows = parseTasks(diskText);
	const ticks = [];
	for (const key of closing.keys()) {
		const row = rows.find((r) => rowKey(r.title) === key || r.id === key);
		if (!row || row.done) continue;
		ticks.push({ id: row.id, title: row.title, verify: row.verify });
	}
	if (ticks.length === 0) return null;
	return { change: change, path: path, ticks: ticks };
}

// The promise a change makes against the delta it actually holds (row 1.2 of
// archive-refuses-while-a-named-capability-has-no-delta). A proposal names its capabilities under
// New, Modified or Removed Capabilities; a delta is a file at specs/<capability path>/spec.md inside
// the change directory. Measured 2026-11-19: a change whose proposal named agent-tool-review and which
// held no such file was archived through openspec_change in silence - the CLI answered specsUpdated
// false and the wrapper reported nothing - so the promised requirement never reached openspec/specs.
//
// The parse is deliberately plain: a capability line is a bullet under one of those three headings, and
// the name is the first backticked word on it or, failing that, the first run of letters, digits,
// underscore, slash and dash. A capability named nowhere is not checked, so a change that promises no
// spec change is left alone. The reading goes both ways: a delta that no bullet names is reported as
// unpromised, because a spec change nobody promised is worth saying out loud without being refused.
const CAPABILITY_HEADINGS = [/^#{2,4}\s+(new|modified|removed) capabilities\s*$/i];

// A capability name is kebab-case, by this project's own rule for spec path segments, and a nested one carries
// slashes. Found in the audit of 2026-11-19: a proposal that says "Pure refactor: no new capability" and "None."
// under those headings was read as promising two capabilities, because the old parse took the first word of the
// sentence. Requiring the shape the naming rule already states is what tells a promise from a sentence.

function capabilityPromises(proposalText) {
	const named = [];
	let inside = false;
	for (const raw of String(proposalText || "").split("\n")) {
		const line = raw.trim();
		if (CAPABILITY_HEADINGS.some((re) => re.test(line))) { inside = true; continue; }
		if (/^#{1,4}\s/.test(line)) { inside = false; continue; }
		if (!inside || !/^[-*]\s+/.test(line)) continue;
		const body = line.replace(/^[-*]\s+/, "");
		const ticked = body.match(/`([^`]+)`/);
		const lead = ticked ? ticked[1] : (body.match(/^[A-Za-z0-9_\/-]+/) || [""])[0];
		const name = String(lead).trim();
		if (!/^[a-z0-9]+(?:-[a-z0-9]+)*(?:\/[a-z0-9]+(?:-[a-z0-9]+)*)*$/.test(name)) continue;
		if (!named.includes(name)) named.push(name);
	}
	return named;
}

function checkCapabilityDeltas(proposalText, deltaCapabilities) {
	const named = capabilityPromises(proposalText);
	const have = (deltaCapabilities || []).filter(Boolean);
	return {
		named: named,
		missing: named.filter((c) => !have.includes(c)),
		unpromised: have.filter((c) => !named.includes(c)),
	};
}

module.exports = {
	capabilityPromises: capabilityPromises,
	checkCapabilityDeltas: checkCapabilityDeltas,
	composeRowWrites,
	doorNote,
	doorCall,
	doorCrossProblems,
	THREE_DOORS,
	isArtifactPath,
	WRITE_ARTIFACT_ALLOW,
	renderArtifactWrite,
	checkRows,
	checklistReading,
	substitutionMarker,
	markerInParams,
	markerRefusal,
	ARTIFACT_KINDS,
	ARTIFACT_FILES,
	renderAddRow,
	parseGroups,
	ACTIONS: ACTIONS,
	goalLine,
	MAX_BATCH_CALLS: MAX_BATCH_CALLS,
	WRITE_ACTIONS: WRITE_ACTIONS,
	isReadOnlyAction: isReadOnlyAction,
	batchLabel: batchLabel,
	composeBatch: composeBatch,
	changeNameProblem: changeNameProblem,
	buildArgv: buildArgv,
	fillsRoot: fillsRoot,
	parseTasks: parseTasks,
	countRows: countRows,
	findRow: findRow,
	renderClose: renderClose,
	compareVersions: compareVersions,
	stateAnswer: stateAnswer,
	WRITE_ALLOW: WRITE_ALLOW,
	isWritablePath: isWritablePath,
	rootState: rootState,
	interpretRun: interpretRun,
	requirementAnswered: requirementAnswered,
	changeAbout: changeAbout,
	CHANGE_ABOUT_MAX: CHANGE_ABOUT_MAX,
	cutWords: cutWords,
	specTitles: specTitles,
	titleListAnswer: titleListAnswer,
	readAsSynonym: readAsSynonym,
	NOTE_LABEL: NOTE_LABEL,
	nearest: nearest,
	shellLeak: shellLeak,
	handTickedRows: handTickedRows,
	activeTasksChange: activeTasksChange,
	rowKey: rowKey,
	WORK_FILE: WORK_FILE,
	GOAL_STATES: GOAL_STATES,
	parseWork: parseWork,
	staleWorkEntries: staleWorkEntries,
	renderWork: renderWork,
	shareOf: shareOf,
	nextTask: nextTask,
	preflightRows: preflightRows,
	rowRefs: rowRefs,
	chooseChange: chooseChange,
	rowNote: rowNote,
	cutRowList: cutRowList,
	rowListOmission: rowListOmission,
	questionOutstanding: questionOutstanding,
	pushHand: pushHand,
	pushChoose: pushChoose,
	briefingText: briefingText,
	goalAgeText: goalAgeText,
	quietBriefingText: quietBriefingText,
	cutHereDocs: cutHereDocs,
	CREATES_ROOT: ["init"],
};
