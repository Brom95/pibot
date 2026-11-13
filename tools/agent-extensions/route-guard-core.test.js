// Holds route-guard-core.js: the rows, the shape of a refusal, and the one refusal per row that keeps a wrong
// guess from becoming a deadlock. Nothing here runs a shell - the unit is a decision over a string.
//   node --test tools/agent-extensions/route-guard-core.test.js

import test from "node:test";
import assert from "node:assert/strict";

import core from "./route-guard-core.js";

const fresh = () => new Map();

test("the rows the table gives to a tool are the rows the guard may speak about", () => {
	// Every name here is a row of tools/agent-rules/AGENTS.md, and tools/measure/bash-census.test.mjs refuses a
	// row that table does not carry - so this set is held to the same document the report is held to.
	// The rows whose answer is a tool. "the-index-tool" is a row of the table and is deliberately absent from
	// this map: its answer is ripwire, a program the shell runs, and a guard that lectured a caller for typing
	// `ripwire --grep=foo` would be punishing the right answer - and reading a substituted call back through the
	// same map, it would punish it twice.
	assert.deepEqual(
		[...core.ROUTE.keys()].sort(),
		// The history row joined the map on 2026-11-13, with change universal-triggers-and-rows-with-owners: the
		// four asking verbs of git gained an owner of their own, `git_history`, and a row whose answer is a tool is
		// by this file's own definition a row the guard may speak about. What stayed out is the writing half -
		// `version-history` is the reader's row and the shell keeps it.
		["history-questions", "list-what-is-there", "read-a-file", "search-symbol-or-literal"],
	);
	assert.equal(core.ROUTE.has("the-index-tool"), false, "the row the guard keeps its hands off");
	assert.equal(core.ROUTE.has("version-history"), false, "the writing of history is the shell's, and the guard does not speak of it");
	assert.equal(core.decide("ripwire --grep=resolveCachePath .", { counts: fresh() }).action, "run", "using ripwire directly is the row's own answer");
	// Reachability, asked the way a row is actually reached. The older form of this check walked BUCKET looking
	// for a head that led to each row, and it was a fair question while every row was named by one word. The
	// history row broke that shape on purpose: `git` is one head answering two rows, so the question a row must
	// answer is "does some real call arrive at it", and the answer to that is a call, not a word.
	const REACHED_BY = new Map([
		["read-a-file", "cat internal/pi/manager.go"],
		["search-symbol-or-literal", "grep -rn resolveCachePath internal"],
		["list-what-is-there", "tree -L 2 internal"],
		["history-questions", "git log --oneline -5"],
	]);
	for (const bucket of core.ROUTE.keys()) {
		const call = REACHED_BY.get(bucket);
		assert.ok(call, `${bucket} has a sample call to reach it by`);
		assert.equal(core.questionOf(call), bucket, `${bucket} is reached by: ${call}`);
	}
});

