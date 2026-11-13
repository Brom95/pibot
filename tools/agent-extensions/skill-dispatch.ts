// skill-dispatch.ts - the half of the dispatcher that talks to pi.
//
// Installed as skill-dispatch/index.ts by tools/agent-extensions/install.sh, together with skill-dispatch-core.js
// (the decisions) and route-guard-core.js (the classifier the guard, the census and this file all read the same way
// about). A new pi process loads it; a running one keeps the tools it started with - but the *rules* are read fresh
// from disk when their bytes change, which is what «влиять на работу без старта новой сессии» means here: the
// extension is fixed at process start, the behaviour is not.
//
// What it does: at the boundaries pi documents, it asks the core whether a skill wants to be read now, and hands the
// skill over as a hint, as the skill's own text, as a reminder kept in front of the model, or as nothing but a
// journal line. What it never does (design §9): block a call, cancel one, replace a message, write a file. Refusing
// belongs to the guards that were argued about row by row; nudging belongs here, and a component that did both could
// only be switched off as a whole.

import core from "./skill-dispatch-core.js";
import routeGuard from "./route-guard-core.js";

// The module loader pi hands an extension provides `require` as a binding beside the module itself, not as a field
// of globalThis: reading it off globalThis would return undefined on the machine and only look tidy in the
// editor. An ambient declaration at the top level of a module is the way to name that binding for the compiler;
// written inside a function, the same line is a syntax error the compiler refuses (TS1035).
declare const require: (spec: string) => unknown;

/** One rule of the plan: the machine's file merged over what the skills declared about themselves. The core builds
 * these; the type is here so this file's own reads - `.mode`, `.maxChars`, `.arg` - are checked and not guesses. */
type Rule = {
	skill: string;
	trigger: string;
	kind: string;
	arg: string | null;
	mode: string;
	maxChars: number;
	why?: string;
	from?: string;
	skillDir?: string;
	skillFile?: string;
	remind?: string | null;
	/** The file this rule was read from and the moment those bytes last changed. The reader's own file and the copy
	 * the installer carries are different files, so a decision has to say which one it came out of. */
	ruleFile?: string;
	ruleMtime?: number | null;
	/** Set only on the rule the wake-up uses for the generated map, which is text the machine wrote, not a skill. */
	map?: boolean;
};

/** What a situation looks like from outside: one shape per boundary pi documents, so a rule cannot ask for a moment
 * nobody can observe. */
type Facts = {
	kind: string;
	prompt?: string;
	paths?: string[];
	detail?: string;
	route?: { row: string; tool: string } | null;
	/** The tool the situation is about, and the first file of its repository that is work on the product. The wiring
	 * fills both in; the rule of the moment `source-touch` reads the second and never has to know where the project
	 * keeps its files. */
	tool?: string;
	touched?: string | null;
};

/** A delivery the core cleared: the rule, the text, the characters it cost. */
type Sent = { rule: Rule; text: string; chars: number };

/** The payload shapes of the events this file listens to. pi's own types are not imported here because the installed
 * copy is loaded by bun from a directory the repository's tsconfig does not describe; these are the fields we touch. */
type ToolCallEvent = {
	toolName?: string;
	toolCall?: { id?: string; name?: string; arguments?: Record<string, unknown> };
	input?: Record<string, unknown>;
};
type ToolResultEvent = { toolCallId?: string; toolCall?: { id?: string }; content?: unknown[] };
type BeforeAgentEvent = {
	prompt?: string;
	/** The structured inputs pi builds the prompt from, as its own documentation describes them: the collections are
	 * mutable, a later handler sees the change, and pi patches the prompt sections that moved rather than resending
	 * the whole prompt. This is the only route to a listing that stops paying for the skills the dispatcher already
	 * owns - and for a skill another repository's installer ships it is the only route at all, since those files are
	 * not ours to edit. */
	systemPromptOptions?: {
		skills?: { name: string; description?: string; filePath?: string; disableModelInvocation?: boolean }[];
		sections?: Record<string, string>;
	};
};
type TurnEndEvent = { toolResults?: unknown[]; assistantText?: string };
type ContextEvent = { messages?: unknown[] };
type StartEvent = Record<string, never>;
type PiContext = { sessionId?: string; cwd?: string };
type PiHost = { on: (event: string, handler: (payload: never, ctx: PiContext) => unknown) => void };

