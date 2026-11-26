## REMOVED Requirements

### Requirement: The translator keeps its own settings file

**Reason**: the settings file is the service's own configuration - its endpoint, model name, reader language,
budgets and named tools - and the service lives in `pi-translator`, not in this repository. Keeping the rule here
leaves a requirement whose owner cannot change the thing it describes.

**Migration**: the requirement moved unchanged to capability `translation-service` in the `pi-translator` root
(`openspec/specs/translation-service/spec.md`), carried there by
`2026-11-26-the-translation-service-keeps-its-own-specs`. The bridge's own half stays here:
`The runtime configuration file has one authority` keeps the translator settings out of the bridge's runtime
document, and `A translator that is not there changes nothing but a journal line` keeps the fallback.

### Requirement: The reader names the tools whose output the translator translates

**Reason**: the list is a setting of the translation service, and which service answers that setting is decided
by the service's own root.

**Migration**: the requirement moved unchanged to capability `translation-service` in the `pi-translator` root.
The bridge keeps applying it: `internal/translate` still asks for a named tool's output and leaves an unnamed
one unchanged, guarded by `internal/translate/named_tool_test.go`.

### Requirement: A long answer is translated in pieces along its prose boundaries

**Reason**: the piece budget belongs to the translation service's contract; a change to how a long text is cut is
a change to the service, and it should be proposed where the service runs.

**Migration**: the requirement moved unchanged to capability `translation-service` in the `pi-translator` root.
The bridge still performs the cutting and the stitching in `internal/translate/chunk.go`, guarded by
`internal/translate/chunk_test.go`.

### Requirement: The bridge sets no time limit of its own

**Reason**: the budgets a translation may cost - the answer budget and the deadline for one call - are values the
reader writes into the service's settings, and the service's root is where a change to them belongs.

**Migration**: the requirement moved unchanged to capability `translation-service` in the `pi-translator` root.
The bridge keeps spending them: `internal/translate/budget_test.go` guards a spent budget leaving the translated
pieces followed by the remainder, and `The translator keeps its own settings file`'s successor in the service's
root names where the values come from.
