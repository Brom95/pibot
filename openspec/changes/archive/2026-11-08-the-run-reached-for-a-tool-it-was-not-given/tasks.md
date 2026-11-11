# Tasks: the run reached for a tool it was not given

## 1. Read the name out of the request

- [x] 1.1 Add an exported extractor for the tool name a run wrote inside its request text, beside the
  regexes that already match that markup, and cover it with the shapes measured on 2026-11-08: `read`,
  `tools.write`, `code`, `codecode_mode`, the request carrying `<parameter=arguments>` with a JSON body, and
  a request holding no `<function=` at all.
  - Verify: a test in `internal/agent/pi` asserts each shape, including no name for the last one.

## 2. Say the name where the fact is already held

- [x] 2.1 Name the tool in the ask the bridge sends for this ending, and drop the instruction to re-issue the
  request in another form while the name is what the harness could not take; keep the sentence that the run is
  not finished and the reader has no answer.
  - Verify: a test asserts the ask carries the measured name and the fact, and carries no name when the
    request text had none.
- [x] 2.2 Name the tool in the closing line the reader gets for this ending, and leave the line unchanged when
    the extractor found no name.
    - Verify: a wording test asserts both shapes, and a test asserts the reader still never receives the markup.
- [x] 2.3 Carry the name in the journal line that records this ending.
    - Verify: a test captures the line and asserts it names the tool, and says nothing about a name when the
      request carried none.
- [x] 2.4 Keep the existing bound on how often the agent is asked in a row unchanged, and pin it with a test
    that ends runs this way in sequence.
    - Verify: a test shows the ask count does not exceed the limit the code states today.

## 3. Close the change

- [x] 3.1 Run the whole suite and the vet gate.
  - Verify: `go test ./... -timeout 90s` and `go vet ./...` are clean.
- [x] 3.2 Rebuild the binary and restart the service the way `AGENTS.md` prescribes.
  - Verify: `systemctl --user is-active pibot.service` answers `active`.
- [x] 3.3 Archive the change so its requirements reach the main specs.
  - Verify: `openspec archive the-run-reached-for-a-tool-it-was-not-given` completes and the requirement
    headings above appear in `openspec/specs/telegram-bridge/spec.md`.
