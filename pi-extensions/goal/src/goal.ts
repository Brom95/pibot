// Goal shape, its limits and the closure guard. OpenSpec change goal-extension-carries-long-runs, rows 2.1,
// 4.2, 6.2 and 6.3. These names live only in this extension: pi has no goal facade, so under the project rule
// of 2026-11-05 no centre package may name them.

import { existsSync, readFileSync } from "node:fs";
import { join } from "node:path";
import type { Goal } from "./state.ts";

export const GOAL_STATUS_ACTIVE = "active";
export const GOAL_STATUS_PAUSED = "paused";
export const GOAL_STATUS_ACHIEVED = "achieved";
export const GOAL_STATUS_UNMET = "unmet";

export const PAUSE_WAITS = "waits-for-the-person";
// A reader pause is a person act, not a limit. It gets its own reason so the status line never says the
// goal waits for a person when the person only asked it to stop.
export const PAUSE_BY_READER = "paused-by-the-reader";
export const PAUSE_NO_PROGRESS = "no-progress";
export const PAUSE_BUDGET = "budget-spent";
export const PAUSE_ABORTED = "aborted";

// The numbers row 6.2 measured. They are no longer defaults (row 6.5 took the limits out): they are the
// record of the window that produced them, and an environment value is what puts a number back.
export const DEFAULT_CONTINUATION_LIMIT = 4;
export const DEFAULT_WALL_SECONDS_LIMIT = 900;
export const NO_PROGRESS_LIMIT = 2;

// Limits are off unless a number is asked for: no default limit exists any more (row 6.5, the Master
// decision of 2026-11-05). An environment value is the way to put a number back, and it is also what
// makes a guard measurable in a short window.
export function defaultContinuationLimit(): number | null {
  return envContinuationLimit();
}

export function defaultWallSecondsLimit(): number | null {
  return envWallSecondsLimit();
}

export function defaultNoProgressLimit(): number | null {
  const raw = process.env.PIBOT_GOAL_NO_PROGRESS_LIMIT;
  if (typeof raw !== "string" || raw.trim() === "") return null;
  const value = Number(raw);
  return Number.isFinite(value) && value >= 0 ? Math.floor(value) : null;
}

// The override read on its own, so a goal an apply act opened can take its budget from the environment
// instead of from the task-row tier. No override answers as null, and then the tier decides.
export function envContinuationLimit(): number | null {
  const raw = process.env.PIBOT_GOAL_CONTINUATION_LIMIT;
  if (typeof raw !== "string" || raw.trim() === "") return null;
  const value = Number(raw);
  return Number.isFinite(value) && value >= 0 ? Math.floor(value) : null;
}

export function envWallSecondsLimit(): number | null {
  const raw = process.env.PIBOT_GOAL_WALL_SECONDS_LIMIT;
  if (typeof raw !== "string" || raw.trim() === "") return null;
  const value = Number(raw);
  return Number.isFinite(value) && value >= 0 ? Math.floor(value) : null;
}


export const OBJECTIVE_MAX_CHARS = 400;
export const BLOCK_CHAR_CEILING = 900;

// A continuation carries the block. The marker is how the extension recognises its own message again, so it
// never reads as a reader act (row 6.4, measured loop at 10:06:33 to 10:06:43 in the probe).
export const CONTINUATION_MARKER = "[PIBOT-GOAL-CONTINUATION]";
export const GOAL_BLOCK_HEAD = "[PIBOT GOAL";
export const EVIDENCE_MARKER = "GOAL-EVIDENCE:";
export const CLAIM_MARKER = "GOAL-CLAIM-ACHIEVED";
export const BLOCKER_MARKER = "GOAL-BLOCKER:";
export const WAIT_MARKER = "GOAL-WAIT-FOR:";
// The agent route to a goal: the agent names the objective in its own answer and the extension opens
// the goal. Row 6.5 - the Master decision of 2026-11-05 that the agent may start a goal itself.
export const OPEN_MARKER = "GOAL-OPEN:";

