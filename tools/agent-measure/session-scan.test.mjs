// The classifiers of session-scan.mjs are the whole value of that tool, and both of them were sighted
// failing in earlier measurements: prose quoting a command counted as a shell run, and another tool's own
// error text counted as a refusal of ours. So they get tests, in the style of the other measure tools.

import test from "node:test";
import assert from "node:assert/strict";
import { existsSync, mkdtempSync, readFileSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, dirname } from "node:path";
import { spawnSync } from "node:child_process";
import { fileURLToPath } from "node:url";
import { callAt, classify, innerPlanningPair, loadoutOf, nestedRuns, planningDoorsOf, proseLanguageCount, proseRule, reachProjects, reachText, reachView, registeredFromSource, report, walk, wrapperShare } from "./session-scan.mjs";

const sessionHead = JSON.stringify({ type: "session", version: 3, id: "s", timestamp: "t", cwd: "/repo" });

let counter = 0;
function user(text) {
	return JSON.stringify({ type: "message", message: { role: "user", content: [{ type: "text", text: "[reader] " + text }] } });
}
function call(toolName, args) {
	counter += 1;
	const id = "call-" + counter;
	return {
		line: JSON.stringify({ type: "message", message: { role: "assistant", content: [{ type: "toolCall", id: id, name: toolName, arguments: args }] } }),
		id: id,
	};
}
function resultOf(id, toolName, text, isError) {
	return JSON.stringify({
		type: "message",
		message: { role: "toolResult", toolCallId: id, toolName: toolName, isError: Boolean(isError), content: [{ type: "text", text: text }] },
	});
}
function run(lines) {
	const walked = walk(lines);
	const flat = walked.windows.reduce((all, window) => all.concat(window.calls), []);
	return { walked: walked, first: flat[0], results: walked.results };
}


// Row 1.1 of enforced-drafts-and-mechanical-tool-choice: two counts that say what the rules-as-text cost
// today, so the enforcement work has a baseline that any session tree can re-run. The counting rule - the
// length threshold, the source-file patterns, the language test and the needle that marks a draft record -
// is read from named arguments, never from a story about this repository.

function assistantText(text) {
	return JSON.stringify({ type: "message", message: { role: "assistant", content: [{ type: "text", text: text }] } });
}

const RUSSIAN_LONG =
	"Это сообщение написано по-русски и оно длинное: в нём больше двадцати слов, чтобы порог длины был померен, а не угадан, потому что правило должно читаться из аргументов, а не из догадки автора инструмента.";
const ENGLISH_LONG =
	"This answer is written in English and it is long enough to clear the declared length threshold, so the language test has to be the thing that keeps it out of the count rather than the word count doing it.";

test("the counting rule is read from named arguments, with every part named (1.1)", () => {
	const rule = proseRule([
		"--min-words", "20",
		"--source-glob", "*.go",
		"--source-glob", "*.ts",
		"--non-latin-share", "0.4",
	]);
	assert.equal(rule.minWords, 20, "the length threshold");
	assert.deepEqual(rule.sourceGlobs, ["*.go", "*.ts"], "the source-file patterns");
	assert(!("draftNeedle" in rule), "the rule still carries a draft needle, which is the pairing row 5.2 retargets: " + JSON.stringify(rule));
	// Row 5.2: the draft pairing is gone from the instrument, so the flag that named its needle is refused as the leftover it now is.
	assert.throws(() => proseRule(["--draft-needle", "prose-shape"]), /is not a part of the prose/, "a flag of the removed pairing has to be refused");
	assert.equal(rule.nonLatinShare, 0.4, "the language test, stated as a share");
});

test("a missing value for a named part is an error, not a silent default (1.1)", () => {
	assert.throws(() => proseRule(["--min-words"]), /min-words/, "a flag with no value has to be refused");
});

// Row 5.2, retargeting the count row 1.1 built. The gate that needed a draft record was taken back out on the reader's
// word of 2026-11-19, and the answer language is one line in the user-level context file, so the count answers a
// simpler question: how many long answers are not in English. Nothing is paired with a draft, and the pairing that used
// to answer it is refused rather than left to read as still working.
test("the prose count reads long answers that are not English, with no draft pairing (5.2)", () => {
	const rule = proseRule(["--min-words", "20", "--source-glob", "*.go", "--non-latin-share", "0.4"]);
	const firstCall = call("bash", { command: "go test ./..." });
	const measureCall = call("bash", { command: "node tools/agent-measure/prose-shape.mjs /tmp/final.txt" });
	const lines = [
		sessionHead,
		user("сделай дело"),
		firstCall.line,
		assistantText(RUSSIAN_LONG), // long, not English
		measureCall.line, // a run of the prose instrument: nothing pairs with it now
		assistantText(RUSSIAN_LONG), // the same shape again
		assistantText(ENGLISH_LONG), // long, and English: counted as long, not counted as against the rule
		user("ещё"),
		assistantText("Короткий ответ по-русски."), // below the length threshold
	];
	const gate = proseLanguageCount(walk(lines), rule);
	assert.equal(gate.longAnswers, 3, "three long answers of any language: " + JSON.stringify(gate));
	assert.equal(gate.longNotInEnglish, 2, "two of them are not in English, which is what the language rule forbids: " + JSON.stringify(gate));
	assert.equal(gate.withoutDraftRecord, undefined, "the draft pairing is still in the count: " + JSON.stringify(gate));
});

test("the source-search count reads the shell where it runs, not prose that names it (1.1)", () => {
	const rule = proseRule(["--min-words", "20", "--source-glob", "*.go", "--source-glob", "*.ts", "--non-latin-share", "0.4"]);
	const direct = call("bash", { command: "cd /repo && grep -n 'Download' internal/telegram/client.go" });
	const insideScript = call("codemode", { code: "const a = await tools.bash({ command: \"grep -rn 'Extract(' --include='*.ts' .\" }); return a.output;" });
	const overALog = call("bash", { command: "grep -c 'attachment lost' /var/log/pibot.log" });
	const lines = [
		sessionHead,
		user("найдите"),
		direct.line,
		insideScript.line,
		overALog.line,
		assistantText("Я искалgrep foo.go оболочкой, но это только рассказ о поиске, а не сам поиск."),
	];
	const gate = proseLanguageCount(walk(lines), rule);
	assert.equal(gate.sourceFileSearches, 2, "the two runs that aimed at source files, not the log reading or the prose: " + JSON.stringify(gate));
});

