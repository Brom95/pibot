# Design

## D1. Which envelope, and in what order

`envelopeWords` today reads `parsed.status[]`. It learns a second reader for `parsed.items[].issues[]` - `LEVEL path: message` per issue, joined by a space, issues from all items - and keeps the `status[]` reading as the first choice, so the store answer measured tonight keeps its exact wording. When neither is present and the output is JSON, the function still returns `""`, and `interpretRun`'s fallback decides.

## D2. The fallback is lines, not a line

For output that carries no known envelope, `interpretRun` takes the first three non-empty lines of `stdout` (then of `stderr`) joined by a space, still inside the existing 400-character bound. The reason is the one this evening showed: pretty-printed JSON makes the first line a brace, and a two-line plain-text error loses its second half, which is where the fix usually is. Three lines is enough for a CLI sentence and short enough that a real dump (a long `validate --all`) stays inside the answer's own cap.

## D3. Red first, because this is a defect, not a wish

Behaviour that differs from the requirement's promise - `the answer carries the CLI's own message` - is a bug by this repository's rule, so the first commit is a test that fails: the validation envelope, asserted to produce the issue sentence, produces `"{"`. The `status[]` shape and the plain-text shape get their assertions in the same test, because the fallback change touches all three paths.
