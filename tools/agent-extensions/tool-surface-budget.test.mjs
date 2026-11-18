// What the tool surface this repository installs costs every request, measured rather than felt - row 2.1 of
// agent-tool-surface-rework.
//
// What is measured is the surface as it is SENT: the ten tools buildTools returns, each with its registered
// description (including the naming text the core appends), the descriptions of its parameters, its prompt snippet
// and its prompt guidelines. workbench.ts is copied by the installer to ~/.pi/agent/extensions/workbench/index.ts,
// which pi loads into EVERY project a session on this machine runs in, so the figure below is paid by every session
// on this machine on every request, not once by this repository.
//
// The method was chosen over scanning string literals in the source, and that choice is measured: a literal scan of
// workbench.ts on 2026-11-17 answered 25114 characters over 66 description keys, while the same surface built and
// measured as it ships answers 36721 characters (descriptions 15574, parameter descriptions 11364, prompt
// guidelines 8615, snippets 1168), about 9180 tokens at the harness estimate of chars/4. The literal scan misses the
// naming text the core appends at build time - 566 to 716 characters per door - and every parameter that only exists
// inside a builder function. An earlier attempt tonight walked per-tool objects and undercounted twice more,
// answering zero for three tools.
//
// The baseline these bounds were set against, measured 2026-11-17 at commit 40ad6a6 with this very test:
// 36721 characters. Before this change's rows the same measure answered 36090; the two rows that merged the journal
// tool's shapes and moved the deploy pair into `state` added 631 between them - a row that removes an action and a
// parameter can still cost tokens, which is why the bound has to live in a test rather than in a note.
//
// What must NOT be trimmed to reach the bounds is a sentence that carries a measurement. Several of these
// descriptions exist because a measured refusal happened when the sentence was absent: openspec_query's rule that
// the same question asked twice is answered once (measured 2 of 14 refused calls, 127731 and 25508 characters
// spent on one question), restart_own_host's difference between the reader's restart and the session's own (one
// measured no-op where the guard was a rule instead of code), service_journal's rule that a match inside a quoted
// payload is not the line's signal. The tests that quote phrases out of these descriptions are what stand in the
// way of a trim that would eat them, and they stay green.

import test from "node:test";
import assert from "node:assert";
import { makeDeps, makeWorkState, makeHostRestartState, buildTools } from "./workbench.ts";

const TOTAL_BOUND = 34000;
const PER_DESCRIPTION_BOUND = 1800;

// Two bounds, because the three OpenSpec doors do not carry prose alone: each ends its description with the
// naming text `core.doorNote` generates, and pi shows that text as part of the same string. Measured 2026-11-17
// with the doors built as they ship: the note is 566 characters for openspec_query, 641 for openspec_work and
// 680 for openspec_write. Cutting those three descriptions to 1800 total would mean cutting prose that six
// wiring tests quote out of them - guards 4.1, 7.3, 2.1, 2.3, 1.2 and 11 each name a sentence and print it in
// its refusal. The trim that leaves every one of them standing leaves openspec_query at 1814 characters of
// prose. So the plain bound guards the seven doors that carry prose only, and a second, stated bound guards
// the three that also carry the generated note. Where the alternative lies is said once, in design decision 7:
// the naming text could live in `promptGuidelines` instead, which costs the same tokens and puts the whole
// 1800 within reach again - a change of shape, not of budget, and the reader's word to take.
const NAMING_NOTE = "What this door never does:";
const NAMED_DESCRIPTION_BOUND = 2400;

// Row 2.2: the doors measured at ZERO calls over the last 30 days of this machine's own session transcripts
// (48 files, 12 projects, 14732 tool calls, counted 2026-11-17). A declared door costs its text on every
// request to every project; a deferred door costs nothing until a session reaches for it.
const DEFERRED = ["openspec_project", "openspec_install_state", "openspec_install_update"];
const RULES_FILE = new URL("../../tools/agent-rules/AGENTS.md", import.meta.url);

