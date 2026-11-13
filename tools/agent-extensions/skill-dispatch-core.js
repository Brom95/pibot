// skill-dispatch-core.js - the decisions of the dispatcher, with no filesystem and no pi.
//
// What the mechanism is for, in the reader's own words (2026-11-12): «Мы можем действовать через наше расширение и
// парсить навыки самостоятельно. Можем определить свой список триггеров. Можем давать скилл предписывающий
// использовать правильные тулы каждый раз, когда ловим агента на прямых вызовах. Можем подсовывать скилл с
// правильным формированием ответа перед тем, как агент ответит. Можем давать карту скилов и тулов при перезапуске.
// Надо наблюдать и смотреть. Идеально добиться такого поведения системы, чтобы избавиться от APPEND_SYSTEM.md и
// иметь возможность влиять на работу без старта новой сессии».
//
// So: a skill says in its own file when it is wanted, the machine's rule file says it for the skills that cannot
// speak, and this file decides - once per situation, at a stated price - what goes to the run. The wiring that talks
// to pi is skill-dispatch.ts; nothing here knows what a tool call is, only what a *situation* is.
//
// The vocabulary of situations is closed on purpose (design §4). A trigger is not a wish; it is a boundary pi
// documents, and a rule that names one that does not exist is reported rather than ignored.

"use strict";

/** The situations we can tell apart. Anything else in a declaration is a typo, and the row says so. */
const KINDS = new Set(["session-start", "every-turn", "before-answer", "direct-call", "watch", "source-touch"]);

/** The ways a fired skill can reach the run. `watch` records the moment and puts nothing in the window. */
const MODES = new Set(["hint", "inject", "remind", "watch"]);

/** The default price of a delivery, when the rule does not name one. A nudge without a price is a leak. */
const DEFAULT_MAX_CHARS = { hint: 700, inject: 4000, remind: 400, watch: 0 };

/** What a run gets of each kind, when the rules do not say otherwise. A reminder is not a delivery: the same skeleton
 * is appended in front of every request, which is what makes it a disposition and not a one-off note. Its ceiling is
 * therefore the length of a long run, not a number of deliveries - a ceiling of six would drop a standing rule out of
 * the window in the middle of the work that needs it, and a rule that leaves the window in silence is the failure
 * this mechanism exists to avoid. The machine's own file holds the real number. */
const DEFAULT_CAPS = { hint: 2, inject: 1, remind: 40, watch: 4 };

/**
 * One rule of a plan, as it travels between the reader of the files and the gate: the machine's file and the skill's
 * own declaration produce the same shape, and the wiring adds where the rule was read from. The TypeScript side
 * declares the same thing (type `Rule` in skill-dispatch.ts); these two descriptions are kept in step by that file's
 * own tests, which pass real rules through every function below.
 *
 * @typedef {Object} TriggerRule
 * @property {string} skill
 * @property {string} trigger
 * @property {string} kind
 * @property {string | null} arg
 * @property {string} mode
 * @property {number} maxChars
 * @property {string} [why]
 * @property {string} [from]
 * @property {string} [skillDir]
 * @property {string} [skillFile]
 * @property {string | null} [remind]
 * @property {string} [ruleFile]
 * @property {number | null} [ruleMtime]
 * @property {boolean} [map]
 */

/**
 * One situation, as the wiring saw it. A shape per boundary pi documents - `session-start`, `every-turn`,
 * `before-answer`, `tool-call`, `direct-call`, `phrase` - so a rule cannot ask for a moment nobody can observe.
 *
 * @typedef {Object} Situation
 * @property {string} kind
 * @property {string} [prompt]
 * @property {string[]} [paths]
 * @property {string | null} [touched]
 * @property {string} [tool]
 * @property {string} [detail]
 * @property {{row: string, tool: string | null} | null} [route]
 */

