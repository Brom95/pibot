// Goal extension wiring. OpenSpec change goal-extension-carries-long-runs.
// Rows it lands: 2.1 (shape), 3.1-3.3 (state, restore, audit), 4.1-4.2 (the block, one focus), 5.1-5.2 (reader
// acts, the wait rule), 6.1-6.4 (continuation, budgets, closure guard, the delivery pair).
//
// The continuation is the pair the kernel accepts, measured in row 1.1: a follow-up message that carries the
// goal block, then the continuation request. A bare request is refused by this host with
// "turn_end requested continuation without runnable model context".

import type { ExtensionAPI, ExtensionContext } from "@earendil-works/pi-coding-agent";
import {
  appendHistory,
  emptyState,
  loadState,
  saveState,
  type Goal,
  type GoalState,
} from "../src/state.ts";
import {
  BLOCKER_MARKER,
  CONTINUATION_MARKER,
  GOAL_STATUS_ACHIEVED,
  GOAL_STATUS_ACTIVE,
  GOAL_STATUS_PAUSED,
  GOAL_STATUS_UNMET,
  defaultNoProgressLimit,
  PAUSE_ABORTED,
  PAUSE_BUDGET,
  PAUSE_NO_PROGRESS,
  PAUSE_WAITS,
  PAUSE_BY_READER,
  answerClearsWait,
  budgetLeft,
  closeGoal,
  focusedGoal,
  newGoal,
  parseGoalAct,
  pauseGoal,
  readMarkers,
  renderContinuationBlock,
  renderGoalBlock,
  resumeGoal,
  statusLine,
  normalizeWait,
  parseApplyAct,
  tasksPathFor,
  readTaskCounts,
  envContinuationLimit,
  envWallSecondsLimit,
  progressEvidence,
  questionPause,
  questionResume,
  questionResult,
  QUESTION_TOOL_NAME,
} from "../src/goal.ts";

const GOAL_BLOCK_CUSTOM_TYPE = "pibot-goal-block";
const GOAL_ENTRY_TYPE = "pibot-goal";
const STATUS_KEY = "pibot-goal";