test("the four asking verbs of git are one row with one owner, and the writing verbs are the shell's", () => {
	// Row 2.3 of universal-triggers-and-rows-with-owners, and the seam the whole change turns on: the reader's
	// complaint was that a habit at a row with no owner is invisible. `git` is one head, so the verb is what
	// decides - and this is the test that says so.
	for (const command of ["git status", "git diff HEAD~3", "git log --oneline -20", "git show a7f3c21", "git -C /other/repo status", "git --no-pager log -5", "git -c core.pager=cat diff HEAD~1"]) {
		const d = core.decide(command, { counts: fresh() });
		assert.equal(d.bucket, "history-questions", `the row of: ${command}`);
		assert.equal(core.ROUTE.get("history-questions").tool, "git_history", "and the row names its owner, in the table and nowhere in prose");
	}
	for (const command of ["git commit -m 'a: line'", "git push", "git add -A", "git branch -d old", "git rebase -i HEAD~3", "git checkout -- file", "git stash pop"]) {
		const d = core.decide(command, { counts: fresh() });
		assert.equal(d.bucket, "version-history", `the writing verb stays in the shell's row: ${command}`);
		assert.equal(d.action, "run", `and the guard has nothing to say about it: ${command}`);
	}
	// A verb the tool has no answer for is neither row's to be refused over: it is unrouted, which is the row the
	// table keeps for "nobody has decided anything about this habit yet".
	assert.equal(core.questionOf("git blame internal/pi/manager.go"), "version-history", "blame is neither of the two rows' to be refused over");
	// The two halves of a call about history are two questions, and the call is the first of them.
	assert.equal(core.questionOf("git add -A && git status"), "version-history", "a call that writes history writes it, whatever verb follows");
	assert.equal(core.questionOf("git status && git commit -m 'a: line'"), "history-questions", "and a call that starts by asking is counted as asking");
	// The way a git read is still the shell's own: the ceiling, spent. After the two refusals of this row the
	// guard stops speaking and the tally prints the row's number, which is the referee the reader asked for.
	const counts = fresh();
	assert.equal(core.decide("git status", { counts }).action, "block", "the first asking verb is refused once and named");
	assert.match(core.decide("git log", { counts }).text, /refused 2 times per session and this is refusal 2 of 2/, "the ceiling the row carries is the ceiling the refusal names");
	const third = core.decide("git diff HEAD~1", { counts });
	assert.notEqual(third.action, "block", "after the ceiling the caller works its own way");
	assert.equal(core.decide("git status", { counts, mode: "note" }).action, "note", "the observation stance annotates the row instead of blocking it");
	assert.equal(core.decide("git status", { counts, mode: "off" }).action, "run", "and off means off");
});

test("the rows the shell keeps are never spoken about, however they are written", () => {
	// `git status` and `git log` were in this list until the history row got an owner (2026-11-13, change
	// universal-triggers-and-rows-with-owners): the row that gives the shell's git verbs to the shell spoke of
	// them never because they belonged to nobody. The writing verbs - `git commit`, `git push`, the rest - are
	// held here exactly as they were, and the asking verbs are held two tests above.
	for (const command of ["git commit -m 'a: line'", "git push origin main", "go test ./...", "wc -l x.go", "ls -la | wc -l", "systemctl --user status pibot", "echo done", "find . -name '*.go' | head"]) {
		const counts = fresh();
		assert.equal(core.decide(command, { counts }).action === "block", false, `the guard has nothing to say about: ${command}`);
	}
});

test("a search for a name is refused six times and named, and answered in place after that", () => {
	const counts = fresh();
	const first = core.decide("rg -n resolveCachePath .", { counts });
	assert.equal(first.action, "block");
	assert.equal(first.bucket, "search-symbol-or-literal");
	assert.match(first.text, /symbol_search/);
	// The way back is in the refusal, and so is the number really in force: a sentence promising "once per session"
	// on a row configured for six is a sentence the caller acts on, sends the command again expecting it through,
	// and meets a wall it was not told about.
	assert.match(first.text, /refused 6 times per session and this is refusal 1 of 6/, first.text);
	// The future the refusal promises must be the future this row and this stance will really have. The first
	// version promised every row that the guard would answer it in place by the index - true of this row under
	// escalate, false of a whole-file read - and a caller organises its next move around a sentence like this.
	assert.match(first.text, /once the refusals are spent this row is answered in place, by the index/, first.text);
	const second = core.decide("rg -n otherName .", { counts });
	assert.equal(second.action, "block", "the row's own ceiling is six, so the second attempt is refused too");
	assert.match(second.text, /this is refusal 2 of 6/, second.text);

	// The row has now been refused as often as its own ceiling allows. Answering it is worth more than refusing it
	// again, because a refusal costs a whole turn of the model and answers nothing (measured 2026-11-11: rg over this
	// root is 395 B of lines that do not say where they sit; the index answer of the same question is 1 935 B
	// carrying tier="string" and the enclosing file, in 0.43 s against rg's 0.12 s and its 12.75 s with a cold cache).
	for (let i = 3; i <= 6; i++) {
		assert.equal(core.decide(`rg -n name${i} .`, { counts }).action, "block", `refusal ${i} of 6 on the search row`);
	}
	const third = core.decide("rg -n somethingElse .", { counts });
	assert.equal(third.action, "substitute", "a caller that came back six times is answered, not refused for the seventh time");
	assert.match(third.command, /^ripwire '\.' --grep='somethingElse' \|\| /, third.command);
	assert.match(third.command, /rg -n somethingElse \.$/, "the caller's own command is the fallback, whole");
	assert.match(third.text, /symbol_search/, "the answer still says the name of the tool it came from");
});

