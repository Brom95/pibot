// The rule behind the moment line, held by a mock rather than by a live session (the row `3.4` of
// `the-tool-surface-pays-for-itself`).
//
// What the check holds is a shape and not a style: a tool of this repository declares the one line pi
// puts into the prompt's Available tools section, and its description's first sentence is short enough
// to be the moment rather than the capability. Whether that line names the right moment is read by a
// person in the diff - which is why the fixtures below are the proof, and no fixture is a paragraph.
//
//   node --test tools/measure/agent-tool-cost.test.mjs
//
// The real half loads the four registration sites through pi's own loader with the machine's calls
// replaced by stubs: `repoRoot` answers the empty string, so nothing is warmed and no index is built
// for the sake of a byte count (measured 2026-11-08: warming this repository's index cost 4 831 827 B).

import test from "node:test";
import assert from "node:assert/strict";
import { fileURLToPath } from "node:url";
import { dirname, join } from "node:path";

import { toolCost, momentFindings, firstSentenceOf, SNIPPET_MAX, MOMENT_SENTENCE_MAX, declaredToolsOf } from "./agent-tool-cost.mjs";

const HERE = dirname(fileURLToPath(import.meta.url));
const SOURCES = ["git-history", "openspec", "repo-index", "user-ask"].map((f) => join(HERE, "..", "agent-extensions", `${f}.ts`));

/** The machine's own half of an activation, replaced: nothing to warm, nothing to spawn. */
const QUIET_DEPS = { repoRoot: async () => "", runCli: async () => "", runGit: async () => "" };

/** A description that is all capability: too long a first sentence to be anything else. */
const CAPABILITY =
	"Reads a repository's index and answers questions about its symbols: where a symbol, function, method, type or struct is defined, who calls it and from where, where it is used or referenced, what one change would break and which tests to run, how one variable flows, and the body of a definition.";

const BYTE_COUNT = Buffer.byteLength(CAPABILITY, "utf8");

test("the first sentence is the sentence, not the paragraph", () => {
	assert.equal(firstSentenceOf("Short one. And the next."), "Short one.");
	assert.equal(firstSentenceOf("No trailing period"), "No trailing period");
	assert.equal(firstSentenceOf("v26.13 is not a sentence boundary. Here is one."), "v26.13 is not a sentence boundary.");
	assert.equal(firstSentenceOf(undefined), "");
});

test("a tool with no line in the listing and its capability in front is named twice, in bytes", () => {
	const findings = momentFindings({ name: "quiet_reader", description: CAPABILITY });
	assert.deepEqual(findings, [
		"no promptSnippet - the prompt's tool section carries no line for it",
		`the description's first sentence is ${BYTE_COUNT} bytes, over the ${MOMENT_SENTENCE_MAX} a moment is held to`,
	], "both halves are missing, and each is said with the number that proves it");
	assert.ok(BYTE_COUNT > MOMENT_SENTENCE_MAX, "the fixture is only a fixture if its first sentence really runs long");
});

test("one moment line in front of the same description is the whole difference", () => {
	const quiet = { name: "quiet_reader", description: CAPABILITY };
	const spoken = {
		name: "quiet_reader",
		description: `Ask it before grepping or reading whole files. ${CAPABILITY}`,
		promptSnippet: "Where a symbol lives, who calls it, and what one edit would break.",
	};
	assert.ok(momentFindings(quiet).length === 2, "the capability-only fixture must fail, or the rule holds nothing");
	assert.deepEqual(momentFindings(spoken), [], "the same words, with the moment in front, pass - so it is placement and not prose");
});

test("a snippet past its bound is named with its bytes; an absent description is not a pass either", () => {
	const longSnippet = { name: "wide", description: "Ask it the question. The rest.", promptSnippet: "x".repeat(SNIPPET_MAX + 1) };
	assert.deepEqual(momentFindings(longSnippet), [`promptSnippet is ${SNIPPET_MAX + 1} bytes, over the ${SNIPPET_MAX} the line is held to`]);
	assert.deepEqual(momentFindings({ name: "bare" }), [
		"no promptSnippet - the prompt's tool section carries no line for it",
		"no description - nothing says when this tool is wanted",
	], "a tool with no description states no moment either, and says so in words rather than in a zero");
});

test("every tool this repository registers carries its line and its moment up front", async () => {
	const rows = [];
	for (const source of SOURCES) {
		for (const tool of await declaredToolsOf(source, QUIET_DEPS)) {
			rows.push({ name: tool.name, exposure: tool.exposure ?? "direct", cost: toolCost(tool), findings: momentFindings(tool) });
		}
	}
	let declaredBytes = 0;
	let listedBytes = 0;
	for (const r of rows) {
		// exposure is pi's own word for whether the model is shown the declaration at all; a `deferred`
		// tool is found by search and paid for by the search, not by every request.
		if (r.exposure === "direct" || r.exposure === "model-only") declaredBytes += r.cost.total;
		else listedBytes += r.cost.total;
		console.log(`${r.name.padEnd(20)} ${r.exposure.padEnd(11)} ${String(r.cost.total).padStart(5)} B  desc ${r.cost.description}  snippet ${r.cost.snippet}  schema ${r.cost.schema}  guidelines ${r.cost.guidelines} in ${r.cost.bullets} bullets`);
	}
	console.log(`${rows.length} tools of this repository: ${declaredBytes} B declared to the model, ${listedBytes} B kept out of the request by exposure`);
	assert.deepEqual(
		rows.filter((r) => r.findings.length > 0).map((r) => `${r.name}: ${r.findings.join("; ")}`),
		[],
		"a tool of this repository speaks its moment nowhere up front",
	);
	assert.ok(rows.length >= 12, `the four sites register ${rows.length} tools; the census names 12 of this repository`);
});