export default function (pi: ExtensionAPI) {
  let conversationId = "";
  let state: GoalState = emptyState("", iso());
  let baseRevision = 0;
  let progressSinceContinuation = false;
  let continuationInFlight = false;

  function iso(): string {
    return new Date().toISOString();
  }

  function goal(): Goal | null {
    return focusedGoal(state);
  }

  function say(ctx: ExtensionContext, text: string, level: string): void {
    try {
      ctx.ui.notify(text, level as "info" | "warning" | "error");
    } catch {}
  }

  // pi 1.5.0 clears a footer status only for undefined: setExtensionStatus deletes on text === void 0 and
  // otherwise stores the value as it came. A null stays in the map, and a later footer frame calls
  // text.replace() on it and throws outside this try/catch - the uncaught crash of 2026-11-05 16:57 UTC that
  // stopped the TUI from opening. statusLine returns null for "no goal", so null becomes undefined here.
  function showGoal(ctx: ExtensionContext): void {
    try {
      ctx.ui.setStatus(STATUS_KEY, statusLine(goal(), iso()) ?? undefined);
    } catch {}
  }

  function audit(act: string, detail: Record<string, unknown>): void {
    if (conversationId === "") return;
    const g = goal();
    const record = { at: iso(), conversationId, act, goalId: g ? g.id : "", goalStatus: g ? g.status : "", revision: state.revision, ...detail };
    try {
      appendHistory(conversationId, record);
      pi.appendEntry(GOAL_ENTRY_TYPE, record);
    } catch {}
  }

  function persist(ctx: ExtensionContext, act: string, detail?: Record<string, unknown>): boolean {
    if (conversationId === "") return false;
    state.revision = baseRevision + 1;
    const res = saveState(conversationId, state, baseRevision, iso());
    if (!res.ok) {
      const reloaded = loadState(conversationId, iso());
      state = reloaded.state;
      baseRevision = state.revision;
      say(ctx, "pibot goal: state write refused - " + (res.error || "unknown reason"), "warning");
      audit(act, { ...detail, writeError: res.error || "unknown" });
      return false;
    }
    baseRevision = state.revision;
    audit(act, detail);
    showGoal(ctx);
    return true;
  }

  function ensureLoaded(ctx: ExtensionContext, why: string): void {
    const id = ctx.sessionManager.getSessionId();
    if (id === conversationId && conversationId !== "") return;
    conversationId = id;
    const loaded = loadState(conversationId, iso());
    state = loaded.state;
    baseRevision = state.revision;
    const open = state.goals.filter((g) => g.status === GOAL_STATUS_ACTIVE || g.status === GOAL_STATUS_PAUSED);
    audit("load", { why, restored: loaded.restored, openGoals: open.length, loadError: loaded.error });
    if (loaded.error) say(ctx, "pibot goal: state file unreadable - " + loaded.error, "warning");
    if (loaded.restored && open.length > 0) {
      const g = open[open.length - 1];
      say(ctx, "pibot goal: restored " + g.id + " " + g.status + " for this conversation", "info");
    }
    showGoal(ctx);
  }

  // Row 3.2: a session start, including a fresh agent process for the same conversation, restores the goal
  // from the state file rather than from a transcript a compaction already shortened.
  pi.on("session_start", async (_event, ctx) => {
    conversationId = "";
    ensureLoaded(ctx, "session_start");
    return undefined;
  });

  // Row 5.1: the reader acts. The command path is checked before the input event, so a /goal line never starts a run.
  pi.registerCommand("goal", {
    description: "Goal: /goal <objective> | show | pause | resume | focus <id> | evidence <fact> | wait <what> | close [achieved <evidence> | unmet <blocker>]. A bare close asks.",
    handler: async (args, ctx) => {
      ensureLoaded(ctx, "command");
      await handleAct(parseGoalAct("/goal " + (args || "")), ctx, "reader-command");
    },
  });

  // The budget words a notice carries: the limits are off unless a number was asked for (row 6.5).
function usedWords(budget: { continuationLimit: number | null; continuationsUsed: number }): string {
  return budget.continuationLimit === null
    ? budget.continuationsUsed + " used, no limit"
    : budget.continuationsUsed + " of " + budget.continuationLimit + " continuations used";
}

// The budget words a notice carries: the limits are off unless a number was asked for (row 6.5).
function budgetWords(budget: { continuationLimit: number | null; wallSecondsLimit: number | null }): string {
  if (budget.continuationLimit === null && budget.wallSecondsLimit === null) return "no limits";
  const parts: string[] = [];
  parts.push(budget.continuationLimit === null ? "no continuation limit" : budget.continuationLimit + " continuations");
  parts.push(budget.wallSecondsLimit === null ? "no wall limit" : budget.wallSecondsLimit + " s wall");
  return parts.join(", ");
}

// The two forms a close act takes, spelled once and reused by every refusal, so a reader who gives up on
// the dialog still gets the same sentence naming what to type instead (row 2.3).
const CLOSE_FORMS = 'write close achieved <evidence> or close unmet <blocker>';

async function handleAct(act: { kind: string; argument: string } | null, ctx: ExtensionContext, source: string): Promise<void> {
    if (!act) return;
    const nowIso = iso();
    const g = goal();
    if (act.kind === "open") {
      if (act.argument.trim() === "") {
        say(ctx, "pibot goal: open refused - name the objective after /goal", "warning");
        return;
      }
      const created = newGoal(act.argument, nowIso);
      state.goals.push(created);
      state.focusedGoalId = created.id;
      progressSinceContinuation = true;
      persist(ctx, "open", { source, objective: created.objective });
      say(ctx, "pibot goal " + created.id + " opened: " + created.objective, "info");
      return;
    }
    if (!g) {
      say(ctx, "pibot goal: no goal is open for this conversation", "info");
      return;
    }
    if (act.kind === "show") {
      const left = budgetLeft(g, nowIso);
      say(ctx, "pibot goal " + g.id + " " + g.status + (g.pauseReason ? "/" + g.pauseReason : "") + " | continuations used " + g.budget.continuationsUsed + " of " + g.budget.continuationLimit + " | wall left " + left.wallSeconds + " s | evidence " + g.evidence.length + (g.blocker ? " | blocker " + g.blocker : ""), "info");
      return;
    }
    if (act.kind === "pause") {
      // A bare pause names the reader act. Only the wait act, and only the pause that writes the wait
      // reason out in full, says the goal waits for a person.
      pauseGoal(g, act.argument.trim().toLowerCase() === PAUSE_WAITS ? PAUSE_WAITS : PAUSE_BY_READER);
      persist(ctx, "pause", { source, reason: g.pauseReason });
      say(ctx, "pibot goal " + g.id + " paused (" + g.pauseReason + ")", "info");
      return;
    }
    if (act.kind === "resume") {
      const res = resumeGoal(g, nowIso);
      if (!res.ok) {
        say(ctx, "pibot goal: " + (res.refusal || "resume refused"), "warning");
        return;
      }
      progressSinceContinuation = true;
      persist(ctx, "resume", { source });
      say(ctx, "pibot goal " + g.id + " resumed, budget restarted", "info");
      return;
    }
    if (act.kind === "focus") {
      const target = state.goals.find((x) => x.id === act.argument.trim());
      if (!target) {
        say(ctx, "pibot goal: focus refused - no goal " + act.argument.trim(), "warning");
        return;
      }
      state.focusedGoalId = target.id;
      persist(ctx, "focus", { source, goalId: target.id });
      say(ctx, "pibot goal focus moved to " + target.id, "info");
      return;
    }
    if (act.kind === "evidence") {
      if (act.argument.trim() === "") {
        say(ctx, "pibot goal: evidence refused - name the fact you checked", "warning");
        return;
      }
      g.evidence.push(act.argument.trim().slice(0, 300));
      g.revision += 1;
      persist(ctx, "evidence", { source });
      say(ctx, "pibot goal " + g.id + ": evidence recorded (" + g.evidence.length + " total)", "info");
      return;
    }
    if (act.kind === "wait") {
      if (act.argument.trim() === "") {
        say(ctx, "pibot goal: wait refused - name what you wait for", "warning");
        return;
      }
      g.blocker = normalizeWait(act.argument).slice(0, 300);
      pauseGoal(g, PAUSE_WAITS);
      persist(ctx, "wait", { source, wait: g.blocker });
      say(ctx, "pibot goal " + g.id + " paused (waits-for-the-person): " + g.blocker, "info");
      return;
    }
    // Rows 2.1-2.3 of goal-close-act-and-abort-recovery. A close act may carry its verdict
    // ("close unmet <blocker>") or carry none ("close"). A bare close asks for the verdict, then asks for
    // the piece the closure guard requires, on the dialog path this host answers: pibot renders select and
    // input as a Telegram dialog the reader can answer. Where no answer comes back - a dismissed dialog, or
    // a host that carries none - the act is refused, and the refusal names the two forms to type.
    if (act.kind === "close-achieved" || act.kind === "close-unmet" || act.kind === "close-unknown") {
      let status = act.kind === "close-achieved" ? GOAL_STATUS_ACHIEVED : act.kind === "close-unmet" ? GOAL_STATUS_UNMET : "";
      // A close act that carried its verdict keeps the text after the verdict as its detail. A bare close
      // carries at most a stray word, which is no evidence and no blocker, so it starts empty and the
      // ask below collects the real thing.
      let detail = act.kind === 'close-unknown' ? '' : act.argument.trim();
      if (status === "") {
        const picked = await ctx.ui.select(
          "Close goal " + g.id + " (" + g.status + "): which verdict?",
          [GOAL_STATUS_ACHIEVED, GOAL_STATUS_UNMET],
        );
        const chosen = (picked || "").trim().toLowerCase();
        if (chosen !== GOAL_STATUS_ACHIEVED && chosen !== GOAL_STATUS_UNMET) {
          const why = picked === undefined || picked === null ? "the verdict dialog came back without an answer" : picked + " is not a verdict";
          say(ctx, "pibot goal: close refused - " + why + "; " + CLOSE_FORMS, "warning");
          return;
        }
        status = chosen;
      }
      // The guard own requirement asked in the reader words before the guard refuses it: achieved wants
      // evidence recorded somewhere in the goal, unmet wants a named blocker. Evidence the goal already
      // holds closes without a second ask.
      const needsDetail =
        status === GOAL_STATUS_ACHIEVED ? g.evidence.length === 0 && detail === "" : detail === "" && (g.blocker || "").trim() === "";
      if (needsDetail) {
        const asked = await ctx.ui.input(
          status === GOAL_STATUS_ACHIEVED ? "Close goal " + g.id + " as achieved: what did you check?" : "Close goal " + g.id + " as unmet: what blocks it?",
          status === GOAL_STATUS_ACHIEVED ? "a commit, a test output, a measured number" : "the thing only a person can do",
        );
        const given = (asked || "").trim();
        if (given === "") {
          const missing = status === GOAL_STATUS_ACHIEVED ? "evidence" : "a named blocker";
          say(ctx, "pibot goal: close refused - " + status + " needs " + missing + " and the ask came back empty; " + CLOSE_FORMS, "warning");
          return;
        }
        detail = detail === "" ? given : detail + " " + given;
      }
      const res = closeGoal(g, status, detail);
      if (!res.ok) {
        say(ctx, "pibot " + (res.refusal || "closure refused"), "warning");
        showGoal(ctx);
        return;
      }
      persist(ctx, "close", { source, status });
      say(ctx, "pibot goal " + g.id + " closed as " + status + (g.blocker ? " - blocker: " + g.blocker : ""), "info");
      return;
    }
    say(ctx, "pibot goal: " + act.kind + " is not a goal act; the acts are show | pause | resume | focus | evidence | wait | close", "warning");
  }

// Row 5.4. An apply act that names a change this project can see opens one goal and takes its budget from
// the open-row count. An act that names nothing usable opens nothing and spends nothing. A second act for
// the same change keeps the goal it already opened instead of stacking a second one. The apply text itself
// is never handled here, so the prompt template still expands and the apply still runs.
function applyAct(text: string, ctx: ExtensionContext): boolean {
  const change = parseApplyAct(text);
  if (!change) return false;
  const cwd = typeof ctx.cwd === "string" && ctx.cwd !== "" ? ctx.cwd : process.cwd();
  const path = tasksPathFor(cwd, change);
  const counts = readTaskCounts(path);
  if (!counts) return false;
  const nowIso = iso();
  const kept = state.goals.find((x) => x.source === path && (x.status === GOAL_STATUS_ACTIVE || x.status === GOAL_STATUS_PAUSED));
  if (kept) {
    const before = typeof kept.openRows === "number" ? kept.openRows : counts.open;
    const evidence = progressEvidence(before, counts.open);
    kept.openRows = counts.open;
    if (evidence) {
      kept.evidence = kept.evidence.concat([evidence]);
      kept.noProgressStreak = 0;
      progressSinceContinuation = true;
    }
    kept.revision += 1;
    state.focusedGoalId = kept.id;
    persist(ctx, "apply-kept", { change, openRows: counts.open, closedRows: counts.done, evidence });
    say(ctx, "pibot goal " + kept.id + " kept for " + change + ": " + counts.open + " open task rows, " + counts.done + " closed", "info");
    showGoal(ctx);
    return true;
  }
  // Row 6.5: no budget is set here. A goal an apply act opens is unlimited like every other goal, and an
  // environment value is what puts a number back on it.
  const opened = newGoal("apply openspec change " + change, nowIso, {
    continuations: envContinuationLimit(),
    wallSeconds: envWallSecondsLimit(),
  });
  opened.source = path;
  opened.openRows = counts.open;
  state.goals.push(opened);
  state.focusedGoalId = opened.id;
  persist(ctx, "apply-open", { change, openRows: counts.open, closedRows: counts.done, budget: opened.budget });
  say(ctx, "pibot goal " + opened.id + " opened by the apply act on " + change + ": " + counts.open + " open task rows, " + counts.done + " closed, " + budgetWords(opened.budget), "info");
  showGoal(ctx);
  return true;
}

  // Row 1.3 and row 6.4. A message the extension sent itself is never a reader act.
  pi.on("input", async (event, ctx) => {
    const text = typeof event.text === "string" ? event.text : "";
    if (event.source === "extension") {
      if (text.includes(CONTINUATION_MARKER)) continuationInFlight = true;
      return { action: "continue" };
    }
    ensureLoaded(ctx, "input");
    const act = parseGoalAct(text);
    if (act) {
      await handleAct(act, ctx, "reader-input");
      return { action: "handled" };
    }
    // Row 5.4: an OpenSpec apply act opens its own goal. The act is not swallowed here - the handler returns
    // continue so the prompt template still expands and the apply still runs.
    applyAct(text, ctx);
    const g = goal();
    // Row 5.2. An unrelated message never resumes a waiting goal. A message that names the wait the goal
    // recorded clears it. The rule is a name match, and its weakness is stated: it matches the recorded wait
    // text, not the meaning of the answer.
    if (g && g.status === GOAL_STATUS_PAUSED && g.pauseReason === PAUSE_WAITS) {
      if (answerClearsWait(text, g.blocker)) {
        const res = resumeGoal(g, iso());
        if (res.ok) {
          persist(ctx, "resume", { source: "answer-named-the-wait", wait: g.blocker });
          say(ctx, "pibot goal " + g.id + " resumed: the message names the wait it was holding", "info");
        }
      }
    }
    return { action: "continue" };
  });

  // Row 4.1. The block opens a run that a reader started. A continuation turn carries its own block already,
  // so it is not injected twice.
  pi.on("before_agent_start", async (event) => {
    const g = goal();
    if (!g) return undefined;
    if (event.messageType === "user") {
      const prompt = typeof event.prompt === "string" ? event.prompt : "";
      if (prompt.includes(CONTINUATION_MARKER)) return undefined;
    }
    return {
      message: {
        customType: GOAL_BLOCK_CUSTOM_TYPE,
        content: renderGoalBlock(g, iso()),
        display: true,
      },
    };
  });

  // Row 4.1 ceiling: only the newest goal block stays in the context a model request carries.
  pi.on("context", async (event) => {
    const g = goal();
    const seen: number[] = [];
    event.messages.forEach((m, i) => {
      const msg = m as { customType?: string };
      if (msg && msg.customType === GOAL_BLOCK_CUSTOM_TYPE) seen.push(i);
    });
    if (seen.length === 0) return undefined;
    const keep = g ? seen[seen.length - 1] : -1;
    const drop = new Set(seen.filter((i) => i !== keep));
    return { messages: event.messages.filter((_, i) => !drop.has(i)) };
  });

  // Row 6.3: the agent records evidence, a blocker, a wait or a closure claim with marker lines in its own
  // answer text. A claim without the missing piece is refused here and the goal stays open.
  // Row 6.5: the agent marker is read before the focused-goal check, because the marker is how an agent
  // opens the first goal of this conversation. GOAL-OPEN: takes effect only while no goal is open, so an
  // agent that echoes the marker legend cannot stack goals.
  pi.on("turn_end", async (event, ctx) => {
    const nowIso = iso();
    const content = (event.message as { content?: unknown } | undefined)?.content;
    const parts: string[] = [];
    if (typeof content === "string") parts.push(content);
    else if (Array.isArray(content)) {
      for (const block of content) {
        const b = block as { type?: unknown; text?: unknown };
        if (b && b.type === "text" && typeof b.text === "string") parts.push(b.text);
      }
    }
    const found = readMarkers(parts.join("\n"));
    const openGoals = state.goals.filter((x) => x.status === GOAL_STATUS_ACTIVE || x.status === GOAL_STATUS_PAUSED);
    if (found.open && openGoals.length === 0) {
      const openedByAgent = newGoal(found.open, nowIso, {
        continuations: envContinuationLimit(),
        wallSeconds: envWallSecondsLimit(),
      });
      state.goals.push(openedByAgent);
      state.focusedGoalId = openedByAgent.id;
      persist(ctx, "agent-open", { objective: openedByAgent.objective, budget: openedByAgent.budget });
      say(ctx, "pibot goal " + openedByAgent.id + " opened by the agent: " + openedByAgent.objective + " (" + budgetWords(openedByAgent.budget) + ")", "info");
      showGoal(ctx);
    }
    const g = goal();
    if (!g || g.status !== GOAL_STATUS_ACTIVE) return undefined;
    // Row 5.5: for a goal an apply act opened, the task file is the progress this goal measures. A drop in
    // open rows is recorded evidence, and it is also what keeps the no-progress guard from firing.
    if (typeof g.source === "string" && g.source !== "") {
      const counts = readTaskCounts(g.source);
      if (counts) {
        const before = typeof g.openRows === "number" ? g.openRows : counts.open;
        const evidence = progressEvidence(before, counts.open);
        g.openRows = counts.open;
        if (evidence) {
          g.evidence = g.evidence.concat([evidence]);
          g.noProgressStreak = 0;
          g.revision += 1;
          progressSinceContinuation = true;
          persist(ctx, "task-progress", { openRows: counts.open, closedRows: counts.done, evidence });
        }
      }
    }
    const results = Array.isArray(event.toolResults) ? event.toolResults : [];
    if (results.length > 0) {
      progressSinceContinuation = true;
      g.noProgressStreak = 0;
    }
    let moved = false;
    if (found.evidence.length > 0) {
      g.evidence = g.evidence.concat(found.evidence);
      g.revision += 1;
      moved = true;
    }
    if (found.blocker) {
      g.blocker = found.blocker;
      g.revision += 1;
      moved = true;
    }
    if (found.wait) {
      g.blocker = normalizeWait(found.wait);
      pauseGoal(g, PAUSE_WAITS);
      moved = true;
      say(ctx, "pibot goal " + g.id + " paused (waits-for-the-person): " + g.blocker, "info");
    }
    if (found.claim) {
      const res = closeGoal(g, GOAL_STATUS_ACHIEVED, "");
      if (res.ok) {
        say(ctx, "pibot goal " + g.id + " closed as achieved on recorded evidence", "info");
      } else {
        say(ctx, "pibot " + (res.refusal || "closure refused"), "warning");
      }
      moved = true;
    }
    if (moved) persist(ctx, "turn", { evidence: g.evidence.length, status: g.status });
    else showGoal(ctx);
    return undefined;
  });
  // Row 5.3. A question the agent put to the reader is a wait the goal can name by itself: in this host a
  // question is a tool call named ask_user_question. The pause happens before the tool runs, so the settle
  // boundary that follows it requests nothing, and the answer resumes the goal.
  pi.on("tool_call", async (event, ctx) => {
    const g = goal();
    const blocker = questionPause(g, event.toolName, event.input);
    if (!g || blocker === null || blocker === "") return undefined;
    g.blocker = blocker;
    g.waitSource = QUESTION_TOOL_NAME;
    pauseGoal(g, PAUSE_WAITS);
    persist(ctx, "question-wait", { tool: event.toolName, blocker });
    say(ctx, "pibot goal " + g.id + " paused (waits-for-the-person): the agent asked the reader - " + blocker, "info");
    showGoal(ctx);
    return undefined;
  });

  // The answer to that question is the resume. No word matching is needed on this route: the tool result is
  // the fact that the question stopped waiting.
  pi.on("tool_result", async (event, ctx) => {
    const g = goal();
    const result = questionResult(event.content, event.isError === true);
    const res = questionResume(g, event.toolName, result);
    if (res.action === "none" || !g) return undefined;
    if (res.action === "keep-paused") {
      persist(ctx, "question-refused", { tool: event.toolName, blocker: g.blocker, result: result.text });
      say(ctx, "pibot goal " + g.id + " stays paused (waits-for-the-person): " + res.why, "warning");
      return undefined;
    }
    const done = resumeGoal(g, iso());
    if (!done.ok) {
      say(ctx, "pibot " + (done.refusal || "resume refused"), "warning");
      return undefined;
    }
    g.waitSource = null;
    persist(ctx, "question-answered", { tool: event.toolName, why: res.why });
    say(ctx, "pibot goal " + g.id + " resumed: " + res.why, "info");
    showGoal(ctx);
    return undefined;
  });

  // An aborted run pauses the goal and claims nothing (spec scenario: a continuation lost to an abort).
  pi.on("agent_end", async (event, ctx) => {
    const g = goal();
    if (!g) return undefined;
    const messages = Array.isArray(event.messages) ? event.messages : [];
    const aborted = messages.some((m) => {
      const msg = m as { role?: unknown; stopReason?: unknown };
      return msg && msg.role === "assistant" && msg.stopReason === "aborted";
    });
    if (aborted) {
      pauseGoal(g, PAUSE_ABORTED);
      persist(ctx, "pause", { reason: PAUSE_ABORTED });
      say(ctx, "pibot goal " + g.id + " paused (aborted): the run ended before its work finished", "warning");
    }
    return undefined;
  });

  // Rows 6.1, 6.2, 6.3 and 6.4: the settle boundary. The pair is the follow-up message that carries the block,
  // then the continuation request. One continuation per settle boundary, under a budget, never a loop.
  pi.on("agent_before_settle", async (event, ctx) => {
    const nowIso = iso();
    const g = goal();
    if (!g) {
      showGoal(ctx);
      return undefined;
    }
    if (g.status !== GOAL_STATUS_ACTIVE) {
      showGoal(ctx);
      return undefined;
    }
    const left = budgetLeft(g, nowIso);
    // Row 6.5: a null limit is no limit, so a guard cannot fire on it. A number an environment value put
    // back is read as a real limit.
    const spentContinuations = left.continuations !== null && left.continuations <= 0;
    const spentWall = left.wallSeconds !== null && left.wallSeconds <= 0;
    if (spentContinuations || spentWall) {
      pauseGoal(g, PAUSE_BUDGET);
      persist(ctx, "pause", { reason: PAUSE_BUDGET, whatRemains: g.objective });
      const wrap = "pibot goal " + g.id + " budget spent. The goal stays open with this still undone: " + g.objective + " (used " + usedWords(g.budget) + ").";
      say(ctx, wrap, "warning");
      try {
        pi.sendMessage({ customType: GOAL_ENTRY_TYPE, content: wrap, display: true }, { triggerTurn: false });
      } catch {}
      return undefined;
    }
    const noProgressLimit = defaultNoProgressLimit();
    if (!progressSinceContinuation && noProgressLimit !== null) g.noProgressStreak += 1;
    if (noProgressLimit !== null && g.noProgressStreak >= noProgressLimit) {
      pauseGoal(g, PAUSE_NO_PROGRESS);
      persist(ctx, "pause", { reason: PAUSE_NO_PROGRESS, streak: g.noProgressStreak });
      say(ctx, "pibot goal " + g.id + " paused (no-progress): " + g.noProgressStreak + " continuations in a row produced no recorded state change", "warning");
      return undefined;
    }
    g.budget.continuationsUsed += 1;
    g.lastContinuationAt = nowIso;
    progressSinceContinuation = false;
    continuationInFlight = false;
    persist(ctx, "continuation", { used: g.budget.continuationsUsed, limit: g.budget.continuationLimit });
    say(ctx, "pibot goal " + g.id + ": the system continues on its own (" + usedWords(g.budget) + ")", "info");
    pi.sendUserMessage(renderContinuationBlock(g, nowIso), { deliverAs: "followUp" });
    return { continue: true } as never;
  });
}