/** One read that notices a change. The mtime is kept with the text so a decision can say which bytes it was taken
 * from - the answer to «это же не заработало само» should be a line in the journal, not a hope. */
type Fresh = { path: string; mtime: number | null; text: string | null };

type Deps = {
	agentDir: string;
	skillDirs: string[];
	journalPath: string;
	mapPath: string;
	/** The rule files, read in this order: the copy the installer carries, then the reader's own. Later wins, so the
	 * file the installer rewrites cannot undo the file the reader wrote. Both are re-read when their bytes move. */
	rulesPaths: string[];
	/** The effects journal's current row, so a review can cut a window at the deploy instead of at a calendar week. */
	effect: () => string | null;
	log: (line: string) => void;
	fsLayer: {
		readFile: (path: string) => string | null;
		appendFile: (path: string, text: string) => void;
		mtimeMs: (path: string) => number | null;
	};
	/** The classifier. Production hands route-guard's; a test hands a table of its own so the assertions are about
	 * this file, not about the guard's patterns. */
	classify: (command: string) => { row: string; tool: string | null } | null;
	/** The root the session works in: a file under it is a file of the project, a file outside it is not. */
	projectRoot: () => string;
	/** The areas the machine owns - read from the rules file, not from a skill, so the day a deploy brings another
	 * area the moments follow the declaration and no skill is touched. */
	machineAreas: () => string[];
	/** The skill names of one directory. Production reads the directory; a test hands a list. */
	listSkills: (dir: string) => string[];
	now: () => string;
};

/** What a run has already been given. Keyed by session so a second session in the same process cannot borrow the
 * first one's budget - the same shape of state every other extension on this machine keeps. */
type RunState = {
	seen: Map<string, number>;
	delivered: Map<string, number>;
	waiting: Map<string, Sent[]>;
	mapSent: boolean;
	reminds: Map<string, { appends: number; chars: number; logged: boolean }>;
	/** The one hint whose effect on the run has not been seen yet: the row it was about and the tool that owns it.
	 *
	 * A hint is a claim about behaviour, and the only evidence for or against it is what the run does next. The row
	 * universal-triggers-and-rows-with-owners is kept in the report by two numbers - how often the hint fired, and how
	 * often the next call went to the owner instead of the shell - and only this file stands where both are visible.
	 * One slot, not a queue: the claim is about the call that follows this one, and a hint whose moment has passed is
	 * not worth carrying. `at` is the journal time of the delivery, so the reading can put the two lines beside each
	 * other; `rule` says which rule made the claim, because two rules can speak about the same row. */
	awaiting: { row: string; tool: string; rule: string; at: string } | null;
};

/** A run's counters are handed to the core under the core's own name for them; this is that shape, and it is the
 * state of the run's reminders rather than a second gate. */
type RemindGate = { seen: Map<string, number>; delivered: Map<string, number> };

const FRESH_MAX = 64;

/** The rules and the skill declarations, read again only when the bytes moved. */
function readFresh(memo: Map<string, Fresh>, path: string, deps: Deps): Fresh {
	const mtime = deps.fsLayer.mtimeMs(path);
	const held = memo.get(path);
	if (held && held.mtime === mtime) return held;
	const text = deps.fsLayer.readFile(path);
	const entry: Fresh = { path, mtime, text };
	if (memo.size > FRESH_MAX) memo.delete(memo.keys().next().value as string);
	memo.set(path, entry);
	return entry;
}

/** Every skill file we can see: the machine's own directory first, then the project's, and a name seen twice keeps
 * the first - the same rule pi itself applies to a name collision. */