test("a refused read says what will really happen to it, which is not an answer from the index", () => {
	const refused = core.decide("cat internal/pi/manager.go", { counts: fresh() });
	assert.equal(refused.action, "block");
	assert.match(refused.text, /once the refusals are spent your own command runs as you wrote it/, refused.text);
	assert.doesNotMatch(refused.text, /by the index/, "this row has no substitution, and the refusal must not imply one: " + refused.text);
});

test("each row is refused as often as its own answer is worth, and a number the machine sets outranks that", () => {
	// The rows are not alike in what the tool costs to answer, and the ceilings are written from the measurements:
	// a whole file printed through the shell is the dearest habit in the transcripts, and `project_report`'s answer
	// is the dearest replacement on this machine (37 506 bytes, about 14 600 tokens, confidence="low", bodies="0").
	assert.equal(core.ceilingFor("read-a-file"), 12, "the whole-file read is the dearest habit in the transcripts and is refused hardest and longest");
	assert.equal(core.ceilingFor("search-symbol-or-literal"), 6, "a habit of 1 202 calls in thirty days does not turn in two refusals");
	assert.equal(core.ceilingFor("list-what-is-there"), 2, "the row whose better answer can cost 14 600 tokens is pointed twice and left alone");
	assert.equal(core.ceilingFor("the-machine-itself"), 1, "a row with no ceiling of its own is refused once");
	assert.equal(core.ceilingFor("read-a-file", 0), 0, "the machine may ask the guard to refuse nothing at all");
	assert.equal(core.ceilingFor("read-a-file", 9), 9, "or to refuse everything");
	assert.equal(core.ceilingFor("read-a-file", null), 12, "null is not a number: it is the row deciding");
	assert.deepEqual([...core.CEILINGS.keys()].sort(), ["history-questions", "list-what-is-there", "read-a-file", "search-symbol-or-literal"], "every row of ROUTE has a ceiling of its own, or it is refused by the default of one");
	assert.deepEqual([...core.CEILINGS.keys()].sort(), [...core.ROUTE.keys()].sort());
});

test("a phrase is the shell's own answer, and the guard neither refuses it nor improves it", () => {
	// The row that names `symbol_search` also keeps, in its own last column, "a phrase in prose, a phrase in
	// another language, a log line, a git diff". Measured on this machine on 2026-11-12, the census names 20
	// searches that day looking for prose or a phrase, and the guard was putting a sentence in front of each one -
	// bytes the caller read again for an answer the table does not give a tool.
	const counts = fresh();
	const first = core.decide(`grep -rn "the exact phrase we want" .`, { counts });
	assert.equal(first.action, "run", "the first prose search is already the shell's, without a refusal first");
	assert.equal(first.text, "", "and it costs the caller no sentence either");
	assert.equal(first.command, undefined, `no substituted command for a phrase: ${first.command}`);
	assert.equal(core.shapeOf("the exact phrase we want"), "prose or phrase");
	// A day of prose must not eat the refusals reserved for the call the tool really answers.
	const named = core.decide("grep -rn resolveCachePath .", { counts });
	assert.equal(named.action, "block", "the row's ceiling is whole: prose spent none of it");
	// The observation stance is the exception, and stays honest: it says a sentence about every call at a row,
	// phrase included, because a reading that hides prose from its own notes under-reads its subject.
	const spoken = core.decide(`grep -rn "the exact phrase we want" .`, { counts: fresh(), mode: "note" });
	assert.equal(spoken.action, "note");
	assert.equal(spoken.command, undefined, spoken.command);
});