function measure() {
	const tools = buildTools(makeDeps({}), makeHostRestartState(), makeWorkState());
	return tools.map((t) => {
		const params = Object.entries((t.parameters && t.parameters.properties) || {})
			.map(([name, p]) => ({ name, length: String((p && p.description) || "").length }));
		return {
			name: t.name,
			// What pi is told about reach: "direct" is declared to the model, "deferred" is registered and
			// callable but undeclared until tool_search loads it. An absent field means pi's own default.
			exposure: String(t.exposure || "direct"),
			namespace: t.namespace ? String(t.namespace.name || "") : "",
			namespaceDescription: t.namespace ? String(t.namespace.description || "").length : 0,
			descriptionText: String(t.description || ""),
			guidelinesText: (t.promptGuidelines || []).join("\n"),
			snippetText: String(t.promptSnippet || ""),
			description: String(t.description || "").length,
			paramTotal: params.reduce((a, p) => a + p.length, 0),
			params,
			guidelines: (t.promptGuidelines || []).reduce((a, g) => a + g.length, 0),
			snippet: String(t.promptSnippet || "").length,
		};
	});
}

const ALL = measure();
const total = (list) => list.reduce((a, m) => a + m.description + m.paramTotal + m.guidelines + m.snippet, 0);
const byLargestDescription = () => [...ALL].sort((a, b) => b.description - a.description);
const report = (list) => list.map((m) => `  ${m.name}: description ${m.description}, parameters ${m.paramTotal}, guidelines ${m.guidelines}, snippet ${m.snippet}`).join("\n");

test("the surface is measured as it ships, and the measurement cannot quietly measure nothing", () => {
	assert(ALL.length >= 10, `the built surface carries ${ALL.length} tools; this repository installs ten, so the measure is reading the wrong thing: ${ALL.map((m) => m.name).join(", ")}`);
	for (const m of ALL) {
		assert(m.description >= 200, `${m.name} carries a ${m.description}-character description; a stub would pass any budget, and the four parts a description owes cannot fit in it`);
	}
	const withParams = ALL.filter((m) => m.params.length >= 1);
	assert(withParams.length >= 8, `${withParams.length} of ${ALL.length} tools carry parameter descriptions; the schema is what an agent reads to call a door correctly, and a measure that finds none is not measuring the surface`, );
	assert(total(ALL) > 30000, `the whole measured surface is ${total(ALL)} characters; that is not this surface, so the bounds below mean nothing`);
});

test("no tool's own description outgrows the bound the surface is written to", () => {
	const boundOf = (m) => (m.descriptionText.includes(NAMING_NOTE) ? NAMED_DESCRIPTION_BOUND : PER_DESCRIPTION_BOUND);
	const over = byLargestDescription().filter((m) => m.description > boundOf(m));
	if (!over.length) return;
	assert(false, `${over.length} tool description(s) exceed the bound written for their kind (${PER_DESCRIPTION_BOUND} for a door carrying prose only, ${NAMED_DESCRIPTION_BOUND} for one that also carries the generated naming note):\n${report(over)}\nThe bound is crossed by prose to be cut, not by traps to keep: a sentence naming a measured refusal, a sentence naming the call this tool stands in for, and the naming text that sends a wrong-door caller to the right door all stay. The tests that quote phrases out of these descriptions say what the meaning has to keep.`);
});

test("the whole surface stays within the budget every session on this machine pays", () => {
	// The bound guards what EVERY request pays: the doors declared to the model. Deferred text is reported, not
	// paid for, and is named separately below so that hiding a door can never mean losing sight of its cost.
	const declared = ALL.filter((m) => m.exposure === "direct" || m.exposure === "model-only");
	const deferred = ALL.filter((m) => m.exposure !== "direct" && m.exposure !== "model-only");
	const sent = total(declared);
	// Printed, not assumed: the next review quotes this line instead of re-deriving the number by hand, and a row's
	// evidence can name the figure the same test measured (the pattern the wiring test's cost line already keeps).
	console.log(`TOOL SURFACE as this test measures it: declared ${sent} characters over ${declared.length} doors (about ${Math.round(sent / 4)} tokens), against the bound of ${TOTAL_BOUND}; deferred ${deferred.length} door(s) carry ${total(deferred)} characters more, paid only when a session reaches for one.`);
	assert(sent <= TOTAL_BOUND, `the declared surface sends ${sent} characters with every request to every project on this machine (about ${Math.round(sent / 4)} tokens; ${deferred.length} door(s) deferred carry ${total(deferred)} more, paid only when a session reaches for one), over the budget of ${TOTAL_BOUND} by ${sent - TOTAL_BOUND}. The largest four:\n${report(byLargestDescription().slice(0, 4))}\nThe baseline recorded in this file is 36721 at commit 40ad6a6, measured by this same test. Cut the prose that repeats the schema, and leave the measured traps: the next review re-measures this number rather than arguing it.`);
});

