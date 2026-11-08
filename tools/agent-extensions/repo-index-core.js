// The verb table behind the repo-index tool: what the agent may ask, and exactly which
// ripwire CLI arguments that becomes. Pure on purpose - no pi types, no file writes, no
// child processes - so `node --test` can hold all of it. The extension is glue over this.
//
//   node --test tools/agent-extensions/
//
// Two rules the tests hold:
//   * a verb answers with argv built only from flags ripwire's own --help declares;
//   * a wrong verb, a missing argument or an argument the verb does not take is refused
//     with words, and produces no argv at all.

"use strict";

// Verbs that answer "what is here, what touches what, what is it worth". The names are the
// agent's, the flags are ripwire's.
const READ_VERBS = {
	// orientation
	orientation: { flag: "--for", args: { task: "value" }, want: ["task"] },
	task_command: { flag: "--help-task", args: { task: "value" }, want: ["task"] },
	file_map: { flag: "--tree", args: {}, want: [] },
	docs_recall: { flag: "--recall", args: { task: "value" }, want: ["task"] },
	interface_impls: { flag: "--lego", args: { type: "value" }, want: ["type"] },
	imitate: { flag: "--exemplar", args: { task: "value" }, want: ["task"] },
	// symbols and their neighbourhood
	symbol: { flag: "--around", args: { symbol: "value", depth: { flag: "--around-depth", kind: "number" }, fanout: { flag: "--around-fanout", kind: "number" } }, want: ["symbol"] },
	callers: { flag: "--callers", args: { symbol: "value" }, want: ["symbol"] },
	callees: { flag: "--callees", args: { symbol: "value" }, want: ["symbol"] },
	uses: { flag: "--uses", args: { symbol: "value" }, want: ["symbol"] },
	locate_name: { flag: "--whereis", args: { name: "value" }, want: ["name"] },
	line_context: { flag: "--at", args: { location: "value" }, want: ["location"] },
	definitions: { flag: "--defs", args: { names: "value" }, want: ["names"] },
	doc_mentions: { flag: "--mentions", args: { symbol: "value" }, want: ["symbol"] },
	// Both of these carry an OPTIONAL value: bare --owners is the whole bus factor, bare
	// --cochange is the whole co-change table. The renderer emits the bare flag when the
	// verb's one plain argument is absent.
	people: { flag: "--owners", args: { symbol: "value" }, want: [] },
	cochange: { flag: "--cochange", args: { file: "value" }, want: [] },
	call_path: { flag: "--path", args: { endpoints: "value" }, want: ["endpoints"] },
	join_symbols: { flag: "--connect", args: { symbols: "value" }, want: ["symbols"] },
	graph_query: { flag: "--graph-query", args: { expr: "value" }, want: ["expr"] },
	external_surface: { flag: "--external-surface", args: {}, want: [] },
	// what a change is worth
	reach: { flag: "--impact", args: { symbol: "value" }, want: ["symbol"] },
	affected_tests: { flag: "--affected", args: { symbol: "value" }, want: ["symbol"] },
	deletable: { flag: "--safe-delete", args: { symbol: "value" }, want: ["symbol"] },
	check_claim: { flag: "--verify", args: { claim: "value" }, want: ["claim"] },
	// reading text and bodies
	trace: { flag: "--from-trace", args: { file: "value" }, want: ["file"] },
	variable_flow: { flag: "--slice", args: { symbol: "value", flow: { flag: "--slice-flow", kind: "value" }, depth: { flag: "--slice-depth", kind: "number" } }, want: ["symbol"] },
	outline: { flag: "--outline", args: { symbol: "value" }, want: ["symbol"] },
	search: { flag: "--grep", args: { pattern: "value", scope: { flag: "--grep-scope", kind: "value" }, context: { flag: "--grep-context", kind: "number" } }, want: ["pattern"] },
	// one call, many lookups
	sweep: { flag: "--batch", args: { file: "value" }, want: ["file"] },
};