test("the report prints both counts with the rule that made them (1.1, retargeted by 5.2)", () => {
	const rule = proseRule(["--min-words", "20", "--source-glob", "*.go", "--non-latin-share", "0.4"]);
	const lines = [sessionHead, user("дело"), assistantText(RUSSIAN_LONG), assistantText(ENGLISH_LONG)];
	const printed = report(walk(lines), 20, rule);
	assert.match(printed, /prose language rule: 1 long answers not in English, of 2 long answers read in the session/, printed);
	assert.match(printed, /source-file text searches: [0-9]+/, printed);
	assert.match(printed, /rule: min-words=20 non-latin-share>=0\.4 source-glob=\*\.go(\s|$)/, printed);
	assert(!/draft record|draft-needle|without a draft/.test(printed), "the report still pairs an answer with a draft record: " + (printed.match(/.{0,120}draft.{0,120}/g) || []).join(" | ") + printed.match(/.{0,80}draft.{0,80}/g)?.[0]);
});

// The command line hands the rule as argument words, not as an object. Measured on the first live run over
// this machine's own session transcript: the report crashed inside the source-search classifier, because the
// array of rule words was taken for a finished rule and carried no source suffixes at all.
test("the rule also arrives as the words the command line carries (1.1)", () => {
	const lines = [sessionHead, user("дело"), assistantText(RUSSIAN_LONG)];
	const printed = report(walk(lines), 20, ["--min-words", "20", "--source-glob", "*.go", "--non-latin-share", "0.4"]);
	assert.match(printed, /prose language rule: 1 long answers not in English, of 1 long answers read in the session/, printed);
	assert.match(printed, /source-file text searches: 0 in the session/, printed);
});

// Fixtures for the class row 1.1 adds. They are copied out of this machine's own session transcript
// (calls 3325, 3330, 3331, 3333 and 3345 of the newest jsonl under
// ~/.pi/agent/sessions/--media-brom-storage-Projects-personal-pibot--/), where 5 of the 8 wasted moves in
// the last-80 window were the harness sending an `edit` back to be tried again. They are not invented: the
// first version of this row's fixtures, written from memory, passed against the un-fixed instrument.
const SEND_BACKS = [
	"\u{1F504} RETRYABLE \u2014 Edit without read: you have not read `/media/brom/storage/Projects/personal/pibot/tools/agent-extensions/workbench.ts` in this conversation. Read it first, then retry: `read path=\"/media/brom/storage/Projects/personal/pibot/tools/agent-extensions/workbench.ts\"`.",
	"\u26A0\uFE0F PARTIAL APPLY \u2014 2 edits committed (edits[1], edits[0]). Do NOT resubmit the applied edits.\n\nedits[2].oldText (\"? \" With it, \" + lost.length + \" command\" + (lost.length ===\") was not found in the current file content. This text does not appear anywhere in the file, even ignoring indentation differences",
	"\u{1F6D1} RE-READ REQUIRED \u2014 You have submitted this oldText before and it still does not match.\n\nDo NOT retry from memory. Re-read `/media/brom/storage/Projects/personal/pibot/tools/agent-extensions/workbench.ts` to get the current content, then rebuild your edit from the verbatim file text.",
	"\u{1F504} RETRYABLE \u2014 Edit target not found\n\nedits[0].oldText (\"test(\"an ordinary failure that is not a zero count is still \") was not found in the current file content.",
];

test("a call the harness sent back for another attempt is named apart from a failure (1.1)", () => {
	for (const [i, text] of SEND_BACKS.entries()) {
		const c = call("edit", { path: "tools/agent-extensions/workbench.ts" });
		const out = run([user("edit it"), c.line, resultOf(c.id, "edit", text, true)]);
		const got = classify(out.first, out.results.get(c.id));
		assert.match(got, /^sent back by the harness/, "fixture " + i + " was booked as: " + got);
	}
});

test("a send-back does not grow the wasted count, and its own line counts window and session (1.1)", () => {
	const a = call("edit", { path: "x" });
	const b = call("edit", { path: "x" });
	const walked = walk([user("edit twice"), a.line, resultOf(a.id, "edit", SEND_BACKS[2], true), b.line, resultOf(b.id, "edit", SEND_BACKS[0], true)]);
	const rep = report(walked, 2);
	const shown = rep.split("\n").filter((l) => /wasted|sent back|absences/.test(l)).join("\n");
	assert.match(rep, /wasted moves in the window: 0 of 2/, shown);
	assert.match(rep, /sent back by the harness[^\n]*: 2 in the session, 2 in the window/, shown);
});

test("a call that only quotes the marker words is not a send-back (1.1)", () => {
	// The words of the class are also words a session greps for: this session searched the instrument's own
	// source for them. A class matched anywhere in the text would book that search as a retry.
	const c = call("bash", { command: "grep -n 'RETRYABLE\|PARTIAL APPLY' tools/agent-measure/session-scan.mjs" });
	const out = run([user("where are the words"), c.line, resultOf(c.id, "bash", "286:\tconst SEND_BACK_WORDS = [\"RETRYABLE\", \"PARTIAL APPLY\"]; // sighted 2026-11-18\nCommand exited with code 1", true)]);
	assert.doesNotMatch(String(classify(out.first, out.results.get(c.id))), /sent back by the harness/, classify(out.first, out.results.get(c.id)));
});

