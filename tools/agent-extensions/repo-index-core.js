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

const crypto = require("node:crypto");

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
	// The cycle the edit verbs need: a floor to measure against, then only what got worse.
	// `--quality-delta` carries its optional revision pair on its own flag, the way `--owners` does.
	quality_baseline: { flag: "--quality-baseline", args: {}, want: [] },
	quality_delta: { flag: "--quality-delta", args: { rev: "value", kinds: { flag: "--quality-kinds", kind: "value" }, scope: { flag: "--scope", kind: "value" } }, want: [] },
	// reading text and bodies
	trace: { flag: "--from-trace", args: { file: "value" }, want: ["file"] },
	variable_flow: { flag: "--slice", args: { symbol: "value", flow: { flag: "--slice-flow", kind: "value" }, depth: { flag: "--slice-depth", kind: "number" } }, want: ["symbol"] },
	outline: { flag: "--outline", args: { symbol: "value" }, want: ["symbol"] },
	fetch_body: { flag: "--expand", args: { names: "value" }, want: ["names"] },
	search: { flag: "--grep", args: { pattern: "value", scope: { flag: "--grep-scope", kind: "value" }, context: { flag: "--grep-context", kind: "number" } }, want: ["pattern"] },
	// No --batch verb here on purpose: since 0.6.10 the flag reads a batch FILE, and the tool already
	// answers a list of lookups in one turn through its own `calls` array, which needs no temp file.
};

// Verbs that change code. Everything here is addressed: a definition, an address, a line seed.
const EDIT_VERBS = {
	replace_body: { flag: "--replace-symbol-body", args: { symbol: "value", payload: { flag: "--edit-payload", kind: "stdin" }, target_file: { flag: "--edit-target-file", kind: "value" }, skip_post_check: { flag: "--no-post-check", kind: "bool" } }, want: ["symbol", "payload"] },
	insert_before: { flag: "--insert-before-symbol", args: { symbol: "value", payload: { flag: "--edit-payload", kind: "stdin" }, target_file: { flag: "--edit-target-file", kind: "value" }, skip_post_check: { flag: "--no-post-check", kind: "bool" } }, want: ["symbol", "payload"] },
	insert_after: { flag: "--insert-after-symbol", args: { symbol: "value", payload: { flag: "--edit-payload", kind: "stdin" }, target_file: { flag: "--edit-target-file", kind: "value" }, skip_post_check: { flag: "--no-post-check", kind: "bool" } }, want: ["symbol", "payload"] },
};

/**
 * Which verbs ripwire answers in JSON, measured per verb by a live call against the installed build
 * (`node tools/measure/ripwire-0610-contract.mjs`, ripwire 0.6.10 built_from=fc0e35967, 2026-11-08).
 * The rest answer in text and say so by refusing the flag, so a caller asking for machine output on
 * one of them would get no answer at all - the knob is dropped here and the drop is reported.
 */
const JSON_ANSWERED = new Set([
	"orientation", "callers", "callees", "definitions", "reach", "quality_delta",
]);

/**
 * Which verbs page, read off ripwire's own refusal (it names the whole set when handed --limit it
 * does not read). --limit on the others is not ignored: the CLI exits 1 and the answer is lost.
 */
const PAGED = new Set([
	"orientation", "file_map", "interface_impls", "callers", "callees", "uses", "locate_name",
	"definitions", "doc_mentions", "people", "cochange", "graph_query", "external_surface",
	"reach", "deletable", "search",
]);

/**
 * Which verbs lose the whole answer when --top-k is handed to them: ripwire exits 1. Probed verb
 * by verb with --top-k=2 against ripwire 0.6.10 built_from=fc0e35967 on 2026-11-08, the same
 * evening a live request for shape.rank_top on verb search came back "REFUSED (exit 1)". The
 * other verbs either honour the knob (orientation, outline, fetch_body, line_context, docs_recall,
 * imitate) or answer anyway and say "--top-k is not read by ..." in the text (symbol, trace,
 * variable_flow, interface_impls, join_symbols, affected_tests) - only the exit-1 set is dropped.
 */
const TOP_K_REFUSED = new Set([
	"callers", "callees", "uses", "definitions", "reach", "search", "file_map", "people",
	"cochange", "locate_name", "doc_mentions", "deletable", "external_surface", "call_path",
	"check_claim", "quality_baseline",
]);

/** A knob this verb does not read, said in one line instead of paid for with a failed call. The verb needs no
 * argument of its own: the flag it carries is the verb's name on the wire, and that is what the line names. */