function collectDeclarations(deps: Deps, log: (l: string) => void) {
	const out: { name: string; dir: string; file: string; triggers: string[]; remind: string | null; maxChars: number | null; off: boolean }[] = [];
	const names = new Set<string>();
	for (const dir of deps.skillDirs) {
		for (const name of deps.listSkills(dir)) {
			if (names.has(name)) continue;
			const file = `${dir}/${name}/SKILL.md`;
			const text = deps.fsLayer.readFile(file);
			if (text === null) continue;
			const decl = core.parseDeclarations(text);
			if (decl.malformed) {
				log(`skill-dispatch: ${name} has frontmatter that never closes - its trigger is not read`);
				continue;
			}
			names.add(name);
			// A skill that declares nothing is still a skill the machine can want: that is what the rule file is for
			// (the skills ripwire and pi-lens install cannot be edited from this repository). So it is collected with
			// an empty list, not skipped - and `plan` reports a rule whose name is not in this list at all.
			out.push({ name, dir: `${dir}/${name}`, file, triggers: decl.triggers, remind: decl.remind, maxChars: decl.maxChars, off: decl.off });
		}
	}
	return out;
}

/** The text that goes in front of the model for one fired rule, in the rule's own mode. Capped by the rule's price,
 * because a nudge whose length nobody bounded is a leak in the context window. */
function compose(rule: Rule, facts: Facts, deps: Deps, mapText: string | null): { text: string; chars: number } | null {
	const build = (): string | null => {
		if (rule.mode === "watch") return null;
		if (rule.map) return mapText ? `Карта машины, собранная из её собственных списков (${deps.mapPath}):\n\n${mapText}` : null;
		if (rule.mode === "remind") return rule.remind ? `[pibot, не слова читателя] ${rule.remind}` : null;
		if (rule.mode === "inject") {
			const body = deps.fsLayer.readFile(String(rule.skillFile));
			if (body === null) return null;
			return `Навык «${rule.skill}» прочитан машиной вместо вас, потому что момент пришёл (${rule.trigger}). Файл: ${rule.skillFile}\n\n${body}`;
		}
		// The owner of the row is named whatever the rule chose to say about why it fires. This is the whole point
		// of giving a row an owner (the reader's ask behind universal-triggers-and-rows-with-owners: a hint that says
		// "this is a table row" without saying whose row it is sends the caller back to the table mid-call, which is
		// the cost the tool was supposed to remove). A rule's own `why` is kept - it is the general reason the rule
		// exists - and the row and its owner are added to it, not traded for it.
		const routePart = facts.route
			? `строка «${facts.route.row}»${facts.route.tool ? `, на неё отвечает ${facts.route.tool}` : ", у которой пока нет хозяина"}`
			: rule.trigger;
		const why = rule.why ? `${rule.why} - ${routePart}` : routePart;
		return (
			`[pibot] Вызов - ${why}. Навык «${rule.skill}» объясняет, чем это спрашивают: ${rule.skillFile}. ` +
			`Если строка таблицы здесь не отвечает - напишите в команде «# pibot-ignore: <инструмент> - <почему>».`
		);
	};
	const text = build();
	if (text === null) return null;
	const cap = rule.maxChars;
	const cut = text.length > cap ? `${text.slice(0, Math.max(0, cap - 1))}…` : text;
	return { text: cut, chars: cut.length };
}