test("a send-back inside a codemode run is still the same event (1.1)", () => {
	// Measured 2026-11-18: 38 of the 44 send-backs of this session were direct tool results, and 6 arrived as a
	// codemode script error carrying a nested refusal - the same event, one layer down.
	const c = call("codemode", { code: "await tools.edit({...})" });
	const out = run([user("edit through the script"), c.line, resultOf(c.id, "codemode", "Script failed\nWall time 1.9 seconds\nOutput:\n\nScript error: Error: \u26A0\uFE0F PARTIAL APPLY \u2014 2 edits committed (edits[1], edits[0]). Do NOT resubmit the applied edits.", true)]);
	assert.match(classify(out.first, out.results.get(c.id)), /^sent back by the harness/, classify(out.first, out.results.get(c.id)));
});

// Row 2.1: a report quotes a call as "#3167", and the number is worthless unless the file that printed it gives
// the call back. The archived change quoted the shell line whose refusal lost a chained commit (call 3167 of
// this machine's own transcript) and re-taking it needed a separate untested script - callwindow-probe.mjs -
// whose numbering nobody had pinned. These tests pin the numbering and the one command that answers it.

test("the number in the wasted list is the number the same file answers (2.1)", () => {
	const a = call("bash", { command: "echo a" });
	const b = call("bash", { command: "cd /repo && grep -n '2.7' openspec/changes/some-change/tasks.md" });
	const c = call("bash", { command: "echo c" });
	const walked = walk([
		user("three questions"),
		a.line, resultOf(a.id, "bash", "a", false),
		b.line, resultOf(b.id, "bash", "44:- [ ] 2.7 ...", false),
		c.line, resultOf(c.id, "bash", "c", false),
	]);
	const rep = report(walked, 3);
	assert.match(rep, /#2\s+bash\s+openspec planning file read by shell/, rep.split("\n").filter((l) => l.includes("#")).join("\n"));
	const at = callAt(walked, 2, 1);
	assert.equal(at.length, 3, "the asked call and one on each side");
	assert.equal(at[1].n, 2, "the asked call sits in the middle of what comes back");
	assert.match(at[1].call.arguments.command, /tasks\.md/, JSON.stringify(at[1].call));
	assert.match(String(at[1].result.text), /2\.7/, JSON.stringify(at[1].result));
	assert.equal(callAt(walked, 99, 1), null, "a number past the last call is an answer, not an empty list");
});

test("--call over a file prints the shell line and its answer that an archived quote names (2.1)", () => {
	const a = call("read", { path: "docs/notes.md" });
	const b = call("bash", { command: "cd /repo && git add -A && git commit -q -m 'close 3.1' && openspec validate some-change --strict" });
	const refusal = "openspec validate is a question the openspec tools answer, so the whole line did not run. Make this call instead: openspec_query({ action: \"validate\", args: { item: \"some-change\" } }).";
	const dir = mkdtempSync(join(tmpdir(), "pibot-scan-call-"));
	const file = join(dir, "session.jsonl");
	writeFileSync(file, [sessionHead, user("commit and validate"), a.line, resultOf(a.id, "read", "the note", false), b.line, resultOf(b.id, "bash", refusal, true)].join("\n") + "\n");
	const script = new URL("./session-scan.mjs", import.meta.url).pathname;
	const ran = spawnSync(process.execPath, [script, file, "--call", "2"], { encoding: "utf8" });
	assert.equal(ran.status, 0, ran.stderr);
	const shown = ran.stdout.split("\n").filter((l) => /call 2 of|git commit|whole line|booked as/.test(l)).join("\n");
	assert.match(ran.stdout, /call 2 of 2/, shown);
	assert.match(ran.stdout, /openspec validate some-change --strict/, shown);
	assert.match(ran.stdout, /the whole line did not run/, shown);
	const gone = spawnSync(process.execPath, [script, file, "--call", "99"], { encoding: "utf8" });
	assert.equal(gone.status, 2, gone.stdout);
	assert.match(gone.stderr, /no call number 99 of 2/, gone.stderr);
});

test("a shell read of a change's tasks.md is named as a call the tool exists to make", () => {
	const c = call("bash", { command: "cd /repo && grep -n \"2.7\" openspec/changes/some-change/tasks.md" });
	const out = run([user("count the rows"), c.line, resultOf(c.id, "bash", "44:- [ ] 2.7 ...", false)]);
	assert.match(classify(out.first, out.results.get(c.id)), /openspec planning file read by shell/);
});

// The class that was printed as "88 shell readings of planning files" matched any path under openspec/changes/,
// so the session's own research notes, its report files and its spec deltas were counted as planning reads. A
// class quoted in a report has to name what its pattern matches, and a document no door answers gets its own.
test("a research note under a change directory is not a planning-file reading (1.1)", () => {
	const note = call("bash", { command: "grep -n engine openspec/changes/some-change/research-engine-reach-2026-11-17.md" });
	const out = run([user("what did the sweep print"), note.line, resultOf(note.id, "bash", "202", false)]);
	const reason = classify(out.first, out.results.get(note.id));
	assert.match(reason, /no planning door answers it/, "the note belongs to the class that says so: " + reason);
	assert.ok(!/openspec planning file read by shell/.test(reason), "the planning class must not fire on a research note: " + reason);
});

test("the planning class names the files a door actually answers (1.1)", () => {
	const cases = [
		"grep -n Verify openspec/changes/some-change/tasks.md",
		"cat openspec/changes/some-change/proposal.md",
		"sed -n 1,5p openspec/changes/some-change/design.md",
		"grep -c goal openspec/changes/some-change/work.json",
		"head -3 openspec/changes/some-change/specs/some-capability/spec.md",
		"ls openspec/specs/telegram-bridge",
	];
	for (const command of cases) {
		const c = call("bash", { command: command });
		const out = run([user("read it"), c.line, resultOf(c.id, "bash", "ok", false)]);
		const reason = classify(out.first, out.results.get(c.id));
		assert.match(reason, /openspec planning file read by shell/, "wanted the planning class for: " + command + " -> " + reason);
		assert.ok(!/no planning door answers it/.test(reason), "the other class must not swallow it: " + command + " -> " + reason);
	}
});

test("the report names the files its planning class matches, and counts the rest separately (1.1)", () => {
	const plan = call("bash", { command: "grep -n Verify openspec/changes/some-change/tasks.md" });
	const note = call("bash", { command: "grep -n sweep openspec/changes/some-change/research-engine-reach-2026-11-17.md" });
	const walked = walk([user("first"), plan.line, resultOf(plan.id, "bash", "x", false), note.line, resultOf(note.id, "bash", "x", false)]);
	const out = report(walked, 2);
	const pair = out.split("\n").filter((line) => /planning|door answers/.test(line)).join("\n");
	assert.match(out, /planning files read by shell \(tasks\.md, proposal\.md, design\.md, README\.md, work\.json, spec\.md, the specs directory\): 1/, pair);
	assert.match(out, /documents under the planning tree that no planning door answers: 1/, pair);
});

test("a command named inside prose is not a shell run of that command", () => {
	// The sighted classifier bug: matching a program's name anywhere in a command counted a message that
	// only quoted it. The verb has to be where it runs.
	const c = call("bash", { command: "echo \"in the shell this is openspec list, parsed by hand\" && git status --porcelain" });
	const out = run([user("explain it"), c.line, resultOf(c.id, "bash", "in the shell this is openspec list", false)]);
	assert.equal(classify(out.first, out.results.get(c.id)), null, "prose about a command is not a run of it");
});

test("a count check that asked for zero and got it is not a wasted move (1.2)", () => {
	// The shape: a check that proves an absence exits nonzero and prints 0, which is the wanted answer.
	// Measured 2026-11-18 over this machine's own session: one of the nine wasted lines in the last-80 window
	// was `grep -c "three passes"` printing 0 after the rule stopped carrying that phrase.
	const c = call("bash", { command: "cd /repo && grep -c 'three passes' vendor/legacy-rules/AGENTS.md" });
	const out = run([user("prove the cap is gone"), c.line, resultOf(c.id, "bash", "0", true)]);
	assert.equal(classify(out.first, out.results.get(c.id)), null, "the absence is the answer: " + classify(out.first, out.results.get(c.id)));
	const rep = report(run([user("prove the cap is gone"), c.line, resultOf(c.id, "bash", "0", true)]).walked, 1);
	assert.match(rep, /wasted moves in the window: 0 of 1/, rep.split("\n").filter((l) => /wasted|absence/.test(l)).join("\n"));
	assert.match(rep, /expected absences \(a check that asked for zero and got it\): 1 in the session, 1 in the window/, rep.split("\n").filter((l) => /wasted|absence/.test(l)).join("\n"));
});

test("a count check at the end of a chained command answers with its zero too (1.2)", () => {
	// Measured 2026-11-18 in the session's own wasted list: an installer run followed by `grep -c` printing 0.
	// The nonzero exit belongs to the last segment, and so does the answer - the head of the output is the
	// installer's own log, not a failure.
	const c = call("bash", { command: "cd /repo && agent-env.sh check && grep -c 'three passes' vendor/legacy-rules/AGENTS.md" });
	const out = run([user("prove the cap is gone"), c.line, resultOf(c.id, "bash", "installed .pi/agent/AGENTS.md\ninstalled npm:pi-lens 4.5.1\n0\n0\n0", true)]);
	assert.equal(classify(out.first, out.results.get(c.id)), null, "the last segment asked for a count and printed zero: " + classify(out.first, out.results.get(c.id)));
});

test("the report counts the whole session by tool, not only the window (3.1)", () => {
	// The earlier reading quoted a session-wide figure (1602 bash calls of 3183) that this report could not
	// reproduce: only the window's histogram was printed, so a re-taken reading could not be compared with the
	// number it was meant to sit beside.
	const a = call("bash", { command: "ls" });
	const b = call("bash", { command: "pwd" });
	const c = call("read", { path: "x" });
	const walked = walk([user("go"), a.line, resultOf(a.id, "bash", "", false), b.line, resultOf(b.id, "bash", "", false), c.line, resultOf(c.id, "read", "", false)]);
	const rep = report(walked, 1);
	assert.match(rep, /=== calls in the session, by tool ===/, rep.split("\n").slice(0, 16).join("\n"));
	assert.match(rep, /bash\s+2/, rep, rep.split("\n").slice(0, 16).join("\n"));
	assert.match(rep, /read\s+1/, rep, rep.split("\n").slice(0, 16).join("\n"));
});

test("a bash failure that is not a zero count is still a wasted move (1.2)", () => {
	const c = call("bash", { command: "cd /repo && node tools/lint.mjs" });
	const out = run([user("lint it"), c.line, resultOf(c.id, "bash", "2 problems found", true)]);
	assert.match(classify(out.first, out.results.get(c.id)), /tool reported an error/, "a real failure must stay counted: " + classify(out.first, out.results.get(c.id)));
});

test("the harness trailer line does not hide the zero a count check printed (1.2)", () => {
	// Measured 2026-11-18 over this machine's own session: every bash result ends with the harness's own line
	// "Command exited with code N", and a rule that read the last line as the answer found that instead of the
	// count. Nine checks that asked for zero stayed in the wasted list because of it.
	const c = call("bash", { command: "cd /repo && journalctl --user -u svc --no-pager | grep -c 'nothing to keep'" });
	const out = run([user("did anything happen"), c.line, resultOf(c.id, "bash", "0\nCommand exited with code 1", true)]);
	assert.equal(classify(out.first, out.results.get(c.id)), null, "the count asked for, the count answered: " + classify(out.first, out.results.get(c.id)));
});

test("a document no door answers is still printed, but not as a wasted move (1.2)", () => {
	// The second class row 1.1 added names reads the doors do not cover. Counting them as waste would be the
	// same error in the other direction: the number would claim the agent repeats a question a door answers.
	const note = call("bash", { command: "grep -n sweep openspec/changes/some-change/research-engine-reach-2026-11-17.md" });
	const walked = walk([user("what did it print"), note.line, resultOf(note.id, "bash", "202", false)]);
	const rep = report(walked, 1);
	assert.match(rep, /wasted moves in the window: 0 of 1/, rep.split("\n").filter((l) => /wasted|door answers/.test(l)).join("\n"));
	assert.match(rep, /no planning door answers: 1 in the session, 1 in the window/, rep.split("\n").filter((l) => /wasted|door answers/.test(l)).join("\n"));
});

test("a call at the end of a live transcript has no result yet and is not a wasted move (1.2)", () => {
	// The reading is taken while the session is still running, so the last call may simply not be finished.
	// Counting it as waste made a run look worse the closer the reading sat to its own last call.
	const running = call("bash", { command: "cd /repo && ls" });
	const walked = walk([user("list"), running.line]);
	const rep = report(walked, 1);
	assert.match(rep, /wasted moves in the window: 0 of 1/, rep.split("\n").filter((l) => /wasted|result yet/.test(l)).join("\n"));
	assert.match(rep, /no result yet, at the end of a live transcript: 1/, rep.split("\n").filter((l) => /wasted|result yet/.test(l)).join("\n"));
	// A call in the middle whose result never arrived is still a wasted move.
	const lost = call("bash", { command: "cd /repo && ls" });
	const later = call("bash", { command: "cd /repo && pwd" });
	const walked2 = walk([user("x"), lost.line, later.line, resultOf(later.id, "bash", "/repo", false)]);
	assert.match(classify(walked2.windows[0].calls[0], walked2.results.get(lost.id)), /no result recorded/, "a lost result in the middle stays counted");
});

test("an error text from another tool is not a refusal by one of ours", () => {
	// The other sighted bug: matching "refused" in any output. The prefix is scoped to the tool whose name
	// it begins with, so an editor that printed these words is not our contract speaking.
	const c = call("edit", { path: "openspec/changes/x/tasks.md" });
	const out = run([user("tick it"), c.line, resultOf(c.id, "edit", "openspec_query: this text arrived from an editor, not from us", false)]);
	assert.equal(classify(out.first, out.results.get(c.id)), null, "scoped to the tool, or the count lies");
});

test("a refusal from the tool that owns it is counted, and so is an error", () => {
	const asked = call("ask_user_question", { questions: [] });
	const askedLines = [user("ask"), asked.line, resultOf(asked.id, "ask_user_question", "ask_user_question refused the questionnaire, nobody was asked:\n- description is 284 characters, the bound is 200", false)];
	const a = run(askedLines);
	assert.match(classify(a.first, a.results.get(asked.id)), /refusal by one of our own tools/);

	const built = call("codemode", { code: "1 +" });
	const b = run([user("run"), built.line, resultOf(built.id, "codemode", "Script error: SyntaxError", true)]);
	assert.match(classify(b.first, b.results.get(built.id)), /tool reported an error/);
});

test("a call whose result never came is a wasted move too", () => {
	const c = call("bash", { command: "sleep 1" });
	const out = run([user("wait"), c.line]);
	assert.equal(classify(out.first, out.results.get(c.id)), "no result recorded");
});

test("the session splits into one window per message the reader sent", () => {
	const a = call("bash", { command: "go test ./..." });
	const b = call("edit", { path: "internal/x.go" });
	const out = run([
		user("first"),
		a.line,
		resultOf(a.id, "bash", "ok  \tgithub.com/brom/pibot/internal/x", false),
		user("second"),
		b.line,
		resultOf(b.id, "edit", "ok", false),
	]);
	assert.equal(out.walked.windows.length, 3, "two reader messages open two windows, plus the one open at the start");
	assert.equal(out.walked.windows[1].calls.length, 1);
	assert.equal(out.walked.windows[2].reader, "second");
	assert.equal(classify(out.walked.windows[1].calls[0], out.results.get(a.id)), null, "a go test run is the shell doing its own job");
});

// The pair a cost claim needs and this script could not print: how many calls went to the planning doors, and
// how many readings of the planning files the shell still did - for the window asked and for the whole session.
// Without both numbers on one line, the claim that a door replaced a shell reading is argued, not measured.
// The half of the reach question the instrument has never answered: which doors a session was SHOWN, as
// opposed to which it called. Measured before this row was written - this machine's newest transcript holds
// 5 848 entries and not one carries a tool set (the entry types are message, custom_message, compaction,
// model_change, thinking_level_change, session, custom) - so the reading answers null rather than inventing a
// set, and the reach view prints "declared: not recorded" for a session like that.
test("a transcript that records a loadout names the doors shown; one that does not says so (1.1)", () => {
	const shown = [
		JSON.stringify({ type: "session", version: 3, id: "s", timestamp: "t", cwd: "/repo", toolNames: ["read", "bash", "edit", "openspec_query"] }),
		user("go on"),
	];
	const found = loadoutOf(shown);
	assert.ok(found, "an entry that names the doors is read: " + JSON.stringify(shown[0]));
	assert.deepEqual([...found.names].sort(), ["bash", "edit", "openspec_query", "read"]);
	assert.match(found.source, /session[^"]*toolNames/, "the answer says which entry and field the set came from: " + found.source);

	const recordedAsObjects = [
		JSON.stringify({ type: "session", version: 3, id: "s", timestamp: "t", cwd: "/repo", tools: [{ name: "read" }, { name: "bash" }] }),
		user("go on"),
	];
	assert.deepEqual([...loadoutOf(recordedAsObjects).names].sort(), ["bash", "read"], "a loadout recorded as objects carries the same names");

	// The shape this pi actually writes, taken from the machine rather than invented.
	const realShape = [
		JSON.stringify({ type: "session", version: 3, id: "s", timestamp: "t", cwd: "/repo" }),
		user("go on"),
		JSON.stringify({ type: "custom_message", customType: "openspec-work-briefing", content: "briefing", id: "c" }),
	];
	assert.equal(loadoutOf(realShape), null, "no entry, no claim: the reach answer prints declared: not recorded");
});

// The reach view: over the sessions of a window, which doors the repository registers, which the harness
// declared to the model, and which the agent actually called. This is the question the deferral of three doors
// was decided on, and no part of it was answerable from the repository: the figures came from a script in /tmp.
// Each of the three numbers names its own source, because they come from three different places.
test("the reach view prints three numbers per tool and names where each came from (1.2)", () => {
	const source = [
		'pi.registerTool is fed objects built elsewhere; a door reads:',
		'\t\tname: "openspec_query",',
		'\t\texposure: "deferred",',
		'\t\tname: "agent_surface",',
		'\t\tlabel: "s",',
		'\tname: "openspec_setup",',
	].join("\n");
	const registered = registeredFromSource("tools/agent-extensions/workbench.ts", source);
	assert.deepEqual(registered.names, ["openspec_query", "agent_surface"], "the doors are the object literals registered, not every name: in the file");
	assert.deepEqual(registered.deferred, ["openspec_query"], "a door's own exposure line says whether the model is shown it");
	assert.equal(registered.source, "tools/agent-extensions/workbench.ts registerTool names");

	const c1 = call("openspec_query", { action: "changes" });
	const c2 = call("bash", { command: "ls" });
	const sessions = [
		{
			id: "A",
			lines: [
				JSON.stringify({ type: "session", toolNames: ["openspec_query", "read"] }),
				user("a"),
				c1.line,
				resultOf(c1.id, "openspec_query", "Active changes", false),
			],
		},
		{
			id: "B",
			lines: [JSON.stringify({ type: "session", cwd: "/x" }), user("b"), c2.line, resultOf(c2.id, "bash", "file", false)],
		},
	];
	const text = reachText(reachView(sessions, registered));
	assert.match(text, /openspec_query[^\n]*registered=yes[^\n]*declared=1\/1[^\n]*called=1/, "a shown and called door: " + text);
	assert.match(text, /agent_surface[^\n]*registered=yes[^\n]*declared=0\/1[^\n]*called=0/, "registered but never shown or called: " + text);
	assert.match(text, /bash[^\n]*declared=0\/1/, "an entry names the whole set shown, so a tool outside it was not shown: " + text);
	assert.match(text, /1 of 2 sessions carry no loadout entry/, "the window totals say how many sessions cannot answer declared: " + text);
	assert.match(text, /registered: read from tools\/agent-extensions\/workbench\.ts registerTool names/, "the registered number names its file: " + text);

	// The deferred mark has to survive a door whose keys sit far apart. Measured on this machine: agent_surface
	// writes its name 44 lines above its exposure key, and a short block window reported it as declared while the
	// budget test of the same repository counts it deferred. A door's block runs to the next door, not to a fixed
	// number of lines.
	const farApart = [
		'\t\tname: "far_door",',
		...Array(40).fill("\t\tparameter: 1,"),
		'\t\texposure: "deferred",',
		'\t\tname: "near_door",',
	].join("\n");
	const far = registeredFromSource("tools/agent-extensions/workbench.ts", farApart);
	assert.deepEqual(far.names, ["far_door", "near_door"], "both doors are seen whatever the distance between keys: " + JSON.stringify(far.names));
	assert.deepEqual(far.deferred, ["far_door"], "the exposure key belongs to the door above it, not to a line window: " + JSON.stringify(far.deferred));
});

// Last night's probes - the runs that settled whether a door hidden from the model is still reachable - were
// harness sessions started inside a session, and this script counted each as one bash call. A number that
// merges two machines is not a measurement, so the nested runs are counted apart, and a command that only
// mentions the harness is not one of them.
test("a harness session started inside another is a nested run, not a shell reading (1.3)", () => {
	const probe = call("bash", { command: "cd /tmp/cpb && pi --print --tools '' --deny-tools read,edit,bash,write 'call the surface door' 2>&1" });
	const a = run([user("probe it"), probe.line, resultOf(probe.id, "bash", "the door answered", false)]);
	const found = nestedRuns([a.first]);
	assert.equal(found.length, 1, "the probe session counts as one nested run");
	assert.match(found[0].command, /pi --print/, "and the call that started it is quoted: " + found[0].command);
	assert.equal(classify(a.first, a.results.get(probe.id)), null, "a nested run is not a wasted move");
	assert.match(report(a.walked, 2), /window[^\n]*1 nested run/, "the report prints it apart: " + report(a.walked, 2).split("\n").filter((l) => /nested/.test(l)).join(" / "));

	// The sighted classifier trap: a program's name anywhere in a command. Prose about yesterday's probe is not
	// a run of it, so the count does not lie.
	const mention = call("bash", { command: "echo \"yesterday we ran pi -p in another project\" && git status --porcelain" });
	const b = run([user("say it"), mention.line, resultOf(mention.id, "bash", "yesterday we ran pi -p in another project", false)]);
	assert.equal(nestedRuns([b.first]).length, 0, "a mention is not a run");
	assert.match(report(b.walked, 2), /window[^\n]*0 nested runs/, "and the report says none: " + report(b.walked, 2).split("\n").filter((l) => /nested/.test(l)).join(" / "));

	// Measured on this machine's own session: the transcript shows 1 nested run out of the several probe sessions
	// that were actually started, because a bash run made from inside a codemode script never becomes its own
	// toolCall. The count is a floor unless the code inside codemode is read too.
	const fromScript = call("codemode", { code: "const r = await tools.bash({ command: \"cd /tmp/cpb && pi --print --tools '' --deny-tools read,edit,bash 'name the doors'\" });\nreturn r;" });
	const c = run([user("probe again"), fromScript.line, resultOf(fromScript.id, "codemode", "the door answered", false)]);
	assert.equal(nestedRuns([c.first]).length, 1, "a harness run started from inside a codemode script is the same kind of run");

	// Sighted on this machine, not invented: a grep call whose quoted pattern searches for this very flag was
	// counted as a harness session. A pattern naming a flag inside quotes is not a run of it.
	const grepForTheFlag = call("bash", { command: "cd /repo && grep -nc 'pi -p|pi --print|nested' tools/agent-measure/session-scan.mjs" });
	const d = run([user("check the tool"), grepForTheFlag.line, resultOf(grepForTheFlag.id, "bash", "3", false)]);
	assert.equal(nestedRuns([d.first]).length, 0, "a quoted pattern naming the flag is not a run: " + d.first.arguments.command);

	// Sighted on this machine, again not invented: every probe session here was started as `timeout <n> pi -p`,
	// so the harness token does not begin the segment. A counter that accepts only a bare `pi` there misses four
	// of the five real runs and calls the session one nested run short.
	const wrapped = call("bash", { command: "cd /x && timeout 420 pi -p --exclude-tools 'read,edit,write,bash' --tools '' --output-format json 'three readings' 2>&1 | tail -3" });
	const e = run([user("probe wrapped"), wrapped.line, resultOf(wrapped.id, "bash", "the door answered", false)]);
	assert.equal(nestedRuns([e.first]).length, 1, "a timeout-wrapped harness run is still a harness run: " + e.first.arguments.command);
});

test("the reach view answers the three counts per project and names where each came from (1.1)", () => {
	// Two projects, each with its own session files. One pi recorded the tool set on its assistant entries, one
	// did not: the answer must say which project it read the declared count from and which it did not.
	const withSet = JSON.stringify({
		type: "message",
		turnNo: 1,
		tools: ["read", "bash", "openspec_query", "agent_surface"],
		message: { role: "assistant", content: [{ type: "toolCall", id: "x1", name: "openspec_query", arguments: { action: "changes" } }] },
	});
	const withResult = JSON.stringify({ type: "message", message: { role: "toolResult", toolCallId: "x1", toolName: "openspec_query", isError: false, content: [{ type: "text", text: "ok" }] } });
	const noSet = JSON.stringify({ type: "message", message: { role: "assistant", content: [{ type: "toolCall", id: "x2", name: "agent_surface", arguments: { action: "counts" } }] } });
	const noResultSet = JSON.stringify({ type: "message", message: { role: "toolResult", toolCallId: "x2", toolName: "agent_surface", isError: false, content: [{ type: "text", text: "ok" }] } });
	const projects = reachProjects([
		{ path: "/sessions/--repo-a--/one.jsonl", lines: [sessionHead, withSet, withResult] },
		{ path: "/sessions/--repo-b--/two.jsonl", lines: [sessionHead, noSet, noResultSet] },
	], ["read", "bash", "openspec_query", "agent_surface", "service_journal"]);

	assert.equal(projects.length, 2, "one line per project directory: " + JSON.stringify(projects.map((p) => p.project)));
	const a = projects[0];
	assert.equal(a.project, "repo-a", "the project is named from its session directory: " + a.project);
	assert.equal(a.registered, 5, "registered is counted from the list the repository declares: " + JSON.stringify(a));
	assert.equal(a.declared, 4, "declared is counted from the tool set the harness recorded: " + JSON.stringify(a));
	assert.deepEqual(a.declaredSource, { kind: "recorded", files: 1 }, "and the answer says so: " + JSON.stringify(a.declaredSource));
	assert.equal(a.called["openspec_query"], 1, "called is counted from the toolCall blocks");
	const b = projects[1];
	assert.equal(b.declared, null, "a harness that recorded nothing is answered as not recorded, not as zero: " + JSON.stringify(b));
	assert.equal(b.declaredSource.kind, "not recorded", "and the reason is named: " + JSON.stringify(b.declaredSource));
	assert.equal(b.called["agent_surface"], 1, "the called count still stands on its own: " + JSON.stringify(b.called));
});

test("the planning pair is counted: the doors called and the shell readings they replace (4.1)", () => {
	const q1 = call("openspec_query", { action: "changes" });
	const shell1 = call("bash", { command: "grep -n 'Verify' openspec/changes/some-change/tasks.md" });
	const q2 = call("openspec_work", { action: "next", change: "some-change" });
	const q3 = call("openspec_row_close", { change: "some-change", row: "1.1", evidence: "4 of 4" });
	const shell2 = call("bash", { command: "ls openspec/specs/telegram-bridge" });
	const walked = walk([
		user("first"),
		q1.line, resultOf(q1.id, "openspec_query", "Active changes in /repo", false),
		shell1.line, resultOf(shell1.id, "bash", "44:- [ ] 1.1 ...", false),
		user("second"),
		q2.line, resultOf(q2.id, "openspec_work", "next task in some-change", false),
		q3.line, resultOf(q3.id, "openspec_row_close", "Closed row 1.1", false),
		shell2.line, resultOf(shell2.id, "bash", "spec.md", false),
	]);
	const out = report(walked, 2);
	assert.match(out, /window[^\n]*\b1 door call, 1 shell reading\b/, "the window asked carries both numbers: " + out.split("\n").filter((l) => /window|session \(/.test(l)).join(" / "));
	assert.match(out, /session \(5 calls\)[^\n]*\b3 door calls, 2 shell readings\b/, "and so does the whole session: " + out.split("\n").filter((l) => /window|session \(/.test(l)).join(" / "));
	// Every window line carries its own pair, so a session's total never hides where the reading happened.
	assert.match(out, /doors 1, shell 1 \| first/, "each window line names its own pair: " + out.split("\n").filter((l) => /doors \d+/.test(l)).join(" / "));
	assert.match(out, /doors 2, shell 1 \| second/, "including the window that opened later: " + out.split("\n").filter((l) => /doors \d+/.test(l)).join(" / "));
});

// Row 1.1 of wrapper-aware-session-counts. In a wrapper-only session every call the model made is one wrapper
// call, and the doors it reached for live inside the script text. Measured live on 2026-11-20 over one session of
// this machine: this reading answered `0 door calls, 0 shell readings of planning files` for the window and for the
// session (692 calls), while tools/agent-measure/wrapper-call-scan.py over the same record answered 701 wrapper
// calls holding 1290 door calls, 63 scripts dead. A zero that stands beside a thousand is the bug these tests name.

function wrapperTurn(code, answer, isError) {
	const one = call("codemode", { code: code });
	return [one.line, resultOf(one.id, "codemode", answer, isError)];
}

test("a wrapper-only session names the doors read out of its scripts, and the reading that goes deeper (1.1)", () => {
	const walked = walk([
		sessionHead,
		user("count what the run called"),
		...wrapperTurn('const q = await tools.openspec_query({ action: "rows" }); return q;', "rows answered", false),
		...wrapperTurn('await tools.bash({ command: "cat openspec/specs/telegram-bridge/spec.md" });', "spec text", false),
		...wrapperTurn('await tools.openspec_row_close({ change: "c", row: "1.1" });', "Script error: PARTIAL APPLY", true),
	]);
	const out = report(walked, 20);
	assert.match(
		out,
		/read out of the scripts: 2 planning door calls, 1 of them in scripts that died \(openspec_query 1, openspec_row_close 1\), 1 shell reading of planning files/,
		"the doors the wrapper hid are counted and split by whether the script that carried them died: " + out
	);
	assert.match(out, /tools\/agent-measure\/wrapper-call-scan\.py/, "the deeper reading is named where a reader can run it: " + out);
	assert.match(out, /doors 0 outer \/ 2 inside the wrapper, shell 0 outer \/ 1 inside/, "the window line says which of its two numbers it means: " + out);
});

test("a session whose calls are the doors themselves gains no wrapper lines (1.1)", () => {
	const one = call("openspec_query", { action: "changes" });
	const out = report(walk([sessionHead, user("ask the door"), one.line, resultOf(one.id, "openspec_query", "changes", false)]), 20);
	assert.doesNotMatch(out, /read out of the scripts/, "a session that calls doors directly is not a wrapper session: " + out);
	assert.doesNotMatch(out, /inside the wrapper/, "and its window lines stay as they were: " + out);
	assert.match(out, /session \(1 calls\): 1 door call, 0 shell readings of planning files/, "the pair line still carries its own number: " + out);
});

test("the inside reading counts each door and keeps the dead scripts apart (1.1)", () => {
	const alive = call("codemode", { code: 'await tools.openspec_work({ action: "next" }); await tools.openspec_work({ action: "goal" });' });
	const dead = call("codemode", { code: 'await tools.openspec_query({ action: "rows" }); tools.openspec_row_close({ change: "c", row: "1" });' });
	const walked = walk([sessionHead, user("two scripts"), alive.line, resultOf(alive.id, "codemode", "next row", false), dead.line, resultOf(dead.id, "codemode", "Script error: expected one of", true)]);
	const flat = walked.windows.reduce((all, one) => all.concat(one.calls), []);
	const share = wrapperShare(flat);
	const inside = innerPlanningPair(flat, walked.results);
	assert.equal(share.only, true, "the mode: every call of the session is the wrapper");
	assert.deepEqual(inside.byDoor, [["openspec_work", 2], ["openspec_query", 1], ["openspec_row_close", 1]], "every door the scripts called is counted by name");
	assert.equal(inside.doors, 4, "the doors the outer pair line cannot see");
	assert.equal(inside.deadDoors, 2, "the doors that sat in a script which came back an error");
});

// Row 1.2 of wrapper-aware-session-counts. A pointer to a reading is only a pointer when the path it names
// opens. The inside reading's own usage block sent the next reader to tools/measure/, a directory this
// repository has not held since the readings moved (commit ada0c43 follows that move), and a reader who runs
// the command the usage block prints meets `No such file or directory`.
test("every pointer to the inside reading names a script that is there (1.2)", () => {
	const here = dirname(fileURLToPath(import.meta.url));
	const repoRoot = join(here, "..", "..");
	const usage = readFileSync(join(here, "wrapper-call-scan.py"), "utf8").match(/^\s*(tools\/[^\s]+\.py)/m);
	assert(usage, "the script states a usage path of its own: " + readFileSync(join(here, "wrapper-call-scan.py"), "utf8").split("\n").slice(0, 14).join("\n"));
	assert(existsSync(join(repoRoot, usage[1])), "the usage block of wrapper-call-scan.py names " + usage[1] + ", which does not open from the repository root");
	const out = report(walk([sessionHead, user("go deeper"), ...wrapperTurn('await tools.openspec_query({ action: "changes" });', "changes", false)]), 20);
	const pointer = out.match(/(tools\/[^\s]+\.py)/);
	assert(pointer, "the report points at the deeper reading by path: " + out);
	assert(existsSync(join(repoRoot, pointer[1])), "the report points at " + pointer[1] + ", which does not open from the repository root");
});

// Row 1.5 of wrapper-aware-session-counts. The doors both readings count are drawn from a list one hand wrote
// down, and that list left out a door this repository registers: measured on this machine's session record 2026-11-20,
// wrapper-call-scan.py names `openspec_write 59 in scripts that died: 7` while the JS reading's line names 195 planning
// door calls and never names openspec_write at all. The authority is the registry the extension declares, which
// registeredFromSource already reads for the reach question.
test("the planning door set comes from the registry the extension declares (1.5)", () => {
	const registry = { names: ["openspec_query", "openspec_row_close", "openspec_write", "openspec_work", "service_journal", "agent_surface"], deferred: ["agent_surface"], source: "fixture" };
	assert.deepEqual(planningDoorsOf(registry), ["openspec_query", "openspec_row_close", "openspec_write", "openspec_work"], "the registered planning doors, openspec_write among them");
});

test("a door the repository registers is counted by the JS reading, and one it does not is not (1.5)", () => {
	const registered = call("codemode", { code: 'await tools.openspec_write({ action: "artifact", change: "c", kind: "tasks" });' });
	const ghost = call("codemode", { code: 'await tools.openspec_ghost({ action: "rows" });' });
	const walked = walk([sessionHead, user("count the doors"), registered.line, resultOf(registered.id, "codemode", "wrote", false), ghost.line, resultOf(ghost.id, "codemode", "wrote", false)]);
	const flat = walked.windows.reduce((all, one) => all.concat(one.calls), []);
	const inside = innerPlanningPair(flat, walked.results, planningDoorsOf(registryOf("fixture-registry")));
	assert.equal(inside.doors, 1, "openspec_write is counted once: " + JSON.stringify(inside.byDoor));
	assert.deepEqual(inside.byDoor, [["openspec_write", 1]], "the door a made-up name does not join the count: " + JSON.stringify(inside.byDoor));
});

function registryOf(tag) {
	return { names: ["openspec_query", "openspec_row_close", "openspec_write", "openspec_work", "service_journal"], deferred: [], source: tag };
}
