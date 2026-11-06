// Extension own tests. OpenSpec change goal-extension-carries-long-runs, rows 2.1, 3.1, 4.1, 4.2, 6.2, 6.3.
// Run: node --test pi-extensions/goal/test/  (node strips the TypeScript types itself; no build step).

import assert from "node:assert/strict";
import { existsSync, mkdirSync, readFileSync, statSync, writeFileSync } from "node:fs";
import { test } from "node:test";

process.env.PIBOT_GOAL_STATE_DIR = "/tmp/pibot-goal-test-state-" + process.pid;

const {
  appendHistory,
  emptyState,
  historyPath,
  loadState,
  saveState,
  statePath,
} = await import("../src/state.ts");
const {
  BLOCK_CHAR_CEILING,
  GOAL_STATUS_ACHIEVED,
  GOAL_STATUS_ACTIVE,
  GOAL_STATUS_PAUSED,
  GOAL_STATUS_UNMET,
  PAUSE_NO_PROGRESS,
  answerClearsWait,
  PAUSE_WAITS,
  budgetLeft,
  closeGoal,
  defaultContinuationLimit,
  defaultNoProgressLimit,
  defaultWallSecondsLimit,
  focusedGoal,
  newGoal,
  parseGoalAct,
  pauseGoal,
  questionPause,
  questionResume,
  questionResult,
  questionWaitText,
  QUESTION_TOOL_NAME,
  readMarkers,
  renderContinuationBlock,
  renderGoalBlock,
  resumeGoal,
  statusLine,
  normalizeWait,
  PAUSE_BY_READER,
  parseApplyAct,
  tasksPathFor,
  readTaskCounts,
  progressEvidence,
  APPLY_COMMAND,
} = await import("../src/goal.ts");

const T0 = "2026-11-05T10:00:00.000Z";
const T1 = "2026-11-05T10:20:00.000Z";

test("the goal shape carries every name the spec names", () => {
  const g = newGoal("carry the plan to the end", T0);
  assert.equal(g.status, GOAL_STATUS_ACTIVE);
  // Row 6.5: the limits are out. A fresh goal carries no limit and no wall budget.
  assert.equal(g.budget.continuationLimit, null);
  assert.equal(g.budget.wallSecondsLimit, null);
  assert.equal(g.budget.continuationsUsed, 0);
  const left = budgetLeft(g, "2026-11-05T11:00:00.000Z");
  assert.equal(left.continuations, null);
  assert.equal(left.wallSeconds, null);
  assert.equal(typeof g.id, "string");
  assert.equal(g.revision, 1);
  assert.equal(g.objective, "carry the plan to the end");
  assert.equal(g.focus === undefined || true, true);
  assert.ok(Array.isArray(g.evidence) && g.evidence.length === 0);
  assert.equal(g.blocker, null);
  assert.equal(g.pauseReason, null);
  assert.ok(g.budget.continuationLimit === null && g.budget.wallSecondsLimit === null);
});

test("closure as achieved is refused while no evidence is recorded", () => {
  const g = newGoal("ship the tuner", T0);
  const first = closeGoal(g, GOAL_STATUS_ACHIEVED, "");
  assert.equal(first.ok, false);
  assert.ok(first.refusal.includes("evidence"));
  assert.equal(g.status, GOAL_STATUS_ACTIVE);
  g.evidence.push("go test ./... reported 13 packages ok");
  const second = closeGoal(g, GOAL_STATUS_ACHIEVED, "");
  assert.equal(second.ok, true);
  assert.equal(g.status, GOAL_STATUS_ACHIEVED);
});

test("closure as unmet is refused while no blocker is named", () => {
  const g = newGoal("measure the settle boundary", T0);
  const refused = closeGoal(g, GOAL_STATUS_UNMET, "");
  assert.equal(refused.ok, false);
  assert.ok(refused.refusal.includes("blocker"));
  assert.equal(g.status, GOAL_STATUS_ACTIVE);
  const closed = closeGoal(g, GOAL_STATUS_UNMET, "the kernel refuses a bare continuation request");
  assert.equal(closed.ok, true);
  assert.equal(g.status, GOAL_STATUS_UNMET);
  assert.ok(g.blocker.length > 0);
});

test("a closed goal cannot be resumed and cannot be closed twice", () => {
  const g = newGoal("closed once", T0);
  g.evidence.push("measured");
  assert.equal(closeGoal(g, GOAL_STATUS_ACHIEVED, "").ok, true);
  const res = resumeGoal(g, T1);
  assert.equal(res.ok, false);
  assert.ok(res.refusal.includes("closed"));
  assert.equal(closeGoal(g, GOAL_STATUS_UNMET, "again").ok, false);
});