let counter = 0;

export function newGoalId(now: string): string {
  counter += 1;
  return "g" + now.replace(/[^0-9]/g, "").slice(-10) + "-" + counter;
}

export interface GoalLimits {
  continuations?: number;
  wallSeconds?: number;
}

export function newGoal(objective: string, now: string, limits?: GoalLimits): Goal {
  return {
    id: newGoalId(now),
    objective: objective.trim().slice(0, OBJECTIVE_MAX_CHARS),
    status: GOAL_STATUS_ACTIVE,
    pauseReason: null,
    revision: 1,
    evidence: [],
    blocker: null,
    budget: {
      continuationLimit: limits?.continuations ?? defaultContinuationLimit(),
      continuationsUsed: 0,
      wallSecondsLimit: limits?.wallSeconds ?? defaultWallSecondsLimit(),
      activatedAt: now,
    },
    noProgressStreak: 0,
    createdAt: now,
    lastContinuationAt: null,
  };
}

export interface GoalStateLike {
  goals: Goal[];
  focusedGoalId: string;
}

export function focusedGoal(state: GoalStateLike): Goal | null {
  const found = state.goals.find((g) => g.id === state.focusedGoalId);
  if (found) return found;
  const open = state.goals.filter((g) => g.status === GOAL_STATUS_ACTIVE || g.status === GOAL_STATUS_PAUSED);
  return open.length > 0 ? open[open.length - 1] : null;
}

export function secondsSince(iso: string, now: string): number {
  const a = Date.parse(iso);
  const b = Date.parse(now);
  if (!Number.isFinite(a) || !Number.isFinite(b)) return 0;
  return Math.max(0, Math.round((b - a) / 1000));
}

export interface BudgetLeft {
  // null means no limit, and a guard that meets null does not fire (row 6.5).
  continuations: number | null;
  wallSeconds: number | null;
}

export function budgetLeft(goal: Goal, now: string): BudgetLeft {
  const used = secondsSince(goal.budget.activatedAt, now);
  const continuations = goal.budget.continuationLimit === null
    ? null
    : Math.max(0, goal.budget.continuationLimit - goal.budget.continuationsUsed);
  const wallSeconds = goal.budget.wallSecondsLimit === null ? null : Math.max(0, goal.budget.wallSecondsLimit - used);
  return { continuations, wallSeconds };
}

// The block that opens a turn: a fixed compact shape with a character ceiling, not a growing text.
export function renderGoalBlock(goal: Goal, now: string): string {
  const left = budgetLeft(goal, now);
  const lines = [
    GOAL_BLOCK_HEAD + " " + goal.id + "]",
    "objective: " + goal.objective,
    "status: " + goal.status + (goal.pauseReason ? " (" + goal.pauseReason + ")" : ""),
    left.continuations === null && left.wallSeconds === null
      ? "budget: none - no limit, the goal runs until a person, a closure or an abort stops it"
      : "budget left: " + (left.continuations === null ? "no continuation limit" : left.continuations + " continuations") + ", " + (left.wallSeconds === null ? "no wall limit" : left.wallSeconds + " s"),
  ];
  if (goal.source) {
    const rows = typeof goal.openRows === "number" ? goal.openRows : -1;
    lines.push("task file: " + goal.source + (rows >= 0 ? " | open rows " + rows : " | open rows unknown"));
  }
  if (goal.evidence.length > 0) lines.push("evidence: " + goal.evidence.slice(-3).join(" | "));
  if (goal.blocker) lines.push("blocker: " + goal.blocker);
  lines.push("close rule: achieved needs recorded evidence, unmet needs a named blocker.");
  lines.push("markers: " + EVIDENCE_MARKER + " <fact you checked>, " + CLAIM_MARKER + " to claim closure, " + BLOCKER_MARKER + " <what blocks you>, " + WAIT_MARKER + " <what you wait for>, " + OPEN_MARKER + " <objective> when no goal is open.");
  const text = lines.join("\n");
  return text.length <= BLOCK_CHAR_CEILING ? text : text.slice(0, BLOCK_CHAR_CEILING);
}