/**
 * Read the declarations out of one SKILL.md. The trigger lives under `metadata`, the field the Agent Skills
 * specification already defines for extra key-value data (design §1): a new top-level key is a field the next
 * implementation is free to reject, and a file that fails to load loses its whole skill, not just its trigger.
 *
 * Shapes accepted: `metadata:` with `pibot-trigger:` under it, a bare top-level `pibot-trigger:` for skills written
 * before the field settled, one value or a comma list or a bracket list. `off` is a declaration too: it says the
 * skill is here and never wants to be fired.
 *
 * @param {string} text
	 * @returns {{triggers: string[], remind: string | null, maxChars: number | null, off: boolean, malformed: boolean, declared: boolean}}
	 */
function parseDeclarations(text) {
	const out = { triggers: [], remind: null, maxChars: null, off: false, malformed: false, declared: false };
	const lines = String(text).split(/\r?\n/);
	if (lines[0].trim() !== "---") {
		// No frontmatter at all: pi does not load such a file either, so there is nothing to say here.
		return out;
	}
	let end = -1;
	for (let i = 1; i < lines.length; i++) {
		if (lines[i].trim() === "---") {
			end = i;
			break;
		}
	}
	if (end === -1) {
		out.malformed = true; // opened and never closed: we refuse to guess where the frontmatter ended
		return out;
	}

	const split = (raw) =>
		raw
			.replace(/^\[|\]$/g, "")
			.split(",")
			.map((s) => s.trim().replace(/^["']|["']$/g, ""))
			.filter(Boolean);

	let inMetadata = false;
	for (const line of lines.slice(1, end)) {
		const indented = /^\s+\S/.test(line);
		// A list form (`pibot-trigger:` with `- item` under it) is legal YAML too, and the dash line has no `key:` of
		// its own - it has to be read before the key test, which would otherwise skip it.
		const item = /^\s*-\s+(.+)$/.exec(line);
		if (item && inMetadata === "items") {
			out.triggers.push(item[1].trim().replace(/^["']|["']$/g, ""));
			continue;
		}
		const key = /^([A-Za-z0-9_-]+):\s*(.*)$/.exec(line.trim());
		if (!indented) inMetadata = key && key[1] === "metadata" ? true : false;
		if (!key) continue;
		const wantsTrigger = key[1] === "pibot-trigger" && (inMetadata === true || inMetadata === "items" || !indented);
		const wantsRemind = key[1] === "pibot-remind" && (inMetadata === true || inMetadata === "items" || !indented);
		const wantsPrice = key[1] === "pibot-max-chars" && (inMetadata === true || inMetadata === "items" || !indented);
		if (wantsTrigger) {
			out.declared = true;
			const value = key[2].trim().replace(/^["']|["']$/g, "");
			out.triggers = value ? split(value) : [];
		} else if (wantsRemind) {
			out.remind = key[2].trim().replace(/^["']|["']$/g, "") || null;
		} else if (wantsPrice) {
			// A skill may say what its own nudge is allowed to cost. The machine's file still wins: this number is the
			// price of a self-declared rule, and a rule written in the file replaces it (design D-1).
			const n = Number(key[2].trim().replace(/^["']|["']$/g, ""));
			out.maxChars = Number.isInteger(n) && n > 0 ? n : null;
		}
		if (wantsTrigger && !key[2].trim()) inMetadata = "items";
	}
	if (out.triggers.length === 1 && out.triggers[0] === "off") out.off = true;
	return out;
}

/**
 * The machine's own list. It exists for the skills this repository does not own - ripwire's, pi-lens's, whatever a
 * package installs tomorrow - and to set the price and the order of a rule a skill declared for itself. An entry may
 * carry `mode`, `maxChars`, and for the ones that need them `glob` / `phrase`; `skill` may name several with `*`.
 *
 * @param {string} text
 * @returns {{rules: TriggerRule[], errors: string[], budget: Record<string, number>, owned: string[] | null}}
 */
function parseRules(text) {
	const rules = [];
	const errors = [];
	let data;
	try {
		data = JSON.parse(text);
	} catch (e) {
		return { rules, errors: ["the rule file is not JSON: " + e.message], budget: {} };
	}
	const list = Array.isArray(data) ? data : data.rules;
	if (!Array.isArray(list)) return { rules, errors: ["the rule file has no `rules` list"], budget: {} };
	list.forEach((raw, i) => {
		const at = `rule ${i + 1}`;
		if (!raw || typeof raw.skill !== "string" || typeof raw.trigger !== "string") {
			errors.push(`${at}: needs a skill and a trigger`);
			return;
		}
		const [kind, ...rest] = raw.trigger.split(/[:\s]+/);
		const arg = raw.trigger.slice(kind.length + 1).trim() || raw.argument || null;
		if (!KINDS.has(kind) && kind !== "row" && kind !== "path" && kind !== "phrase") {
			errors.push(`${at}: no such situation "${kind}"`);
			return;
		}
		const mode = raw.mode || defaultMode(raw.trigger);
		if (!MODES.has(mode)) {
			errors.push(`${at}: no such mode "${mode}"`);
			return;
		}
		rules.push({
			skill: raw.skill,
			trigger: raw.trigger,
			kind,
			arg: kind === "row" ? arg : kind === "path" || kind === "phrase" ? arg || rest.join(":") : null,
			mode,
			maxChars: Number.isFinite(raw.maxChars) ? raw.maxChars : DEFAULT_MAX_CHARS[mode],
			why: typeof raw.why === "string" ? raw.why : "",
			at: at,
		});
	});
	const budget = data && typeof data.budget === "object" && data.budget !== null ? data.budget : {};
	// The areas the machine owns, in its own words. A rule file that does not name them says nothing: the caller falls
	// back to the default, and the day the installer brings a new area, the file says it and no skill is touched.
	const declared = data && Array.isArray(data["области"]) ? data["области"] : Array.isArray(data?.owned) ? data.owned : null;
	const owned = declared === null ? null : declared.filter((s) => typeof s === "string" && s.trim()).map((s) => s.trim());
	return { rules, errors, budget, owned };
}

/** What a situation wants when nobody said: a moment of choice wants a hint, a disposition wants a reminder. */
function defaultMode(trigger) {
	if (trigger === "every-turn") return "remind";
	if (trigger === "before-answer") return "watch";
	if (trigger === "session-start") return "inject";
	return "hint";
}

/**
 * Several rule files, read in order, merged into one plan source. The repository's copy and the reader's own copy
 * are different things: the installer may rewrite the first and must never touch the second, so the reader's file is
 * read last and its rule for a `skill`+`trigger` pair replaces the repository's. Budgets merge the same way.
 *
 * @param {{parsed: {rules: TriggerRule[], errors: string[], budget: Record<string, number>}, path: string, mtime: number | null}[]} reads
 * @returns {{rules: TriggerRule[], errors: string[], budget: Record<string, number>}}
 */
function mergeParsed(reads) {
	const byKey = new Map();
	const errors = [];
	const budget = {};
	let owned = null;
	for (const one of reads) {
		if (one.parsed === null) {
			errors.push(`${one.path}: unreadable`);
			continue;
		}
		for (const err of one.parsed.errors) errors.push(`${one.path}: ${err}`);
		Object.assign(budget, one.parsed.budget);
		if (one.parsed.owned) owned = one.parsed.owned; // the last file read is the reader's own copy, and it wins
		for (const rule of one.parsed.rules) {
			byKey.set(`${rule.skill}|${rule.trigger}`, { ...rule, ruleFile: one.path, ruleMtime: one.mtime });
		}
	}
	return { rules: [...byKey.values()], errors, budget, owned };
}

/**
 * The plan: every rule paired with the skill it wants, out of the declarations we read off the files and the
 * machine's file. Where both speak of the same skill, the machine's file wins about price and order (design §2) and
 * the skill's own declaration supplies the reminder text it is the only one to know.
 *
 * @param {{declarations: object[], rules: TriggerRule[], log?: (line: string) => void}} input
 * @returns {{wanted: TriggerRule[], skipped: {at: string, why: string}[]}}
 */
function plan({ declarations, rules, log = () => {} }) {
	const bySkill = new Map(); // name → {name, dir, triggers, remind, off, file}
	for (const d of declarations) bySkill.set(d.name, d);
	const wanted = [];
	const skipped = [];
	for (const rule of rules) {
		if (rule.skill.includes("*")) {
			const re = new RegExp("^" + rule.skill.split("*").join(".*") + "$");
			let matched = 0;
			for (const d of bySkill.values()) {
				if (!re.test(d.name)) continue;
				matched++;
				wanted.push({ ...rule, skill: d.name, from: "machine", skillDir: d.dir, skillFile: d.file, remind: d.remind });
			}
			if (matched === 0) skipped.push({ at: rule.at, why: `no installed skill matches "${rule.skill}"` });
			continue;
		}
		const decl = bySkill.get(rule.skill);
		if (!decl) {
			skipped.push({ at: rule.at, why: `no installed skill named "${rule.skill}"` });
			continue;
		}
		if (decl.off) {
			skipped.push({ at: rule.at, why: `${rule.skill} declared itself off` });
			continue;
		}
		wanted.push({ ...rule, skill: rule.skill, from: "machine", skillDir: decl.dir, skillFile: decl.file, remind: decl.remind });
	}
	// What the skill declared itself, for the moments the machine's file did not speak of. The file wins about a moment
	// it named - that is design D-1 - but it does not get to silence the skill's other moments by naming one of them:
	// a skill that says "catch me on a direct call and on a changed row" keeps both when the machine only wrote about
	// the direct call. Price comes from the skill's own `pibot-max-chars`, and the default fills the gap.
	const declared = new Set(wanted.map((w) => `${w.skill}|${w.trigger}`));
	for (const d of bySkill.values()) {
		if (d.off) continue;
		for (const trigger of d.triggers) {
			if (declared.has(`${d.name}|${trigger}`)) continue;
			const [kind] = trigger.split(/[:\s]+/);
			if (!KINDS.has(kind) && kind !== "row" && kind !== "path" && kind !== "phrase") {
				log(`skill-dispatch: ${d.name} declares no such situation "${kind}" - skipped`);
				continue;
			}
			const mode = defaultMode(trigger);
			wanted.push({
				skill: d.name,
				trigger,
				kind,
				arg: kind === "row" || kind === "path" || kind === "phrase" ? trigger.slice(kind.length + 1).trim() : null,
				mode,
				maxChars: Number.isInteger(d.maxChars) && d.maxChars > 0 ? d.maxChars : DEFAULT_MAX_CHARS[mode],
				why: "",
				from: "skill",
				skillDir: d.dir,
				skillFile: d.file,
				remind: d.remind,
			});
		}
	}
	return { wanted, skipped };
}

/**
 * The areas a run may be writing in without that counting as work on the product: the change artifacts, the agent's
 * own installed copies, what a package manager brought, what a build produced. The machine declares them, the skills
 * read them - a skill that holds its own copy of this list is a skill that stops working the day the installer brings
 * another area. Written in the machine's rule file as `"области"`, and read here as `owned`.
 */
const DEFAULT_OWNED = ["openspec/", ".pi/", "node_modules/", "dist/", "build/", "bin/", "target/", ".venv/"];

/**
 * Which tool names change a file. The shell is deliberately absent: what a shell command writes is not knowable from
 * its text, and that is the same limit the route guard states for its own rows - the trigger says what it can see.
 */
const WRITE_TOOLS = new Set(["write", "edit", "multiedit", "str_replace", "search_replace", "apply_patch", "create_file", "repo_edit"]);

/**
 * The first path of a call that is work on the product, or null. A path counts when it lies inside the repository the
 * session works in and is not under an owned area - which is the whole definition, and says nothing about whether the
 * repository keeps its sources in `src/`, in `internal/` or in three languages at once.
 *
 * @param {{tool?: string, paths?: string[], root?: string | null, owned?: string[]}} input
 * @returns {string | null}
 */
function firstProductTouch({ tool, paths = [], root = null, owned = DEFAULT_OWNED }) {
	if (!WRITE_TOOLS.has(String(tool || ""))) return null;
	for (const raw of paths) {
		if (typeof raw !== "string" || !raw) continue;
		const p = raw.replace(/\\/g, "/");
		if (p.includes("..")) continue; // outside the repository, or too clever to guess
		let rel = p;
		if (p.startsWith("/")) {
			if (!root) continue; // an absolute path with no root to weigh it against is not an answer
			const base = root.replace(/\\/g, "/").replace(/\/+$/, "") + "/";
			if (!p.startsWith(base)) return null; // the run is writing outside the repository it works in
			rel = p.slice(base.length);
		} else if (!root && p.startsWith("~/")) {
			continue;
		}
		if (rel.startsWith("./")) rel = rel.slice(2);
		if (!rel) continue;
		if (owned.some((area) => rel === area.replace(/\/$/, "") || rel.startsWith(area.endsWith("/") ? area : area + "/"))) continue;
		return rel;
	}
	return null;
}

/** `**` crosses directories, `*` does not - the same reading the census and the guards use for a glob. */
function globToRe(glob) {
	const escaped = String(glob).replace(/[.+^${}()|[\]\\]/g, "\\$&");
	return new RegExp("^" + escaped.replace(/\*\*/g, "\u0000").replace(/\*/g, "[^/]*").replace(/\u0000/g, ".*") + "$");
}

/**
 * Does this situation want this rule? `facts` is what the wiring saw, and it is deliberately small: a shape per
 * boundary pi documents, so a rule cannot ask for a situation nobody can observe.
 *
 * @param {TriggerRule} rule
 * @param {Situation} facts
 * @returns {boolean}
 */
function wants(rule, facts) {
	switch (rule.kind) {
		case "session-start":
			return facts.kind === "session-start";
		case "every-turn":
			return facts.kind === "every-turn";
		case "before-answer":
			return facts.kind === "before-answer";
		case "direct-call":
			return facts.kind === "direct-call" && !!facts.route && !!facts.route.tool;
		case "row":
			return !!facts.route && facts.route.row === rule.arg;
		case "path":
			return (facts.paths || []).some((p) => globToRe(rule.arg).test(p));
		case "source-touch":
			// The moment is the first file of the product the run changed. Where that product lives is the wiring's
			// answer, not the rule's: the same declaration works in every repository the machine is installed in.
			return !!facts.touched;
		case "phrase":
			return !!facts.prompt && new RegExp(rule.arg, "i").test(facts.prompt);
		default:
			return false;
	}
}

/**
 * The gate. Same trigger on same skill once per run; the run's ceiling per mode; the rule's own price. A `no` here
 * is still a fact worth journaling - which is how a mechanism that fires too rarely and one that fires too loudly
 * can be told apart by reading instead of by arguing.
 *
 * @param {{plan: TriggerRule[], facts: Situation, state: {seen: Map<string, number>, delivered: Map<string, number>}, caps?: Record<string, number>, log?: (line: string) => void}} input
 * @returns {{fired: {rule: TriggerRule, decision: string}[], refused: {rule: TriggerRule, decision: string}[]}}
 */
function gate({ plan, facts, state, caps = DEFAULT_CAPS, log = () => {} }) {
	const fired = [];
	const refused = [];
	for (const rule of plan) {
		if (!wants(rule, facts)) continue;
		const id = `${rule.skill}|${rule.trigger}`;
		const seen = state.seen.get(id) || 0;
		state.seen.set(id, seen + 1);
		if (seen > 0) {
			refused.push({ rule, decision: "duplicate" });
			continue;
		}
		const ceiling = Number.isFinite(caps[rule.mode]) ? caps[rule.mode] : DEFAULT_CAPS[rule.mode];
		const used = state.delivered.get(rule.mode) || 0;
		if (used >= ceiling) {
			refused.push({ rule, decision: "over-cap" });
			continue;
		}
		state.delivered.set(rule.mode, used + 1);
		fired.push({ rule, decision: "fire" });
	}
	if (refused.length) log(`skill-dispatch: ${refused.map((r) => `${r.rule.skill} ${r.decision}`).join(", ")}`);
	return { fired, refused };
}

/**
 * One line of the record. Everything in it is measured, and nothing in it is written for the model to read.
 *
 * @param {{at: string, effect?: string | null, session: string, decision: string, rule?: TriggerRule | null, chars?: number, detail?: string | null, ruleFile?: string | null, ruleMtime?: number | null, times?: number, note?: string}} input
 * @returns {Record<string, unknown>}
 */
function journalLine({ at, effect, session, decision, rule, chars, detail, ruleFile, ruleMtime, times }) {
	return {
		at,
		effect,
		session,
		decision,
		trigger: rule ? rule.trigger : null,
		skill: rule ? rule.skill : null,
		mode: rule ? rule.mode : null,
		from: (rule && rule.from) || null,
		chars: Number.isFinite(chars) ? chars : 0,
		...(detail ? { detail } : {}),
		...(ruleFile ? { ruleFile, ruleMtime } : {}),
		...(Number.isFinite(times) ? { times } : {}),
	};
}

/**
 * The id of the moment the machine last wrote into its journal of effects - E26, E27, E28. A reading of the
 * dispatcher cuts its window by that name and the journal line carries it, so a review can ask «what did the
 * mechanism do since it became live?" instead of comparing a mechanism with a calendar week it mostly did not live
 * in. The row's own `effect` field says which kind of live-from a moment is ("new-session", "restart") - that is not
 * a name anyone can cut by, so the id comes first and the kind is the fallback for an old row that has no id.
 *
 * @param {string} text
 * @returns {string | null}
 */
function latestEffectId(text) {
	const lines = String(text).split("\n").filter((l) => l.trim());
	for (let i = lines.length - 1; i >= 0; i--) {
		let row;
		try {
			row = JSON.parse(lines[i]);
		} catch {
			continue; // a torn last line is how a journal dies; the row above it still names the moment
		}
		if (row && (row.id || row.effect)) return String(row.id || row.effect);
	}
	return null;
}

/**
 * The same line as the machine writes it: one key order, one shape, so `jq` and the reading agree.
 *
 * @param {Record<string, unknown>} entry
 * @returns {string}
 */
function formatLine(entry) {
	return (
		JSON.stringify({
			at: entry.at,
			effect: entry.effect,
			session: entry.session,
			decision: entry.decision,
			trigger: entry.trigger,
			skill: entry.skill,
			mode: entry.mode,
			from: entry.from ?? null,
			chars: entry.chars,
			...(entry.detail ? { detail: entry.detail } : {}),
			...(entry.ruleFile ? { ruleFile: entry.ruleFile, ruleMtime: entry.ruleMtime } : {}),
			...(Number.isFinite(entry.times) ? { times: entry.times } : {}),
			...(entry.note ? { note: entry.note } : {}),
		}) + "\n"
	);
}

/** The listing every request pays for, trimmed of the skills this dispatcher already owns.
 *
 * pi keeps a skill out of the model's listing when the skill's own frontmatter says so, and the same thing is
 * reached at runtime by setting the flag on the loaded skill - which is the only route for a skill another
 * repository's installer ships, since those files are not ours to edit. Either way the description stops being sent
 * in every request of every session, and a skill that arrives on its own trigger was never meant to be paid for in
 * advance. Measured 2026-11-13 before any of this: 33 skills listed at 15 690 bytes, 3 371 tokens, 27.7% of the
 * context a session starts with, and not one of them hidden.
 *
 * A skill whose rule asks for it on every turn, or before every answer, stays in the listing. Hiding those is not a
 * saving but a bet that a trigger never misfires, and a missed trigger there is the shape of an answer going wrong
 * quietly, which costs more than the tokens it saved.
 *
 * The map is what keeps the rest reachable: the name, the moment it is wanted, and the file, in one line where a
 * paragraph was. It is byte-stable on purpose - pi patches a prompt section by diffing it, so a map that changed its
 * order between runs would cost a patch per request - and the paths share one header line instead of repeating the
 * same root twenty times.
 *
 * @param {{name: string, description?: string, filePath?: string, disableModelInvocation?: boolean}[]} skills
 * @param {{skill: string, kind: string, arg?: string | null}[]} rules
 * @returns {{hidden: {name: string, when: string, path: string, rel: string, entryChars: number}[], savedChars: number, listedOutChars: number, mapChars: number, mapText: string, root: string}}
 */
function listingTrim(skills, rules) {
	// The kinds that name a moment a run can be caught in. The kinds left out are the two that do not: `every-turn`
	// and `before-answer` say "wanted always", and an always-wanted skill that the model cannot see is a loss paid in
	// silence rather than in tokens.
	const sharp = new Set(["session-start", "direct-call", "watch", "source-touch", "row", "path", "phrase"]);
	const claimed = new Map();
	for (const r of rules || []) {
		if (!r || typeof r.skill !== "string" || !sharp.has(r.kind)) continue;
		if (!claimed.has(r.skill)) claimed.set(r.skill, r);
	}

	const hidden = [];
	let savedChars = 0;
	let outChars = 0;
	for (const s of skills || []) {
		if (!s || typeof s.name !== "string") continue;
		const rule = claimed.get(s.name);
		if (!rule) continue;
		const entry = skillEntryChars(s.name, s.description, s.filePath);
		if (!s.disableModelInvocation) {
			s.disableModelInvocation = true;
			savedChars += entry;
		}
		outChars += entry;
		hidden.push({ name: s.name, when: rule.arg ? `${rule.kind} ${rule.arg}` : rule.kind, path: String(s.filePath || ""), rel: "", entryChars: entry });
	}

	hidden.sort((a, b) => a.name.localeCompare(b.name));
	// One root said once: the paths of these files are long, and saying the same directory twenty times is the part
	// of the map that would teach the model nothing.
	let root = "";
	if (hidden.length) {
		const parts = hidden[0].path.split("/");
		let shared = parts.length - 1;
		for (const h of hidden) {
			const p = h.path.split("/");
			let i = 0;
			while (i < shared && i < p.length - 1 && p[i] === parts[i]) i++;
			shared = i;
		}
		if (shared >= 2) root = parts.slice(0, shared).join("/");
		for (const h of hidden) h.rel = root && h.path.startsWith(root + "/") ? h.path.slice(root.length + 1) : h.path;
	}

	const mapText = hidden.length
		? `These skills are not in the listing: the machine hands each one to the run when the moment named below shows up, and the file is there for a run that judges on its own that it is wanted now.
		${root ? `(the paths below live under ${root})` : ""}
		${hidden.map((h) => `- ${h.name}: ${h.when} - ${h.rel}`).join("\n")}`
		: "";

	return { hidden, savedChars, listedOutChars: outChars, mapChars: mapText.length, mapText, root };
}

/** What one skill costs in the listing, in characters: the five lines pi puts in its <available_skills> block, the
 * name, the description and the location each on its own. This copies that template on purpose and only for a
 * number - nothing here decides behaviour, so if pi changes the block, the figure this gives drifts with it and the
 * reading of the journal says so, rather than a mechanism breaking quietly.
 *
 * @param {string} name @param {string} [description] @param {string} [path]
 * @returns {number}
 */
function skillEntryChars(name, description, path) {
	return [`  <skill>`, `    <name>${name || ""}</name>`, `    <description>${description || ""}</description>`, `    <location>${path || ""}</location>`, `  </skill>`].join("\n").length;
}

module.exports = {
	KINDS,
	MODES,
	DEFAULT_CAPS,
	DEFAULT_MAX_CHARS,
	DEFAULT_OWNED,
	firstProductTouch,
	parseDeclarations,
	parseRules,
	defaultMode,
	mergeParsed,
	plan,
	globToRe,
	wants,
	gate,
	journalLine,
	latestEffectId,
	formatLine,
	listingTrim,
};