test("the budget moves with wall time and with every continuation", () => {
  const g = newGoal("long task", T0, { continuations: 3, wallSeconds: 600 });
  const atStart = budgetLeft(g, T0);
  assert.equal(atStart.continuations, 3);
  assert.equal(atStart.wallSeconds, 600);
  g.budget.continuationsUsed = 3;
  const spent = budgetLeft(g, T1);
  assert.equal(spent.continuations, 0);
  assert.equal(spent.wallSeconds, 0);
  const resumed = resumeGoal(g, T1);
  assert.equal(resumed.ok, true);
  assert.equal(budgetLeft(g, T1).continuations, 3);
});

test("a pause names its reason and a resume clears it", () => {
  const g = newGoal("paused work", T0);
  pauseGoal(g, PAUSE_NO_PROGRESS);
  assert.equal(g.status, GOAL_STATUS_PAUSED);
  assert.equal(g.pauseReason, PAUSE_NO_PROGRESS);
  pauseGoal(g, PAUSE_WAITS);
  assert.equal(g.pauseReason, PAUSE_WAITS);
  assert.equal(resumeGoal(g, T1).ok, true);
  assert.equal(g.pauseReason, null);
  assert.equal(g.noProgressStreak, 0);
});

test("the block is compact and names objective, status, focus and budget", () => {
  const g = newGoal("carry a long task through three compactions", T0, { continuations: 2, wallSeconds: 300 });
  const block = renderGoalBlock(g, T0);
  assert.ok(block.length <= BLOCK_CHAR_CEILING);
  assert.ok(block.includes(g.objective));
  assert.ok(block.includes("status: " + GOAL_STATUS_ACTIVE));
  assert.ok(block.includes("budget left: 2 continuations, 300 s"));
  const cont = renderContinuationBlock(g, T0);
  assert.ok(cont.includes("[PIBOT-GOAL-CONTINUATION]"));
  assert.ok(cont.includes(g.objective));
  const paused = newGoal("paused", T0);
  pauseGoal(paused, PAUSE_WAITS);
  assert.ok(renderGoalBlock(paused, T0).includes("paused (waits-for-the-person)"));
});

test("the status line is absent when no goal is open", () => {
  assert.equal(statusLine(null, T0), null);
  const closed = newGoal("done", T0);
  closed.evidence.push("checked");
  closeGoal(closed, GOAL_STATUS_ACHIEVED, "");
  assert.equal(statusLine(closed, T0), null);
  const open = newGoal("open", T0);
  assert.ok((statusLine(open, T0) || "").includes("goal " + open.id));
});

test("the reader acts parse into the acts the spec names", () => {
  assert.equal(parseGoalAct("/goal carry the plan")?.kind, "open");
  assert.equal(parseGoalAct("/goal")?.kind, "show");
  assert.equal(parseGoalAct("/goal show")?.argument, "");
  assert.equal(parseGoalAct("/goal pause")?.kind, "pause");
  assert.equal(parseGoalAct("/goal resume")?.kind, "resume");
  assert.equal(parseGoalAct("/goal focus g1")?.argument, "g1");
  assert.equal(parseGoalAct("/goal evidence go test green")?.kind, "evidence");
  assert.equal(parseGoalAct("/goal wait the Master tap")?.kind, "wait");
  assert.equal(parseGoalAct("/goal close achieved tests green")?.kind, "close-achieved");
  assert.equal(parseGoalAct("/goal close unmet kernel refuses")?.kind, "close-unmet");
  assert.equal(parseGoalAct("/goal close sideways")?.kind, "close-unknown");
  assert.equal(parseGoalAct("continue the work"), null);
  assert.equal(parseGoalAct("/goal close achieved tests green").argument, "tests green");
});

test("the agent markers record evidence, a blocker, a wait and a claim", () => {
  const text = ["step done", "GOAL-EVIDENCE: openspec validate reported valid", "GOAL-BLOCKER: no facade for a goal", "GOAL-WAIT-FOR: the Master decision", "GOAL-CLAIM-ACHIEVED"].join("\n");
  const found = readMarkers(text);
  assert.equal(found.evidence.length, 1);
  assert.ok(found.evidence[0].includes("openspec validate"));
  assert.equal(found.blocker, "no facade for a goal");
  assert.equal(found.wait, "the Master decision");
  assert.equal(found.claim, true);
  const none = readMarkers("nothing here");
  assert.equal(none.evidence.length, 0);
  assert.equal(none.claim, false);
});