test("the doors this machine never calls are registered undeclared, under one class the caller can see", () => {
	const byName = new Map(ALL.map((m) => [m.name, m]));
	const stillDeclared = DEFERRED.filter((name) => {
		const m = byName.get(name);
		return !m || m.exposure === "direct" || m.exposure === "model-only";
	});
	assert(
		!stillDeclared.length,
		`${stillDeclared.length} of the ${DEFERRED.length} doors measured at zero calls in 30 days are still declared to every request: ${stillDeclared.map((n) => `${n} (exposure ${byName.get(n)?.exposure ?? "absent"})`).join(", ")}. They cost ${DEFERRED.reduce((a, n) => a + (byName.get(n) ? byName.get(n).description + byName.get(n).paramTotal + byName.get(n).guidelines + byName.get(n).snippet : 0), 0)} characters on every request of every session on this machine. pi's own reach field is what changes that: register with exposure "deferred" (docs/extensions.md, "Tool Exposure", pi 1.5.2) and the door stays callable - a codemode script reaches it the moment it is registered - while tool_search finds it and declares it when a session needs it.`
	);
	const groups = new Set(DEFERRED.map((name) => byName.get(name).namespace));
	assert(groups.size === 1 && !groups.has(""), `the deferred doors share one namespace: ${[...groups].join(" | ") || "(no namespace)"}. The class heading and its description are what a caller reads instead of the ten paragraphs of the doors themselves.`);
	const [group] = [...groups];
	const groupDescription = Math.max(...DEFERRED.map((name) => byName.get(name).namespaceDescription));
	assert(groupDescription > 80 && groupDescription <= 400, `the namespace "${group}" carries a ${groupDescription}-character class description: short enough to read, long enough to say what the class is for.`);
});

// Row 1.1 of the-rules-name-the-way-to-a-tool-not-the-tools. The old version of this check walked every hidden door
	// name and required it to appear in the rules file, because pi warns ONCE when neither tool_search nor codemode is
	// active and a door nobody names is a door that quietly disappeared. That assertion is what put eleven names of
	// one repository into the machine-wide rules (measured 2026-11-18: the paragraph grew to 11 names and 10 lines).
	// On this machine codemode is always active, and a hidden door stays reachable from inside its scripts and through
	// the finding call, so the standing text owes the way rather than the list: the rules must name the call that finds
	// a tool the session was not shown, must say that asking it comes before a shell answers the same work, and must
	// hold no door name of one repository - a list that goes stale the day a door is added and costs characters in
	// every request of every project the surface is installed into (tools/agent-extensions/tool-surface-budget.test.mjs
	// keeps the bound; the bound measured 2026-11-18 was 37432 characters of hidden door text against 34000 declared).
	test("the rules name the way to a hidden tool and no tool of one repository", async () => {
		const { readFile } = await import("node:fs/promises");
		const rules = await readFile(RULES_FILE, "utf8");
		const hidden = [...new Set(ALL.filter((m) => m.exposure !== "direct" && m.exposure !== "model-only").map((m) => m.name))];
		const named = hidden.filter((name) => rules.includes(name));
		assert(
			!named.length,
			`${named.length} of ${hidden.length} hidden tool names still stand in the machine-wide rules at ${RULES_FILE.pathname}: ${named.join(", ")}. Those names belong to one repository and travel into every project this machine installs the rules into, where they go stale the day a door is added or dropped; the standing text is to name the call that finds a hidden tool instead, and the names belong in the code that registers it.`,
		);
		const sentences = rules.split(/(?<=[.!?])\s+/);
		// Row 3.3: the way named in the standing text is the one that answers from inside the script. A codemode-only
		// session is not declared the model-side finding call at all - the run-start guard withdraws it - so naming that
		// call in the rules would send a session looking for a tool it is no longer shown. The script-side readings answer
		// with no declaration: measured 2026-11-18, searchTools answered a hidden door of this extension with its full
		// description, and ALL_TOOLS listed 27 script-callable tools in the same script.
		const namesTheWay = sentences.some((s) => /searchTools|describeTool|ALL_TOOLS/.test(s) && /shell|bash/i.test(s));
		assert(
			namesTheWay,
			`the machine-wide rules at ${RULES_FILE.pathname} never say in one sentence both which call inside a script finds a tool the session was not shown (searchTools, describeTool, ALL_TOOLS) and that asking it comes before a shell does the same work. A codemode-only session is not declared the model-side finding call at all (the run-start guard withdraws it), so the standing text that names that call sends the session looking for a tool it is no longer shown, and it reaches for bash inside the script instead of the ready-made tool it cannot see.`,
		);
	});