export function attach(pi: PiHost, deps: Deps) {
	const runs = new Map<string, RunState>();
	const fresh = new Map<string, Fresh>();
	const state = (session: string): RunState => {
		let s = runs.get(session);
		if (!s) {
			s = { seen: new Map(), delivered: new Map(), waiting: new Map(), mapSent: false, reminds: new Map(), awaiting: null };
			runs.set(session, s);
		}
		return s;
	};

	// What reaches the file is one shaped line, so the type says so: `core.journalLine` shapes it, `core.formatLine`
	// writes it. Asking for journalLine's *input* here made every caller pass a shaped line into a slot typed for an
	// unshaped one, and the checker was right to complain about ten of them.
	const journal = (entry: Parameters<typeof core.formatLine>[0]) => {
		try {
			deps.fsLayer.appendFile(deps.journalPath, core.formatLine(entry));
		} catch (e: unknown) {
			deps.log(`skill-dispatch: the journal did not take the line: ${e instanceof Error ? e.message : String(e)}`);
		}
	};

	/** The rules and the declarations, read fresh, merged into one plan. Cheap: one stat per file per decision. */
	const decide = () => {
		const reads: { parsed: ReturnType<typeof core.parseRules>; path: string; mtime: number | null }[] = [];
		for (const path of deps.rulesPaths) {
			const held = readFresh(fresh, path, deps);
			// A file the machine names and that is simply not there is not a fault: the installer's copy alone is a
			// whole machine. A file that is there and does not parse is, and mergeParsed says so with its path.
			if (held.text === null) continue;
			reads.push({ parsed: core.parseRules(held.text), path, mtime: held.mtime });
		}
		const merged = core.mergeParsed(reads);
		for (const err of merged.errors) deps.log(`skill-dispatch: ${err}`);
		const built = core.plan({ declarations: collectDeclarations(deps, deps.log), rules: merged.rules, log: deps.log });
		return { wanted: built.wanted as Rule[], budget: merged.budget as Record<string, number> };
	};

	const fire = (session: string, facts: Facts, opts: { mapText?: string | null } = {}): Sent[] => {
		const run = state(session);
		const { wanted, budget } = decide();
		const mapRule: Rule[] =
			opts.mapText === undefined
				? []
				: [{ skill: "skill-map", trigger: "session-start", kind: "session-start", arg: null, mode: "inject", maxChars: 8000, from: "machine", map: true }];
		const { fired, refused } = core.gate({ plan: [...mapRule, ...wanted], facts, state: run, caps: budget, log: deps.log });
		const out: Sent[] = [];
		for (const f of fired) {
			const rule = f.rule as Rule;
			const composed = compose(rule, facts, deps, opts.mapText ?? null);
			if (composed === null) {
				if (rule.mode === "watch") {
					// The moment happened and nothing was added to the window. That is a decision of the mechanism, and
					// the reading of a watch rule is exactly the question «how often does this situation come?».
					journal(core.journalLine({ at: deps.now(), effect: deps.effect(), session, decision: "watched", rule, chars: 0, detail: facts.detail, ruleFile: rule.ruleFile, ruleMtime: rule.ruleMtime }));
				} else if (rule.mode === "remind") {
					// A remind rule with no reminder text is a rule nobody wrote: the skill declared the situation but
					// not the line to hold. Saying so beats holding an empty message in front of the model all run.
					journal(core.journalLine({ at: deps.now(), effect: deps.effect(), session, decision: "no-reminder-text", rule, chars: 0, detail: `${rule.skill} declares every-turn without a pibot-remind line`, ruleFile: rule.ruleFile, ruleMtime: rule.ruleMtime }));
				}
				continue;
			}
			if (composed.chars >= rule.maxChars && !rule.map) {
				journal(core.journalLine({ at: deps.now(), effect: deps.effect(), session, decision: "over-budget", rule, chars: composed.chars, detail: `the text is ${composed.chars} characters against a budget of ${rule.maxChars}`, ruleFile: rule.ruleFile, ruleMtime: rule.ruleMtime }));
			}
			out.push({ rule, ...composed });
			journal(core.journalLine({ at: deps.now(), effect: deps.effect(), session, decision: "delivered", rule, chars: composed.chars, detail: facts.detail, ruleFile: rule.ruleFile, ruleMtime: rule.ruleMtime }));
		}
		for (const r of refused) {
			journal(core.journalLine({ at: deps.now(), effect: deps.effect(), session, decision: r.decision, rule: r.rule as Rule, chars: 0, detail: facts.detail, ruleFile: (r.rule as Rule).ruleFile, ruleMtime: (r.rule as Rule).ruleMtime }));
		}
		return out;
	};

	const handlers = {
		/** The wake-up: the map of the surface the run actually has, built from the machine's own lists. */
		onSessionStart(_payload: StartEvent, session: string) {
			const run = state(session);
			if (run.mapSent) return undefined;
			run.mapSent = true;
			const map = readFresh(fresh, deps.mapPath, deps);
			if (map.text === null) {
				deps.log(`skill-dispatch: no map at ${deps.mapPath} - the run starts without one`);
				journal(core.journalLine({ at: deps.now(), effect: deps.effect(), session, decision: "map-absent", rule: null, chars: 0 }));
				return undefined;
			}
			const sent = fire(session, { kind: "session-start", detail: `map ${map.text.length} characters` }, { mapText: map.text });
			const text = sent.map((s) => s.text).join("\n\n");
			if (!text) return { message: undefined as unknown };
			return { message: { role: "assistant", content: [{ type: "text", text }], timestamp: Date.now() } };
		},

		/** The reader's words: a phrase rule can want a skill before the run does anything. */
		onBeforeAgentStart(payload: BeforeAgentEvent, session: string) {
			const prompt = typeof payload?.prompt === "string" ? payload.prompt : "";
			const sent = fire(session, { kind: "phrase", prompt, detail: prompt.slice(0, 120) });
			const text = sent.filter((s) => s.rule.mode !== "remind").map((s) => s.text).join("\n\n");

			// The listing every request pays for is trimmed of the skills this dispatcher owns, and the map of their
			// moments is put in place of their descriptions. In-place mutation is what pi documents for
			// `systemPromptOptions`, and the map is byte-stable, so pi patches that section once rather than per
			// request. The journal line is what turns the saving from a claim into a measurement: it says how many
			// skills left the listing, how many characters of description stopped being sent, and what the map costs.
			const opts = payload?.systemPromptOptions;
			const trimmed = core.listingTrim(opts?.skills ?? [], decide().wanted);
			if (trimmed.hidden.length && opts?.sections) {
				opts.sections.skills_map = trimmed.mapText;
				journal(
					core.journalLine({
						at: deps.now(),
						effect: deps.effect(),
						session,
						decision: "listing-trimmed",
						chars: trimmed.savedChars,
						detail: `${trimmed.hidden.length} skills kept out of the model's listing; the listing is ${trimmed.listedOutChars} characters smaller than it was, ${trimmed.savedChars} of them taken out by this run, ${trimmed.mapChars} characters of map in their place`,
						ruleFile: null,
						ruleMtime: null,
					}),
				);
			}
			return text ? { message: { role: "user", content: [{ type: "text", text: `[pibot, не слова читателя]\n\n${text}` }], timestamp: Date.now() } } : undefined;
		},

		/** The call itself. A hint cannot be appended to a call that has not happened yet, so the wanted skills are
		 * remembered by the call's id and written into the answer at tool_result - the same seam route-guard labels
		 * an answer in, and the reason is the same: the call is the moment the habit is visible.
		 *
		 * `cwd` is the session's own working directory, and it is the root the product is weighed against - not the
		 * process's. Measured 2026-11-13: the daemon sits in /home/brom while the session it started sits in the
		 * repository it works on, so a moment that asked the process would call every product file of every chat
		 * outside the project, and would never fire anywhere. */
		onToolCall(payload: ToolCallEvent, session: string, cwd?: string) {
			const run = state(session);
			const call = payload?.toolCall ?? {};
			const input = payload?.input ?? call.arguments ?? {};
			const command = typeof input.command === "string" ? input.command : "";
			const tool = payload?.toolName ?? call.name ?? "";
			// The observation of the hint that was standing: the row is judged by two numbers, and this is the second.
			// Written before anything else is decided, because the next call is the evidence whatever it turns out to be
			// - including a call of the very tool the hint asked for, which fires no rule of its own and would otherwise
			// leave the reading with a delivered hint and no answer to it.
			if (run.awaiting) {
				const seen = run.awaiting;
				run.awaiting = null;
				// The rule that made the claim, looked up the way every other decision here looks it up: the plan is read
				// fresh per decision, so a rule file the reader edits mid-session is reflected in the observation too.
				const rule = decide().wanted.find((r) => r.skill === seen.rule && r.trigger === "direct-call") ?? null;
				journal(
					core.journalLine({
						at: deps.now(),
						effect: deps.effect(),
						session,
						decision: tool === seen.tool ? "hint-followed" : "hint-unmoved",
						rule,
						chars: 0,
						detail: tool === seen.tool ? `${seen.row} -> ${seen.tool}, and the next call went there (hint at ${seen.at})` : `${seen.row} -> ${seen.tool}, the next call was ${tool || "an unnamed tool"} (hint at ${seen.at})`,
					}),
				);
			}
			const paths = [input.path, input.file_path, input.filePath, ...(Array.isArray(input.paths) ? input.paths : [])].filter((p: unknown): p is string => typeof p === "string");
			const facts: Facts = { kind: "tool-call", paths, tool, detail: `${tool} ${command.slice(0, 80)}`.trim() };
			// The first file of the project a call changes is where the pipeline is wanted. What counts as the project's
			// own ground is the machine's declaration, so this line says the same thing in every repository.
			facts.touched = core.firstProductTouch({ tool, paths, root: cwd || deps.projectRoot(), owned: deps.machineAreas() });
			if (facts.touched) facts.detail = `${tool} → ${facts.touched}`; // the journal names the file that made the moment
			if (tool === "bash" && command) {
				const route = deps.classify(command);
				if (route && route.tool) {
					facts.kind = "direct-call";
					facts.route = { row: route.row, tool: route.tool };
					facts.detail = `${route.row} -> ${route.tool}`;
				}
			}
			const sent = fire(session, facts);
			if (sent.length && call.id) {
				if (run.waiting.size > 256) run.waiting.delete(run.waiting.keys().next().value as string);
				run.waiting.set(call.id, sent);
			}
			// Stand ready for the evidence. Only a hint that named an owner can be followed to that owner, and only the
			// last such hint is carried: the claim is about the call that comes next, not about a queue of claims.
			if (facts.kind === "direct-call" && facts.route && facts.route.tool && sent.length) run.awaiting = { row: facts.route.row, tool: facts.route.tool, rule: sent[sent.length - 1].rule.skill, at: deps.now() };
			return undefined; // the call runs as the agent wrote it; only its answer is annotated
		},

		onToolResult(payload: ToolResultEvent, session: string) {
			const run = state(session);
			const id = payload?.toolCallId ?? payload?.toolCall?.id;
			const waiting = id ? run.waiting.get(id) : undefined;
			if (!id || !waiting || !waiting.length) return undefined;
			run.waiting.delete(id);
			const content = Array.isArray(payload?.content) ? payload.content : [];
			return { content: [...content, ...waiting.map((w) => ({ type: "text", text: w.text }))] };
		},

		/** A turn that carried no tool call is an answer. Here it is only measured: the skill that shapes the answer
		 * arrives earlier, in front of every request (see onContext), because after the answer the moment is gone. */
		onTurnEnd(payload: TurnEndEvent, session: string) {
			if ((payload?.toolResults ?? []).length > 0) return undefined;
			fire(session, { kind: "before-answer", detail: `turn of ${String(payload?.assistantText ?? "").length} characters` });
			return undefined;
		},

		/** The disposition: while the run works, the short rule stays in front of the model, so the answer is written
		 * with it there. Pi asks this hook before every request - that is the moment «перед тем, как агент ответит». */
		onContext(payload: ContextEvent, session: string) {
			const run = state(session);
			const messages = Array.isArray(payload?.messages) ? payload.messages : [];
			const { wanted, budget } = decide();
			// A standing rule is asked for again on every request: `seen` is therefore the request's own, not the run's.
			// With the run's map in here the rule was held once and then refused as a duplicate for the rest of the run -
			// which is not a disposition, it is a note that arrived at the wrong end of the run and never came back.
			// What limits it is the run's ceiling for the mode, counted in appends, and that counter stays the run's.
			const gate: RemindGate = { seen: new Map(), delivered: run.delivered };
			const { fired } = core.gate({ plan: wanted.filter((r: Rule) => r.mode === "remind"), facts: { kind: "every-turn" }, state: gate, caps: budget, log: () => {} });
			const extras: unknown[] = [];
			for (const f of fired) {
				const rule = f.rule as Rule;
				const composed = compose(rule, { kind: "every-turn" }, deps, null);
				if (!composed) continue;
				const held = run.reminds.get(rule.skill) || { appends: 0, chars: 0, logged: false };
				held.appends += 1;
				held.chars += composed.chars;
				run.reminds.set(rule.skill, held);
				if (held.appends === 1) {
					// The first append is said out loud: a standing rule that is never written down anywhere is a rule
					// the reading of the journal cannot show holding the window, and the reading is the proof the reader
					// asked for. The bill for the rest of the run arrives at agent_end as one line.
					journal(core.journalLine({ at: deps.now(), effect: deps.effect(), session, decision: "remind-held", rule, chars: composed.chars, detail: `the first of the run; the ceiling for the mode is ${budget.remind ?? "the default"}`, ruleFile: rule.ruleFile, ruleMtime: rule.ruleMtime }));
				}
				extras.push({ role: "user", content: [{ type: "text", text: composed.text }], timestamp: Date.now() });
			}
			return extras.length ? { messages: [...messages, ...extras] } : undefined;
		},

		/** The bill for the reminders: one line per skill per run, so the price of holding a rule in the window is a
		 * number in the journal rather than a feeling. */
		onAgentEnd(_payload: StartEvent, session: string) {
			const run = state(session);
			for (const [skill, held] of run.reminds) {
				if (held.logged) continue;
				held.logged = true;
				journal(core.journalLine({ at: deps.now(), effect: deps.effect(), session, decision: "remind-window", rule: { skill, trigger: "every-turn", kind: "every-turn", arg: null, mode: "remind", maxChars: 0, from: "machine" }, chars: held.chars, times: held.appends }));
			}
			return undefined;
		},
	};

	pi.on("session_start", (p, c) => handlers.onSessionStart(p as StartEvent, c?.sessionId ?? "session"));
	pi.on("before_agent_start", (p, c) => handlers.onBeforeAgentStart(p as BeforeAgentEvent, c?.sessionId ?? "session"));
	pi.on("tool_call", (p, c) => handlers.onToolCall(p as ToolCallEvent, c?.sessionId ?? "session", typeof c?.cwd === "string" ? c.cwd : undefined));
	pi.on("tool_result", (p, c) => handlers.onToolResult(p as ToolResultEvent, c?.sessionId ?? "session"));
	pi.on("turn_end", (p, c) => handlers.onTurnEnd(p as TurnEndEvent, c?.sessionId ?? "session"));
	pi.on("context", (p, c) => handlers.onContext(p as ContextEvent, c?.sessionId ?? "session"));
	pi.on("agent_end", (p, c) => handlers.onAgentEnd(p as StartEvent, c?.sessionId ?? "session"));

	return handlers;
}

