// skill-dispatch-core.test.js - the declarations, the merge, the matching and the gate.
//
// Rows 1.1, 1.2 and 1.3 of openspec/changes/skills-declare-their-own-triggers are decided here: what a skill's own
// file says, what the machine's file says on top of it, and what the run is given when both speak.
//   node --test tools/agent-extensions/skill-dispatch-core.test.js

import test from "node:test";
import assert from "node:assert/strict";

import core from "./skill-dispatch-core.js";

const SKILL_STRING = `---
name: own-the-tool
description: Which tool answers which question.
metadata:
  pibot-trigger: direct-call
  pibot-remind: "Спроси инструмент."
---
Body.
`;

const SKILL_LIST = `---
name: multi
description: Several situations.
metadata:
  pibot-trigger: [direct-call, path:openspec/**]
---
Body.
`;

const SKILL_COMMAS = `---
name: commas
description: Comma list.
metadata:
  pibot-trigger: "session-start, every-turn"
---
Body.
`;

const SKILL_DASHES = `---
name: dashes
description: A YAML list.
metadata:
  pibot-trigger:
    - direct-call
    - row:unrouted
---
Body.
`;

const SKILL_TOPLEVEL = `---
name: toplevel
description: Declared before the field settled.
pibot-trigger: before-answer
---
Body.
`;

const SKILL_OFF = `---
name: silent
description: Here, never fired.
metadata:
  pibot-trigger: off
---
Body.
`;

const SKILL_SILENT = `---
name: plain
description: Says nothing about when it is wanted.
---
Body.
`;

const SKILL_UNCLOSED = `---
name: broken
description: The fence never closes.
metadata:
  pibot-trigger: direct-call
`;

const SKILL_NO_FENCE = `# Just a body, no frontmatter at all.
`;

/** Row 1.1: the shapes a declaration can take, and the two ways a file can say nothing. */
test("1.1 a skill's own trigger is read from its frontmatter, in both shapes, and silence is a declaration too", () => {
	const cases = [
		["the string form", SKILL_STRING, { triggers: ["direct-call"], remind: "Спроси инструмент.", off: false, declared: true }],
		["the bracket list", SKILL_LIST, { triggers: ["direct-call", "path:openspec/**"], off: false, declared: true }],
		["the comma form", SKILL_COMMAS, { triggers: ["session-start", "every-turn"], off: false, declared: true }],
		["the YAML list form", SKILL_DASHES, { triggers: ["direct-call", "row:unrouted"], off: false, declared: true }],
		["the bare top-level form", SKILL_TOPLEVEL, { triggers: ["before-answer"], off: false, declared: true }],
		["declared off", SKILL_OFF, { triggers: ["off"], off: true, declared: true }],
		["declared nothing", SKILL_SILENT, { triggers: [], off: false, declared: false }],
	];
	for (const [what, text, want] of cases) {
		const got = core.parseDeclarations(text);
		assert.deepEqual(got.triggers, want.triggers, `${what}: triggers`);
		assert.equal(got.off, want.off, `${what}: off`);
		assert.equal(got.declared, want.declared, `${what}: declared`);
		if (want.remind !== undefined) assert.equal(got.remind, want.remind, `${what}: remind`);
		assert.equal(got.malformed, false, `${what}: must not be malformed`);
	}

	// A file whose frontmatter never closes is reported, not guessed at: guessing where a fence ended would put
	// body lines into the machine's picture of what the skill declared.
	assert.equal(core.parseDeclarations(SKILL_UNCLOSED).malformed, true, "an unclosed fence is reported as unreadable");
	// A file with no frontmatter declares nothing and is not an error: pi does not load it either.
	const naked = core.parseDeclarations(SKILL_NO_FENCE);
	assert.equal(naked.declared, false, "no frontmatter declares nothing");
	assert.equal(naked.malformed, false, "no frontmatter is not a broken file");

	// Seven fixture skills above; six of them declare something about when they are wanted (one says nothing, one
	// says off, which is still a declaration).
	assert.equal([SKILL_STRING, SKILL_LIST, SKILL_COMMAS, SKILL_DASHES, SKILL_TOPLEVEL, SKILL_OFF, SKILL_SILENT].filter((t) => core.parseDeclarations(t).declared).length, 6);
});

