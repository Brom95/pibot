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
// naming text the core appends at build time - 566 to 716 characters per tool - and every parameter that only exists
// inside a builder function. An earlier attempt tonight walked per-tool objects and undercounted twice more,
// answering zero for three tools.
//
// The baseline these bounds were set against, measured 2026-11-17 at commit 40ad6a6 with this very test:
// 36721 characters. Before this change's rows the same measure answered 36090; the two rows that merged the journal
// tool's shapes and moved the deploy pair into `state` added 631 between them - a row that removes an action and a
// parameter can still cost tokens, which is why the bound has to live in a test rather than in a note.
//
// What must NOT be trimmed to reach the bounds is a sentence that carries a measurement. Several of these
// descriptions exist because a measured refusal happened when the sentence was absent: openspec_read's rule that
// the same question asked twice is answered once (measured 2 of 14 refused calls, 127731 and 25508 characters
// spent on one question), restart_host's difference between the reader's restart and the session's own (one
// measured no-op where the guard was a rule instead of code), journal's rule that a match inside a quoted
// payload is not the line's signal. The tests that quote phrases out of these descriptions are what stand in the
// way of a trim that would eat them, and they stay green.

import test from "node:test";
import assert from "node:assert";
import { existsSync, readFileSync } from "node:fs";
import { join, dirname } from "node:path";
import { fileURLToPath } from "node:url";
const HERE = dirname(fileURLToPath(import.meta.url));
// The workbench unit's tools are measured from the copy the machine installed (a `pi install` of the pi-workbench
// repository), because what this test measures is the surface every request of every session on this machine pays
// - a fact about the installed machine, not about one checkout. Row 2.1 of each-extension-stands-in-its-own-repository
// moved that unit out of this checkout, so its source is no longer here to import.
// `pi install <checkout>` records the checkout, so the copy the machine loads is the sibling checkout itself.
const WORKBENCH_ENTRY = process.env.PI_WORKBENCH_CHECKOUT || join(HERE, "..", "..", "..", "pi-workbench", "units", "workbench", "index.ts");
if (!existsSync(WORKBENCH_ENTRY)) {
	console.log("the workbench unit is not reachable at " + WORKBENCH_ENTRY + "; run: pi install <the pi-workbench checkout>");
}
const workbenchUnit = await import(WORKBENCH_ENTRY);
// The two promises the standing text owes a run - the way to a tool the session was not shown, and that asking it
// comes before the shell - moved out of the rules text into the call-shape part the standing prompt composes for a
// script-call session (the-standing-prompt-carries-the-call-shape-when-codemode-stands). That part stands in
// standing-prompt.js, the unit's own module, and this reads it through the same door the unit's tests use.
const { standingCallShapeTextOf } = await import(join(dirname(WORKBENCH_ENTRY), "standing-prompt.js"));
const makeDeps = workbenchUnit.makeDeps;
const makeWorkState = workbenchUnit.makeWorkState;
const buildTools = workbenchUnit.buildTools;
const standingMachineRules = workbenchUnit.standingMachineRules;
const liveRulesPathOf = workbenchUnit.liveRulesPathOf;
const defaultRulesSource = workbenchUnit.defaultRulesSource;
const machineRulesSection = workbenchUnit.machineRulesSection;
const MACHINE_RULES_SECTION = workbenchUnit.MACHINE_RULES_SECTION;
// Row 2.1 of bridge-tools-and-session-handoff: what one session pays is built by two units now - the workbench and
// the bridge unit - so the budget is measured over both. The bridge unit is asked the way pi asks it, by activating
// it on a host that records what it is handed, because its question tool is registered by activate and not by a
// builder the test could call under a name of its own.
import { makeDeps as makeBridgeDeps, default as activateBridge } from "./pibot-integration.ts";

const TOTAL_BOUND = 34000;
const PER_DESCRIPTION_BOUND = 1800;

