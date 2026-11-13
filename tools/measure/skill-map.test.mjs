// skill-map.test.mjs - the map, the replay and the reading of the journal.
//
// Rows 3.1 and 3.2 of openspec/changes/skills-declare-their-own-triggers are decided here: the map is generated from
// the lists this repository already owns and every line names where it came from, and a replay reads transcripts
// without leaving a trace in the journal of live decisions.
//   node --test tools/measure/skill-map.test.mjs

import test from "node:test";
import assert from "node:assert/strict";
import { existsSync, readFileSync, writeFileSync, rmSync } from "node:fs";
import { homedir, tmpdir } from "node:os";
import { join } from "node:path";

import { buildMap, replay, account, readSkills } from "./skill-map.mjs";

const REPO = join(import.meta.dirname, "..", "..");
const JOURNAL = join(homedir(), ".pibot/journal/dispatch.jsonl");

/** Row 3.1: the map is a reading of the machine, not a text somebody typed. */
test("3.1 the map prints tools by origin and skills by trigger, and every part names the file it was read from", async () => {
	const text = await buildMap();

	// The three origins the census counts by, and the file that holds those lists.
	for (const origin of ["pi's own", "pibot's own", "what the installer brings"]) {
		assert.match(text, new RegExp(`## ${origin} - \\d+ шт`), `the map names the origin ${origin} with its count`);
	}
	assert.match(text, /tools\/measure\/tool-surface\.mjs/, "and says which file the tool lists live in");

	// The skills, with the trigger each declares, and the directories they were read from.
	const counts = /Всего навыков: (\d+), из них объявляют триггер: (\d+)/.exec(text);
	assert.ok(counts, "the map states how many skills it read and how many of them speak");
	const [, total, declared] = counts.map(Number);
	assert.ok(total >= 8, `at least the eight skills this repository installs are in the map, got ${total}`);
	assert.ok(declared >= 2, `the skills that declare a trigger are counted, got ${declared}`);
	assert.match(text, /own-the-tool` - direct-call/, "a skill installed with a trigger appears in the map with that trigger");
	assert.match(text, /answer-shape` - every-turn/, "and so does the skill that shapes the answer");
	for (const dir of [join(REPO, "tools/agent-skills"), join(REPO, ".pi/skills")]) {
		assert.ok(text.includes(dir), `the map names the directory ${dir} it read`);
	}

	// The rules of the machine, and the file they came from, and the extension that reads them.
	assert.match(text, /tools\/agent-rules\/skill-triggers\.json/, "the rules file is named");
	assert.match(text, /`own-the-tool` - direct-call, row:unrouted -> по умолчанию того момента, цена своя: 700/, "a skill that declared its moments is printed with them, and with the price it set for itself");
	// The machine's own rules: the map either prints them or says in words that there are none. Both states are
	// honest, so the test follows the file instead of pinning whichever state it was written in.
	const machineRules = JSON.parse(readFileSync(join(REPO, "tools/agent-rules/skill-triggers.json"), "utf8")).rules;
	if (machineRules.length) {
		for (const r of machineRules) assert.ok(text.includes(`\`${r.skill}\` на \`${r.trigger}\``), `the map prints the machine's own rule for ${r.skill} at ${r.trigger}`);
		assert.match(text, /не дороже \d+ символов|не дороже того момента/, "and each printed rule carries the price the machine set for it");
	} else {
		assert.match(text, /ни одного правила/, "a machine's file that holds no rule says so in words instead of printing an empty section");
	}
	assert.match(text, /skill-dispatch\.ts/, "and the reader of the rules is named");
	assert.ok(!/ОШИБКА/.test(text), "the live rules parse clean, or the map says so loudly");

	// The listing behind the skill count is the same listing the dispatcher sees.
	const { skills } = readSkills([join(REPO, "tools/agent-skills"), join(REPO, ".pi/skills"), join(homedir(), ".pi/agent/skills")]);
	assert.equal(total, skills.size, "the count in the map is the count of the directories read");
});

/** Row 3.2: a rehearsal rehearses. The replay is the tuning instrument, so it must not touch the record it shares
 * with the live mechanism. */
test("3.2 the replay reads transcripts and prints what would have fired, and the live journal is untouched", async () => {
	const before = existsSync(JOURNAL) ? readFileSync(JOURNAL) : null;
	const r = await replay({ limit: 2, project: "pibot" });
	const after = existsSync(JOURNAL) ? readFileSync(JOURNAL) : null;

	assert.equal(after === null ? null : after.toString(), before === null ? null : before.toString(), "the journal of live decisions is byte-identical after a replay");
	assert.ok(r.sessions >= 1, `the replay read at least one session, got ${r.sessions}`);
	assert.ok(r.calls > 100, `and more than a handful of calls to decide about, got ${r.calls}`);
	// What the replay ran is the whole plan it would have acted on: the machine's file (which holds no rule of ours
	// today, since our skills speak for themselves) plus every moment any installed skill declared.
	assert.ok(r.rulesRead >= 8, `the replay decided with ${r.rulesRead} rules - the machine's file and the declarations together`);
	assert.ok(Array.isArray(r.fired), "and it answers with the list of deliveries it would have made");
	for (const f of r.fired) {
		assert.match(f.session, /\.jsonl$/, "each firing names the session it would have fired in");
		assert.ok(f.skill && f.trigger && f.mode, "and names the skill, the trigger and the mode");
		assert.ok(Number.isFinite(f.upTo) && f.upTo >= 0, "and the characters it would have cost");
	}
});