// Verbs that change code. Everything here is addressed: a definition, an address, a line seed.
const EDIT_VERBS = {
	replace_body: { flag: "--replace-symbol-body", args: { symbol: "value", payload: { flag: "--edit-payload", kind: "stdin" }, target_file: { flag: "--edit-target-file", kind: "value" }, skip_post_check: { flag: "--no-post-check", kind: "bool" } }, want: ["symbol", "payload"] },
	insert_before: { flag: "--insert-before-symbol", args: { symbol: "value", payload: { flag: "--edit-payload", kind: "stdin" }, target_file: { flag: "--edit-target-file", kind: "value" }, skip_post_check: { flag: "--no-post-check", kind: "bool" } }, want: ["symbol", "payload"] },
	insert_after: { flag: "--insert-after-symbol", args: { symbol: "value", payload: { flag: "--edit-payload", kind: "stdin" }, target_file: { flag: "--edit-target-file", kind: "value" }, skip_post_check: { flag: "--no-post-check", kind: "bool" } }, want: ["symbol", "payload"] },
};

// Shape knobs any answer may ask for. Kept separate from the verbs so a verb cannot grow
// silently and so the tests can tell "verb flag" from "shape flag".
const SHAPE_FLAGS = {
	rank_top: { flag: "--top-k", kind: "number" },
	token_budget: { flag: "--token-budget", kind: "value" },
	max_tokens: { flag: "--max-tokens", kind: "number" },
	limit: { flag: "--limit", kind: "number" },
	offset: { flag: "--offset", kind: "number" },
	rank_by: { flag: "--rank-by", kind: "value" },
	order: { flag: "--order", kind: "value" },
	adaptive: { flag: "--adaptive", kind: "bool" },
	detail: { flag: "--detail", kind: "bool" },
	signatures_only: { flag: "--signatures-only", kind: "bool" },
	no_route: { flag: "--no-route", kind: "bool" },
	no_mention_boost: { flag: "--no-mention-boost", kind: "bool" },
	sections: { flag: "--sections", kind: "value" },
	handles: { flag: "--handles", kind: "bool" },
	machine: { flag: "--json", kind: "bool" },
	no_post_check: { flag: "--no-post-check", kind: "bool" },
};

const VERB_KIND = { read: READ_VERBS, edit: EDIT_VERBS };

function verbNames(kind) {
	return Object.keys(kind === "edit" ? EDIT_VERBS : READ_VERBS);
}

function lookup(verb) {
	if (Object.prototype.hasOwnProperty.call(READ_VERBS, verb)) return { verb, spec: READ_VERBS[verb], kind: "read" };
	if (Object.prototype.hasOwnProperty.call(EDIT_VERBS, verb)) return { verb, spec: EDIT_VERBS[verb], kind: "edit" };
	return null;
}

function refuse(reason, help) {
	return { ok: false, reason, help };
}

/**
 * Build the ripwire argv for one call.
 *
 * @param {{verb: string, args?: object, shape?: object, path?: string}} request
 * @returns {{ok: true, argv: string[], kind: string} | {ok: false, reason: string, help?: string[]}}
 */