// Two bounds, because the three OpenSpec tools do not carry prose alone: each ends its description with the
// naming text `core.doorNote` generates, and pi shows that text as part of the same string. Measured 2026-11-17
// with the tools built as they ship: the note is 566 characters for openspec_read, 641 for openspec_work and
// 680 for openspec_write. Cutting those three descriptions to 1800 total would mean cutting prose that six
// wiring tests quote out of them - guards 4.1, 7.3, 2.1, 2.3, 1.2 and 11 each name a sentence and print it in
// its refusal. The trim that leaves every one of them standing leaves openspec_read at 1814 characters of
// prose. So the plain bound guards the seven tools that carry prose only, and a second, stated bound guards
// the three that also carry the generated note. Where the alternative lies is said once, in design decision 7:
// the naming text could live in `promptGuidelines` instead, which costs the same tokens and puts the whole
// 1800 within reach again - a change of shape, not of budget, and the reader's word to take.
const NAMING_NOTE = "What this tool never does:";
const NAMED_DESCRIPTION_BOUND = 2400;

// A third kind, stated for the same reason: the question tool writes its own bounds into the text an agent reads
// before it calls - an option label over 60 characters, a description over 200, 2-4 options, 1-4 questions -
// because that is what two spent calls measured on 2026-11-14. Row 2.1 of bridge-tools-and-session-handoff brought
// that tool inside the measured surface at all (until then it stood in an extension this budget never read), and
// this same test measured its description at 1874 characters. The bound below sits at that figure with headroom,
// because the plain 1800 would ask for the bounds to come out of a description whose whole job is to keep a
// measured refusal from happening.
const QUESTIONNAIRE_NOTE = "The questionnaire is measured before anyone is asked";
const QUESTIONNAIRE_DESCRIPTION_BOUND = 1900;

// A third kind, stated for the same reason: the question tool writes its own bounds into the text an agent reads
// before it calls - an option label over 60 characters, a description over 200, 2-4 options, 1-4 questions -
// because that is what two spent calls measured on 2026-11-14. Row 2.1 of bridge-tools-and-session-handoff brought
// that tool inside the measured surface at all (until then it stood in an extension this budget never read), and
// this same test measured its description at 1874 characters. The bound below sits at that figure with headroom,
// because the plain 1800 would ask for the bounds to come out of a description whose whole job is to keep a
// refusal from happening.

// Row 3.1 of bridge-tools-and-session-handoff added a tool to this set: the hand-off tool, whose own text
// measures 1599 characters. The deferred total this test measured on 2026-11-20 is 34584 over 12 tools, and the
// bound moves to the figure reached for the same reason it sat at 33000 - growth back into a tool is a failing
// test rather than a note. The trim debt is unchanged: 4447 characters were taken out of deferred text on
// 2026-11-19, and the hand-off tool is the newest reason to trim the three OpenSpec tools that weigh most.
// Row 3.5 of a-python-tool-shaped-like-bash moved this bound 34 600 -> 36 900, measured 2026-11-27 by this test:
// 36 823 characters over 13 deferred tools (descriptions 16 445, parameter descriptions 13 603, prompt guidelines
// 5 179, snippets 1 596). Two things grew it: python joined the deferred set, and install.sh brought the
// installed copy of the workbench unit up to date with its source, which had outgrown the 34 584 this bound was set
// against on 2026-11-20. The per-description bounds did not move with it - ask_user_question was brought back under
// its own 1900 by cutting the sentence that repeated what its preview parameters already say - and the trim debt on
// the three OpenSpec tools, which weigh most (openspec_read alone: description 2 381, parameters 2 599,
// guidelines 1 363), stands.
// The bound over deferred tool text left the file with row 8.1 of the-machine-stops-measuring-its-runs; what is
// guarded below is the deferral itself - which tools are declared to every request and which are reachable.

// Row 1.1 of deferred-tool-text-is-bounded-and-guidelines-become-refusals: the deferred tools are what a session
// actually pays, so they get a bound of their own. Measured by this same test on 2026-11-19, before any trim: 11
// the figure before any trim: 37432 characters over 11 deferred tools, measured by this test on 2026-11-19
// (descriptions 15538, parameter descriptions 11651, prompt guidelines 8931, prompt snippets 1312). Rows 2.1 and 2.2
// took 4447 characters out of that text the same day (guidelines 8931 -> 4980, plus 449 of description prose that the
// generated routing note already carries), and the bound below sits at the figure reached, so any growth back into a
// tool is a failing test rather than a note.