function droppedKnob(name, flag) {
	if (name === "rank_top") {
		return `rank_top: --top-k is refused by ${flag} on this ripwire - bound the answer with limit, offset or token_budget instead`;
	}
	if (name === "machine") {
		return `machine: ${flag} answers in text on this ripwire (JSON is ${[...JSON_ANSWERED].join(", ")}) - the text is below, no knob needed`;
	}
	return `${name}: ${flag} has no page to walk on this ripwire - bound the answer with top_k or max_tokens instead`;
}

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
	// The repository's own cache path, named on every call: a reboot or a /tmp clean-up must not make
	// the next question pay for the parse again (design D1).
	if (request.cache !== undefined && request.cache !== null && request.cache !== "") {
		if (typeof request.cache !== "string" || request.cache.charAt(0) !== "/") {
			return refuse("cache path must be an absolute path, got " + JSON.stringify(request.cache));
		}
	}
	let stdin;
	const argv = [request.path];
	if (request.cache) argv.push("--cache=" + request.cache);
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

	const dropped = [];
	for (const [name, on] of Object.entries(shape)) {
		if (!Object.prototype.hasOwnProperty.call(SHAPE_FLAGS, name)) {
			return refuse(`"${name}" is not a shape knob`, Object.keys(SHAPE_FLAGS));
		}
		const knob = SHAPE_FLAGS[name];
		if (on === undefined || on === false || on === "") continue;
		// Two knobs ripwire reads only for some verbs. They are dropped and named, not sent: on the
		// verbs that do not read them the CLI either exits 1 (the answer is lost) or answers in a
		// shape the caller did not ask for. Which verbs read which is measured, not guessed.
		if (name === "machine" && !JSON_ANSWERED.has(verb)) {
			dropped.push(droppedKnob(name, spec.flag));
			continue;
		}
		if (name === "rank_top" && TOP_K_REFUSED.has(verb)) {
			dropped.push(droppedKnob(name, spec.flag));
			continue;
		}
		if ((name === "limit" || name === "offset") && !PAGED.has(verb)) {
			dropped.push(droppedKnob(name, spec.flag));
			continue;
		}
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
	return { ok: true, argv, kind, stdin, allowedArgs: [...allowed], dropped };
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
	flags.add("--cache"); // neither a verb flag nor a shape knob: the module adds it to every call
	flags.add("--no-post-check"); // an edit verb carries it through its own argument
	return [...flags].sort();
}


// ---------------------------------------------------------------------------
// Where a repository's index lives (design D1). TMPDIR is not a home: a reboot or a /tmp clean-up
// throws the artifact away and the next question pays for the parse again - measured on this
// repository at 95-98 s cold against 180 ms warm, 4 731 878 B for the artifact of one root. The key
// is the repository root: one daemon serves many projects, and every root owns one artifact. ripwire
// refuses a --cache whose parent directory is missing (measured 2026-11-08: it names the directory
// instead of losing the cache silently), so making the directory belongs to the caller and naming
// the path belongs to here.
// ---------------------------------------------------------------------------

const CACHE_HOME_SUBDIR = ".cache/pibot-ripwire";
const CACHE_KEY_HEX = 15; // 60 bits of a sha256 over the root: two roots sharing a path is not a practical worry

/**
 * The cache path of one repository root.
 *
 * @param {string} root absolute repository root - the key
 * @param {{home?: string, cacheDir?: string, mustNotContain?: string[]}} [options]
 * @returns {{ok: true, path: string, dir: string, key: string, root: string} | {ok: false, reason: string}}
 */
function cachePathFor(root, options) {
	const opts = options || {};
	if (typeof root !== "string" || root.trim() === "") return refuse("cache: the repository root is the key, and it is missing");
	if (root.charAt(0) !== "/") return refuse("cache: the key must be an absolute repository root, got " + JSON.stringify(root));
	const home = typeof opts.home === "string" ? opts.home : process.env.HOME || "";
	const named = typeof opts.cacheDir === "string" && opts.cacheDir !== "";
	const dir = named ? opts.cacheDir : home !== "" ? home + "/" + CACHE_HOME_SUBDIR : "";
	if (dir === "" || dir.charAt(0) !== "/") return refuse("cache: there is no absolute directory to hold the index (name cacheDir or set HOME)");
	// Only the default is guarded against a temp tree: a caller naming a directory under one made that
	// choice out loud, and arguing twice would leave it with no cache at all.
	if (!named && /(^|\/)tmp(\/|$)/.test(dir)) return refuse("cache: " + dir + " sits under a directory named tmp, and an index there dies with it; name cacheDir outside one");
	const trimmed = root.replace(/\/+$/, "");
	const key = crypto.createHash("sha256").update(trimmed, "utf8").digest("hex").slice(0, CACHE_KEY_HEX);
	const file = dir.replace(/\/+$/, "") + "/" + key + ".idx";
	for (const inside of opts.mustNotContain || []) {
		const base = typeof inside === "string" ? inside.replace(/\/+$/, "") : "";
		if (base !== "" && (file === base || file.startsWith(base + "/"))) {
			return refuse("cache: " + file + " would land inside " + base + ", a tree this tool does not write into");
		}
	}
	return { ok: true, path: file, dir: dir, key: key, root: trimmed };
}