export function renderContinuationBlock(goal: Goal, now: string): string {
  const step = "State one concrete next step, do that step, then record evidence or a blocker.";
  return CONTINUATION_MARKER + "\n" + renderGoalBlock(goal, now) + "\n" + step;
}

export interface GoalAct {
  kind: string;
  argument: string;
}

// Rows 5.4 and 5.5: the OpenSpec apply act as a goal trigger, and its task file as the budget and the
// progress signal. The pi processing order puts the input event on the raw text before a prompt template
// expands (docs/extensions.md:1114-1119, event.text is raw), so the apply template name arrives here as
// plain text. The openspec CLI offers no apply command and no hook (openspec --help, 11:16 UTC), so this
// is the only place the act can be seen.
export const APPLY_COMMAND = "/opsx-apply";
export const TASK_ROW_OPEN = "- [ ] ";
export const TASK_ROW_DONE = "- [x] ";

// The change the apply act names, or null when it names nothing usable. A flag (--store x) is not a name.
export function parseApplyAct(text: string): string | null {
  const trimmed = (text || "").trim();
  if (trimmed.toLowerCase().indexOf(APPLY_COMMAND) !== 0) return null;
  const rest = trimmed.slice(APPLY_COMMAND.length).trim();
  if (rest === "") return null;
  const parts = rest.split(/\s+/);
  const name = parts[0];
  if (name === "" || name.indexOf("-") === 0) return null;
  if (!/^[A-Za-z0-9._-]+$/.test(name)) return null;
  return name;
}

export function tasksPathFor(cwd: string, change: string): string {
  return join(cwd, "openspec", "changes", change, "tasks.md");
}

export interface TaskCounts {
  path: string;
  open: number;
  done: number;
}

// The same criterion this project uses to close a run: an open row is a line that starts with the open-task
// marker (AGENTS.md, "A run closes only when the change closes"). Null when the file does not exist, which
// is the answer to "this apply names no change I can see".
export function readTaskCounts(path: string): TaskCounts | null {
  if (!existsSync(path)) return null;
  let text = "";
  try {
    text = readFileSync(path, "utf8");
  } catch {
    return null;
  }
  let open = 0;
  let done = 0;
  for (const line of text.split("\n")) {
    const trimmed = line.trimStart();
    if (trimmed.indexOf(TASK_ROW_OPEN) === 0) open += 1;
    else if (trimmed.indexOf(TASK_ROW_DONE) === 0) done += 1;
  }
  return { path, open, done };
}

// The budget is taken from the size of the work, not from a constant. The environment override still wins
// inside newGoal, so a short measurement window can force a smaller number.

// A drop in open rows is the progress this goal measures. The evidence names both counts so a reader can
// retrace it. No change, no evidence.
export function progressEvidence(before: number, after: number): string | null {
  if (after >= before) return null;
  return "task rows closed: open " + before + " -> open " + after;
}

export function parseGoalAct(text: string): GoalAct | null {
  const trimmed = (text || "").trim();
  if (!trimmed.startsWith("/goal")) return null;
  const rest = trimmed.slice(5).trim();
  if (rest === "" || rest === "show") return { kind: "show", argument: "" };
  const verb = rest.split(/\s+/)[0].toLowerCase();
  const argument = rest.slice(verb.length).trim();
  if (verb === "pause") return { kind: "pause", argument };
  if (verb === "resume") return { kind: "resume", argument };
  if (verb === "focus") return { kind: "focus", argument };
  if (verb === "evidence") return { kind: "evidence", argument };
  if (verb === "wait") return { kind: "wait", argument };
  if (verb === "close") {
    const mode = argument.split(/\s+/)[0].toLowerCase();
    if (mode === "achieved") return { kind: "close-achieved", argument: argument.slice(mode.length).trim() };
    if (mode === "unmet") return { kind: "close-unmet", argument: argument.slice(mode.length).trim() };
    return { kind: "close-unknown", argument };
  }
  return { kind: "open", argument: rest };
}