/** What the classifier of production is: route-guard's own reading of the machine's table. The census, the guard and
 * this file count the same call the same way because there is one classifier and it is the one the report reads by.
 * The counts map is ours and thrown away: the guard's tally, its ceilings and its refusals are untouched by a read
 * that only wants to know which row a command sits in.
 *
 * Exported because it is the seam between two files of this repository, and a seam tested only through a fake of
 * itself is a seam nobody tests: the wiring test below hands the real one to the dispatcher and asks what a
 * `git log` from a real session arrives as.
 */
export function productionClassify() {
	// The counts map belongs to the core and holds one number per row: how many times that row has been asked in
	// this reading. Ours is a scratch pad - the dispatcher wants the row and the tool of a call, nothing else - and
	// it is thrown away with the closure. Declaring it as anything richer than what the core writes into it is a
	// type error the compiler is right to refuse: the core does `counts.set(bucket, already + 1)`.
	const counts = new Map<string, number>();
	const st = { mode: "note", ceiling: 0, log: () => {}, counts };
	return (command: string): { row: string; tool: string | null } | null => {
		const decided = routeGuard.decide(command, { ...st, mode: "note" });
		if (decided.action === "pass") return null;
		return { row: decided.bucket ?? decided.action, tool: decided.action === "note" ? (decided as { tool?: string }).tool ?? null : null };
	};
}

