// The measurement this change is closed by lives here: a fake journalctl/systemctl answers from canned records,
// so the numbers the tool prints can be re-read by the next review with `node --test tools/agent-extensions/`.
//
// The fixtures are the shapes this machine's journal actually produced on 2026-11-16: a payload line that quotes
// the phrase another line carries as its signal, a 4 KB MESSAGE line, a burst of look-alike lines, and a unit
// whose ExecStart runs a plain binary with no ExecStartPre.

import test from "node:test";
import assert from "node:assert";
import { journalAnswer, buildJournalArgv } from "./journal-core.js";

function runner(handlers) {
	const calls = [];
	return {
		calls,
		runCli: async (argv) => {
			calls.push(argv);
			for (const h of handlers) {
				if (h.match(argv)) return { code: h.code ?? 0, stdout: h.stdout(argv), stderr: typeof h.stderr === "function" ? h.stderr(argv) : (h.stderr ?? ""), killed: false };
			}
			return { code: 0, stdout: "", stderr: "", killed: false };
		},
	};
}

const jrun = (msg, t) => JSON.stringify({ __REALTIME_TIMESTAMP: String(t * 1e6), MESSAGE: msg, _PID: "123" });

const systemctlShow = (over) => {
	const base = {
		Id: "pibot.service", LoadState: "loaded", ActiveState: "active", SubState: "running", MainPID: "1234",
		NRestarts: "3", ActiveEnterTimestamp: "Mon 2026-11-16 12:19:58 MSK",
		ExecMainStartTimestamp: "Mon 2026-11-16 12:19:58 MSK",
		ExecStart: "/home/brom/.local/bin/pibot", ExecStartPre: "", FragmentPath: "/x/pibot.service",
	};
	return Object.entries(Object.assign(base, over)).map(([k, v]) => `${k}=${v}`).join("\n") + "\n";
};

const procFix = (btime, starttime) => ({
	"/proc/stat": `btime ${btime}\n`,
	// field 22 of /proc/<pid>/stat is the start time in clock ticks since boot; fields 9..21 are filler here.
	"/proc/1234/stat": `1234 (pibot) S 1 1234 1234 0 -1 ${"0 ".repeat(13)}${starttime} 0 0 0 0 0 0 0 20 0 1\n`,
});

test("state says the restart rebuilds nothing and the disk artifact is newer than the running process", async () => {
	const r = runner([{ match: (a) => a[0] === "systemctl", stdout: () => systemctlShow() }]);
	const answer = await journalAnswer("state", { unit: "pibot.service" }, {
		runCli: r.runCli,
		stat: async () => ({ mtimeMs: Date.parse("2026-11-16T12:00:00Z"), size: 10004460 }),
		readFile: async (p) => procFix(1700000000, 100)[p],
	});
	assert(answer.includes("rebuild at start: no"), answer);
	assert(answer.includes("/home/brom/.local/bin/pibot"), answer);
	assert(answer.includes("the artifact on disk is newer than the running process"), answer);
	assert(answer.includes("written 2026-11-16T12:00:00"), answer);
});

// Measured live 2026-11-16 and wrong in the first version of this code: the artifact stamp is milliseconds and
// the process stamp is seconds, so the comparison said "newer than the running process" for every unit that has
// ever started. The verdict line is the one a deploy is judged by, so the direction is asserted both ways.
test("an artifact written before the process started is reported as what is running", async () => {
	const r = runner([{ match: (a) => a[0] === "systemctl", stdout: () => systemctlShow() }]);
	const answer = await journalAnswer("state", { unit: "pibot.service" }, {
		runCli: r.runCli,
		stat: async () => ({ mtimeMs: Date.parse("2026-11-16T09:17:44Z"), size: 10004460 }),
		readFile: async (p) => procFix(1794821000, 0)[p],
	});
	assert(!answer.includes("the artifact on disk is newer than the running process"), answer);
	assert(answer.includes("the running process is not older than the artifact on disk"), answer);
});