const RULES_JSON = JSON.stringify({
	budget: { hint: 1, inject: 1, remind: 2, watch: 1 },
	rules: [
		{ skill: "own-the-tool", trigger: "direct-call", mode: "inject", maxChars: 123, why: "по вопросу строки" },
		{ skill: "not-installed", trigger: "row:unrouted", mode: "hint" },
		{ skill: "ripwire-*", trigger: "phrase:разбор", mode: "hint", maxChars: 300 },
		{ skill: "silent", trigger: "direct-call", mode: "hint" },
		{ skill: "bad-mode", trigger: "direct-call", mode: "shout" },
		{ skill: "bad-kind", trigger: "telepathy", mode: "hint" },
	],
});

/** Row 1.2, the shape half: what the machine's file may say, and what it says wrong. */
test("1.2 the machine's file is read, and a rule that cannot be honoured is named rather than skipped in silence", () => {
	const parsed = core.parseRules(RULES_JSON);
	assert.equal(parsed.rules.length, 4, `four rules can be honoured, got ${parsed.rules.length}: ${parsed.errors.join("; ")}`);
	assert.deepEqual(
		parsed.errors.map((e) => e.split(": ")[1]).sort(),
		[`no such mode "shout"`, `no such situation "telepathy"`].sort(),
		"the two impossible rules are named with their reason",
	);
	assert.equal(parsed.rules[0].mode, "inject", "the rule's mode is honoured");
	assert.equal(parsed.rules[0].maxChars, 123, "the rule's price is honoured");
	assert.equal(parsed.budget.hint, 1, "the run's budget is read");

	const broken = core.parseRules("{not json");
	assert.equal(broken.rules.length, 0);
	assert.match(broken.errors[0], /^the rule file is not JSON/);
	assert.deepEqual(core.parseRules('{"nothing":1}').errors, ["the rule file has no `rules` list"]);
});

/** Row 1.2, the merge half: who wins where both speak, and what happens to a name that is not there. */
test("1.2 the machine's file wins about price and order, and a skill that declares itself off stays out", () => {
	const declarations = [
		{ name: "own-the-tool", dir: "/s/own-the-tool", file: "/s/own-the-tool/SKILL.md", triggers: ["direct-call"], remind: "Спроси инструмент.", off: false },
		{ name: "silent", dir: "/s/silent", file: "/s/silent/SKILL.md", triggers: ["off"], remind: null, off: true },
		{ name: "ripwire-orient", dir: "/s/ripwire-orient", file: "/s/ripwire-orient/SKILL.md", triggers: [], remind: null, off: false },
		{ name: "self-declared", dir: "/s/self-declared", file: "/s/self-declared/SKILL.md", triggers: ["before-answer"], remind: "Черновик, потом правка.", off: false },
	];
	const parsed = core.parseRules(RULES_JSON);
	const logged = [];
	const { wanted, skipped } = core.plan({ declarations, rules: parsed.rules, log: (l) => logged.push(l) });

	const own = wanted.find((w) => w.skill === "own-the-tool");
	assert.ok(own, "the skill the machine named is wanted");
	assert.equal(own.mode, "inject", "the machine's mode wins over the skill's default");
	assert.equal(own.maxChars, 123, "the machine's price wins");
	assert.equal(own.remind, "Спроси инструмент.", "the reminder text stays the skill's, because only its file knows it");
	assert.equal(own.from, "machine", "the decision says where the rule came from");

	assert.ok(!wanted.some((w) => w.skill === "silent"), "a skill that declared itself off is not fired by anyone");
	assert.ok(skipped.some((s) => s.why.includes("silent declared itself off")), "and the skip is recorded with its reason");
	assert.ok(skipped.some((s) => s.why.includes('no installed skill named "not-installed"')), "a rule naming a skill that is not installed names the skill and fires nothing");
	assert.ok(wanted.some((w) => w.skill === "ripwire-orient" && w.kind === "phrase"), "a wildcard rule reaches a skill that cannot speak for itself");

	const self = wanted.find((w) => w.skill === "self-declared");
	assert.ok(self, "a declaration with no machine rule is a rule of its own");
	assert.equal(self.mode, "watch", "a bare situation takes the mode the situation implies");
	assert.equal(self.from, "skill", "and the decision says the skill itself asked for it");
	assert.equal(self.maxChars, core.DEFAULT_MAX_CHARS.watch, "at the default price");
});