function buildArgv(request) {
	const found = lookup(request && request.verb);
	if (!found) {
		return refuse(
			`unknown verb "${String(request && request.verb)}"`,
			verbNames("read").concat(verbNames("edit")).sort(),
		);
	}
	const { spec, kind, verb } = found;
	const args = request.args || {};
	const shape = request.shape || {};

	if (kind === "edit" && args.payload === "") {
		return refuse("an empty payload is refused: it must never be read as deleting a definition");
	}
	const missing = spec.want.filter((name) => args[name] === undefined || args[name] === "");
	if (missing.length) {
		return refuse(
			`verb "${verb}" needs ${missing.map((m) => `"${m}"`).join(", ")}`,
			Object.keys(spec.args),
		);
	}

	// The repository is part of the request, not an ambient: the caller (the extension) resolves
	// the working directory and says which tree the answer is about.
	if (typeof request.path !== "string" || request.path === "") {
		return refuse("a repository path is required");
	}
	let stdin;
	const argv = [request.path];
	// A verb with no arguments is a switch: the CLI flag is the whole request.
	if (Object.keys(spec.args).length === 0) argv.push(spec.flag);

	// A table bug is refused before any call: plain-string arguments all wear the verb's own
	// flag, so a verb may declare at most one of them.
	const plain = Object.entries(spec.args).filter(([, d]) => d === "value" || d === "file").map(([n]) => n);
	if (plain.length > 1) {
		return refuse(`verb "${verb}" puts ${plain.length} arguments (${plain.join(", ")}) on one flag ${spec.flag}`);
	}
	const allowed = new Set([...Object.keys(spec.args), ...Object.keys(SHAPE_FLAGS)]);
	for (const given of Object.keys(args)) {
		if (!Object.prototype.hasOwnProperty.call(spec.args, given)) {
			return refuse(`verb "${verb}" does not take "${given}"`, Object.keys(spec.args));
		}
	}

	for (const [name, decl] of Object.entries(spec.args)) {
		const value = args[name];
		if (value === undefined || value === "") {
			// The verb's one plain argument is its carrier: absent but allowed, the flag goes
			// out bare (--owners, --cochange). A required one was refused above.
			if (typeof decl === "string" && plain.length === 1 && name === plain[0]) argv.push(spec.flag);
			continue;
		}
		const isPlain = typeof decl === "string";
		const flag = isPlain ? spec.flag : decl.flag;
		const kindOfArg = isPlain ? decl : decl.kind;
		if (kindOfArg === "bool") {
			if (value === true) argv.push(flag);
			continue;
		}
		if (kindOfArg === "stdin") {
			if (typeof value !== "string") return refuse(`"${name}" must be the text to pipe, got ${typeof value}`);
			stdin = value;
			argv.push(`${flag}=-`); // the CLI reads the exact bytes from stdin
			continue;
		}
		if (kindOfArg === "number") {
			if (!Number.isInteger(Number(value)) || Number(value) < 0) {
				return refuse(`"${name}" must be a whole number, got "${value}"`);
			}
			argv.push(`${flag}=${Number(value)}`);
			continue;
		}
		// "value" and "file" travel as `--flag=value`, exactly the spelling ripwire's own
		// --help documents, and as one argv element so no shell quoting is ever involved.
		argv.push(`${flag}=${value}`);
	}

	for (const [name, on] of Object.entries(shape)) {
		if (!Object.prototype.hasOwnProperty.call(SHAPE_FLAGS, name)) {
			return refuse(`"${name}" is not a shape knob`, Object.keys(SHAPE_FLAGS));
		}
		const knob = SHAPE_FLAGS[name];
		if (on === undefined || on === false || on === "") continue;
		if (knob.kind === "bool") argv.push(knob.flag);
		else if (knob.kind === "number") {
			if (!Number.isInteger(Number(on)) || Number(on) < 0) return refuse(`"${name}" must be a whole number`);
			argv.push(`${knob.flag}=${Number(on)}`);
		} else argv.push(`${knob.flag}=${String(on)}`);
	}

	// No flag goes on the wire twice: a verb argument and a shape knob that name the same
	// flag are a caller's mistake, not something to guess about.
	const counts = new Map();
	for (const token of argv.slice(1)) {
		const key = token.split("=")[0];
		if (!key.startsWith("--")) continue;
		counts.set(key, (counts.get(key) || 0) + 1);
	}
	for (const [flag, times] of counts) {
		if (times > 1) return refuse(`flag ${flag} was asked for twice`);
	}
	// stdin is the text the caller must pipe: a payload never travels as a command-line
	// argument, so quoting and argument-length limits stay out of the picture.
	return { ok: true, argv, kind, stdin, allowedArgs: [...allowed] };
}