/**
 * How a call names a wait it was told about beforehand (design D3). The bound is an argument, so a
 * test crosses it on milliseconds instead of sitting through the production wait. The line asserts
 * only that the bound was crossed - which is why it never has to be right about why the answer was
 * slow, and cannot lie about a hang.
 *
 * @param {{elapsedMs: number, boundMs: number, cachePath?: string}} request
 * @returns {string} one note line, or "" when the call stayed inside the bound
 */
/** A span a note may print without pretending at precision: seconds from a second up, ms below. */
function prettySpan(ms) {
	return ms >= 1000 ? (ms / 1000).toFixed(1) + " s" : Math.round(ms) + " ms";
}

function coldParseNotice(request) {
	const took = Number(request && request.elapsedMs);
	const bound = Number(request && request.boundMs);
	if (!Number.isFinite(took) || !Number.isFinite(bound) || bound < 0 || took <= bound) return "";
	const cache = request && typeof request.cachePath === "string" && request.cachePath !== ""
		? " The cache this call used is " + request.cachePath + "."
		: "";
	return "note: this answer took " + prettySpan(took) + ", past the " + prettySpan(bound)
		+ " bound this tool was given. If the index for that cache had not been built yet, that build is where the time went; the next call on the same cache answers in a fraction of it, and if it does not, the cache path is what to look at." + cache;
}

// The bound a first call honours while it waits for the warming this process started. One copy
// lives here; the extension reads PIBOT_RIPWIRE_WARM_WAIT_MS over it. Twelve seconds is the number
// measured 2026-11-09: a cold parse of this repository on an idle machine ran 19.4 s, and a call that
// waits should learn it gave up before the parse would have finished anyway.
const DEFAULT_WARM_WAIT_MS = 12000;

/**
 * The one line that says what this process did about warming the index (design D2). The glue states
 * it once per process, in the first answer that can carry it: the fact is about the process, and an
 * agent reading an unexpectedly slow answer is exactly where it belongs.
 *
 * Since the change first-index-call-waits-for-warm the first call is no longer free of the warming:
 * it waits for it up to the bound, then answers from the warm cache. The sentence names that bound,
 * because a reader watching the first call for ten seconds has to be told what is being waited for.
 *
 * @param {{state: string, pid?: number|null, cachePath?: string, boundMs?: number}} request
 */
function warmNotice(request) {
	const state = request && request.state;
	if (state === "off") return "note: index warming is switched off for this process (PIBOT_RIPWIRE_WARM=0), so the first call on a cold cache pays the parse.";
	if (state !== "started") return "";
	const pid = request.pid ? " pid " + request.pid + "," : "";
	const cache = typeof request.cachePath === "string" && request.cachePath !== "" ? " cache " + request.cachePath : "";
	const bound = request.boundMs && request.boundMs > 0 ? request.boundMs : DEFAULT_WARM_WAIT_MS;
	return "note: this process started warming its own repository index in the background at activation," + pid + " and the first call on that root waits for it up to " + prettySpan(bound) + "; a call whose wait runs out refuses and names the warming process" + cache + ".";
}

/**
 * What a call says when the warming it waited for did not deliver a warm cache. Five parts the
 * caller has to be able to act on: the action it gave up on, the cache path, the warming's pid, the
 * time waited, and the fact that no parse was started. A refusal that hides which of them it dropped
 * is the mistake this module already made once with a missing ripwire binary, and the same rule
 * answers it here: name the parts, do not guess on the caller's behalf.
 *
 * @param {{action: string, outcome: string, pid?: number|null, cachePath?: string, waitedMs?: number, exitCode?: number|null}} request
 */
