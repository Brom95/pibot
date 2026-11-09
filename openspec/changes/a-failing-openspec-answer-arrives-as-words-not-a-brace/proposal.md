# A failing OpenSpec answer arrives as words, not as a brace

## Why, measured tonight

While finishing `one-openspec-skill-carries-the-pipeline`, its spec delta was refused by the strict validator. Asked through the tool, the answer was twenty-four characters:

    openspec_query: openspec exited 1: {

The same question read from the CLI (once, after the shell pointer named its rule and stated the repeat-this-command escape) carries the sentence that says what to do:

    MODIFIED "The generated skills stay the CLI's own files" omits scenario(s) the current spec still has:
    "the number is quoted". ... It adds 1 scenario not in the current spec: "the surface is retired".
    Copy the omitted scenarios into the MODIFIED block (a MODIFIED requirement replaces the whole block,
    so archive refuses to drop them).

That is the whole point of the requirement `The wrapper answers in the CLI's own words`: on a refusal the answer carries the CLI's own message. Tonight it carried the first character of the first line, because the envelope that carries validation issues is not the envelope the wrapper knows.

The code says why, in nine lines (`tools/agent-extensions/openspec-core.js:320-342`): `envelopeWords` reads exactly one shape - a `status[]` array with `code`/`severity`/`message`/`fix` - and if the JSON is anything else it returns `""`; `interpretRun` then falls back to `stdout.trim().split("\n")[0]`, which for pretty-printed JSON is `"{"`. The message is finally cut to 400 characters, so the length was never the problem; the shape was.

Measured shapes of a non-zero CLI exit, tonight, all from this project:
- `openspec validate --strict --json` on an invalid change: exit 1, `{ "items": [ { "issues": [ { "level": "ERROR", "path": "...", "message": ... } ] } ], "summary": { "totals": { "failed": 1 } } }` - the wrapper answered `"{"`.
- `openspec doctor --json` with an unknown store: exit 1, `status[]` envelope - the wrapper rendered it in full, `no_registered_stores (error): Unknown store ... - fix: Run openspec store setup ...`. So the known shape works; only the validation envelope is missed.

## What changes

One function's reach, and a bounded fallback for text: a non-zero exit whose JSON carries `items[].issues[]` answers with those issue sentences (level, path, message), and a non-zero exit whose output is not JSON answers with its first few non-empty lines rather than its first line. The exit code, the argv and the `stderr` field stay where they are; nothing is invented and nothing is rephrased.

## Capabilities

- **Modified**: `openspec-workflow-access` - `The wrapper answers in the CLI's own words` gains the case where the CLI's own message is inside a validation envelope, and a scenario for it. Both scenarios the requirement already has are copied into the delta untouched.

## Out of scope

- **The bridge's rendering of tool results.** That is `readable-codemode-tool-output` (7 rows open) and it lives in Go, on the Telegram side. This is the wrapper's own answer string.
- **Changing what the CLI prints.** The wrapper passes the CLI's words; it does not reformat the CLI.