/** Row 1.3: which situation wants which rule, at the boundary where the situation is real. */
test("1.3 each trigger fires on its own situation and not on the others", () => {
	const rule = (trigger) => ({ skill: "s", trigger, kind: trigger.split(/[:\s]+/)[0], arg: trigger.slice(trigger.split(/[:\s]+/)[0].length + 1) || null, mode: "hint", maxChars: 100 });
	const yes = (trigger, facts) => assert.ok(core.wants(rule(trigger), facts), `${trigger} should want ${JSON.stringify(facts)}`);
	const no = (trigger, facts) => assert.ok(!core.wants(rule(trigger), facts), `${trigger} should not want ${JSON.stringify(facts)}`);

	yes("session-start", { kind: "session-start" });
	no("session-start", { kind: "tool-call" });
	yes("every-turn", { kind: "every-turn" });
	yes("before-answer", { kind: "before-answer" });
	yes("direct-call", { kind: "direct-call", route: { row: "the-index-tool", tool: "repo_read" } });
	no("direct-call", { kind: "tool-call", route: null });
	no("direct-call", { kind: "direct-call", route: { row: "build-or-test", tool: null } }); // the shell's own row is not a catch
	yes("row:unrouted", { kind: "tool-call", route: { row: "unrouted", tool: null } });
	no("row:unrouted", { kind: "tool-call", route: { row: "version-history", tool: null } });
	yes("path:openspec/**", { kind: "tool-call", paths: ["openspec/changes/x/tasks.md"] });
	no("path:openspec/**", { kind: "tool-call", paths: ["tools/x.mjs"] });
	yes("phrase:разбор", { kind: "phrase", prompt: "сделай разбор прогона" });
	no("phrase:разбор", { kind: "phrase", prompt: "почини тест" });

	// The glob is the same reading the guards use: `**` crosses directories, `*` does not.
	assert.ok(core.globToRe("openspec/**/*.md").test("openspec/changes/a/b/tasks.md"));
	assert.ok(!core.globToRe("*.ts").test("tools/agent-extensions/a.ts"));
	assert.ok(core.globToRe("*.ts").test("a.ts"));
});

/** Row 1.3, the price half: once per run, per mode ceiling, and a text over its own budget is reported. */
test("1.3 the same trigger fires once, a mode stops at its ceiling, and what is refused is still recorded", () => {
	const mk = (trigger, mode, maxChars) => {
		const kind = trigger.split(/[:\s]+/)[0];
		return { skill: trigger, trigger, kind, arg: trigger.slice(kind.length + 1) || null, mode, maxChars };
	};
	const rules = [mk("direct-call", "hint", 700), mk("row:unrouted", "hint", 500), mk("every-turn", "remind", 400)];
	const state = { seen: new Map(), delivered: new Map() };

	const first = core.gate({ plan: rules, facts: { kind: "direct-call", route: { row: "unrouted", tool: "x" } }, state, caps: { hint: 2, remind: 6 } });
	assert.deepEqual(first.fired.map((f) => f.rule.skill), ["direct-call", "row:unrouted"], "a call can sit in one row and answer to two rules at once");
	assert.deepEqual(first.refused, [], "nothing is refused on an empty run");

	const again = core.gate({ plan: rules, facts: { kind: "direct-call", route: { row: "unrouted", tool: "x" } }, state, caps: { hint: 2, remind: 6 } });
	assert.deepEqual(again.fired, [], "the same trigger on the same skill does not fire twice in one run");
	assert.deepEqual(again.refused.map((r) => [r.rule.skill, r.decision]), [["direct-call", "duplicate"], ["row:unrouted", "duplicate"]]);

	// A mode the run has spent: a rule nobody met yet, in a mode whose ceiling is already reached. The refusal names
	// the ceiling, because «this trigger fired before» and «this run has no hints left» are different findings about
	// different rules and a reading that conflates them would tune the wrong one.
	const third = core.gate({ plan: [mk("path:**", "hint", 100)], facts: { kind: "tool-call", paths: ["a/b"] }, state, caps: { hint: 2, remind: 6 } });
	assert.deepEqual(third.fired, [], "a rule in a spent mode delivers nothing");
	assert.deepEqual(third.refused.map((r) => [r.rule.skill, r.decision]), [["path:**", "over-cap"]], "and the refusal is the ceiling's, not the trigger's");

	const state2 = { seen: new Map(), delivered: new Map() };
	const every = core.gate({ plan: [mk("every-turn", "remind", 400)], facts: { kind: "every-turn" }, state: state2, caps: { remind: 3 } });
	assert.deepEqual(every.fired.map((f) => f.rule.skill), ["every-turn"], "a disposition is asked for once, and the wiring keeps it in front of the run");

	// The line the machine writes is one shape and one key order: the reading and `jq` agree or they do not agree.
	const line = core.formatLine(core.journalLine({ at: "2026-11-12T00:00:00.000Z", effect: "E26", session: "s1", decision: "delivered", rule: rules[0], chars: 42, ruleFile: "/r/skill-triggers.json", ruleMtime: 111 }));
	assert.deepEqual(Object.keys(JSON.parse(line)), ["at", "effect", "session", "decision", "trigger", "skill", "mode", "from", "chars", "ruleFile", "ruleMtime"]);
	assert.deepEqual(core.journalLine({ at: "x", effect: null, session: "s", decision: "duplicate", rule: rules[0], chars: 0 }), { at: "x", effect: null, session: "s", decision: "duplicate", trigger: "direct-call", skill: "direct-call", mode: "hint", from: null, chars: 0 });
});

