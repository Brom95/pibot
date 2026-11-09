# Tasks

## 1. The pointer fires before the CLI does

- [ ] 1.1 `openspec-core.js` gains `shellLeak(command)`: it names the covered verb, the action that answers it and
      the exact call text to use instead, and returns nothing for a verb the tools do not own or for a mention inside a
      quoted pattern.
  - Verify: the core test asserts each covered form with the call text it offers, and asserts nothing is returned for
    `init`, `update`, `install`, `store`, `view`, `config`, `workset`, `templates`,
    `completion`, `feedback`, `help`, `version`, and for a grep pattern that quotes a covered verb. The
    file's tests spawn nothing.
- [ ] 1.2 The openspec extension subscribes to `tool_call`: it blocks the first `bash` attempt of a covered verb with
      the call to make instead, and lets a repeat of the same command through with one logged line.
  - Verify: the wiring test drives the registered handler through a fake host: the first attempt returns
    { block: true } with the call text in its reason, the second returns nothing, the log line is quoted, and an
    uncovered verb returns nothing the first time as well. The CLI is not reached on a blocked attempt, which the
    block return proves.
- [ ] 1.3 The installed copy carries it, and a fresh process loads the extension without an error.
  - Verify: `install.sh` output, the comparison of installed and repository source, the loader check, and
    `systemctl --user is-active pibot.service` with its MainPID, all quoted.

## 2. The skills keep their generated text, the findings get recorded

- [ ] 2.1 This change touches none of the six generated skills.
  - Verify: `git diff --name-only` over the change's commits lists no path under `.pi/skills/`.
- [ ] 2.2 `NOTES.md` carries the dated measurement - the window, 130 tool calls, 15 shell runs, 6 of them
      tool-answerable - and the two findings about the skills: five verbs they name that CLI 1.16.1 does not have, and
      `generatedBy: "1.15.0"` against an installed 1.16.1.
  - Verify: `grep -n` over `NOTES.md` names the dated line, and that line holds the three numbers.

## 3. The suite stays green

- [ ] 3.1 The extension suite runs green with the new code in it.
  - Verify: `node --test tools/agent-extensions/` totals quoted once before the edit and once after it.