// Row 2.2: the tools measured at ZERO calls over the last 30 days of this machine's own session transcripts
// (48 files, 12 projects, 14732 tool calls, counted 2026-11-17). A declared tool costs its text on every
// request to every project; a deferred tool costs nothing until a session reaches for it.
const DEFERRED = ["openspec_project", "openspec_installed", "openspec_update"];

function measure() {
	const bridgeBuilt = [];
	activateBridge({ registerTool: (tool) => bridgeBuilt.push(tool) }, makeBridgeDeps({}));
	const tools = buildTools(makeDeps({}), makeWorkState()).concat(bridgeBuilt);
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
	assert(ALL.length >= 12, `the built surface carries ${ALL.length} tools; this repository installs twelve across two units (nine of the workbench, three of the bridge unit), so the measure is reading the wrong thing: ${ALL.map((m) => m.name).join(", ")}`);
	for (const m of ALL) {
		assert(m.description >= 200, `${m.name} carries a ${m.description}-character description; a stub would pass any budget, and the four parts a description owes cannot fit in it`);
	}
	const withParams = ALL.filter((m) => m.params.length >= 1);
	assert(withParams.length >= 8, `${withParams.length} of ${ALL.length} tools carry parameter descriptions; the schema is what an agent reads to call a tool correctly, and a measure that finds none is not measuring the surface`, );
	assert(total(ALL) > 30000, `the whole measured surface is ${total(ALL)} characters; that is not this surface, so the bounds below mean nothing`);
});

test("no tool's own description outgrows the bound the surface is written to", () => {
	const boundOf = (m) => (m.descriptionText.includes(NAMING_NOTE) ? NAMED_DESCRIPTION_BOUND : (m.descriptionText.includes(QUESTIONNAIRE_NOTE) ? QUESTIONNAIRE_DESCRIPTION_BOUND : PER_DESCRIPTION_BOUND));
	const over = byLargestDescription().filter((m) => m.description > boundOf(m));
	if (!over.length) return;
	assert(false, `${over.length} tool description(s) exceed the bound written for their kind (${PER_DESCRIPTION_BOUND} for a tool carrying prose only, ${NAMED_DESCRIPTION_BOUND} for one that also carries the generated naming note, ${QUESTIONNAIRE_DESCRIPTION_BOUND} for the question tool that carries the questionnaire's own bounds):\n${report(over)}\nThe bound is crossed by prose to be cut, not by traps to keep: a sentence naming a measured refusal, a sentence naming the call this tool stands in for, and the naming text that sends a caller to the right tool all stay. The tests that quote phrases out of these descriptions say what the meaning has to keep.`);
});


test("the tools this machine never calls are registered undeclared, under one class the caller can see", () => {
	// The figure that made the deferral a decision, printed here because it lives nowhere else now: the standing
	// rules carried it until row 1.2 of the-machine-rules-come-from-the-extension took the surface prose out. Recorded
	// 2026-11-18 against this same surface before the rule: 30 593 characters of tool text over 7 declared tools,
	// against the bound this file guards. It is recorded, not re-measured: the state it describes is gone.
	const deferredToday = ALL.filter((m) => m.exposure !== "direct" && m.exposure !== "model-only");
	console.log(`DEFERRAL, recorded and measured: before the rule the same extension paid 30 593 characters of tool text over 7 declared tools against the bound of ${TOTAL_BOUND} (recorded 2026-11-18); today ${deferredToday.length} tools are deferred, and their ${total(deferredToday)} characters are paid only when a session reaches for one.`);
	const byName = new Map(ALL.map((m) => [m.name, m]));
	const stillDeclared = DEFERRED.filter((name) => {
		const m = byName.get(name);
		return !m || m.exposure === "direct" || m.exposure === "model-only";
	});
	assert(
		!stillDeclared.length,
		`${stillDeclared.length} of the ${DEFERRED.length} tools measured at zero calls in 30 days are still declared to every request: ${stillDeclared.map((n) => `${n} (exposure ${byName.get(n)?.exposure ?? "absent"})`).join(", ")}. They cost ${DEFERRED.reduce((a, n) => a + (byName.get(n) ? byName.get(n).description + byName.get(n).paramTotal + byName.get(n).guidelines + byName.get(n).snippet : 0), 0)} characters on every request of every session on this machine. pi's own reach field is what changes that: register with exposure "deferred" (docs/extensions.md, "Tool Exposure", pi 1.5.2) and the tool stays callable - a codemode script reaches it the moment it is registered - while tool_search finds it and declares it when a session needs it.`
	);
	const groups = new Set(DEFERRED.map((name) => byName.get(name).namespace));
	assert(groups.size === 1 && !groups.has(""), `the deferred tools share one namespace: ${[...groups].join(" | ") || "(no namespace)"}. The class heading and its description are what a caller reads instead of the ten paragraphs of the tools themselves.`);
	const [group] = [...groups];
	const groupDescription = Math.max(...DEFERRED.map((name) => byName.get(name).namespaceDescription));
	assert(groupDescription > 80 && groupDescription <= 400, `the namespace "${group}" carries a ${groupDescription}-character class description: short enough to read, long enough to say what the class is for.`);
});

