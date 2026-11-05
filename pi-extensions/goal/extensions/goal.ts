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

  function showGoal(ctx: ExtensionContext): void {
    try {
      ctx.ui.setStatus(STATUS_KEY, statusLine(goal(), iso()));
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
    description: "Goal of this conversation: /goal <objective> | show | pause | resume | focus <id> | evidence <fact> | wait <what> | close achieved <evidence> | close unmet <blocker>",
    handler: async (args, ctx) => {
      ensureLoaded(ctx, "command");
      handleAct(parseGoalAct("/goal " + (args || "")), ctx, "reader-command");
    },
  });

  function handleAct(act: { kind: string; argument: string } | null, ctx: ExtensionContext, source: string): void {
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
    if (act.kind === "close-achieved" || act.kind === "close-unmet") {
      const status = act.kind === "close-achieved" ? GOAL_STATUS_ACHIEVED : GOAL_STATUS_UNMET;
      const res = closeGoal(g, status, act.argument);
      if (!res.ok) {
        say(ctx, "pibot " + (res.refusal || "closure refused"), "warning");
        showGoal(ctx);
        return;
      }
      persist(ctx, "close", { source, status });
      say(ctx, "pibot goal " + g.id + " closed as " + status + (g.blocker ? " - blocker: " + g.blocker : ""), "info");
      return;
    }
    say(ctx, "pibot goal: close refused - write close achieved <evidence> or close unmet <blocker>", "warning");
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
      handleAct(act, ctx, "reader-input");
      return { action: "handled" };
    }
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
  pi.on("turn_end", async (event, ctx) => {
    const g = goal();
    if (!g) return undefined;
    const results = Array.isArray(event.toolResults) ? event.toolResults : [];
    if (results.length > 0) {
      progressSinceContinuation = true;
      g.noProgressStreak = 0;
    }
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
    if (left.continuations <= 0 || left.wallSeconds <= 0) {
      pauseGoal(g, PAUSE_BUDGET);
      persist(ctx, "pause", { reason: PAUSE_BUDGET, whatRemains: g.objective });
      const wrap = "pibot goal " + g.id + " budget spent. The goal stays open with this still undone: " + g.objective + " (used " + g.budget.continuationsUsed + " of " + g.budget.continuationLimit + " continuations).";
      say(ctx, wrap, "warning");
      try {
        pi.sendMessage({ customType: GOAL_ENTRY_TYPE, content: wrap, display: true }, { triggerTurn: false });
      } catch {}
      return undefined;
    }
    if (!progressSinceContinuation) g.noProgressStreak += 1;
    if (g.noProgressStreak >= defaultNoProgressLimit()) {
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
    say(ctx, "pibot goal " + g.id + ": the system continues on its own (" + g.budget.continuationsUsed + " of " + g.budget.continuationLimit + " continuations used)", "info");
    pi.sendUserMessage(renderContinuationBlock(g, nowIso), { deliverAs: "followUp" });
    return { continue: true } as never;
  });
}