// 1.2 of `universal-triggers-and-rows-with-owners`: where the machine's own ground is, the machine says. The file the
// installer carries and the file the reader wrote are read in that order, and the last one that names areas decides -
// so a reader may add an area without editing a single skill, and a deploy that brings a new area changes the moment
// for every skill at once.
test("the areas the machine owns come from its own declaration", () => {
	const plain = core.parseRules(JSON.stringify({ rules: [], budget: {} }));
	assert.equal(plain.owned, null, "a file that says nothing about areas does not decide the matter");

	const declared = core.parseRules(JSON.stringify({ rules: [], "области": ["openspec/", "generated/"] }));
	assert.deepEqual(declared.owned, ["openspec/", "generated/"], "the areas are read as they are written");

	const merged = core.mergeParsed([
		{ parsed: declared, path: "/installer/skill-triggers.json", mtime: 1 },
		{ parsed: core.parseRules(JSON.stringify({ rules: [], "области": ["vendor/"] })), path: "/reader/skill-triggers.json", mtime: 2 },
	]);
	assert.deepEqual(merged.owned, ["vendor/"], "the reader's own file is read last and decides");

	// And the decision is applied where it belongs: to the touch, not to a copy of the list inside a skill.
	const root = "/proj";
	assert.equal(core.firstProductTouch({ tool: "write", paths: ["/proj/src/app.ts"], root, owned: declared.owned }), "src/app.ts", "the product is still the product");
	assert.equal(core.firstProductTouch({ tool: "write", paths: ["/proj/generated/schema.json"], root, owned: declared.owned }), null, "and an area the machine named is not");
	assert.equal(core.firstProductTouch({ tool: "write", paths: ["/home/u/scratch/x.ts"], root, owned: declared.owned }), null, "and a file outside the repository the session works in is nobody's product");
	assert.equal(core.firstProductTouch({ tool: "read", paths: ["/proj/src/app.ts"], root, owned: declared.owned }), null, "reading is not touching: the moment is about a change");
	assert.equal(core.firstProductTouch({ tool: "edit", paths: ["../outside/x.ts"], root, owned: declared.owned }), null, "and a path that walks out of the repository is not answered by guessing");
});

// ---------------------------------------------------------------------------
// Row 5.7 of openspec/changes/the-tool-surface-pays-for-itself: the listing every request pays for is
// trimmed of the skills the dispatcher owns, and a map of their moments takes the place of their
// descriptions. Measured 2026-11-13 before any of this: 33 skills listed at 15 690 bytes, 3 371 tokens,
// 27.7% of the context a session starts with, none hidden.
// ---------------------------------------------------------------------------