test("the one question of a search, and what it is looking for, are read in one place", () => {
	// The advice and the substitution ask the same question, so the answer is asked once: two places that decide
	// what counts as a name would be free to disagree, and the disagreement would arrive as a refusal.
	const named = core.searchQuestion("cd tools/measure && grep -rn resolveCachePath .");
	assert.deepEqual(
		{ shape: named.shape, needle: named.needle, front: named.front },
		{ shape: "one identifier", needle: "resolveCachePath", front: ["cd tools/measure"] },
		JSON.stringify(named),
	);
	assert.equal(core.searchQuestion("grep -rn \"одним предложением по-русски\" .").shape, "prose or phrase");
	assert.equal(core.searchQuestion("wc -l tasks.md"), null, "a command that does not search asks no search question");
	const guard = core.decide(`grep -rn "одним предложением по-русски" .`, { counts: fresh() });
	assert.equal(guard.action, "run", "and the guard's pass and the substitution read the same classifier");
});

test("a command that edits the tree is not a read, whatever its first word looks like", () => {
	// `sed -n` reads and `sed -i` edits; the routing table's rows are about reading, and applying one to an edit
	// is a wrong answer delivered with confidence.
	for (const command of ["sed -i 's/old/new/' main.go", "find . -name '*.orig' -delete", "find . -exec rm {} \\;", "echo x | tee main.go"]) {
		const counts = fresh();
		const d = core.decide(command, { counts });
		assert.equal(d.action, "run", `the guard has nothing to say about: ${command}`);
		assert.equal(core.writesToDisk(command), true, command);
	}
	assert.equal(core.writesToDisk("sed -n '1,20p' main.go"), false, "reading with sed is still reading");
	assert.equal(core.writesToDisk("rg -i pattern ."), false, "rg's -i is ignore-case, not in-place");
});

test("a whole file read is refused, and a pipeline that reads in order to count is not", () => {
	assert.equal(core.decide("cat internal/pi/manager.go", { counts: fresh() }).action, "block");
	assert.equal(core.decide("sed -n '10,20p' main.go", { counts: fresh() }).action, "block");
	const counted = core.decide("rg resolveCachePath . | wc -l", { counts: fresh() });
	assert.equal(counted.action, "note", "two questions in one call, and the count is the shell's row");
	// The same call after the row's refusals are spent (the search row's own ceiling is two): escalate cannot refuse
	// a pipeline (its first answer is not its purpose) and cannot substitute it (the shell's half of the table), and
	// a sentence it has already said twice is noise the caller pays for in bytes. Measured live on this machine the
	// evening the guard was installed: the note came back on every call of this shape for the rest of the session,
	// which is what this line holds.
	const spent = fresh();
	for (let i = 0; i < 6; i++) core.decide("rg resolveCachePath . | wc -l", { counts: spent });
	const again = core.decide("rg resolveCachePath . | wc -l", { counts: spent });
	assert.equal(again.action, "run", "the row was spoken about twice; after that the pipeline is the shell's");
	assert.equal(core.solo("rg x | wc -l").solo, false);
	assert.match(core.solo("echo hi > out.txt").why, /moves bytes/);
	assert.match(core.solo("echo $(date)").why, /moves bytes|builds a string/);
});