function defaultDeps(): Deps {
	const proc = (globalThis as { process?: { env?: Record<string, string | undefined>; cwd?: () => string } }).process;
	const env = proc?.env ?? {};
	const home = env.HOME ?? "/root";
	const agentDir = env.PI_AGENT_DIR || `${home}/.pi/agent`;
	const fsNode = require("node:fs") as {
		readFileSync: (p: string, e: string) => string;
		appendFileSync: (p: string, t: string) => void;
		mkdirSync: (p: string, o: { recursive: boolean }) => void;
		statSync: (p: string) => { mtimeMs: number };
		readdirSync: (p: string, o: { withFileTypes: true }) => { name: string; isDirectory: () => boolean }[];
	};
	const pathNode = require("node:path") as { join: (...p: string[]) => string; dirname: (p: string) => string };
	const journalDir = `${home}/.pibot/journal`;
	const deps: Deps = {
		agentDir,
		skillDirs: [`${agentDir}/skills`, `${proc?.cwd?.() ?? "."}/.pi/skills`],
		journalPath: pathNode.join(journalDir, "dispatch.jsonl"),
		mapPath: `${agentDir}/skill-map.md`,
		rulesPaths: [`${agentDir}/extensions/skill-dispatch/skill-triggers.json`, `${agentDir}/skill-triggers.json`],
		effect: () => {
			try {
				return core.latestEffectId(fsNode.readFileSync(pathNode.join(journalDir, "effectiveness.jsonl"), "utf8"));
			} catch {
				return null;
			}
		},
		log: (line) => {
			try {
				fsNode.appendFileSync(pathNode.join(journalDir, "skill-dispatch.log"), `${new Date().toISOString()} ${line}\n`);
			} catch {
				/* nothing here may take a call down */
			}
		},
		fsLayer: {
			readFile: (p) => {
				try {
					return fsNode.readFileSync(p, "utf8");
				} catch {
					return null;
				}
			},
			appendFile: (p, text) => {
				fsNode.mkdirSync(pathNode.dirname(p), { recursive: true });
				fsNode.appendFileSync(p, text);
			},
			mtimeMs: (p) => {
				try {
					return fsNode.statSync(p).mtimeMs;
				} catch {
					return null;
				}
			},
		},
		classify: () => null, // replaced below with route-guard's reading; until then nothing classifies and nothing fires
		projectRoot: () => proc?.cwd?.() ?? ".",
		machineAreas: () => readOwnedAreas(fsNode, deps.rulesPaths),
		listSkills: (dir) => {
			try {
				return fsNode.readdirSync(dir, { withFileTypes: true }).filter((d) => d.isDirectory()).map((d) => d.name);
			} catch {
				return [];
			}
		},
		now: () => new Date().toISOString(),
	};
	deps.classify = productionClassify();
	return deps;
}

/**
 * The areas the machine owns, read out of the rule files in the order the dispatcher reads them, last declaration
 * winning - the same order that lets the reader's own file override the installer's copy about a rule. The bytes are
 * looked at only when they moved. Nothing here repeats the list: the default is the core's, and a file that names one
 * adds to it for every skill at once.
 */
function readOwnedAreas(fsNode: { readFileSync: (p: string, e: string) => string }, paths: string[]): string[] {
	let out = core.DEFAULT_OWNED as string[];
	for (const path of paths) {
		try {
			const parsed = core.parseRules(fsNode.readFileSync(path, "utf8"));
			if (parsed.owned) out = parsed.owned;
		} catch {
			/* a file the machine names and that is not there is not a fault */
		}
	}
	return out;
}

export default function skillDispatch(pi: PiHost) {
	attach(pi, defaultDeps());
}
