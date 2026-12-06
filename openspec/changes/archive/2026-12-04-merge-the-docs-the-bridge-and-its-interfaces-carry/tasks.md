# Tasks

## 1. The finished-piece rule stands as a requirement of the stream

The reader's stream has to say, in the spec and not in a comment, that a piece of the agent's working text
reaches him only once the agent finished writing it.

## 2. Report delivery names the cadence it speaks for

Both homes that speak about a report block say which cadence they speak for, so a row obeying one stops reading
as though it broke the other.

## 3. The slot stops promising 30 seconds in its own titles

The two requirements that gather and flush a slot are named for the window the chat chose, not for a figure half
of the chats do not hold.

## 4. The four documents this change rewrites

Rows 4.1 to 4.4 carry the four statements above: the finished-piece rule, the report cadence in both homes, the
retitled slot requirements, and the one thinking render contract left in the bridge.

- [x] 4.1 The stream spec states the finished-piece rule as a requirement, replacing the comment that carries it today
  Measured 2026-12-04: Document measurement, 2026-12-04. openspec_read action=validate item=merge-the-docs-the-bridge-and-its-interfaces-carry strict=true answers valid=true, 0 issues. The rule stands as the ADDED requirement "A piece of working text reaches the chat only when the agent finished it" in changes/.../specs/agent-message-streaming/spec.md (1 926 characters, 2 ADDED requirements, 4 scenarios). The comment it replaces, quoted: internal/agent/live.go:119-121 - "NoticeWords carries one closed piece of the agent's working text or answer ... a centre that showed fragments of a half-written sentence would be showing the agent's drafts as its answers". No Go file was edited: git status --porcelain names openspec/ paths only.
- [x] 4.2 Report delivery carries the cadence it speaks for in both agent-stream-reports and agent-message-streaming
  Measured 2026-12-04: The code half was measured before either text was written: internal/ui/telegram/bot.go:4632 fills the window buffer only under `if !eachBlock {`; its comment at :4638-4643 reads "The buffer collects the interim blocks the draft stream does not deliver by itself: thinking, tool actions, reports and section anchors. Prose paragraphs are excluded by their content KIND"; :4629-4631 names the other cadence - "In per-block cadence every block is already delivered as a message of its own, so an accumulator filling beside it would be a second copy of the same content waiting to be sent". Both texts now name the cadence: specs/agent-stream-reports/spec.md (1 364 characters, 1 MODIFIED requirement, 3 scenarios) and the ADDED "A window carries its chat's reports with its other interim blocks" in specs/agent-message-streaming/spec.md. Strict validation of this change answers valid=true, 0 issues.
- [x] 4.3 The two slot requirements are retired and re-added naming the window the chat chose
  Measured 2026-12-04: Before the delta: openspec/specs/message-slot-coalescing/spec.md holds 4 requirements and 8 scenarios, two of them titled for a figure their bodies no longer hold - "Accumulate blocks into a 30-second slot" over "for as long as the window that chat chose - 15 seconds or 30 seconds", and "Flush slot after 30 seconds" over "15 seconds for a chat holding the 15-second window". The change now holds REMOVED 2 + ADDED 2, the re-added headings naming the window the chat chose. Precedent followed: 2026-12-03-the-chat-chooses-15-or-30-second-delivery-windows, design D6, retired and re-added the buffer requirement for the same reason. Limit named for the next reader: an archive rewrites requirement text only - the Purpose line of this spec still reads "fixed 30-second slots", stale since 2026-12-03, and no delta of this change can retitle it.
- [x] 4.4 telegram-bridge is left one render contract for a thinking block, the one its transport builds
  Measured 2026-12-04: Measured 2026-12-04 in this checkout: a search for `expandable_blockquote` over internal/ui/telegram/*.go and internal/telegram/*.go answers no match, while the working blocks of a run are built as "type": "details" at internal/ui/telegram/render_blocks.go:66, :296, :483, :537 and internal/ui/telegram/bot.go:4930, the shape chosen by content kind at bot.go:4486-4495 (ToolStreamBlock for a tool call, StreamTagForBlock for thinking, heading and report). The delta removes "Render thinking as a collapsible block" (specs/telegram-bridge/spec.md, 914 characters) and leaves "Deliver agent thinking as collapsible block" as the single contract of that kind.