// The commonest shape a caller writes when it wants to be somewhere else while it asks: a `cd` and then the
// question. Counting segments counted that as two questions, so the guard - which refuses one-question calls and
// annotates the rest - never refused any of them. Measured live on this machine on 2026-11-12: in the window after
// the guard was reloaded, 15 bash calls went through and exactly two were refused, and the searches that walked
// past the wall were the ones with `cd` in front of them (`cd /media/.../pibot && rg -n "watching the shell" tools`,
// for a plain example from the same hour). Glue is not a question.
test("a question written behind a cd is still one question, and the cd is kept where the answer needs it", () => {
	const counts = fresh();
	const cdSearch = "cd /media/brom/storage/Projects/personal/pibot && rg -n resolveCachePath .";
	const refused = core.decide(cdSearch, { counts });
	assert.equal(refused.action, "block", "the guarded shape is the one the caller actually writes: " + JSON.stringify(refused));
	assert.equal(refused.bucket, "search-symbol-or-literal");

	// The substitution that comes after the refusals are spent has to keep the caller's directory in front of both
	// halves. An index search of whatever directory the process happens to stand in, answering a question asked
	// about another one, is a wrong answer with a confident shape - and `a || cd x && rg` groups as `(a || cd x) && rg`,
	// which runs the fallback search in a directory its author never chose.
	for (let i = 1; i < 6; i++) core.decide(`cd /repo && rg -n name${i} .`, { counts });
	const moved = core.decide("cd /repo && rg -n resolveCachePath .", { counts });
	assert.equal(moved.action, "substitute", moved.text);
	assert.match(moved.command, /^cd \/repo && \( ripwire '\.' --grep='resolveCachePath' \|\| /, moved.command);
	assert.match(moved.command, /\|\| rg -n resolveCachePath \. \)$/, `the caller's own search, whole and grouped, is the fallback: ${moved.command}`);

	// The same holds for the read row, and for the cases that are genuinely more than one question.
	assert.equal(core.decide("cd /repo && cat internal/pi/manager.go", { counts: fresh() }).action, "block");
	assert.equal(core.solo("cd /repo && rg x | wc -l").solo, false, "a count beside a search is two questions whoever wrote it");
	assert.equal(core.decide("cd .. && cd ..", { counts: fresh() }).action, "run", "nothing but glue is the shell's own");
	assert.match(core.solo("cd /repo && cd elsewhere").why, /shell glue/, "walking the tree is not a question a tool answers");
});

// Two shapes the split used to get wrong, both read off this machine's own transcripts on 2026-11-12 morning.
// A pipe inside quotes is not a pipe: `rg -n "a|b" .` was cut in half, and the half beginning `b" .` has a head no
// row recognises, so the whole call fell out of the table - invisible to the count and to the refusal alike. A
// here-document's body is not a sequence of commands: forty lines of Python became forty segments headed by
// `import`, `const`, `assert`, and a window of 15 bash calls reported 105 segments no row of the table covers.
test("a pipe inside quotes belongs to the search, and the body of a here-document belongs to no question at all", () => {
	const alternation = `rg -n "a|b" .`;
	assert.deepEqual(core.segments(alternation), [alternation], "one segment, because the pipe is inside the quotes");
	assert.equal(core.questionOf(alternation), "search-symbol-or-literal");
	assert.equal(core.solo(alternation).solo, true, "and it is the one question of the call, so the guard may speak about it");
	const counts = fresh();
	assert.equal(core.decide(alternation, { counts }).action, "block", "this shape was walking past the wall entirely before the split was fixed");

	// A pipe written outside the quotes is still a second question, and the call is a pipeline.
	assert.equal(core.segments(`grep -E "x|y" f.go | head`).length, 2, "the real operator still separates the two");
	assert.equal(core.solo(`grep -E "x|y" f.go | head`).solo, false);

	const here = "python3 - <<PY\nimport os\nconst x = 1\nassert x\nprint(os.getcwd())\nPY";
	assert.deepEqual(core.segments(here), ["python3 -"], "the program is asked one thing; its body is data");
	assert.equal(core.questionOf(here), "build-or-test", "which is the row the shell keeps for running a program");
	assert.equal(core.solo(here).solo, false, "it moves bytes, so the guard does not refuse it either");

	// Quoting is honoured both ways, and a semicolon inside a quoted string is not a command separator.
	assert.equal(core.segments(`echo "a; b" && cat f.go`).length, 2);
	assert.equal(core.questionOf(`echo "a; b" && cat f.go`), "read-a-file", "glue is not a question, so the read is");
});