export interface ClosureResult {
  ok: boolean;
  refusal: string | null;
}

// The closure guard: a claim that lacks the missing piece is refused, the refusal names the missing piece, and
// the goal stays open. A closed goal cannot be reopened.
export function closeGoal(goal: Goal, status: string, detail: string): ClosureResult {
  if (goal.status === GOAL_STATUS_ACHIEVED || goal.status === GOAL_STATUS_UNMET) {
    return { ok: false, refusal: "goal " + goal.id + " is closed as " + goal.status + " and cannot be reopened" };
  }
  if (status === GOAL_STATUS_ACHIEVED) {
    const evidence = goal.evidence.concat(detail && detail.trim() !== "" ? [detail.trim()] : []);
    if (evidence.length === 0) {
      return {
        ok: false,
        refusal: "closure refused: achieved needs evidence recorded in the goal, and goal " + goal.id + " records none",
      };
    }
    goal.evidence = evidence;
    goal.status = GOAL_STATUS_ACHIEVED;
    goal.pauseReason = null;
    goal.revision += 1;
    return { ok: true, refusal: null };
  }
  if (status === GOAL_STATUS_UNMET) {
    const blocker = (detail || goal.blocker || "").trim();
    if (blocker === "") {
      return {
        ok: false,
        refusal: "closure refused: unmet needs a named blocker, and goal " + goal.id + " names none",
      };
    }
    goal.blocker = blocker;
    goal.status = GOAL_STATUS_UNMET;
    goal.pauseReason = null;
    goal.revision += 1;
    return { ok: true, refusal: null };
  }
  return { ok: false, refusal: "closure refused: unknown closing status " + status };
}

// Row 5.3. A question the agent put to the reader is a wait the goal can name without being told: in this
// host a question is a tool call, and the tool name is read from the installed ask-user-question extension
// (ask-user-question.ts:86, ASK_USER_QUESTION_TOOL_NAME). If that extension is not loaded, no wait is
// recognised and the route does not exist - stated as a limit, not guessed at.
export const QUESTION_TOOL_NAME = "ask_user_question";

export function questionWaitText(input: unknown): string {
  const data = input as { questions?: unknown } | undefined;
  const list = Array.isArray(data?.questions) ? data.questions : [];
  for (const item of list) {
    const q = item as { question?: unknown; header?: unknown };
    const text = typeof q?.question === "string" ? q.question.trim() : "";
    const short = typeof q?.header === "string" ? q.header.trim() : "";
    const chosen = text !== "" ? text : short;
    if (chosen !== "") return chosen.slice(0, 160);
  }
  return "";
}

// A question pauses an active goal only. A closed goal, a goal that is already paused, and a call of any
// other tool are none of this business.
export function questionPause(goal: Goal | null, toolName: string, input: unknown): string | null {
  if (toolName !== QUESTION_TOOL_NAME) return null;
  if (!goal || goal.status !== GOAL_STATUS_ACTIVE) return null;
  const text = questionWaitText(input);
  return text === "" ? null : text;
}

export interface QuestionResume {
  action: string;
  why: string;
}

export interface QuestionResult {
  answered: boolean;
  refused: boolean;
  text: string;
}

// The two envelope texts the question act itself spells, read in the installed package source:
// tool/response-envelope.ts:9-11 - DECLINE_MESSAGE "User declined to answer questions", ENVELOPE_PREFIX
// "User has answered your questions:". The Master ruled on 2026-11-05 (row 5.7) that a refusal is not an
// answer, so only the answered envelope clears the wait. Anything the reading does not recognise holds the
// goal paused: the conservative side of the ruling, named rather than guessed at.
export const QUESTION_DECLINE_TEXT = "User declined to answer questions";
export const QUESTION_ANSWER_PREFIX = "User has answered your questions:";