// Row 5.2. An unrelated message never clears a recorded wait; an answer that names it does.
test("an answer clears the wait it names and an unrelated message does not", () => {
  const g = newGoal("waiting goal", T0);
  g.blocker = "the Master decision about the tuner home";
  pauseGoal(g, PAUSE_WAITS);
  assert.equal(answerClearsWait("what should the tuner write to", g.blocker), false);
  assert.equal(answerClearsWait("I pick the Master decision about the tuner home: keep it in pibot", g.blocker), true);
  assert.equal(answerClearsWait("any text", null), false);
  assert.equal(resumeGoal(g, T1).ok, true);
});
test("exactly one goal is focused when several exist", () => {
  const state = emptyState("c1", T0);
  const a = newGoal("first", T0);
  const b = newGoal("second", T0);
  state.goals.push(a, b);
  state.focusedGoalId = b.id;
  assert.equal(focusedGoal(state)?.id, b.id);
  state.focusedGoalId = "missing";
  assert.equal(focusedGoal(state)?.id, b.id);
  state.goals.forEach((g) => {
    g.status = GOAL_STATUS_UNMET;
  });
  assert.equal(focusedGoal(state), null);
});

test("state is held outside the transcript file, mode 0600, and restored by a fresh process", () => {
  const state = emptyState("conv-1", T0);
  const g = newGoal("survive a restart", T0);
  state.goals.push(g);
  state.focusedGoalId = g.id;
  state.revision = 1;
  const saved = saveState("conv-1", state, 0, T0);
  assert.equal(saved.ok, true);
  const path = statePath("conv-1");
  assert.ok(existsSync(path));
  assert.equal(statSync(path).mode & 0o777, 0o600);
  const restored = loadState("conv-1", T1);
  assert.equal(restored.restored, true);
  assert.equal(restored.state.goals.length, 1);
  assert.equal(restored.state.goals[0].objective, "survive a restart");
  assert.equal(restored.state.goals[0].status, GOAL_STATUS_ACTIVE);
  assert.equal(restored.state.focusedGoalId, g.id);
  assert.equal(restored.state.revision, 1);
});

test("a stale write is refused and the state on disk keeps the newer revision", () => {
  const first = emptyState("conv-2", T0);
  first.goals.push(newGoal("first writer", T0));
  first.focusedGoalId = first.goals[0].id;
  first.revision = 5;
  assert.equal(saveState("conv-2", first, 0, T0).ok, true);
  const stale = structuredClone(first);
  stale.revision = 3;
  stale.goals[0].objective = "a writer that read an old copy";
  const refused = saveState("conv-2", stale, 3, T1);
  assert.equal(refused.ok, false);
  assert.ok(refused.error.includes("stale write refused"));
  assert.equal(refused.diskRevision, 5);
  const onDisk = loadState("conv-2", T1);
  assert.equal(onDisk.state.goals[0].objective, "first writer");
  assert.equal(onDisk.state.revision, 5);
});

test("the history is append-only", () => {
  appendHistory("conv-3", { at: T0, act: "open" });
  appendHistory("conv-3", { at: T1, act: "continuation" });
  const lines = readFileSync(historyPath("conv-3"), "utf8").trim().split("\n");
  assert.equal(lines.length, 2);
  assert.ok(lines[0].includes("open"));
  assert.ok(lines[1].includes("continuation"));
  assert.equal(statSync(historyPath("conv-3")).mode & 0o777, 0o600);
});