function warmWaitNotice(request) {
	const r = request || {};
	const action = r.action ? String(r.action) : "the call";
	const pid = r.pid ? "pid " + r.pid : "a warmer whose pid ripwire did not report";
	const cache = typeof r.cachePath === "string" && r.cachePath !== "" ? ", cache " + r.cachePath : "";
	const waited = typeof r.waitedMs === "number" ? "waited " + prettySpan(r.waitedMs) : "waited as long as it was allowed";
	if (r.outcome === "died") {
		const code = typeof r.exitCode === "number" && r.exitCode !== 0 ? " exit " + r.exitCode : " no exit code";
		return "note: the background warming (" + pid + cache + ") died with" + code + " - " + waited +
			". This call ran the index itself instead of waiting again, so the cache is being filled as it answers.";
	}
	if (r.outcome === "lost-the-wait") {
		return "note: the background warming (" + pid + cache + ") is still running - " + waited +
			". This call ran the index itself rather than refuse, so a second parse is now in flight for the same cache.";
	}
	if (r.outcome === "refuse-after-death") {
		return "REFUSED: " + action + " found the index warming had died (" + pid + cache + ", " + waited +
			"), and only one call per process may re-run the parse itself. No parse was started for this call; retry it and the next one warms the index on its own.";
	}
	return "REFUSED: " + action + " gave up waiting for the index to warm (" + pid + cache + ", " + waited +
		"), and no parse was started. Retry the call - the warming may have finished - or lower the bound with PIBOT_RIPWIRE_WARM_WAIT_MS.";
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
// ---- The version story (row 4.1). Design D4: "newer" is a revision comparison, not a version
// comparison. The install can sit ahead of the release tag and behind the branch in the same
// breath, and only two rev-list counts say so out loud.

/** The CLI's own line, e.g. `ripwire 0.6.9 (Release, GNU 13.3.0, built_from=b059ac593)`. */
function parseInstalledVersion(text) {
	const line = String(text === undefined || text === null ? "" : text).split("\n")[0].trim();
	if (line === "") return refuse("state: the installed binary wrote nothing to name its version");
	const version = line.match(/(\d+\.\d+\.\d+[0-9A-Za-z.+-]*)/);
	const builtFrom = line.match(/built_from=([0-9a-f]{7,40})/);
	if (!version && !builtFrom) return refuse("state: cannot read a version or a build revision out of " + JSON.stringify(line));
	return { ok: true, line, version: version ? version[1] : null, builtFrom: builtFrom ? builtFrom[1] : null };
}

/** Tag lines from `git for-each-ref --format=%(refname:short) %(creatordate:iso-strict)`, newest first.
 *  A tag name cannot hold a space (git check-ref-format forbids it), so the first space divides. */
function parseTagList(text) {
	return String(text === undefined || text === null ? "" : text)
		.split("\n")
		.map((line) => line.trim())
		.filter((line) => line !== "")
		.map((line) => {
			const space = line.indexOf(" ");
			return space === -1 ? { tag: line, date: null } : { tag: line.slice(0, space), date: line.slice(space + 1).trim() };
		});
}

/** `HEAD 3e5f1a2\t2026-11-05T23:52:10-05:00`. */
function parseHeadLine(text) {
	const line = String(text === undefined || text === null ? "" : text).split("\n")[0].trim();
	if (line === "") return refuse("state: the clone answered nothing about its HEAD");
	const parts = line.split(/\s+/);
	if (!/^[0-9a-f]{7,40}$/.test(parts[0])) return refuse("state: expected a revision at the start of " + JSON.stringify(line));
	return { ok: true, sha: parts[0], date: parts.slice(1).join(" ") || null };
}

/**
 * The arithmetic, stated from the installed build's side of the pair: `ahead` commits are ones the
 * build has and the reference lacks, `behind` ones the other way. Both non-zero means diverged.
 */
function versionGap(ahead, behind) {
	const a = Number(ahead);
	const b = Number(behind);
	if (!Number.isInteger(a) || !Number.isInteger(b) || a < 0 || b < 0) {
		return refuse("state: ahead and behind must be non-negative whole numbers, got " + JSON.stringify([ahead, behind]));
	}
	let relation = "diverged";
	if (a === 0 && b === 0) relation = "equal";
	else if (a === 0) relation = "behind";
	else if (b === 0) relation = "ahead";
	return { ok: true, ahead: a, behind: b, relation };
}

/** `git -C <clone> rev-list --count <from>..<to>` — the command behind one of the two counts. */
function revCountCommand(clone, from, to) {
	if (typeof clone !== "string" || clone === "") return refuse("state: a clone directory is required");
	if (typeof from !== "string" || from === "" || typeof to !== "string" || to === "") {
		return refuse("state: a rev-list count needs two revisions, got " + JSON.stringify([from, to]));
	}
	return { ok: true, binary: "git", argv: ["-C", clone, "rev-list", "--count", from + ".." + to] };
}

/**
 * The read-only steps of one state answer, in the order the tool runs them. `fetch: false` drops the
 * one step that can reach the network, so a test (or an offline machine) still gets the local story.
 */
function stateCommands(request) {
	const clone = request && request.clone;
	if (typeof clone !== "string" || clone === "") return refuse("state: a clone directory is required");
	const steps = [];
	steps.push({ id: "version", binary: "cli", argv: ["--version"] });
	if (!(request && request.fetch === false)) {
		steps.push({ id: "fetch", binary: "git", argv: ["-C", clone, "fetch", "--tags", "--quiet"], writes: "tags and refs in the clone, nothing in a working tree" });
	}
	steps.push({ id: "head", binary: "git", argv: ["-C", clone, "log", "-1", "--format=%H %cd", "--date=iso-strict", "HEAD"] });
	steps.push({ id: "tags", binary: "git", argv: ["-C", clone, "for-each-ref", "--sort=-creatordate", "--format=%(refname:short) %(creatordate:iso-strict)", "refs/tags"] });
	return { ok: true, clone, fetch: !(request && request.fetch === false), steps };
}

/** How a gap reads in one line, with the counts kept visible. */
function gapLine(label, gap) {
	if (!gap || !gap.ok) return label + ": unknown (" + (gap && gap.reason ? gap.reason : "the counts did not arrive") + ")";
	if (gap.relation === "equal") return label + ": the same revision";
	return label + ": " + gap.relation + " (" + gap.ahead + " ahead, " + gap.behind + " behind)";
}

/**
 * The answer as prose over the same object `details.state` carries. A part that could not be reached
 * is named by its step id and never guessed at (row 4.2); the rest of the story is still reported.
 */
function formatState(state) {
	const lines = [];
	const shown = (value, why) => (value === null || value === undefined || value === "" ? "unknown (" + (why || "not read") + ")" : String(value));
	lines.push("installed ripwire " + shown(state.installedVersion, "the binary answered nothing") + ", built from " + shown(state.installedRevision, "the version line carries no built_from"));
	lines.push("clone " + state.clone + " HEAD " + shown(state.cloneHead, state.fetchFailed ? "git could not read the clone" : "not read") + (state.cloneDate ? " dated " + state.cloneDate : ""));
	lines.push("newest tag " + shown(state.latestTag, "the clone holds no tags") + (state.latestTagDate ? " dated " + state.latestTagDate : ""));
	lines.push(gapLine("installed vs clone HEAD", state.gapToHead));
	lines.push(gapLine("installed vs " + shown(state.latestTag, "no tag"), state.gapToTag));
	// Row 4.2: the languages ripwire parses, in the one place a session goes to ask what the index is. The
	// alternative was a sentence in every tool description - paid once per prompt forever; a state answer is
	// paid by the call that asked. What a refusal counted for one root is already in the refusal itself.
	const families = new Set(PARSABLE_LANGUAGES.map((entry) => entry.language)).size;
	lines.push(`parses ${families} languages over ${PARSABLE_BY_EXTENSION.size} file extensions; a root holding none of them is refused by repo_read and repo_edit before the spawn`);
	if (state.unreachable && state.unreachable.length) {
		lines.push("not reached: " + state.unreachable.map((part) => part.id + " (" + part.error + ")").join("; "));
	}
	if (state.fetched === false) lines.push("the clone was read without a fetch (fetch=false)");
	return { ok: true, text: lines.join("\n") };
}

/**
 * The update plan (row 4.3): the exact commands, in order, with the revisions they move between -
 * and nothing executed and nothing written. `cwd` is carried per command because the build commands
 * are relative to the clone by design (CONTRIBUTING.md:26).
 */
function updatePlan(request) {
	const clone = request && request.clone;
	const target = request && request.target;
	const installed = request && request.installed;
	if (typeof clone !== "string" || clone === "") return refuse("update: a clone directory is required");
	if (!target || typeof target.tag !== "string" || target.tag === "") return refuse("update: there is no release tag to plan against");
	const behind = request.gapToTarget && request.gapToTarget.ok ? request.gapToTarget.behind : null;
	if (behind === null) return refuse("update: the comparison with " + target.tag + " did not arrive, so there is nothing to plan against");
	const binPath = request.binPath;
	if (typeof binPath !== "string" || binPath === "") return refuse("update: an install path is required to name in the plan");
	const commands = [
		{ cwd: clone, argv: ["git", "-C", clone, "fetch", "--tags"], display: "git -C " + clone + " fetch --tags", writes: "tags and refs in the clone" },
		{ cwd: clone, argv: ["cmake", "-S", ".", "-B", "build"], display: "cmake -S . -B build", writes: "build/ inside the clone" },
		{ cwd: clone, argv: ["cmake", "--build", "build", "-j"], display: "cmake --build build -j", writes: "build/ inside the clone" },
		{ cwd: clone, argv: ["install", "-D", "-m", "755", clone + "/build/ripwire", binPath], display: "install -D -m 755 " + clone + "/build/ripwire " + binPath, writes: binPath },
	];
	return {
		ok: true,
		clone,
		applied: false,
		from: installed ? { version: installed.version || null, revision: installed.builtFrom || null } : null,
		to: { tag: target.tag, date: target.date || null },
		behind,
		needed: behind > 0,
		commands: behind > 0 ? commands : [],
	};
}

function formatPlan(plan) {
	const lines = [];
	const from = plan.from && plan.from.revision ? plan.from.version + " built from " + plan.from.revision : "unknown install";
	lines.push("installed " + from + "; newest release " + plan.to.tag + (plan.to.date ? " dated " + plan.to.date : "") + "; behind by " + plan.behind);
	if (!plan.needed) {
		lines.push("nothing to update: the installed build is not behind " + plan.to.tag);
		return { ok: true, text: lines.join("\n") };
	}
	lines.push("the plan, in order - this call ran none of them and wrote nothing:");
	for (const step of plan.commands) {
		lines.push("  (cd " + step.cwd + ") " + step.display + "   # writes: " + step.writes);
	}
	lines.push("applying a plan is a separate step, and it is the reader's to ask for by name.");
	return { ok: true, text: lines.join("\n") };
}

/**
 * ripwire explains its own format inside the answer, as HTML comments starting at column 0. Measured
 * 2026-11-08 on this repository: 646 B of a 1 620 B `--callers` answer, 2 237 B of 3 316 B for
 * `--around`, 315 B of 390 B for `--uses`, 1 573 B of 5 807 B for `--grep`, 1 325 B of 2 617 B for
 * `--affected`. The explanation is the same text every call, so the module drops it and the tool's
 * own guideline bullet says what the counts mean instead: one sentence in the prompt rather than a
 * page in every answer.
 *
 * Two boundaries the implementation honours, both measured rather than assumed:
 *  * the answer element often sits on the SAME line as the legend (`--at` writes its whole `<at .../>`
 *    after `-->`), so only the comment span is removed and the rest of the line survives;
 *  * a comment counts as legend only when it opens at column 0 - quoted code is indented. A source
 *    line that itself starts with `<!--` (an HTML template quoted by --grep) is therefore also
 *    dropped: known and accepted, the row's file:line carries the finding; --recall and --tree keep
 *    every byte because there the document is the payload (their legend measured 114 B of 15 023 B,
 *    459 B of 12 531 B - stripping would cost more than it saves).
 */
function stripLegend(text) {
	const kept = [];
	for (const line of String(text).split("\n")) {
		if (!line.startsWith("<!--")) {
			kept.push(line);
			continue;
		}
		let rest = line;
		let removedHere = 0;
		while (rest.startsWith("<!--")) {
			const close = rest.indexOf("-->");
			if (close < 0) break; // never closed: leave what is there rather than guess
			removedHere += close + 3;
			rest = rest.slice(close + 3).replace(/^[ \t]+/, "");
		}
		if (removedHere === 0) {
			kept.push(line);
			continue;
		}
		if (rest !== "") kept.push(rest);
	}
	const stripped = kept.join("\n").replace(/\n{3,}/g, "\n\n").replace(/^\n+/, "");
	const removedBytes = Buffer.byteLength(String(text), "utf8") - Buffer.byteLength(stripped, "utf8");
	return { text: stripped, removedBytes };
}

// Which lookups get the legend removed: the ones measured above, where the explanation is a large
// share of the answer. Verbs whose payload IS a document or a map keep the legend with it.
const LEGEND_STRIPPED = new Set([
	"symbol", "callers", "callees", "uses", "locate_name", "line_context", "definitions",
	"doc_mentions", "people", "cochange", "call_path", "join_symbols", "graph_query",
	"external_surface", "reach", "affected_tests", "deletable", "check_claim", "trace",
	"variable_flow", "outline", "search", "fetch_body", "interface_impls", "imitate",
]);

function stripsLegend(verb) {
	return LEGEND_STRIPPED.has(verb);
}

/**
 * What a stripped legend used to say about a list the answer calls a floor. The attributes
 * (`counts_floor=`, `graph_unresolved=`, `hop_untested=`) survive the strip; their meaning went with
 * the paragraph, so the meaning rides back as one line. Deterministic: it appears if and only if the
 * answer itself declares `counts_floor="1"`, so an answer that claims a total is not annotated.
 */
const FLOOR_NOTE =
	"ripwire: count= and the lists below are a FLOOR, not a total (counts_floor=\"1\"); " +
	"graph_ambiguous=/graph_unresolved=/hop_untested= name what did not resolve.";

function floorNotice(text) {
	return String(text).includes('counts_floor="1"') ? FLOOR_NOTE : "";
}

/**
 * What ripwire reads, as a named list of extensions, copied from the sentence `ripwire --help` prints
 * beginning "Languages:" on this machine on 2026-11-11. It lives in code rather than being asked of the CLI
 * per call, because asking costs a spawn every call, and it is re-read on the day the reader updates ripwire
 * - which repo-index.language.test.mjs says out loud, by comparing this list against the installed CLI when
 * one is present and skipping when none is.
 *
 * This is a gate, and the cost it removes is measured, not imagined: one `repo_read verb orientation` answer
 * on this repository came back at 37 506 bytes - about 14 600 tokens - carrying confidence="low" and
 * bodies="0". For a root holding nothing ripwire parses, that is the price of finding out.
 */
const PARSABLE_LANGUAGES = [
	{ language: "C++", extensions: [".cc", ".cpp", ".cxx", ".hh", ".hpp", ".hxx"] },
	{ language: "C", extensions: [".c", ".h"] },
	{ language: "Objective-C", extensions: [".m", ".mm"] },
	{ language: "Metal", extensions: [".metal"] },
	{ language: "CUDA", extensions: [".cu", ".cuh"] },
	{ language: "Python", extensions: [".py", ".pyi"] },
	{ language: "TypeScript", extensions: [".ts", ".tsx", ".mts", ".cts", ".astro"] },
	{ language: "JavaScript", extensions: [".js", ".jsx", ".mjs", ".cjs"] },
	{ language: "Java", extensions: [".java"] },
	{ language: "Ruby", extensions: [".rb"] },
	{ language: "PHP", extensions: [".php", ".phtml"] },
	{ language: "Lua", extensions: [".lua"] },
	{ language: "Elixir", extensions: [".ex", ".exs"] },
	{ language: "Dart", extensions: [".dart"] },
	{ language: "Kotlin", extensions: [".kt"] },
	{ language: "Clojure", extensions: [".clj", ".cljs", ".cljc", ".bb"] },
	{ language: "Bash", extensions: [".sh", ".bash"] },
	{ language: "Go", extensions: [".go"] },
	{ language: "Rust", extensions: [".rs"] },
	{ language: "Swift", extensions: [".swift"] },
	{ language: "C#", extensions: [".cs"] },
	{ language: "GDScript", extensions: [".gd"] },
	{ language: "JSON", extensions: [".json"] },
	{ language: "TOML", extensions: [".toml"] },
	{ language: "YAML", extensions: [".yaml", ".yml"] },
	{ language: "Protocol Buffers", extensions: [".proto"] },
	{ language: "Markdown", extensions: [".md", ".markdown"] },
];

const PARSABLE_BY_EXTENSION = new Map();
for (const entry of PARSABLE_LANGUAGES) {
	for (const ext of entry.extensions) PARSABLE_BY_EXTENSION.set(ext, entry.language);
}

// How many files one gate looks at. The walk is bounded because a refusal costs less than a directory walk
// of a monorepo, and a root that reaches the bound without showing a single parsable file is refused on what
// it showed - the answer says so, and says the walk stopped.
const GATE_SCAN_LIMIT = 4000;

/**
 * What a root holds that ripwire can read, from a list of its file paths. Pure on purpose: the walk belongs
 * to the extension, the counting belongs here, and a test can hand in any list it likes.
 *
 * Every count is a floor, like every other count this tool reports: a walk that stopped at the bound says so.
 */
function languageGate(files) {
	let scanned = 0;
	let parsable = 0;
	const byExtension = new Map();
	for (const one of files) {
		if (scanned >= GATE_SCAN_LIMIT) break;
		scanned += 1;
		const base = String(one).slice(String(one).lastIndexOf("/") + 1);
		const dot = base.lastIndexOf(".");
		const ext = dot > 0 ? base.slice(dot).toLowerCase() : "";
		if (PARSABLE_BY_EXTENSION.has(ext)) {
			parsable += 1;
			continue;
		}
		const label = ext === "" ? "(no extension)" : ext;
		byExtension.set(label, (byExtension.get(label) || 0) + 1);
	}
	const top = [...byExtension.entries()].sort((a, b) => b[1] - a[1] || (a[0] < b[0] ? -1 : 1)).slice(0, 6);
	return {
		scanned,
		parsable,
		unparsable: scanned - parsable,
		topUnparsable: top.map(([ext, n]) => `${ext} x${n}`).join(", "),
		walkStopped: scanned >= GATE_SCAN_LIMIT && files.length > GATE_SCAN_LIMIT,
	};
}

/**
 * A root ripwire cannot read, said before anything is spawned. The route named in it is a route a session of
 * this machine can actually be given - reading the file, and searching a literal string - because a refusal
 * that sends the agent to a tool it does not hold costs it a second turn to find that out.
 */
function gateRefusal(scan) {
	const shown = scan.topUnparsable === "" ? "no files" : scan.topUnparsable;
	const stopped = scan.walkStopped ? ` (the walk stopped at ${GATE_SCAN_LIMIT} files, so the counts are a floor)` : "";
	return `REFUSED: this root holds no file ripwire parses - it looked at ${scan.scanned} file(s), all unreadable by the index: ${shown}. ripwire reads ${PARSABLE_LANGUAGES.length} languages (C, Go, TypeScript, Python, Markdown among them); a symbol tool has nothing to rank in a tree it cannot parse.` +
		" Read the files and search the literal strings instead." +
		" Ask `ripwire_state` for the installed build, and re-read `ripwire --help` if this root should be supported." + stopped;
}

/**
 * The answer's own header, lifted out of the XML so it arrives where a reader looks first. ripwire states
 * confidence, bodies, reason and margin inside the root element's attributes; the legend that explained them
 * is stripped from structural answers by stripLegend, so without this the numbers ride along unexplained.
 */
function answerHeader(xml) {
	const open = String(xml).match(new RegExp("<[a-zA-Z][\\w:.-]*[^>]*>"));
	if (!open) return {};
	const attrs = {};
	for (const one of open[0].matchAll(/([a-zA-Z_][\w:.-]*)="([^"]*)"/g)) attrs[one[1]] = one[2];
	return attrs;
}

/**
 * The header as one line, in front of the bundle. Only what the answer's own header carried is stated: a
 * `confidence="high"` gets its confidence and no warning, and a `bodies="0"` is read as the fact, not as an
 * editorial about it.
 */
function answerNotice(xml, elapsedMs) {
	const attrs = answerHeader(xml);
	const parts = [];
	if (attrs.confidence) parts.push(`confidence=${attrs.confidence}`);
	if (attrs.bodies !== undefined) parts.push(`bodies=${attrs.bodies}`);
	if (attrs.reason) parts.push(`reason=${attrs.reason}`);
	if (attrs.margin_pct !== undefined) parts.push(`margin_pct=${attrs.margin_pct}`);
	if (attrs.tokens !== undefined) parts.push(`tokens=${attrs.tokens}`);
	if (elapsedMs !== undefined && elapsedMs !== null) parts.push(`this call took ${elapsedMs} ms`);
	if (parts.length === 0) return "";
	const caution = attrs.confidence && attrs.confidence !== "high"
		? " - read this before spending a second call on the same root"
		: "";
	return "header: " + parts.join(", ") + caution;
}

module.exports = {
	updatePlan,
	formatPlan,
	buildArgv,
	allFlags,
	cachePathFor,
	CACHE_HOME_SUBDIR,
	coldParseNotice,
	warmNotice,
	warmWaitNotice,
	DEFAULT_WARM_WAIT_MS,
	verbNames,
	lookup,
	truncateAnswer,
	JSON_ANSWERED,
	PAGED,
	stripLegend,
	stripsLegend,
	floorNotice,
	FLOOR_NOTE,
	utf8Cut,
	READ_VERBS,
	EDIT_VERBS,
	SHAPE_FLAGS,
	parseInstalledVersion,
	parseTagList,
	parseHeadLine,
	versionGap,
	revCountCommand,
	stateCommands,
	formatState,
	gapLine,
	PARSABLE_LANGUAGES,
	PARSABLE_BY_EXTENSION,
	GATE_SCAN_LIMIT,
	languageGate,
	gateRefusal,
	answerHeader,
	answerNotice,
};
