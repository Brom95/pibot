// Goal state store. OpenSpec change goal-extension-carries-long-runs, rows 3.1 and 3.2.
// The state lives outside the transcript on purpose. A compaction shortens the transcript, and a restart ends
// the process. Neither one may remove the criterion of the task, so the criterion is not transcript text.
// One file per conversation, mode 0600, an append-only history, and a revision compare-and-set that refuses a
// stale write when two pi processes for one conversation reach the same file.

import { appendFileSync, existsSync, mkdirSync, readFileSync, renameSync, statSync, writeFileSync } from "node:fs";
import { homedir } from "node:os";
import { join } from "node:path";

export const STATE_SCHEMA_VERSION = 1;
export const STATE_FILE_MODE = 0o600;

export interface GoalBudget {
  // A null limit means no limit: the goal keeps being continued until a person pauses it, a closure
  // closes it, or the run is aborted. The Master took the limits out on 2026-11-05 (row 6.5); an
  // environment value puts a number back.
  continuationLimit: number | null;
  continuationsUsed: number;
  wallSecondsLimit: number | null;
  activatedAt: string;
}

export interface Goal {
  id: string;
  objective: string;
  status: string;
  pauseReason: string | null;
  revision: number;
  evidence: string[];
  blocker: string | null;
  // Names the route that recorded the wait: "ask_user_question" when a question the agent put to the
  // reader paused the goal (row 5.3), null for a wait a reader or a marker named.
  waitSource?: string | null;
  // The task file an apply act opened this goal on, and the open-row count read at the last turn boundary.
  // Both are null for a goal a reader opened by hand (rows 5.4 and 5.5).
  source?: string | null;
  openRows?: number | null;
  budget: GoalBudget;
  noProgressStreak: number;
  createdAt: string;
  lastContinuationAt: string | null;
}

export interface GoalState {
  schemaVersion: number;
  conversationId: string;
  revision: number;
  updatedAt: string;
  focusedGoalId: string;
  goals: Goal[];
}

// The state home follows the pi agent directory: PI_CODING_AGENT_DIR, then ~/.pi/agent. The pi-kernel rows 2.2
// and 2.4 move that home, and this is the one function that has to move with it.
export function goalStateDir(): string {
  const override = process.env.PIBOT_GOAL_STATE_DIR;
  if (typeof override === "string" && override.trim() !== "") return override.trim();
  const fromEnv = process.env.PI_CODING_AGENT_DIR;
  const root = typeof fromEnv === "string" && fromEnv.trim() !== "" ? fromEnv.trim() : join(homedir(), ".pi", "agent");
  return join(root, "pibot", "goals");
}

function safePart(value: string): string {
  return value.replace(/[^A-Za-z0-9._-]/g, "_").slice(0, 96);
}

export function statePath(conversationId: string): string {
  return join(goalStateDir(), "goal-" + safePart(conversationId) + ".json");
}

export function historyPath(conversationId: string): string {
  return join(goalStateDir(), "goal-" + safePart(conversationId) + ".history.jsonl");
}

export function emptyState(conversationId: string, now: string): GoalState {
  return {
    schemaVersion: STATE_SCHEMA_VERSION,
    conversationId,
    revision: 0,
    updatedAt: now,
    focusedGoalId: "",
    goals: [],
  };
}

export interface LoadResult {
  state: GoalState;
  restored: boolean;
  error: string | null;
}

export function loadState(conversationId: string, now: string): LoadResult {
  const path = statePath(conversationId);
  if (!existsSync(path)) return { state: emptyState(conversationId, now), restored: false, error: null };
  try {
    const raw = JSON.parse(readFileSync(path, "utf8")) as GoalState;
    if (!raw || !Array.isArray(raw.goals)) {
      return { state: emptyState(conversationId, now), restored: false, error: "unreadable goal state file" };
    }
    return { state: raw, restored: true, error: null };
  } catch (error) {
    return { state: emptyState(conversationId, now), restored: false, error: String(error).slice(0, 200) };
  }
}

export interface SaveResult {
  ok: boolean;
  error: string | null;
  diskRevision: number;
}

// Compare-and-set. The write lands only when the file on disk still carries the revision the writer read. A
// higher revision on disk means another process moved the goal first, and that writer keeps its own state.
export function saveState(conversationId: string, state: GoalState, expectedRevision: number, now: string): SaveResult {
  const path = statePath(conversationId);
  mkdirSync(goalStateDir(), { recursive: true });
  let diskRevision = 0;
  if (existsSync(path)) {
    try {
      const onDisk = JSON.parse(readFileSync(path, "utf8")) as GoalState;
      diskRevision = typeof onDisk.revision === "number" ? onDisk.revision : 0;
    } catch {
      diskRevision = 0;
    }
  }
  if (diskRevision > expectedRevision) {
    return {
      ok: false,
      error: "stale write refused: the file carries revision " + diskRevision + " and this writer holds " + expectedRevision,
      diskRevision,
    };
  }
  const next: GoalState = { ...state, schemaVersion: STATE_SCHEMA_VERSION, conversationId, updatedAt: now };
  const body = JSON.stringify(next, null, 2) + "\n";
  const tmp = path + ".tmp-" + process.pid;
  writeFileSync(tmp, body, { mode: STATE_FILE_MODE });
  renameSync(tmp, path);
  try {
    const info = statSync(path);
    if ((info.mode & 0o777) !== STATE_FILE_MODE) {
      // The mode is verified on the file, not only asked for: a umask can narrow a request but never widen it.
      writeFileSync(path, body, { mode: STATE_FILE_MODE });
    }
  } catch {}
  return { ok: true, error: null, diskRevision };
}

export function appendHistory(conversationId: string, event: Record<string, unknown>): void {
  mkdirSync(goalStateDir(), { recursive: true });
  appendFileSync(historyPath(conversationId), JSON.stringify(event) + "\n", { mode: STATE_FILE_MODE });
}