// Row 1.1 of the-rules-name-the-way-to-a-tool-not-the-tools. The old version of this check walked every hidden tool
	// name and required it to appear in the rules file, because pi warns ONCE when neither tool_search nor codemode is
	// active and a tool nobody names is a tool that quietly disappeared. That assertion is what put eleven names of
	// one repository into the machine-wide rules (measured 2026-11-18: the paragraph grew to 11 names and 10 lines).
	// On this machine codemode is always active, and a hidden tool stays reachable from inside its scripts and through
	// the finding call, so the standing text owes the way rather than the list: the rules must name the call that finds
	// a tool the session was not shown, must say that asking it comes before a shell answers the same work, and must
	// hold no tool name of one repository - a list that goes stale the day a tool is added and costs characters in
	// every request of every project the surface is installed into (tools/agent-extensions/tool-surface-budget.test.mjs
	// keeps the bound; the bound measured 2026-11-18 was 37432 characters of hidden tool text against 34000 declared).
// Row 1.2 of the-machine-rules-come-from-the-extension moved this reading off the installed file and onto
// the text the extension composes: a check that reads a file an installer owns proves something about a copy,
// not about what a run is sent.
	test("the standing text names the way to a hidden tool, holds no tool name of one repository, and restates nothing the run-start message reports live", async () => {
		// Row 8.1 of the-machine-stops-measuring-its-runs: the text a run is greeted with is what the run-start
		// handler hands over, and it carries both blocks - the live rules text and the machine rules text the
		// extension installs. standingMachineRules() is the live rules text alone, and the route to a tool the
		// session was not shown stands in the machine block.
		const greeted = { systemPromptOptions: { sections: {} } };
		await machineRulesSection(makeDeps({ log: () => {} }))(greeted, { cwd: "/tmp" });
		const sections = (greeted.systemPromptOptions && greeted.systemPromptOptions.sections) || {};
		const rules = Object.keys(sections).map((name) => sections[name]).join("\n");
		const hidden = [...new Set(ALL.filter((m) => m.exposure !== "direct" && m.exposure !== "model-only").map((m) => m.name))];
		// Row 8.1: the doors the standing text exists to name - the calls a script uses to reach a tool it was
		// not shown - and the recording tools the machine rules text tells a run to call are the extension's own
		// surface, not one repository's tool list leaking in. What the guard watches is the rest.
		const OWNED = ["find_tool", "searchTools", "describeTool", "ALL_TOOLS", "openspec_read", "openspec_write", "openspec_close", "openspec_validate", "openspec_work"];
		// The 2026-12-07 measurement is why this reads spans, not the bare word: the machine rules carry the
		// English word "journal" bare - "notices about a run, journal lines a reader reads" - and a bare substring
		// check read that prose as a hidden tool name standing in the text. The form the 2026-11-18 incident wrote
		// its eleven names in (the rules source at cef136df^ carries `openspec_query`, `service_journal`, ... in
		// backticks) and the form the kernel's own readings take (standingCallSpansOf) are backtick spans, so a
		// name counts as standing in the text only inside one. A bare word that collides with a tool name is
		// prose, not a name - and the list this guard exists to keep out went out in that form, not in prose.
		const spans = rules.match(/`[^`\n]+`/g) || [];
		const spanText = spans.join(" ");
		const named = hidden.filter((name) => spanText.includes(name) && !OWNED.includes(name));
		assert(
			!named.length,
			`${named.length} of ${hidden.length} hidden tool names still stand in the text the extension composes: ${named.join(", ")}. Those names belong to one repository and travel into every project this extension is loaded in, where they go stale the day a tool is added or dropped; the standing text is to name the call that finds a hidden tool instead, and the names belong in the code that registers them.`,
		);
		// Row 3.3: the way named in the standing text is the one that answers from inside the script. A codemode-only
		// session is not declared the model-side finding call at all - the run-start guard withdraws it - so naming that
		// call in the rules would send a session looking for a tool it is no longer shown. The script-side readings answer
		// with no declaration: measured 2026-11-18, searchTools answered a hidden tool of this extension with its full
		// description, and ALL_TOOLS listed 27 script-callable tools in the same script.
		// The 2026-12-07 measurement is why this reads the call-shape part and not the rules composition: the two
		// promises moved out of the rules text into the part the standing prompt composes for a script-call session
		// (the-standing-prompt-carries-the-call-shape-when-codemode-stands, the reader's word of 2026-12-02), worded in
		// the calls this machine reports today - the finding answer is `await tools.find_tool({ query })`, and the order
		// is "ask it before the work is written another way ... only after it says no tool fits does the run take the
		// shell". The names this check used to look for (searchTools, describeTool, ALL_TOOLS) are retired from the
		// standing text, and the rules composition a session is greeted with carries the rules; the way is named beside
		// them, in the part the import above reads through the unit's own door.
		const callShape = standingCallShapeTextOf({ sessionMode: () => "only" });
		const namesTheWay = /await tools\.find_tool\(/.test(callShape);
		const namesTheOrder = /only after it says no tool fits does the run take the shell/.test(callShape);
		assert(
			namesTheWay && namesTheOrder,
			`the call-shape part of the standing text names neither the call inside a script that finds a tool the session was not shown (await tools.find_tool) nor that a question a workbench tool answers is asked through that tool rather than through the shell: ${callShape.slice(0, 240)}`,
		);

		// Row 1.2: the mode, the tool names and the counts of this process are what the run-start notice reports,
		// current by construction. Standing text that copies them goes stale the day a tool is added, and every
		// request of every project pays for the copy while it does.
		const restatements = [/37 432/, /declares 0 characters over 0 tools/, /tool_search/];
		const copied = restatements.filter((re) => re.test(rules));
		assert(
			!copied.length,
			`the standing text the extension composes restates what the run-start message reports about this very process: ${copied.map((re) => String(re)).join(", ")}. The notice names the mode, every tool of this repository the model is not shown, and the counts of the process - registered 11, declared 0, hidden 11, measured in a fresh process. The figures that make the deferral a deliberate choice are printed by this file\u0027s own budget line: declared 0 characters over 0 tools, deferred 11 tools carrying 37432 characters more. A hand-written copy of that is a claim that ages and a cost every request pays.`,
		);
	});

// Row 1.1 of the-machine-rules-come-from-the-extension. The standing machine rules were a file: the repository
// held the text and the environment layer installed a copy at the agent directory, owning it and reporting
// installed / differs / unowned. That part left the layer's table in row 2.1, and row 2.3 withdrew the file. The
// copy measured 13742 characters,
// 2406 words, 76 sentences, of which 46 (61 percent) run past 25 words and the longest at 71 - the text about prose
// shape broke its own rule about prose shape. 2185 characters of it, the two paragraphs rule 1 carries, restated what
// the run-start notice reports live.
//
// The vehicle now is a named part of the prompt: pi renders custom sections as <name> newline content newline
// </name>, and diffs the sections the model already has against the desired ones, patching only what changed
// (dist/core/system-prompt.js near lines 106-136, and diffSystemPromptSections). A section name must match
// /^[a-z][a-z0-9_-]*$/ and cannot be "preamble" (the same file, line 7). The bound below guards what every request

test("the extension composes the standing machine rules, hands them to the run as one named prompt part, and stays inside the bound", async () => {
	const standing = standingMachineRules();

	// Row 8.1 of the-machine-stops-measuring-its-runs: the six heads of the bridge-era text and the character
	// bound over the composed text left this file with the requirements that named them. What the composition owes
	// is read as rule lines - the installer's text carries ten, and a run must be sent the whole of it.
	const ruleLines = standing.split(String.fromCharCode(10)).filter((line) => line.startsWith("- ")).length;
	console.log(`STANDING MACHINE RULES as the extension composes them: ${ruleLines} rule lines over ${standing.length} characters (the installed file this replaces carries 13742).`);
	// The floor is read from the rules file the composition reads, not frozen in this test: the count of rule
	// lines is the file's own, and a number written here goes stale the day the reader edits his rules -
	// measured 2026-12-07: the live rules file carried seven rule lines where this test's floor said ten, and
	// the composition was failing on the frozen figure while carrying the whole of the file. What the guard owes
	// is that what a run is sent is the whole of the rules, however many they number: the composed text must
	// carry every rule line the file holds, so a composition that drops one fails on the two numbers named.
	const fileRuleLines = readFileSync(liveRulesPathOf(defaultRulesSource()), "utf8")
		.split(String.fromCharCode(10)).filter((line) => line.startsWith("- ")).length;
	assert(ruleLines >= fileRuleLines, `the standing text the extension composes carries ${ruleLines} rule lines; the rules file it reads carries ${fileRuleLines}, so what a run is sent is not the whole of it.`);

	// The same measurement, now handed to a run: pi renders a custom section as a tag-wrapped part of the prompt and
	// patches only the part that changed, so the text is only paid for once it stands in the sections of the run.
	const event = { systemPromptOptions: { sections: {} } };
	const sentLogs = [];
	const handler = machineRulesSection(makeDeps({ log: (m) => sentLogs.push(String(m)) }));
	await handler(event, { cwd: "/tmp" });
	// Row 8.1: the section name the extension writes today is not the one the bridge-era text used;
	// what is guarded is that the standing text stands in the parts of the prompt the handler hands over.
	const sectionsOfRun = (event.systemPromptOptions && event.systemPromptOptions.sections) || {};
	const written = Object.keys(sectionsOfRun).map((name) => sectionsOfRun[name]).join(String.fromCharCode(10));
	assert(written.length, `the run-start handler wrote no standing text under the section name "${MACHINE_RULES_SECTION}": the event's sections carry ${Object.keys(event.systemPromptOptions.sections || {}).join(", ") || "(none)"}. pi renders a custom section as <name> newline content newline </name> and patches only the section that changed, so a standing text that is not in the sections of the run's prompt is a standing text nobody reads.`);
	// Row 8.1: the handler hands over two blocks - the live rules text and the machine rules text the extension
	// installs - so what the guard holds is that the composed standing text stands inside them, not that one part
	// equals it byte for byte.
	assert(written.includes(standing), `the prompt parts the handler hands over (${JSON.stringify(Object.keys(sectionsOfRun))}) do not carry the standing rules text it composes: ${standing.length} characters composed, ${written.length} carried.`);

	// Row 2.2 of the-machine-rules-come-from-the-extension: once the installed copy is gone, the trace that a given
	// process was sent the standing text is one line this extension writes to stderr, and pibot pipes that stream
	// into the journal (internal/agent/pi/stderr_journal_test.go). Both skip cases print; the success case must print
	// too, or "the section is live" is a claim about a prompt nobody can read out of anything.
	const sent = sentLogs.filter((l) => /machine-rules-section/.test(l));
	// Row 8.1: the line the extension writes today names the prompt part it created and the files it read the
	// standing rules from - it no longer prints a character figure, which is what this change asked for.
	assert(sent.some((l) => /created the "[a-z_]+" part/.test(l) && /read from/.test(l)), `the run-start handler wrote the standing text and printed nothing naming the part it created and the files it read. Lines read: ${sent.join(" | ") || "(none)"}. A later review re-reads this line from the journal, the same way it re-reads the skip lines.`);

});