/** The reading of the live journal: shares are printed with the number of runs they come from, and a window too
 * small to conclude anything says so in words. */
test("the reading prints firings with the runs they come from, and admits when the window is too small", () => {
	const line = (session, decision, skill, trigger, mode, chars = 0, times) =>
		JSON.stringify({ at: "2026-11-12T15:00:00.000Z", effect: "E27", session, decision, trigger, skill, mode, from: "machine", chars, ...(times ? { times } : {}) });
	const rows = [
		line("s1", "delivered", "own-the-tool", "direct-call", "hint", 210),
		line("s1", "delivered", "answer-shape", "every-turn", "remind", 300),
		line("s1", "remind-window", "answer-shape", "every-turn", "remind", 1800, 6),
		line("s2", "delivered", "own-the-tool", "direct-call", "hint", 210),
		line("s2", "duplicate", "own-the-tool", "direct-call", "hint"),
		// A line the machine wrote but this reading does not know: unknown to a reading is a fact, not a filter.
		`{"at":"x","session":"s3","decision":"from-the-future","skill":"x","trigger":"y","mode":"z","chars":0}`,
	];
	const text = account({ lines: rows });
	assert.match(text, /6 строк журнала, прогонов \(сессий\): 3/, "it counts the lines and the runs they came from");
	assert.match(text, /Прогонов меньше пяти/, "and says out loud that three runs is not a verdict");
	assert.match(text, /\| `direct-call` \| `own-the-tool` \| hint \| 2 \| 1 \| 0 \|/, "firings, duplicates and refusals per trigger and skill");
	assert.match(text, /2100 \(6 раз приложено\)/, "and the price of a standing reminder is added to what was delivered, with how many times it was appended");

	// An empty window is reported as an empty window, not as a clean one.
	const empty = account({ lines: [] });
	assert.match(empty, /0 строк журнала/, "no lines is said plainly");
	assert.match(empty, /ни одной доставки/, "and so is nothing delivered");
});

/** A share of a window is not a share of the world. A rule installed at 17:52 cannot be judged by the hours it did
 * not live in, so the reading cuts the journal at the moment the change became live and says what the cut left out. */
test("the reading cuts at the moment the change became live, by instant and by the id of that moment", () => {
	const row = (iso, session, decision, skill, trigger, chars = 0) => JSON.stringify({ at: iso, effect: "E28", session, decision, trigger, skill, mode: "hint", from: "machine", chars });
	const rows = [
		row("2026-11-12T17:00:00.000Z", "s0", "delivered", "own-the-tool", "direct-call", 300),
		row("2026-11-12T17:52:43.000Z", "s1", "delivered", "skill-map", "session-start", 3423),
		row("2026-11-12T17:58:17.000Z", "s1", "delivered", "own-the-tool", "direct-call", 280),
		row("2026-11-12T18:04:00.000Z", "s2", "duplicate", "own-the-tool", "direct-call"),
		JSON.stringify({ at: "not a stamp", session: "s3", decision: "delivered", skill: "x", trigger: "y", mode: "hint", chars: 10 }),
	];

	const cut = account({ lines: rows, from: "2026-11-12T17:52:41.170Z" });
	assert.match(cut, /3 строк журнала, прогонов \(сессий\): 2/, "only the lines inside the window are counted, against the runs they came from");
	assert.match(cut, /окно с 2026-11-12T17:52:41\.170Z: в окне 3, до него 1, без штампа 1/, "and the cut says what it left out - including the line it could not place");
	assert.ok(!(cut.split("\n").find((l) => l.includes("direct-call")) || "").includes("300"), "the delivery from before the window did not join the totals");

	// The same window by the id of the moment: the effects journal is where the installer writes when a change went
	// live, and a reading that cannot find the id refuses to answer with an uncut journal.
	assert.match(account({ lines: rows, effect: "E99", effectsFile: join(homedir(), ".pibot", "journal", "effectiveness.jsonl") }), /Эффекта E99 нет/, "an unknown moment is refused in words");
	const fixture = join(tmpdir(), "pibot-effects-fixture.jsonl");
	writeFileSync(fixture, JSON.stringify({ id: "E28", applied_at: "2026-11-12T17:52:53.342Z", live_from: "2026-11-12T17:52:41.170Z" }) + "\n");
	try {
		const named = account({ lines: rows, effect: "E28", effectsFile: fixture });
		assert.match(named, /окно E28, live from 2026-11-12T17:52:41\.170Z: в окне 3, до него 1, без штампа 1/, "named by its id, the same window opens from the journal of moments");
	} finally {
		rmSync(fixture, { force: true });
	}
});