/** The flags a verb's own arguments carry (object form names its flag explicitly). */
function argFlags(spec) {
	return Object.values(spec.args)
		.filter((a) => a && typeof a === "object" && a.flag)
		.map((a) => a.flag);
}

/** Every flag name this module can put on the wire, for the "no invented flags" test. */
function allFlags() {
	const flags = new Set();
	for (const table of [READ_VERBS, EDIT_VERBS]) {
		for (const spec of Object.values(table)) {
			flags.add(spec.flag);
			for (const f of argFlags(spec)) flags.add(f);
		}
	}
	for (const knob of Object.values(SHAPE_FLAGS)) flags.add(knob.flag);
	flags.add("--no-post-check"); // an edit verb carries it through its own argument
	return [...flags].sort();
}


// ---------------------------------------------------------------------------
// The size bound of an answer (design D8). The ceiling is handed in by the caller -
// the extension owns the number, the module owns what a cut looks like.
// ---------------------------------------------------------------------------

const DROP_TAIL = " \u2026 the tail is missing; page it (--limit, --top-k, --sections) or narrow the verb";

/** Cut a UTF-8 string at a byte budget without splitting a character. */
function utf8Cut(text, byteBudget) {
	const buf = Buffer.from(text, "utf8");
	let end = Math.min(Math.max(0, byteBudget), buf.length);
	while (end > 0 && (buf[end] & 0xc0) === 0x80) end -= 1; // step back off a continuation byte
	const head = buf.subarray(0, end).toString("utf8");
	return { text: head, bytes: Buffer.byteLength(head, "utf8") };
}

/**
 * Keep an answer inside a byte ceiling, or say exactly what was dropped.
 *
 * @param {{text: string, ceilingBytes: number}} request
 * @returns {object} ok:true with text/bytes/ceiling/droppedBytes/notice, or ok:false with a reason
 */
function truncateAnswer(request) {
	const text = request && request.text;
	const ceiling = request && request.ceilingBytes;
	if (typeof text !== "string") return refuse('truncate: "text" must be a string');
	if (!Number.isInteger(ceiling) || ceiling < 1) {
		return refuse("truncate: the ceiling must be a positive whole number of bytes, got " + JSON.stringify(ceiling));
	}
	const full = Buffer.byteLength(text, "utf8");
	if (full <= ceiling) return { ok: true, text, bytes: full, keptBytes: full, ceiling, droppedBytes: 0, notice: null };

	// The notice is inside the budget, not bolted on after it: whatever comes back from here
	// is no bigger than the ceiling the caller promised.
	const noticeFor = (keptBytes) => "\u2026 " + (full - keptBytes) + " B dropped of " + full + " B, " + keptBytes + " B kept" + DROP_TAIL;
	const separator = 1; // the newline in front of the notice
	let kept = ceiling - separator - Buffer.byteLength(noticeFor(0), "utf8");
	for (let attempt = 0; attempt < 6; attempt += 1) {
		const cut = utf8Cut(text, kept);
		const notice = noticeFor(cut.bytes);
		const total = cut.bytes + separator + Buffer.byteLength(notice, "utf8");
		if (total <= ceiling) {
			return {
				ok: true,
				text: cut.text + "\n" + notice,
				bytes: total, // what the caller may hand out, notice included
				keptBytes: cut.bytes, // the answer proper, notice excluded
				ceiling,
				droppedBytes: full - cut.bytes,
				notice,
			};
			// keptBytes + droppedBytes is always the whole answer the CLI gave.
		}
		kept -= total - ceiling;
	}
	return refuse("truncate: a ceiling of " + ceiling + " B cannot hold both an answer and the line that says it was cut");
}
module.exports = { buildArgv, allFlags, verbNames, lookup, truncateAnswer, utf8Cut, READ_VERBS, EDIT_VERBS, SHAPE_FLAGS };
