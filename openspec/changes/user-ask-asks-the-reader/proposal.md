# Proposal: user_ask asks the reader a question the wrapper can carry

## Why

The question is the wrapper own surface: the agent needs a decision from the reader, and the reader answers
it from Telegram with a tap. That path works today, and it works because of a package the reader installed
himself. Measured 2026-11-06: pi 1.5.0 has no built-in tool for asking the user - no ask tool name appears
anywhere in its docs or dist - while its documented way to reach a person is the extension UI dialog,
ctx.ui.select, confirm and input (docs/extensions.md:14, :84, :1454), with notification events around a
blocking prompt: ui_prompt_start and ui_prompt_end carrying the kind and the title
(docs/extensions.md:699-707). The reader settings list npm:@juicesharp/rpiv-ask-user-question, and that is
the package whose tool answered the questions in this session. A wrapper should not depend on a third-party
package for its own headline surface: the ask tool that carries this project rules (one question per call,
no invented refusal option, short labels with the weight in the description) should be ours, small, and
readable in one screen.

## What Changes

- Add user_ask: one extension file, one registered tool, no state of its own. The tool takes a question and
  2 to 4 options with descriptions, calls the harness dialog, and answers with the option the reader chose.
- Keep the rules where they belong. The wording rules already live in the ask-the-master skill and in
  carry-agent-questions-to-the-interface; the tool enforces only what the transport cannot carry, and says
  so in its own description.
- The daemon side gains what the protocol makes possible and nothing else: the waiting state of a run comes
  from ui_prompt_start and ui_prompt_end instead of being guessed, and the dialog keeps its own message with
  one control per option. No new protocol surface.
- Where the file loads from is a measured decision, not a default, and the measurement comes before the
  file: the reader global extensions directory, the project .pi/extensions directory, or the launch flag the
  daemon owns. design.md names what each costs.
- No goal, no supervision, no continuation, no other extension. This change is one question surface and the
  wrapper side of it.

## Scope

Out of scope: any behaviour that decides what the model does next (the harness own loop), the rendering of
the controls (already specified in carry-agent-questions-to-the-interface, whose last two rows this change
does not re-do), and the reader own decision about which packages stay in his settings.

## Impact

New file under user-ask/ in this repository; the load path is chosen by the measurement in task 1.
Daemon side: internal/pi (the waiting events) and internal/ui/telegram (the waiting state line) - both
small, both already carrying dialogs. Tests: the daemon side is Go tests; the extension side is a live
check against the harness, because a fake cannot tell whether the dialog arrived.
Depends on: the rule that this repository ships no agent-side code (pibot-wraps-the-global-pi) - this change
is the one exception the reader asked for, so it must say in its own proposal why it is allowed.
Risk: a question that blocks a run forever is the harness own behaviour, and the wrapper cannot shorten it;
the run can still be stopped, and the refusal control closes the question.
