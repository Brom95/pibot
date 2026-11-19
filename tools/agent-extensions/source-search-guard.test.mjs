// Row 3.2 of enforced-drafts-and-mechanical-tool-choice, and the requirement "A text search aimed at source files is
// refused with its replacement named" in this change's spec delta. The baseline is counted by this repository's own
// session scanner: 125 text searches aimed at source files in one session, against 3 calls of the semantic tools, and
// the work table in tools/agent-extensions/workbench.ts counts the same substitution over one transcript (grep stood in
// 246 script runs, sed in 149, while those names were called twice between them). What is refused is the search over
// files of a source kind; a reading of a log, a configuration file or a work record is the same call shape and stays.
import test from "node:test";
import assert from "node:assert/strict";
import { mkdtempSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { makeDeps, default as activate } from "./workbench.ts";

function host() {
	const handlers = {};
	const logs = [];
	const pi = {
		registerTool: () => undefined,
		on: (name, handler) => { (handlers[name] = handlers[name] || []).push(handler); },
		getSettings: () => ({ codemode: { mode: "only" } }),
		getAllTools: () => [],
		getActiveTools: () => ["codemode"],
	};
	activate(pi, makeDeps({ log: (m) => logs.push(String(m)) }));
	return { handlers, logs, outside: mkdtempSync(join(tmpdir(), "no-openspec-root-")) };
}

async function ask(f, command) {
	for (const handler of f.handlers.tool_call || []) {
		const answer = await handler({ toolName: "bash", toolInput: { command }, input: { command } }, { cwd: f.outside });
		if (answer !== undefined) return answer;
	}
	return undefined;
}

test("a text search aimed at source files is refused, naming the tool and the pattern that matched", async () => {
	const f = host();
	const answer = await ask(f, 'grep -rn "DocumentSendMaxBytes" internal/telegram/*.go');
	assert(answer && answer.block === true, "the call ran unchallenged: " + JSON.stringify(answer) + ". Journal lines: " + f.logs.join(" | "));
	assert(/ast_grep_search/.test(String(answer.reason)), "the reason does not name the tool that answers the same work: " + answer.reason);
	assert(/DocumentSendMaxBytes/.test(String(answer.reason)), "the reason does not quote the pattern that matched: " + answer.reason);
	assert(f.logs.some((l) => /source-search/.test(String(l))), "no journal line marks the refusal: " + f.logs.join(" | "));
	// The second chance the pointer of the OpenSpec shell already offers: the same command again runs, with a line.
	const again = await ask(f, 'grep -rn "DocumentSendMaxBytes" internal/telegram/*.go');
	assert(!again || again.block !== true, "the same command was refused twice, so a search over a log misread as source stays impossible: " + JSON.stringify(again));
});

test("the same call shape over a log, a configuration file or a work record runs unchanged", async () => {
	const f = host();
	const reads = [
		'grep -i "error" /var/log/pibot.log',
		'grep -n "timeout" ~/.pi/agent/settings.json',
		'grep -rn "row 3.2" openspec/changes/enforced-drafts-and-mechanical-tool-choice',
		'grep -c "restart" ~/.pi/agent/sessions/--media-pibot/2026-11-19T11-31-21-871Z_01a1f393.jsonl',
	];
	const blocked = [];
	for (const command of reads) {
		const answer = await ask(f, command);
		if (answer && answer.block === true) blocked.push(command + " -> " + answer.reason);
	}
	assert(blocked.length === 0, "reading a log, a config file or a work record was refused: " + blocked.join(" | ") + ". Journal lines: " + f.logs.join(" | "));
	// One case of this test was first written as a negative and corrected during the row: a search that names one .go
	// file together with a directory of records is a search of a source file, whatever else it names. It is refused.
	const mixed = await ask(f, 'grep -rn "budget" internal/telegram/attachment_failure_test.go openspec/changes/archive');
	assert(mixed && mixed.block === true, "a search naming a .go file ran unchallenged because a records path stood beside it: " + JSON.stringify(mixed));
});