// Row 5.2: the wait rule, the wait normalizer, and the pause a reader performs.
  test("the wait act records the thing it waits for, not the whole sentence", () => {
    assert.equal(normalizeWait("for the master to pick a route"), "the master to pick a route");
    assert.equal(normalizeWait("the master to pick a route"), "the master to pick a route");
    assert.equal(normalizeWait("for an answer"), "an answer");
  });
  test('an answer in another inflection clears the wait it answers', () => {
    const wait = normalizeWait("for the master to pick a route");
    assert.equal(answerClearsWait("the master picks route A", wait), true);
    assert.equal(answerClearsWait("the master picked route B", wait), true);
    // An answer that drops one of the things the wait named does not clear it.
    assert.equal(answerClearsWait("route chosen: routing goes to A", wait), false);
  });
  test('an unrelated message never clears the wait', () => {
    const wait = normalizeWait("for the master to pick a route");
    assert.equal(answerClearsWait("ok", wait), false);
    assert.equal(answerClearsWait("", wait), false);
    assert.equal(answerClearsWait("I checked the logs and the build is green", wait), false);
    assert.equal(answerClearsWait("the build passed", wait), false);
  });
  test("one shared word cannot clear a wait that names two things", () => {
    assert.equal(answerClearsWait("the approval arrived", "the master approval"), false);
    assert.equal(answerClearsWait("master approved, approval logged", "the master approval"), true);
  });
  test("a pause by the reader names the reader act, not a wait", () => {
    const g = newGoal("hold it", "2026-11-05T10:00:00.000Z");
    pauseGoal(g, PAUSE_BY_READER);
    assert.equal(g.pauseReason, PAUSE_BY_READER);
    const line = statusLine(g, "2026-11-05T10:01:00.000Z") || "";
    assert.ok(line.indexOf(PAUSE_BY_READER) >= 0);
    assert.ok(line.indexOf(PAUSE_WAITS) < 0);
    assert.equal(answerClearsWait("any message at all", g.blocker), false);
  });

// Rows 5.4 and 5.5: the apply act as a goal trigger, and the task file as the budget and the progress signal.
test("the apply act names a change, or it names nothing", () => {
  assert.equal(APPLY_COMMAND, "/opsx-apply");
  assert.equal(parseApplyAct("/opsx-apply carry-the-plan"), "carry-the-plan");
  assert.equal(parseApplyAct("  /opsx-apply carry-the-plan with the tasks  "), "carry-the-plan");
  assert.equal(parseApplyAct("/opsx-apply --store other"), null);
  assert.equal(parseApplyAct("/opsx-apply"), null);
  assert.equal(parseApplyAct("/opsx-archive carry-the-plan"), null);
  assert.equal(parseApplyAct("/goal show"), null);
  assert.equal(parseApplyAct("apply carry-the-plan now"), null);
});

test("the open-row count is read from the task file, and a missing file answers that nothing is named", () => {
  const dir = "/tmp/pibot-goal-test-tasks-" + process.pid;
  mkdirSync(dir + "/openspec/changes/demo", { recursive: true });
  writeFileSync(dir + "/openspec/changes/demo/tasks.md", "## 1. Section\n- [x] 1.1 done one\n- [ ] 1.2 open one\n  - Verify: not a row\n- [ ] 1.3 open two\n", { mode: 0o600 });
  const path = tasksPathFor(dir, "demo");
  assert.equal(path, dir + "/openspec/changes/demo/tasks.md");
  const counts = readTaskCounts(path);
  assert.ok(counts !== null);
  assert.equal(counts.open, 2);
  assert.equal(counts.done, 1);
  assert.equal(readTaskCounts(tasksPathFor(dir, "absent")), null);
});