test("state on an unknown unit names the scope and the near matches", async () => {
	const r = runner([
		{ match: (a) => a.includes("show"), code: 5, stdout: () => "", stderr: () => "Unit pibot.srvice not loaded." },
		{ match: (a) => a.includes("list-units"), stdout: () => "pibot.service loaded active running pi Telegram bot bridge\nother.service loaded active running other\n" },
	]);
	const answer = await journalAnswer("state", { unit: "pibot.srvice" }, { runCli: r.runCli, stat: async () => null, readFile: async () => "" });
	assert(answer.includes("not loaded"), answer);
	assert(answer.includes("scope: user"), answer);
	assert(answer.includes("pibot.service"), answer);
	assert(!answer.includes("rebuild at start"), answer);
});

test("units reports the failed unit and states read versus shown", async () => {
	const lines = [];
	for (let i = 0; i < 60; i++) lines.push(`svc${i}.service loaded active running service ${i}`);
	lines.push("broken.service loaded failed failed the thing that broke");
	const r = runner([{ match: (a) => a[0] === "systemctl", stdout: () => lines.join("\n") + "\n" }]);
	const answer = await journalAnswer("units", { unit: "svc", cap: 5 }, { runCli: r.runCli });
	assert(answer.includes("broken.service"), answer);
	assert(answer.includes("read 61"), answer);
	assert(answer.includes("showing 5 of 61"), answer);
});

test("count answers an exact N over the window and says at least when the ceiling was reached", async () => {
	const many = Array.from({ length: 7 }, (_, i) => jrun(`bot: draft replayed chat=1 draft_id=${i}`, 100 + i));
	const r = runner([{ match: (a) => a[0] === "journalctl", stdout: () => many.join("\n") + "\n" }]);
	const answer = await journalAnswer("count", { unit: "pibot.service", pattern: "draft replayed", since: "1h" }, { runCli: r.runCli });
	assert(answer.includes("7"), answer);
	assert(!answer.includes("at least"), answer);

	const big = Array.from({ length: 40 }, (_, i) => jrun(`bot: draft replayed chat=1 draft_id=${i}`, 200 + i));
	const r2 = runner([{ match: (a) => a[0] === "journalctl", stdout: () => big.join("\n") + "\n" }]);
	const answer2 = await journalAnswer("count", { unit: "pibot.service", pattern: "draft replayed", since: "1h", ceiling: 40 }, { runCli: r2.runCli });
	assert(answer2.includes("at least 40"), answer2);
});

test("find prints showing K of N and never more than the cap", async () => {
	const many = Array.from({ length: 11 }, (_, i) => jrun(`bot: draft replayed chat=1 draft_id=${i}`, 300 + i));
	const r = runner([{ match: (a) => a[0] === "journalctl", stdout: () => many.join("\n") + "\n" }]);
	const answer = await journalAnswer("find", { unit: "pibot.service", pattern: "draft replayed", since: "1h", cap: 4 }, { runCli: r.runCli });
	assert(answer.includes("showing 4 of 11"), answer);
	assert((answer.match(/draft_id=/g) || []).length === 4, answer);
	assert(answer.includes("window"), answer);
});

test("a long line arrives cut with its length named", async () => {
	const msg = "bot: emit run_end chat=1 text=\"" + "x".repeat(4000) + "\" stop=stop";
	const r = runner([{ match: (a) => a[0] === "journalctl", stdout: () => jrun(msg, 400) + "\n" }]);
	const answer = await journalAnswer("find", { unit: "pibot.service", pattern: "run_end", since: "1h", maxChars: 60 }, { runCli: r.runCli });
	assert(answer.includes("…"), answer);
	assert(answer.includes(String(msg.length)), answer);
	assert(answer.length < 800, "the answer itself must stay bounded: " + answer.length);
});

