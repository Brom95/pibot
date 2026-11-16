// The measurement this change is closed by lives here: a fake journalctl/systemctl answers from canned records,
// so the numbers the tool prints can be re-read by the next review with `node --test tools/agent-extensions/`.
//
// The fixtures are the shapes this machine's journal actually produced on 2026-11-16: a payload line that quotes
// the phrase another line carries as its signal, a 4 KB MESSAGE line, a burst of look-alike lines, and a unit
// whose ExecStart runs a plain binary with no ExecStartPre.

import test from "node:test";
import assert from "node:assert";
import { journalAnswer } from "./journal-core.js";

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
		stat: async () => ({ mtimeMs: Date.parse("2023-11-14T22:46:20Z"), size: 10004460 }),
		readFile: async (p) => procFix(1700000000, 100)[p],
	});
	assert(answer.includes("rebuild at start: no"), answer);
	assert(answer.includes("/home/brom/.local/bin/pibot"), answer);
	assert(answer.includes("the artifact on disk is newer than the running process"), answer);
	assert(answer.includes("2023-11-14T22:46:20"), answer);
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

test("the anchored reading drops the line whose payload quotes the phrase", async () => {
	// The 12:22 shape exactly: no genuine signal line in the window, and one payload line whose quoted answer
	// happens to carry the phrase. A plain read called that a signal; an anchored read does not.
	const payload = jrun('bot: emit run_end chat=1 text="the phrase nothing to keep is quoted inside this answer ' + "y".repeat(1200) + '" stop=stop', 601);
	const r = runner([{ match: (a) => a[0] === "journalctl", stdout: () => payload + "\n" }]);
	const plain = await journalAnswer("count", { unit: "pibot.service", pattern: "nothing to keep", since: "1h" }, { runCli: r.runCli });
	assert(plain.includes("1 line(s) matched"), plain);
	const anchored = await journalAnswer("find", { unit: "pibot.service", pattern: "nothing to keep", since: "1h", anchor: true }, { runCli: r.runCli });
	assert(anchored.includes("0 kept line(s)"), anchored);
	assert(anchored.includes("dropped 1"), anchored);
	assert(!anchored.includes("emit run_end"), anchored);
});

test("around returns the neighbourhood of a match with its window named", async () => {
	const r = runner([
		{ match: (a) => a.includes("--grep"), stdout: () => jrun("bot: draft closed instead of replayed chat=1 nothing to keep", 700) + "\n" },
		{ match: (a) => a[0] === "journalctl", stdout: () => [jrun("bot: emit run_block chat=1 kind=thinking", 699), jrun("bot: draft closed instead of replayed chat=1 nothing to keep", 700), jrun("bot: emit run_block chat=1 kind=answer", 701)].join("\n") + "\n" },
	]);
	const answer = await journalAnswer("around", { unit: "pibot.service", pattern: "nothing to keep", since: "1d", around: 2 }, { runCli: r.runCli });
	assert(answer.includes("kind=thinking"), answer);
	assert(answer.includes("kind=answer"), answer);
	assert(answer.includes("window"), answer);
	assert(r.calls.length >= 2, "the neighbourhood reading must read the window around the match");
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