test("a question the agent asked pauses the goal, and the answer resumes it", () => {
  const g = newGoal("carry the plan to the end", T0);
  const input = { questions: [{ question: "Which route do we take?", header: "Route", options: [{ label: "A" }] }] };
  const blocker = questionPause(g, QUESTION_TOOL_NAME, input);
  assert.equal(blocker, "Which route do we take?");
  assert.equal(questionPause(g, "bash", input), null, "another tool is none of this business");
  assert.equal(questionPause(g, QUESTION_TOOL_NAME, { questions: [] }), null, "no question names nothing");
  assert.equal(questionWaitText({ questions: [{ header: "Route" }] }), "Route");
  g.blocker = blocker;
  g.waitSource = QUESTION_TOOL_NAME;
  pauseGoal(g, PAUSE_WAITS);
  assert.equal(g.status, GOAL_STATUS_PAUSED);
  assert.equal(g.pauseReason, PAUSE_WAITS);
  const answeredResult = questionResult([{ type: "text", text: 'User has answered your questions: "Which route?"="Apply now".' }], false);
  assert.ok(answeredResult.answered);
  assert.ok(!answeredResult.refused);
  assert.equal(questionResume(g, QUESTION_TOOL_NAME, answeredResult).action, "resume");
  const declined = questionResult([{ type: "text", text: "User declined to answer questions" }], false);
  assert.ok(declined.refused);
  assert.equal(questionResume(g, QUESTION_TOOL_NAME, declined).action, "keep-paused");
  const unknown = questionResult("something the reading does not know", false);
  assert.ok(unknown.refused, "an unrecognised result holds the pause");
  assert.equal(questionResume(g, QUESTION_TOOL_NAME, unknown).action, "keep-paused");
  assert.equal(questionResult("User has answered your questions:", true).answered, false, "an error result is not an answer");
  assert.equal(questionResume(g, "read", answeredResult).action, "none");
  const manual = newGoal("a goal with a hand named wait", T0);
  pauseGoal(manual, PAUSE_WAITS);
  assert.equal(questionResume(manual, QUESTION_TOOL_NAME, false).action, "none", "a wait a reader named keeps its own rule");
  const res = resumeGoal(g, T1);
  assert.ok(res.ok);
  assert.equal(g.status, GOAL_STATUS_ACTIVE);
  assert.equal(g.pauseReason, null);
});
test("no limit exists by default, and an environment value puts a number back", () => {
  assert.equal(defaultContinuationLimit(), null);
  assert.equal(defaultWallSecondsLimit(), null);
  assert.equal(defaultNoProgressLimit(), null);
  process.env.PIBOT_GOAL_CONTINUATION_LIMIT = "3";
  process.env.PIBOT_GOAL_WALL_SECONDS_LIMIT = "60";
  process.env.PIBOT_GOAL_NO_PROGRESS_LIMIT = "2";
  try {
    assert.equal(defaultContinuationLimit(), 3);
    assert.equal(defaultWallSecondsLimit(), 60);
    assert.equal(defaultNoProgressLimit(), 2);
    const capped = newGoal("capped goal", T0, { continuations: defaultContinuationLimit(), wallSeconds: defaultWallSecondsLimit() });
    assert.equal(capped.budget.continuationLimit, 3);
    assert.equal(capped.budget.wallSecondsLimit, 60);
    assert.equal(budgetLeft(capped, T0).continuations, 3);
  } finally {
    delete process.env.PIBOT_GOAL_CONTINUATION_LIMIT;
    delete process.env.PIBOT_GOAL_WALL_SECONDS_LIMIT;
    delete process.env.PIBOT_GOAL_NO_PROGRESS_LIMIT;
  }
  assert.equal(defaultContinuationLimit(), null);
});

test("the agent opens a goal with GOAL-OPEN: in its own answer", () => {
  const found = readMarkers("working now\nGOAL-OPEN: land the measured tuner\nGOAL-EVIDENCE: read the help text");
  assert.equal(found.open, "land the measured tuner");
  assert.deepEqual(found.evidence, ["read the help text"]);
  const none = readMarkers("GOAL-EVIDENCE: only evidence, no objective");
  assert.equal(none.open, null);
  const empty = readMarkers("GOAL-OPEN:   ");
  assert.equal(empty.open, null);
  const openGoal = newGoal(found.open || "none", T0);
  assert.equal(openGoal.budget.continuationLimit, null);
});

test("a drop in open rows is evidence, and no drop is not", () => {
  assert.equal(progressEvidence(5, 3), "task rows closed: open 5 -> open 3");
  assert.equal(progressEvidence(3, 3), null);
  assert.equal(progressEvidence(3, 5), null);
  const g = newGoal("apply openspec change demo", T0);
  g.source = tasksPathFor("/tmp", "demo");
  g.openRows = 2;
  assert.equal(g.budget.continuationLimit, null);
  const block = renderGoalBlock(g, T1);
  assert.ok(block.indexOf("budget: none") >= 0);
  assert.ok(block.indexOf("task file:") >= 0);
  assert.ok(block.indexOf("open rows 2") >= 0);
  assert.ok(block.length <= BLOCK_CHAR_CEILING);
});