test("fifty look-alike lines fold into one group counted fifty", async () => {
	const burst = Array.from({ length: 50 }, (_, i) => jrun(`bot: telegram call ok: method=getUpdates status=200 answer=${20 + i} bytes`, 500 + i));
	const r = runner([{ match: (a) => a[0] === "journalctl", stdout: () => burst.join("\n") + "\n" }]);
	const answer = await journalAnswer("fold", { unit: "pibot.service", since: "1h" }, { runCli: r.runCli });
	assert(answer.includes("count 50"), answer);
	assert(answer.includes("500") && answer.includes("549"), answer);
	assert((answer.match(/getUpdates/g) || []).length <= 2, "the burst must not arrive fifty times: " + answer);
	assert(answer.includes("alike means"), answer);
});

// Row 1.1 of agent-tool-surface-rework. Measured 2026-11-17 14:27-14:28: one question about draft-refusal lines
// cost five calls (count, then find, then find again, then around, then count with anchor:true), and only the fifth
// answered it: "3 matched, 3 dropped as quoted payload". The default reading was the reason - it counted the
// session's own quoted words as signal, so the caller had to reach for the guard to learn what the number meant.
const payloadLine = (t) => jrun('bot: emit run_end chat=1 text="the phrase nothing to keep is quoted inside this answer ' + "y".repeat(1200) + '" stop=stop', t);

test("one count call names the matches and the payload lines it dropped, without a second call", async () => {
	// Three lines carrying the phrase as their own signal and three carrying it only inside the payload they
	// quote: the one question that took five calls is answered here once, with both numbers beside the window and
	// the program that was run.
	const signal = [1, 2, 3].map((i) => jrun(`bot: draft closed instead of replayed chat=${i} nothing to keep`, 800 + i));
	const quoted = [1, 2, 3].map((i) => payloadLine(810 + i));
	const r = runner([{ match: (a) => a[0] === "journalctl", stdout: () => signal.concat(quoted).join("\n") + "\n" }]);
	const answer = await journalAnswer("count", { unit: "pibot.service", pattern: "nothing to keep", since: "1h" }, { runCli: r.runCli });
	assert(answer.includes("6 line(s) matched"), answer);
	assert(answer.includes("dropped 3"), "the default reading did not name what it dropped: " + answer);
	assert(answer.includes("inside quoted payload"), answer);
	assert(answer.includes("3 line(s) carry"), "the answer did not state how many carry the pattern as their own signal: " + answer);
	assert(answer.includes("window"), answer);
	assert(answer.includes("read through: journalctl"), answer);
});

test("the anchored reading is the default, and the raw reading is reachable under a name the caller gives", async () => {
	// The 12:22 shape exactly: no genuine signal line in the window, and one payload line whose quoted answer
	// happens to carry the phrase. A default read that called that a signal is what cost the five calls; the raw
	// reading is still owed to whoever asks for it, and it must say that it was asked for.
	const signal = jrun("bot: draft closed instead of replayed chat=1 nothing to keep", 600);
	const r = runner([{ match: (a) => a[0] === "journalctl", stdout: () => signal + "\n" + payloadLine(601) + "\n" }]);
	const byDefault = await journalAnswer("find", { unit: "pibot.service", pattern: "nothing to keep", since: "1h" }, { runCli: r.runCli });
	assert(byDefault.includes("1 kept line(s)"), "the default read did not keep exactly the signal line: " + byDefault);
	assert(byDefault.includes("dropped 1"), byDefault);
	assert(!byDefault.includes("emit run_end"), "the default read showed a line whose only match lay in payload: " + byDefault);
	const raw = await journalAnswer("find", { unit: "pibot.service", pattern: "nothing to keep", since: "1h", unanchored: true }, { runCli: r.runCli });
	assert(raw.includes("2 kept line(s)"), "the raw reading did not count the payload match as a match: " + raw);
	assert(raw.includes("emit run_end"), raw);
	assert(/unanchored/i.test(raw), "the raw reading did not say it was the unanchored one, asked for by name: " + raw);
});