test("a pass past the table's tool is declared in the command itself, and then the call is the caller's", () => {
	// The Master's word on 2026-11-12, and the reason the guard does not end at a wall: bash stays, but a session
	// that ignores a tool says so at the moment it ignores it - in the one field a shell call has, the command text,
	// because a field invented here would be a second place where the same fact is written and could disagree.
	const inline = `rg -n "x|y" . # pibot-ignore: ripwire - the index is cold on this checkout`;
	const counts = fresh();
	const d = core.decide(inline, { mode: "escalate", counts });
	assert.equal(d.action, "record", "a declared pass is never refused - that would be a wall with extra words");
	assert.deepEqual(d.ignored, { named: "ripwire", why: "the index is cold on this checkout", rowTool: d.tool });
	assert.equal(core.segments(inline).length, 1, "the comment is not a second question");
	assert.equal(counts.get("search-symbol-or-literal"), 1, "the row still counts the call, so the analysis sees the pass");

	// The shape a caller writes when it thinks in lines rather than in comments: the sentence over the command.
	const above = "# pibot-ignore: read - read cannot show me a minified line\ncat app.min.js";
	assert.deepEqual(core.segments(above), ["cat app.min.js"], "a comment line is not a question in any shell");
	assert.equal(core.questionOf(above), "read-a-file", "the call is still the row it is, explained or not");
	assert.equal(core.solo(above).solo, true, "one question, so the guard could have spoken about it");
	const second = core.decide(above, { mode: "escalate", counts: fresh() });
	assert.equal(second.action, "record");
	assert.deepEqual({ named: second.ignored.named, why: second.ignored.why }, {
		named: "read",
		why: "read cannot show me a minified line",
	});

	// A declaration with no reason is still a pass, and reads as what it is: a tax paid without an answer.
	const bare = core.decide("# pibot-ignore: ripwire\nrg -n name .", { mode: "escalate", counts: fresh() });
	assert.equal(bare.action, "record");
	assert.equal(bare.ignored.named, "ripwire");
	assert.equal(bare.ignored.why, "", "and the empty reason is carried to the log rather than filled in here");

	// What the caller is told when it has not declared: the line to write, written out for it.
	const refused = core.decide(`rg -n "x|y" .`, { mode: "escalate", counts: fresh() });
	assert.equal(refused.action, "block");
	assert.match(refused.text, /# pibot-ignore: \S+ - /, "the refusal hands over the exact line, not an idea of one");

	// And a comment that declares nothing is still not a question.
	assert.deepEqual(core.segments("# just a heading\ncat a.go"), ["cat a.go"]);
});

test("off is off, and a mode the file does not name runs the call and says so", () => {
	assert.equal(core.decide("cat x.go", { mode: "off", counts: fresh() }).action, "run");
	const quiet = core.decide("cat x.go", { mode: "nonsense", counts: fresh() });
	assert.equal(quiet.action, "run");
	assert.equal(quiet.badMode, "nonsense", "a mode that does not exist is reported, not obeyed");
});

test("the census and the guard read one classifier, so a number and a refusal cannot disagree", async () => {
	const census = await import("../measure/bash-census.mjs");
	assert.equal(census.BUCKET, core.BUCKET, "the map the census counts by is the map the guard refuses by - one object, not two equal ones");
	assert.equal(census.bucketOf, core.bucketOf);
	for (const command of ["grep -rn Thing .", "cat x.go", "ls", "ripwire --help", "git log"]) {
		assert.equal(core.questionOf(command), census.questionOf(command), command);
	}
});

test("a call that redirects writes, whatever it reads first - and the guard does not advise reading it", () => {
	// Found by the guard's own sentence on 2026-11-12: `cat >> notes.md <<EOF` carried a note telling the caller to
	// use `read`. The purpose of the call was to add bytes to a file, and no reading tool answers that.
	assert.equal(core.writesToDisk("cat >> notes.md"), true);
	assert.equal(core.writesToDisk("node suite.mjs 2>err.log"), true, "a descriptor sent to a file is still a file being written");
	assert.equal(core.writesToDisk("node suite.mjs 2>&1"), false, "duplicating a descriptor writes no new file");
	assert.equal(core.writesToDisk("node suite.mjs > /dev/null"), false, "output sent to disappear is not a write worth staying quiet about");
	assert.equal(core.writesToDisk("python3 - <<'PY'\nprint(1)\nPY"), false, "a heredoc feeds a call, it does not write to a path");
	assert.equal(core.writesToDisk("grep -rn name . | head -3"), false, "a pipe moves bytes between processes, not onto disk");
	const appended = core.decide("cat >> openspec/changes/x/tasks.md <<'EOF'\nsome prose\nEOF", { counts: fresh() });
	assert.equal(appended.action, "run", JSON.stringify(appended));
	assert.equal(appended.bucket, "the-shell-edits-it");
	assert.equal(appended.text, "", "and it costs the caller no sentence about a tool that could not help");
});

// The repeat, not the refusal: row 6.5 of the-tool-surface-pays-for-itself, 2026-11-13. The guard stopped
// refusing (see the note under CEILINGS in the core), and what speaks instead is the count of identical calls -
// counted here on a mock replay, because the number the reader asked for is a shape of behaviour, not a live
// window: three, five and eight identical calls named, the ninth silent, and the count cleared by a different
// question rather than by an argument that changed nothing.
test("the same call sent again is counted in a row, and a different question starts the count over", () => {
	const loop = { command: "", count: 0, excerpt: "" };
	const sent = (cmd) => core.repeatOf(loop, cmd);
	assert.equal(sent("cat src/app.js"), 1, "the first of its own");
	assert.equal(sent("cat   src/app.js"), 2, "whitespace between the words is not a new question");
	assert.equal(sent("cat src/app.js"), 3, "the third time is what the third number is for");
	assert.equal(sent("cat src/other.js"), 1, "another file is another question, and the count follows it");
	assert.equal(sent("cat src/app.js"), 1, "and coming back to the first file is the first time again");
	assert.equal(sent("cat src/app.js # a comment"), 1, "a word added is another thing sent: the count follows the words, not the intent behind them");
	const heredoc = { command: "", count: 0, excerpt: "" };
	assert.equal(core.repeatOf(heredoc, "cat > f <<'EOF'\nfirst body\nEOF"), 1);
	assert.equal(core.repeatOf(heredoc, "cat > f <<'EOF'\nsecond body\nEOF"), 2, "a here-document body is data: the command behind it is the same question");
});

test("the repeat is named at 3, 5 and 8, and the ninth is silent", () => {
	const held = { row: "read-a-file", tool: "read", excerpt: "12:the routing table of this machine" };
	const said = [1, 2, 4, 6, 7, 9, 12].map((n) => core.loopLine(n, held));
	assert.deepEqual(said, [null, null, null, null, null, null, null], `counts that say nothing say nothing at all: ${JSON.stringify(said)}`);
	const named = [3, 5, 8].map((n) => core.loopLine(n, held));
	assert.ok(named.every((line) => line !== null && line.length > 0), "the three counts that are named are named");
	assert.match(named[0], /third identical call in a row \(3\)/, "the word and the number, so a reader cannot miscount");
	assert.match(named[1], /fifth identical call in a row \(5\)/);
	assert.match(named[2], /eighth identical call in a row \(8\)/);
	assert.ok(named.every((line) => line.includes('"12:the routing table of this machine"')), "the earlier answer's own words are quoted, not summarised");
	assert.ok(named.every((line) => line.includes('the table\'s row "read-a-file"') && line.includes("answers read")), "the row that owns the question is named with its tool");
	assert.ok(named.every((line) => /nothing is being stopped/i.test(line)), "advisory in its own words: it cannot reach the call, which has already run");
});

test("a repeat of a call the table gives to the shell is named without naming a tool", () => {
	const line = core.loopLine(3, { row: "", tool: "", excerpt: "3" });
	assert.match(line, /third identical call in a row \(3\)/, "the count is the point; the tool is only half of it");
	assert.doesNotMatch(line, /the table's row/, "and a row of the shell's own is not dressed up as someone else's");
	const bare = core.loopLine(3, {});
	assert.match(bare, /third identical call in a row \(3\)/, "an excerptless repeat is still named - the absence of an earlier answer is not an excuse for silence");
	assert.doesNotMatch(bare, /the table's row/, "and no row is invented where none was given");
});