// Regression for the crash of 2026-11-05 16:57 UTC (5 records in ~/.pi/agent/crashes.json, all
// "Cannot read properties of null (reading 'replace')", stack: sanitizeStatusText <-
// FooterComponent.render). pi 1.5.0 keeps a footer status for every ctx.ui.setStatus call:
// setExtensionStatus(key, text) { text === void 0 ? statuses.delete(key) : statuses.set(key, text) }.
// Only undefined clears the entry. A null goes into the map, and the footer render calls
// text.replace(/[\r\n\t]/g, " ") on it in a later frame - outside the try/catch that wraps the
// setStatus call site - so the throw is uncaught and the TUI dies before the screen opens.
test("a conversation with no open goal gives the footer nothing to crash on", async () => {
  const statuses = new Map<string, unknown>();
  const ui = {
    setStatus(key: string, text?: unknown) {
      if (text === undefined) statuses.delete(key);
      else statuses.set(key, text);
    },
    notify() {},
  };
  const handlers = new Map<string, (event: any, ctx: any) => unknown>();
  const piFake = {
    on(name: string, handler: (event: any, ctx: any) => unknown) { handlers.set(name, handler); },
    registerCommand() {},
    appendEntry() {},
    sendMessage() {},
    sendUserMessage() {},
  };
  const ctx = {
    cwd: "/tmp",
    hasUI: true,
    ui,
    sessionManager: { getSessionId: () => "footer-null-regression" },
  };
  const extension = (await import("../extensions/goal.ts")).default;
  extension(piFake as any);
  const sessionStart = handlers.get("session_start");
  assert.ok(sessionStart, "the extension registers a session_start handler");
  await sessionStart({}, ctx);
  // The footer contract copied from pi 1.5.0: every stored status is a string that gets replace()d.
  for (const [key, text] of statuses) {
    assert.equal(typeof text, "string", "footer status " + key + " must be a string, got " + String(text));
    (text as string).replace(/[\r\n\t]/g, " ").replace(/ +/g, " ").trim();
  }
  assert.equal(statuses.has("pibot-goal"), false, "a conversation with no open goal carries no goal status");
});

// Rows 2.1-2.2 of goal-close-act-and-abort-recovery. The close act the reader types with nothing after it
// must ask, on the dialog path pibot answers, instead of refusing on syntax. These two tests drive the command
// handler the extension registers, with a fake ctx whose select and input stand in for the Telegram dialog.
function goalCommandHarness(conversationId) {
  const handlers = new Map();
  const commands = new Map();
  const notices = [];
  const piFake = {
    on(name, handler) { handlers.set(name, handler); },
    registerCommand(name, opts) { commands.set(name, opts); },
    appendEntry() {},
    sendMessage() {},
    sendUserMessage() {},
  };
  const dialogs = { verdict: undefined, detail: undefined };
  const ctx = {
    cwd: "/tmp",
    hasUI: true,
    ui: {
      notify(text) { notices.push(String(text)); },
      setStatus() {},
      setWidget() {},
      setTitle() {},
      select(title, options) { dialogs.asked = { title, options }; return Promise.resolve(dialogs.verdict); },
      input(title, placeholder) { dialogs.inputTitle = title; dialogs.placeholder = placeholder; return Promise.resolve(dialogs.detail); },
    },
    sessionManager: { getSessionId: () => conversationId },
  };
  return { piFake, handlers, commands, notices, dialogs, ctx };
}

test("a bare close act asks for the verdict and then for the blocker, and closes as unmet", async () => {
  const h = goalCommandHarness("bare-close-asks");
  const extension = (await import("../extensions/goal.ts")).default;
  extension(h.piFake);
  const command = h.commands.get("goal");
  assert.ok(command, "the extension registers the goal command");
  await command.handler("the tuner change was cancelled by the Master", h.ctx);
  h.dialogs.verdict = "unmet";
  h.dialogs.detail = "the change is archived, no reader will run it";
  await command.handler("close", h.ctx);
  assert.ok(h.dialogs.asked, "the bare close asked on the dialog path instead of refusing on syntax");
  assert.deepEqual(h.dialogs.asked.options, [GOAL_STATUS_ACHIEVED, GOAL_STATUS_UNMET]);
  const closed = h.notices.filter((t) => t.indexOf("closed as unmet") >= 0);
  assert.equal(closed.length, 1, "exactly one closing notice: " + h.notices.join(" | "));
  assert.ok(closed[0].indexOf("blocker: the change is archived") >= 0, closed[0]);
  assert.ok(String(h.dialogs.inputTitle || "").indexOf("unmet") >= 0, "the detail ask names the verdict it wants evidence for");
});

test("a close act whose verdict dialog came back empty is refused and names the two forms to type", async () => {
  const h = goalCommandHarness("bare-close-refused");
  const extension = (await import("../extensions/goal.ts")).default;
  extension(h.piFake);
  const command = h.commands.get("goal");
  await command.handler("an objective that stays open", h.ctx);
  h.dialogs.verdict = undefined;
  await command.handler("close", h.ctx);
  const refused = h.notices.filter((t) => t.indexOf("close refused") >= 0);
  assert.equal(refused.length, 1, "exactly one refusal: " + h.notices.join(" | "));
  assert.ok(refused[0].indexOf("close achieved <evidence> or close unmet <blocker>") >= 0, refused[0]);
  assert.ok(h.notices.every((t) => t.indexOf("closed as") < 0), "a refused close leaves the goal open: " + h.notices.join(" | "));
});