test("find answers the lines around a match when asked with around, and the old action name is refused with the shape taught", async () => {
	const r = runner([
		{ match: (a) => a.includes("--grep"), stdout: () => jrun("bot: draft closed instead of replayed chat=1 nothing to keep", 700) + "\n" },
		{ match: (a) => a[0] === "journalctl", stdout: () => [jrun("bot: emit run_block chat=1 kind=thinking", 699), jrun("bot: draft closed instead of replayed chat=1 nothing to keep", 700), jrun("bot: emit run_block chat=1 kind=answer", 701)].join("\n") + "\n" },
	]);
	const answer = await journalAnswer("find", { unit: "pibot.service", pattern: "nothing to keep", since: "1d", around: 2 }, { runCli: r.runCli });
	assert(answer.includes("kind=thinking"), answer);
	assert(answer.includes("kind=answer"), answer);
	assert(answer.includes("window"), answer);
	assert(/find with around/.test(answer), "the answer did not name the shape it answered: " + answer);
	assert(r.calls.length >= 2, "the neighbourhood reading must read the window around the match");
	const asked = await journalAnswer("around", { unit: "pibot.service", pattern: "nothing to keep", since: "1d" }, { runCli: r.runCli });
	assert(/around is not an action/i.test(asked), "the withdrawn action was answered without teaching the new shape: " + asked);
	assert(/find[^"]*around=/.test(asked), "the refusal did not name the shape to ask instead: " + asked);
});

test("the neighbourhood shown is the lines either side of the match, not the tail of the window read", async () => {
	// Measured on this machine 2026-11-17 by the live reading: a window of 54 lines around a match answered with
	// its last 7 lines, and the match's own line was not among them. The scenario the specification asks for names
	// the lines either side of the match, so the slice is taken around the match, not around the end of the read.
	const t0 = 1000, step = 10, at = 10;
	const near = Array.from({ length: 20 }, (_, i) => jrun(i === at ? "bot: draft closed instead of replayed chat=1 nothing to keep" : `bot: telegram call ok: method=sendChatAction n=${i}`, t0 + step * i));
	const r = runner([
		{ match: (a) => a.includes("--grep"), stdout: () => jrun("bot: draft closed instead of replayed chat=1 nothing to keep", t0 + step * at) + "\n" },
		{ match: (a) => a[0] === "journalctl", stdout: () => near.join("\n") + "\n" },
	]);
	const answer = await journalAnswer("find", { unit: "pibot.service", pattern: "nothing to keep", since: "1d", around: 2 }, { runCli: r.runCli });
	assert(answer.includes(">>"), "the match's own line was not marked in the answer: " + answer);
	assert(answer.includes("n=8") && answer.includes("n=12"), "the lines either side of the match were not shown: " + answer);
	assert(!answer.includes("n=19") && !/n=0\b/.test(answer), "the answer showed the ends of the window instead of the neighbourhood: " + answer);
	assert(answer.includes("5 shown"), "the answer did not name how many lines it showed: " + answer);
});

test("the lines around a match are not read around a payload match", async () => {
	// The centre of a neighbourhood reading must be the line's own signal: reading around a quoted payload gives
	// a sequence that never happened, which is the 12:22 false positive wearing a wider window.
	const r = runner([{ match: (a) => a[0] === "journalctl", stdout: () => payloadLine(700) + "\n" }]);
	const answer = await journalAnswer("find", { unit: "pibot.service", pattern: "nothing to keep", since: "1d", around: 2 }, { runCli: r.runCli });
	assert(/no line carrying the pattern as its own signal/i.test(answer), answer);
	assert(/1 .*dropped|dropped 1/.test(answer), "the answer did not name the match it dropped as payload: " + answer);
});



test("no journal on the machine answers a refusal and no sections", async () => {
	const r = runner([{ match: (a) => a[0] === "journalctl", code: 1, stdout: () => "", stderr: () => "No journal files were found." }]);
	const answer = await journalAnswer("find", { unit: "pibot.service", pattern: "anything", since: "1h" }, { runCli: r.runCli });
	assert(answer.includes("no journal"), answer);
	assert(!answer.includes("showing"), answer);
	const missing = await journalAnswer("find", { unit: "pibot.service", pattern: "anything", since: "1h" }, {
		runCli: async () => { const e = new Error("spawn journalctl ENOENT"); e.code = "ENOENT"; throw e; },
	});
	assert(missing.includes("no journal"), missing);
});

// Two things only the machine itself told us, measured 2026-11-16 at 13:48 while answering row 1.6 against the
// live unit: the property read came back as bare values because the command asked for --value while the parser
// reads Name=value lines, so the live active unit was answered as "not loaded"; and this journalctl refuses
// --since 1h with "Failed to parse timestamp: 1h", which is what the tool's own default window says.

test("the property read asks for names with its values, not for values alone", async () => {
	// A Name=value fixture is what the real systemctl prints when the read does not ask for --value; the parser
	// in the core reads the names, so an argv carrying --value makes every live unit look "not loaded".
	const withNames = runner([{ match: (a) => a[0] === "systemctl" && a.includes("show"), stdout: () => "Id=pibot.service\nLoadState=loaded\nActiveState=active\nSubState=running\nMainPID=4242\nNRestarts=2\nExecStart={ path=/usr/local/bin/pibot ; argv[]=/usr/local/bin/pibot }\nExecStartPre=\nExecStartPost=\n" }]);
	const answer = await journalAnswer("state", { unit: "pibot.service" }, { runCli: withNames.runCli, stat: async () => ({ mtimeMs: 1e12, size: 10 }), procStatus: async () => null });
	const shown = withNames.calls.find((a) => a[0] === "systemctl" && a.includes("show"));
	assert(shown, "no systemctl show read was issued: " + JSON.stringify(withNames.calls.map((c) => c.argv)));
	assert(!shown.includes("--value"), "the property read asks for --value while the parser reads Name=value lines: " + JSON.stringify(shown));
	assert(answer.includes("pibot.service scope: user loaded active running"), answer);
	assert(!answer.includes("is not loaded"), answer);
});

// The third thing only the live unit told us (2026-11-16): systemctl prints ExecStart as a structured value,
// "{ path=/abs/argv ; argv[]=/abs/argv ; ignore_errors=no ; start_time=[...] ; stop_time=[n/a] }", and a token
// scan of that string finds no bare absolute path - the answer said the unit "names no absolute path" while the
// unit runs /home/brom/.local/bin/pibot.
test("the artifact path is read out of the structured ExecStart value the unit prints", async () => {
	const structured = runner([{ match: (a) => a[0] === "systemctl" && a.includes("show"), stdout: () => "Id=pibot.service\nLoadState=loaded\nActiveState=active\nSubState=running\nMainPID=4242\nNRestarts=0\nExecStart={ path=/media/brom/storage/Projects/personal/pibot/bin/pibot ; argv[]=/media/brom/storage/Projects/personal/pibot/bin/pibot --foreground ; ignore_errors=no ; start_time=[Mon 2026-11-16 12:19:58 MSK] ; stop_time=[n/a] }\nExecStartPre=\nExecStartPost=\n" }]);
	const answer = await journalAnswer("state", { unit: "pibot.service" }, { runCli: structured.runCli, stat: async (p) => (p === "/media/brom/storage/Projects/personal/pibot/bin/pibot" ? { mtimeMs: 1e12, size: 15125764 } : null), procStatus: async () => null });
	assert(answer.includes("artifact /media/brom/storage/Projects/personal/pibot/bin/pibot size=15125764"), answer);
	assert(!answer.includes("names no absolute path"), answer);
});

test("a window word is sent in a form this journalctl parses", async () => {
	// The seam is the command the tool would actually run: this machine's journalctl answers `--since 1h` with
	// "Failed to parse timestamp: 1h", and a refused read is a refused answer.
	const asked = async (since) => {
		const r = runner([{ match: (a) => a[0] === "journalctl", stdout: () => "" }]);
		await journalAnswer("tail", { unit: "x.service", since }, { runCli: r.runCli });
		const argv = r.calls.find((a) => a[0] === "journalctl");
		const i = argv.indexOf("--since");
		return i < 0 ? "" : argv[i + 1];
	};
	assert((await asked("1h")) === "1 hour ago", "1h became: " + (await asked("1h")));
	assert((await asked("6h")) === "6 hours ago", "6h became: " + (await asked("6h")));
	assert((await asked("30min")) === "30 minutes ago", "30min became: " + (await asked("30min")));
	assert((await asked("2d")) === "2 days ago", "2d became: " + (await asked("2d")));
	const abs = await asked("2026-11-16 12:00:00");
	assert(abs === "2026-11-16 12:00:00", "an absolute window was rewritten: " + abs);
	const epoch = await asked("@1700000000");
	assert(epoch === "@1700000000", "an epoch window was rewritten: " + epoch);
	const word = await asked("yesterday");
	assert(word === "yesterday", "a word this journalctl already parses was rewritten: " + word);
	// The same reading at the exported shape seam: the normalized word and the ceiling the answer counts against
	// both have to reach the command, or the count the answer gives is not the count of anything.
	const argv = buildJournalArgv({ scope: "user", unit: "x.service", since: "1 hour ago", until: "", ceiling: 137, cap: 40, maxChars: 240, pattern: "sig", fixedString: false, anchor: false, exclude: "" }, true);
	assert(argv[argv.indexOf("--since") + 1] === "1 hour ago", "the window word does not reach the command: " + argv.join(" "));
	assert(argv[argv.indexOf("-n") + 1] === "137", "the ceiling does not reach the command: " + argv.join(" "));
	assert(argv[argv.indexOf("--grep") + 1] === "sig", "the pattern does not reach the command: " + argv.join(" "));
});

// Measured live on this machine at 14:20 on 2026-11-16, with the installed copy: asked for a pattern that matches
// nothing since 2 hours ago, journalctl exits 1 with an empty stdout and an empty stderr, and both count and find
// answered "journalctl refused the reading (exit 1): no reason given - no partial answer is offered for this
// scope." That is the answer the specification asks for only when the journal cannot be read at all. An empty
// window is the most ordinary answer there is, and it was indistinguishable from "I could not look".
test("a window where nothing matched answers a measured zero, not a refusal", async () => {
	const empty = runner([{ match: (a) => a[0] === "journalctl", code: 1, stdout: () => "", stderr: () => "" }]);
	for (const action of ["count", "find"]) {
		const answer = await journalAnswer(action, { unit: "pibot.service", pattern: "nothing-of-this-shape-at-all", since: "2h" }, { runCli: empty.runCli });
		assert(answer.includes("0 line(s) matched"), action + " did not answer a measured zero: " + answer);
		assert(answer.includes("window"), action + " did not name the window it read: " + answer);
		assert(!/refus/i.test(answer), action + " reported the empty window as a refusal: " + answer);
	}
	// The genuine refusal keeps its single sentence and its cause.
	const nojournal = runner([{ match: (a) => a[0] === "journalctl", code: 1, stdout: () => "", stderr: () => "No journal files were found." }]);
	const refusal = await journalAnswer("count", { unit: "pibot.service", pattern: "anything", since: "1h" }, { runCli: nojournal.runCli });
	assert(refusal.includes("no journal"), refusal);
	assert(!refusal.includes("0 line(s) matched"), refusal);
	// And a read the machine answered with a cause in stderr stays a refusal too.
	const broken = runner([{ match: (a) => a[0] === "journalctl", code: 1, stdout: () => "", stderr: () => "Failed to parse timestamp: nonsense" }]);
	const refused = await journalAnswer("count", { unit: "pibot.service", pattern: "anything", since: "nonsense" }, { runCli: broken.runCli });
	assert(/refus|refused/i.test(refused), refused);
	assert(!refused.includes("0 line(s) matched"), refused);
});

// Rows 2.1 and 3.1 of openspec/changes/the-journal-tool-runs-journalctl-and-systemctl. The first test asks that a
// number in the answer can be traced to the machine command that produced it; the second asks the artifact ExecStart
// names whether its own bytes carry a marker - the reading that cost a hand-built strings call on 2026-11-16.

test("the answer names the program the reading ran, in the form it was run", async () => {
	const many = Array.from({ length: 3 }, (_, i) => jrun(`bot: draft replayed chat=1 draft_id=${i}`, 100 + i));
	const r = runner([{ match: (a) => a[0] === "journalctl", stdout: () => many.join("\n") + "\n" }]);
	const answer = await journalAnswer("count", { unit: "pibot.service", pattern: "draft replayed", since: "1h" }, { runCli: r.runCli });
	assert(answer.includes("read through: journalctl --user"), answer);
});

function showFor(path) {
	return [
		"Id=pibot.service", "LoadState=loaded", "ActiveState=active", "SubState=running", "MainPID=4321", "NRestarts=0",
		"ExecStart={ path=" + path + " ; argv[]=" + path + " ; ignore_errors=no ; start_time=[n/a] ; stop_time=[n/a] }",
	].join("\n") + "\n";
}

const procFixture = { "/proc/stat": "btime 1700000000\n", "/proc/4321/stat": Array(21).fill("0").join(" ") + " 100" };

// Row 1.2 of agent-tool-surface-rework. Measured 2026-11-17: the question "is the code I built the code that
// runs?" was asked three times in fifteen minutes (14:24:38, 14:25:20, 14:26:24), and every one of them cost two
// calls - the tool's state reading, then a shell call for `go version -m` over the artifact and the stamp of the
// answering process. The pair is the deploy question, so the state reading answers it once.
test("the state answer names the revision stamped into the artifact and the program that read it", async () => {
	const goOut = "/home/brom/.local/bin/pibot go1.24.7 linux/amd64\n"
		+ "\tbuild\t-buildvcs=true\n\tvcs=git\n\tvcs.revision=15f90d7fabc123\n\tvcs.time=2026-11-17T14:23:31Z\n\tvcs.modified=true\n";
	const r = runner([
		{ match: (a) => a[0] === "systemctl", stdout: () => systemctlShow() },
		{ match: (a) => a[0] === "go", stdout: () => goOut },
	]);
	const answer = await journalAnswer("state", { unit: "pibot.service" }, {
		runCli: r.runCli,
		stat: async () => ({ mtimeMs: Date.parse("2026-11-16T12:00:00Z"), size: 10004460 }),
		readFile: async (p) => procFix(1700000000, 100)[p],
	});
	assert(answer.includes("15f90d7fabc123"), "the stamped revision did not reach the answer: " + answer);
	assert(/modified=true/.test(answer), "the modified flag was not reported as stamped: " + answer);
	assert(answer.includes("go version -m /home/brom/.local/bin/pibot"), "the answer did not name the program that read the revision: " + answer);
});

test("an artifact with no build info is named as such, and a machine with no go invents no revision", async () => {
	const plain = runner([
		{ match: (a) => a[0] === "systemctl", stdout: () => systemctlShow() },
		{ match: (a) => a[0] === "go", stdout: () => "/home/brom/.local/bin/pibot go1.24.7 linux/amd64\n" },
	]);
	const noBuild = await journalAnswer("state", { unit: "pibot.service" }, {
		runCli: plain.runCli,
		stat: async () => ({ mtimeMs: Date.parse("2026-11-16T12:00:00Z"), size: 10 }),
		readFile: async (p) => procFix(1700000000, 100)[p],
	});
	assert(/no stamped revision/i.test(noBuild), "a build with no vcs stamp was left unexplained: " + noBuild);
	assert(!/vcs\.revision/.test(noBuild), noBuild);

	const gone = runner([
		{ match: (a) => a[0] === "systemctl", stdout: () => systemctlShow() },
		{ match: (a) => a[0] === "go", code: 127, stdout: () => "", stderr: () => "go: command not found" },
	]);
	const noGo = await journalAnswer("state", { unit: "pibot.service" }, {
		runCli: gone.runCli,
		stat: async () => ({ mtimeMs: Date.parse("2026-11-16T12:00:00Z"), size: 10 }),
		readFile: async (p) => procFix(1700000000, 100)[p],
	});
	assert(/revision: not read/i.test(noGo), "the missing program was not named: " + noGo);
	assert(noGo.includes("go"), noGo);
	assert(!/vcs\.revision/.test(noGo), noGo);
});

test("the state answer carries the agent-side pair: the copy this process loaded and when it started", async () => {
	// Measured 2026-11-17 14:25:21: a session had to read the loaded copy of the extension (52b47b7b) against the
	// host start (14:21:14) by hand, in a second call. The copy this repository installs is index.ts in the agent
	// extensions directory, and the answering process is the one reading the question.
	const surface = {
		dir: "/home/brom/.pi/agent/extensions/workbench",
		files: [{ path: "/home/brom/.pi/agent/extensions/workbench/index.ts", md5: "9be6beed8", writtenMs: Date.parse("2026-11-17T13:23:52Z") }],
		pid: "2293857",
	};
	// btime plus the start time in clock ticks: 1794900000 + 2196600/100 = 2026-11-17T13:26:06Z.
	const proc = { "/proc/stat": "btime 1794900000\n", "/proc/2293857/stat": Array(21).fill("0").join(" ") + " 2196600" };
	const r = runner([{ match: (a) => a[0] === "systemctl", stdout: () => systemctlShow() }]);
	const answer = await journalAnswer("state", { unit: "pibot.service" }, {
		runCli: r.runCli,
		stat: async () => ({ mtimeMs: Date.parse("2026-11-16T09:17:44Z"), size: 10 }),
		readFile: async (p) => proc[p] || "",
		agentSurface: surface,
	});
	assert(answer.includes("agent surface /home/brom/.pi/agent/extensions/workbench/index.ts md5=9be6beed8"), "the loaded copy of the agent surface is not named: " + answer);
	assert(answer.includes("this process started 2026-11-17T13:26:06"), "the answering process is not stamped: " + answer);
	assert(/the answering process is not older than the agent surface on disk/i.test(answer), "the agent-side verdict is missing or wrong: " + answer);

	// And the other direction: a copy written after the process started is not carried by this process.
	const r2 = runner([{ match: (a) => a[0] === "systemctl", stdout: () => systemctlShow() }]);
	const later = await journalAnswer("state", { unit: "pibot.service" }, {
		runCli: r2.runCli,
		stat: async () => ({ mtimeMs: Date.parse("2026-11-16T09:17:44Z"), size: 10 }),
		readFile: async (p) => proc[p] || "",
		agentSurface: { ...surface, files: [{ path: surface.files[0].path, md5: "9be6beed8", writtenMs: Date.parse("2026-11-17T13:30:00Z") }] },
	});
	assert(/the agent surface on disk is newer than the answering process/i.test(later), later);
});

test("the marker count is read from the artifact's own bytes", async () => {
	const bytes = Buffer.from("xx richPayloadParts yy richPayloadParts zz richPayloadParts", "latin1");
	const depsFor = (readBytes) => ({
		runCli: runner([{ match: (a) => a[0] === "systemctl", stdout: () => showFor("/fixture/pibot") }]).runCli,
		stat: async () => ({ mtimeMs: Date.parse("2026-11-16T12:00:00Z"), size: bytes.length }),
		readFile: async (p) => procFixture[p] || "",
		readBytes,
	});
	const answer = await journalAnswer("state", { unit: "pibot.service", marker: "richPayloadParts" },
		depsFor(async (p) => (p === "/fixture/pibot" ? bytes : null)));
	assert(answer.includes('marker "richPayloadParts" in /fixture/pibot: 3 occurrence(s)'), answer);

	const absent = await journalAnswer("state", { unit: "pibot.service", marker: "noSuchSymbol" },
		depsFor(async () => bytes));
	assert(absent.includes('marker "noSuchSymbol" in /fixture/pibot: 0 occurrence(s)') && absent.includes("does not carry it"), absent);

	const unreadable = await journalAnswer("state", { unit: "pibot.service", marker: "richPayloadParts" },
		depsFor(async () => null));
	assert(unreadable.includes("not read") && unreadable.includes("/fixture/pibot"), unreadable);
});
