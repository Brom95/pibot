# Design

## 1. Two words, one spelling

"Door" means two things in this repository. In `tools/agent-extensions` it names a tool a run calls - that is the word the reader objected to, and it goes. In the Go bridge it names a port the centre hands down: `manager/drain.go` says "no restart door is wired", `internal/app` wires a rebuild door, a Telegram update is worked at a door. That vocabulary describes how the bridge is assembled, and renaming it would move the architecture spec without moving anything an operator or a session can feel. Only the first meaning changes here, and the tests keep the second one's wording so a later reader can see the difference.

## 2. The names, and the one that stays

`service_journal` → `journal`, `restart_own_host` → `restart_host`, `start_next_session` → `next_session`: each old name carried a reflexive phrase (`own_host`) or a filler verb, and the new one says the job. `ask_user_question` keeps its name - it already says what it does. No alias is kept: a running pi process keeps the tools it loaded when it started, so a session never sees both spellings.

## 3. A Purpose is edited where it stands

`agent-tool-evaluation` carries the retired word in its Purpose and in no requirement. A delta carries requirements, so the rewording stands in the live spec file, and the row that did it says so in its evidence. The requirements of that capability are untouched.

## 4. History keeps what it recorded

The 2026-11-25 machine tool table under `tools/agent-measure/fixtures`, the archived changes and the analyses keep the names they were measured with. A new dated table is written from the surface as it now registers.
