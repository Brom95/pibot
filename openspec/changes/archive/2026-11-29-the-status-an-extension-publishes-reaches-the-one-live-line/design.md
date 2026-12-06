## Context

See proposal.md - Why. The bridge already receives the record (`setStatus` among the show-only methods, internal/agent/pi/dialog.go:21) and already keeps one line per key while a run reader lives (ShowOnlyReader.status). What is missing is where the value is held after the record and what draws it. The constraints the existing code sets: the centre owns per-chat state (internal/manager), the status line is composed per message from doors the bridge asks (internal/ui/telegram/bot.go statusLineFor), and the element set with its visibility and position is generic over names (manager.StatusElements, StatusLineVisibility, StatusLinePosition).

## Goals / Non-Goals

Goals: one mechanism for a status an extension publishes; the value survives from the record that published it to the line drawn for the next message; the reader configures it like every other element.

Non-goals: a status channel between chats; a history of statuses the reader can read back; changing what `notify` is (a one-way notice stays a notice); changing the centre's own run state and its icon.

## Decisions

1. **The published status is held by the centre, not by the run reader and not by the bot.** The centre keys it by chat and by the record's `statusKey`. The run reader (ShowOnlyReader) is per run and dies with it, so a status published at the third message would vanish from the fifth; the bot holds no chat state today and this change does not start it holding some. The door the bridge asks is one call - the published status for a chat - and it is asked once per composed message, like the work figures already are.
2. **One element, drawn from every key the chat holds, in the order the keys sort.** A reader configuring a setting cannot know which keys an extension used, so per-key settings would be settings he cannot name. Joining sorted keys with ` - ` keeps the drawn text stable between runs, which an unordered map read would not. Alternative considered: one element per key - refused for the setting reason.
3. **The element is named `published` in the machine and reads "Published status" to the reader.** It names who supplied the part. The centre's own state keeps its icon and its element: two sources, two parts, never one overwriting the other. Alternative considered: reusing the state element - refused because it would hide one fact behind another word.
4. **A published value stands until it is restated, cleared, or a new run starts.** An empty `statusText` for a key removes that key's part. A run start clears published parts, because a status carried from a finished run would claim work that is not happening. Alternative considered: letting a value stand across runs - refused for that false claim.
5. **The record stops producing a report block.** ShowOnlyReader answers the stored-and-shown decision instead of a block of kind ReportAgentStatus; `notify` is untouched. This is the closure row 1.4 asks for, and it follows the ruling of 2026-11-03 quoted in the row's notes.
6. **What arrives is checked at the boundary.** A key is kept to lower-case letters, digits and `-`, and a chat holds at most four keys - the fourth published without one of the existing keys cleared is refused with the keys named, because a status line is one line. A status text longer than 80 characters is cut to 80 and the cut is shown with an ellipsis. Alternatives considered: trusting the extension - refused at a trust boundary; a longer bound - the footer already carries up to seven parts.
7. **The extension side lands in the bridge's own integration unit** (`pibot-agent`, unit `pibot-integration`): a publish door that emits the existing `setStatus` record rather than inventing a channel. The Go side never depends on which extension published.

## Risks / Trade-offs

- A published status reads as a fact of the run and can be stale by the time a message is drawn. Mitigated by decision 4 (cleared at run start) and by the line being recomposed per message rather than remembered.
- Four keys is a guess about how many things one extension publishes at once. Mitigated by the refusal naming the keys, so the extension author learns the bound from the answer rather than from silence; the bound is written where the value lives and a quoted measurement can move it.
- Chats that never touched the settings gain a new visible part they did not ask for. Mitigated by the default the other elements already have (visible, footer) and by the reader's existing menu, which is where every other element is switched.
- The Go side of the bridge only reloads through the reader's restart command, so the change is not visible until he uses it. Mitigated by naming it in the row's evidence rather than pretending a reload.

## Migration Plan

1. Centre holds the published status per chat and key, with the door the bridge reads. 2. ShowOnlyReader stores instead of answering a block. 3. The element joins the set, the wording table and the reader's menu. 4. The element loop draws it. 5. The bridge's integration unit gains the publish door. Rollback: hide the element per chat - the stored value draws nothing.

## Open Questions

- Whether the reader should see the key beside the text (`index: reading the checklist`) or only the text. Decided at implementation with a rendered case, and the answer written in the row's evidence.
- Whether an extension may publish a status about a chat other than the one its run stands in. Left open; nothing in this change needs it.