// Row 1.1 of archive-refuses-while-a-named-capability-has-no-delta: the gap, reproduced.
//
// Seen live on 2026-11-19: openspec_change action=archive for make-a-run-choose-the-ready-tool-by-wording-or-by-declaring
// answered "archivedAs: 2026-11-19-make-a-run-choose-the-ready-tool-by-wording-or-by-declaring, specsUpdated: false", and
// that change's archive directory holds proposal.md, tasks.md and work.json with no specs/ - while its proposal.md names
// agent-tool-review under Modified Capabilities and promises a requirement there. A sibling archive from the same day
// (2026-11-19-tool-catalog-in-the-mode-message-names-what-a-tool-replaces) keeps its specs directory, so the silent one
// is distinguishable without re-running anything. The reader's word that day: our tools allowed this, so the bug is ours
// to fix.
//
// The seam that makes this testable without an openspec CLI: the door's CLI runs go through deps.runCli (workbench.ts
// line 254, and deps has cwd, readFile, existsDir, listDir at lines 47-50), so the test points the fixture root at a
// temporary project and records the argv the archive would have run.
import test from "node:test";
import assert from "node:assert/strict";
import { mkdirSync, mkdtempSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { buildTools, makeDeps, makeHostRestartState, makeWorkState } from "./workbench.ts";
import { capabilityPromises } from "./openspec-core.js";

const CAPABILITY = "agent-tool-review";
const CHANGE = "promised-without-a-delta";
const PROPOSAL = ["# Proposal", "", "## Why", "", "A reason that stands on its own.", "", "## What Changes", "", "- One thing changes.", "", "## Capabilities", "", "### Modified Capabilities", "", "- " + CAPABILITY + ": one requirement is added about how the door behaves.", "", "## Impact", "", "- The door."].join("\n");

function fixture(options) {
	const root = mkdtempSync(join(tmpdir(), "archive-delta-"));
	mkdirSync(join(root, "openspec", "specs", CAPABILITY), { recursive: true });
	writeFileSync(join(root, "openspec", "specs", CAPABILITY, "spec.md"), "# " + CAPABILITY + " Specification\n\n### Requirement: An older rule\n\nThe older rule, as it stands.\n");
	const change = join(root, "openspec", "changes", CHANGE);
	mkdirSync(change, { recursive: true });
	writeFileSync(join(change, "proposal.md"), PROPOSAL);
	writeFileSync(join(change, "tasks.md"), "# Tasks\n\n## 1. Work\n\n- [x] 1.1 the one row\n  Verify: it was done, and the evidence is its own line.\n");
	writeFileSync(join(change, "work.json"), JSON.stringify({ change: CHANGE, goal: { state: "active", reason: "carried on" }, rows: [] }));
	if (options.delta) {
		mkdirSync(join(change, "specs", options.capability || CAPABILITY), { recursive: true });
		writeFileSync(join(change, "specs", options.capability || CAPABILITY, "spec.md"), "## ADDED Requirements\n\n### Requirement: A new rule\n\nThe new rule, written as a delta.\n");
	}
	// Row 1.3: a second delta the proposal never promised. The capability the proposal does name must have its own
	// delta, or the guard stops the run for the row-1.2 reason instead (measured 2026-11-19: the first version of
	// this fixture moved the named capability's delta to the other name, and the refusal was correct).
	if (options.extraDelta) {
		mkdirSync(join(change, "specs", "some-other-capability"), { recursive: true });
		writeFileSync(join(change, "specs", "some-other-capability", "spec.md"), "## ADDED Requirements\n\n### Requirement: A rule nobody promised\n\nIt arrived anyway.\n");
	}
	return root;
}

// The door under test, with the CLI replaced by a recorder: it answers with the archive shape the real CLI gave on
// 2026-11-19, specsUpdated false and all, and it writes down every argv it was handed.
async function ask(root, out) {
	const deps = makeDeps({
		cwd: () => root,
		log: () => undefined,
		runCli: (argv) => {
			out.argv.push(argv);
			return Promise.resolve({ code: 0, stdout: JSON.stringify({ archive: { change: CHANGE, archivedAs: "2026-11-19-" + CHANGE, specsUpdated: false } }), stderr: "", killed: false });
		},
	});
	const door = buildTools(deps, makeHostRestartState(), makeWorkState()).filter((t) => t.name === "openspec_change")[0];
	const answer = await door.execute("call-1", { action: "archive", change: CHANGE, confirm: CHANGE });
	return { text: answer.content[0].text, details: answer.details };
}

test("an archive whose change names a capability and holds no delta for it is refused before any command is built", async () => {
	const out = { argv: [] };
	const answer = await ask(fixture({ delta: false }), out);
	assert.deepEqual(out.argv, [], "the archive ran, in silence, over a promise with no delta: " + JSON.stringify(out.argv) + " - the answer it gave: " + answer.text.slice(0, 200));
	assert.match(answer.text, new RegExp(CAPABILITY), "the refusal does not name the capability whose delta is missing: " + answer.text);
	assert.match(answer.text, /specs\/agent-tool-review\/spec\.md/, "the refusal does not say which file it looked for: " + answer.text);
});
// Rows 1.2 and 1.3 of the same change: the rule must not stop the ordinary archive, and an unpromised delta is
// said out loud rather than refused. Written after the guard existed, so their weight is shown by the mutation run
// quoted in the row's close: with the refusal block taken out, the refusal test fails again; with it back, all three
// pass. These two are regression guards - they passed before the guard too, because the bug was that everything ran.
test("a change that holds a delta for every capability it names archives as it did before the guard", async () => {
	const out = { argv: [] };
	const answer = await ask(fixture({ delta: true }), out);
	assert.equal(out.argv.length, 1, "the guard stopped an archive whose promise and delta agree: " + JSON.stringify(out.argv));
	assert.deepEqual(out.argv[0], ["archive", CHANGE, "--json", "--yes"], "the argv changed from what the CLI needs: " + JSON.stringify(out.argv[0]));
	assert.equal(answer.details.moved, true, "the answer no longer says the archive moved: " + answer.text);
});

// Found while auditing the archive tree (row 1.4): of 171 archived directories, 92 proposals name at least one
// capability and 2 hold no specs/ delta. One of the two is this change's own incident; the other, from 2026-10-26,
// is the parser's fault - its proposal says under New Capabilities "Pure refactor: no user-facing behavior changes,
// no new capability" and under Modified Capabilities "None. Behavior is unchanged", and the plain parse took the
// first words of those sentences as capability names. A bullet that promises nothing must not read as a promise.
test("a capability bullet is a kebab-case name, not the first word of a sentence that promises nothing", () => {
	const none = capabilityPromises(["### New Capabilities", "", "- Pure refactor: no user-facing behavior changes, no new capability. The change", "  restructures how the system is organized.", "", "### Modified Capabilities", "", "- None. Behavior is unchanged; only implementation structure changes."].join("\n"));
	assert.deepEqual(none, [], "the parse read a promise out of a bullet that names no capability: " + JSON.stringify(none));
	const named = capabilityPromises(["### Modified Capabilities", "", "- agent-tool-review: one requirement is added.", "- identity/user-auth: a nested capability is touched.", "- `quoted-capability` - in backticks."].join("\n"));
	assert.deepEqual(named, ["agent-tool-review", "identity/user-auth", "quoted-capability"], "the names this rule should read came out wrong: " + JSON.stringify(named));
});
test("a delta no capability line names still archives, and the answer says the spec change arrived unpromised", async () => {
	const out = { argv: [] };
	const answer = await ask(fixture({ delta: true, extraDelta: true }), out);
	assert.equal(out.argv.length, 1, "an unpromised delta was refused, and a change that documents more than it promised is not punished: " + answer.text);
	assert.match(answer.text, /some-other-capability/, "the answer does not name the spec change that arrived unpromised: " + answer.text);
	assert.match(answer.text, /did not promise/, "the answer names the unpromised delta without saying what it is: " + answer.text);
});