const loadedSkill = (name, description, path, hidden = false) => ({ name, description, filePath: path, disableModelInvocation: hidden });
const claim = (skill, kind, arg = null) => ({ skill, kind, arg, mode: "hint", maxChars: 200 });
const loadedSet = () => [
	// The two descriptions are the real ones, taken from the catalog ripwire's own installer put on this machine, so
	// the byte comparison below is made against what the machine really sends rather than against toy text.
	loadedSkill("ripwire-find-bug", "You have a SYMPTOM - crash, exception, wrong output, failing test, error string - and don't know which code is responsible. Ranks candidates; a stack trace or sanitizer output maps onto frames innermost-first; one clear hit plus one focused read is enough.", "/home/u/.pi/agent/skills/ripwire-find-bug/SKILL.md"),
	loadedSkill("pi-lens-ast-grep", "Use when searching or replacing code patterns - use ast-grep instead of text search for semantic accuracy", "/home/u/.pi/agent/npm/node_modules/pi-lens/skills/pi-lens-ast-grep/SKILL.md"),
	loadedSkill("answer-shape", "The shape of an answer to the reader.", "/home/u/.pi/agent/skills/answer-shape/SKILL.md"),
	loadedSkill("plain-russian-prose", "Prose the reader reads.", "/home/u/.pi/agent/skills/plain-russian-prose/SKILL.md"),
	loadedSkill("own-the-tool", "Which tool answers which question.", "/home/u/.pi/agent/skills/own-the-tool/SKILL.md", true),
	loadedSkill("never-claimed", "Nobody's rule names it.", "/home/u/.pi/agent/skills/never-claimed/SKILL.md"),
];
const CLAIMS = [claim("ripwire-find-bug", "phrase", "(?:crash|failing test)"), claim("pi-lens-ast-grep", "path", "src/**"), claim("answer-shape", "every-turn"), claim("plain-russian-prose", "before-answer"), claim("own-the-tool", "direct-call")];

test("5.7 a skill the dispatcher brings on a moment stops being described, and says so in the map", () => {
	const LOADED = loadedSet();
	const out = core.listingTrim(LOADED, CLAIMS);
	assert.equal(LOADED[0].disableModelInvocation, true, "the sharp claim took the description out of the listing");
	assert.equal(LOADED[1].disableModelInvocation, true, "a path claim does the same, and this is the only route for a skill another repository installed");
	assert.equal(LOADED[5].disableModelInvocation, false, "a skill no rule claims is left exactly as it was");
	assert.ok(out.savedChars > 200, `the listing entry that stopped being sent is measured as the whole entry, description and path and all: ${out.savedChars}`);
	const names = out.hidden.map((h) => h.name);
	assert.deepEqual(names, ["own-the-tool", "pi-lens-ast-grep", "ripwire-find-bug"], "the map is sorted, so two runs read the same bytes and pi patches the section once");
	assert.ok(out.hidden.every((h) => h.rel && !h.rel.includes("/home/u/")), "the paths share one root in the header instead of repeating it per line");
	assert.match(out.mapText, new RegExp(`\\n- ripwire-find-bug: phrase \\(\\?:crash\\|failing test\\) - ${out.hidden[2].rel.replace(/[/\\]/g, "\\$&")}`), "the line says the name, the moment, and where the file is");
});

test("5.7 a skill wanted on every turn or before every answer stays where the model can see it", () => {
	const LOADED = loadedSet();
	const out = core.listingTrim(LOADED, CLAIMS);
	assert.equal(LOADED[2].disableModelInvocation, false, "every-turn is not a moment, it is a standing want: hiding it trades tokens for a silent loss");
	assert.equal(LOADED[3].disableModelInvocation, false, "before-answer the same - the shape of an answer is not something a trigger may be trusted to catch");
	assert.ok(!out.hidden.some((h) => h.name === "answer-shape" || h.name === "plain-russian-prose"), "and neither of them appears in the map, because neither of them left the listing");
});

test("5.7 the map is the same bytes twice, and a skill pi already hides is not counted twice", () => {
	// A fresh set per call: the function is allowed to mutate what it was given, and a test that shares one array
	// between two runs would measure its own earlier run instead of the second one.
	const LOADED = loadedSet();
	const first = core.listingTrim(LOADED, CLAIMS);
	const second = core.listingTrim(LOADED, CLAIMS);
	assert.equal(second.mapText, first.mapText, "byte-stable: a map that changed between runs would cost a prompt patch per request");
	assert.equal(second.savedChars, 0, "the second run takes nothing out - the descriptions were already out, and a saving may not be booked twice");
	const ours = first.hidden.find((h) => h.name === "own-the-tool");
	assert.ok(ours, "a skill pi hides from its own frontmatter is still in the map, because reachability is the map's job and not pi's");
	assert.ok(first.mapChars > 0 && first.mapChars < first.listedOutChars, `the map of the moments costs less than the listing it replaces: ${first.mapChars} against ${first.listedOutChars}`);
	assert.equal(first.hidden.reduce((sum, h) => sum + h.entryChars, 0), first.listedOutChars, "every hidden skill is accounted for by the entry bytes it took out of the listing");
	assert.ok(second.savedChars === 0 && second.mapChars === first.mapChars, "the second run over the same loaded set takes nothing more out and says the same bytes");
});