export function questionResultText(content: unknown): string {
  if (typeof content === "string") return content.slice(0, 300);
  const list = Array.isArray(content) ? content : [];
  const parts: string[] = [];
  for (const block of list) {
    const b = block as { type?: unknown; text?: unknown };
    if (b && b.type === "text" && typeof b.text === "string") parts.push(b.text);
  }
  return parts.join(" ").slice(0, 300);
}

export function questionResult(content: unknown, isError: boolean): QuestionResult {
  const text = questionResultText(content);
  if (isError) return { answered: false, refused: true, text };
  if (text.indexOf(QUESTION_ANSWER_PREFIX) >= 0) return { answered: true, refused: false, text };
  return { answered: false, refused: true, text };
}

// Only a wait this route recorded is read here; a wait a reader or a marker named keeps its own resume rule
// (D7). An answer resumes. A refusal, a decline or an unrecognised result holds the pause and names why.
export function questionResume(goal: Goal | null, toolName: string, result: QuestionResult): QuestionResume {
  if (toolName !== QUESTION_TOOL_NAME) return { action: "none", why: "" };
  if (!goal) return { action: "none", why: "" };
  if (goal.status !== GOAL_STATUS_PAUSED || goal.pauseReason !== PAUSE_WAITS || goal.waitSource !== QUESTION_TOOL_NAME) {
    return { action: "none", why: "" };
  }
  if (!result.answered) {
    const why = result.text.indexOf(QUESTION_DECLINE_TEXT) >= 0
      ? "the reader refused the question, so the wait is not cleared"
      : "the question ended with no answer the reading recognises, so the wait is not cleared";
    return { action: "keep-paused", why };
  }
  return { action: "resume", why: "the reader answered the question the goal was waiting for" };
}

export function pauseGoal(goal: Goal, reason: string): void {
  if (goal.status === GOAL_STATUS_ACHIEVED || goal.status === GOAL_STATUS_UNMET) return;
  goal.status = GOAL_STATUS_PAUSED;
  goal.pauseReason = reason;
  goal.revision += 1;
}

export function resumeGoal(goal: Goal, now: string): ClosureResult {
  if (goal.status === GOAL_STATUS_ACHIEVED || goal.status === GOAL_STATUS_UNMET) {
    return { ok: false, refusal: "goal " + goal.id + " is closed as " + goal.status + " and cannot be resumed" };
  }
  goal.status = GOAL_STATUS_ACTIVE;
  goal.pauseReason = null;
  goal.noProgressStreak = 0;
  goal.budget.continuationsUsed = 0;
  goal.budget.activatedAt = now;
  goal.revision += 1;
  return { ok: true, refusal: null };
}

export interface MarkerFindings {
  evidence: string[];
  claim: boolean;
  blocker: string | null;
  wait: string | null;
  open: string | null;
}

export function readMarkers(text: string): MarkerFindings {
  const out: MarkerFindings = { evidence: [], claim: false, blocker: null, wait: null, open: null };
  for (const line of (text || "").split("\n")) {
    const t = line.trim();
    if (t.startsWith(EVIDENCE_MARKER)) {
      const value = t.slice(EVIDENCE_MARKER.length).trim();
      if (value !== "") out.evidence.push(value.slice(0, 300));
    } else if (t.startsWith(BLOCKER_MARKER)) {
      const value = t.slice(BLOCKER_MARKER.length).trim();
      if (value !== "") out.blocker = value.slice(0, 300);
    } else if (t.startsWith(WAIT_MARKER)) {
      const value = t.slice(WAIT_MARKER.length).trim();
      if (value !== "") out.wait = value.slice(0, 300);
    } else if (t.startsWith(OPEN_MARKER)) {
      const value = t.slice(OPEN_MARKER.length).trim();
      if (value !== "" && out.open === null) out.open = value.slice(0, OBJECTIVE_MAX_CHARS);
    } else if (t.includes(CLAIM_MARKER)) {
      out.claim = true;
    }
  }
  return out;
}

// Row 5.2. A waiting goal is cleared by an answer that names the wait it recorded. The rule is a name match
// on the recorded wait text, and its weakness is stated in design: it compares the words, not the meaning.
// The vocabulary of the wait rule. Words shorter than three characters and the stop words below carry no
// name, so they cannot clear a wait on their own.
const WAIT_STOP_WORDS = ["the", "that", "this", "with", "from", "into", "onto", "over", "then", "than", "them", "they", "their", "your", "ours", "of", "to", "and", "or", "in", "on", "is", "are", "was", "it", "as", "by", "be", "will", "would", "should", "could", "when", "what", "which", "who", "how", "me", "we", "you", "he", "she", "for"];

function significantWords(text: string): string[] {
  return text.toLowerCase().split(" ").map((word) => word.replace(/[^a-z0-9]/g, "")).filter((word) => word.length >= 3 && WAIT_STOP_WORDS.indexOf(word) < 0);
}

// Two words name the same thing when one is a prefix of the other and the shorter one has three characters
// or more: "pick" names "picks", "route" names "routes". That is how an answer in a different inflection
// still clears the wait it answers.
function wordNamesSame(a: string, b: string): boolean {
  const short = a.length <= b.length ? a : b;
  const long = a.length <= b.length ? b : a;
  return short.length >= 3 && long.indexOf(short) === 0;
}

// A wait act written as "wait for the master to pick a route" records the thing the goal waits for, not the
// whole sentence: the leading "for" is dropped so a later answer can name the same thing.
export function normalizeWait(text: string): string {
  const parts = (text || "").trim().split(" ").filter((part) => part !== "");
  if (parts.length > 1 && parts[0].toLowerCase().replace(/[^a-z0-9]/g, "") === "for") parts.shift();
  return parts.join(" ");
}

export function answerClearsWait(text: string, wait: string | null): boolean {
  const wanted = (wait || "").trim();
  if (wanted === "") return false;
  const message = (text || "").trim();
  if (message === "") return false;
  if (message.toLowerCase().indexOf(wanted.toLowerCase()) >= 0) return true;
  const recorded = significantWords(wanted);
  if (recorded.length === 0) return false;
  const said = significantWords(message);
  if (said.length === 0) return false;
  // Every significant word the goal recorded has to appear in the message. One common word never clears a
  // wait. The rule is still a name match: it reads the words the person wrote, not the meaning of the answer.
  for (const word of recorded) {
    if (!said.some((other) => wordNamesSame(word, other))) return false;
  }
  return true;
}
// The status text stays stable while a turn runs: it names the goal, its status and the continuation count,
// and it leaves the wall clock out. The daemon turns every change of this text into a report block, so a
// text that moves every second would multiply chat messages (measured: 6 status changes in one harness run).
export function statusLine(goal: Goal | null, now: string): string | null {
  if (!goal) return null;
  if (goal.status === GOAL_STATUS_ACHIEVED || goal.status === GOAL_STATUS_UNMET) return null;
  const left = budgetLeft(goal, now);
  const objective = goal.objective.length > 48 ? goal.objective.slice(0, 48) + "..." : goal.objective;
  const pause = goal.pauseReason ? "/" + goal.pauseReason : "";
  const used = goal.budget.continuationLimit === null
    ? goal.budget.continuationsUsed + " used, no limit"
    : goal.budget.continuationsUsed + "/" + goal.budget.continuationLimit;
  return "goal " + goal.id + " " + goal.status + pause + " | " + objective + " | continuations " + used;
}
