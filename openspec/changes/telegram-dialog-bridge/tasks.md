# Tasks

- [x] 0.1 Measure before writing: the record shape was read from the installed implementation rather than inferred - `dist/modes/rpc/rpc-mode.js:84,85,86,92,106,129,148,165,191` emit `{type:"extension_ui_request", id, method, ...}` with `select` carrying `title`+`options`, `confirm` carrying `title`+`message`, `input` carrying `title`+`placeholder`, `editor` carrying `title`+`prefill`, each dialog optionally carrying `timeout`; `notify`/`setStatus`/`setWidget`/`setTitle`/`set_editor_text` need no answer. Types agree in `dist/modes/rpc/rpc-types.d.ts:406-475`. Responses are read at `rpc-mode.js:179-183`: a `cancelled` field resolves a refusal, a `value` field resolves the answer. `timeout` is resolved agent-side by a timer (`rpc-mode.js:46-68`) with `confirm` defaulting to false, so this daemon sends nothing on expiry. A second asking side is installed and measured: askUserQuestion from pi-ask-user-question (/home/brom/.pi/agent/npm/node_modules/pi-ask-user-question/extensions/index.ts) guards on ctx.hasUI (:33), then calls ctx.ui.select(question, options) for choices (:50) or ctx.ui.input(question, placeholder) for free text (:55), and reads a null answer as a dismissal (:57) - so the live half of this change is tested against a real tool that pauses, not a fixture.
  **Amended 2026-11-02:** that asking side is no longer installed. `pi-ask-user-question` was removed on
  2026-11-02 because it declared `promptGuidelines` as a string where pi expects a list of bullets
  (`docs/extensions.md`): the value reached the prompt as 22 one-character bullets, and the codemode
  tool description, which carries per-tool guidelines, failed with `guidelines.flatMap is not a function`
  on every call. The measurement above stands as what was measured on the installed package at the time;
  the path it names no longer exists.

  The asking side installed today is `@juicesharp/rpiv-ask-user-question` 2.15.0
  (`npm:@juicesharp/rpiv-ask-user-question`), whose tool is `ask_user_question`
  (`ask-user-question.ts:86`). It was checked against the failure above rather than trusted. Its bullets are
  `DEFAULT_PROMPT_GUIDELINES: string[]` (`ask-user-question.ts:446-451`), and an override is accepted only as a
  non-empty array of non-empty strings (`@juicesharp/rpiv-config/config.ts:198,219-223`), so a bare string cannot
  reach the field that broke codemode; a fresh `pi --print --mode json` run that calls codemode returned
  `Script completed` with no `guidelines.flatMap` error, and the four bullets read whole in the prompt's rules
  section. It also settles the exposure question 0.3 measured: the tool registers with `exposure: "model-only"`
  (`ask-user-question.ts:476-484` — "always a top-level call, never from a codemode script, so codemode `only`
  keeps declaring it to the model (#310)"), so an `only`-mode session keeps the question tool declared to the model
  and holds no script-side handle that no script could use. And it independently confirms the transport this change
  carries: `rpc-fallback.ts:2-16` records that RPC-mode hosts report `hasUI: true` because the
  `extension_ui_request`/`extension_ui_response` sub-protocol works while `ui.custom()` resolves `undefined`
  without rendering anything (its issue #78), so it walks the questionnaire with `select` and `input`
  (`runRpcQuestionnaire`, `rpc-fallback.ts:88`, gated by `hasDialogUI` at `ask-user-question.ts:342-343`) and
  refuses only when no dialog primitive exists (`:345`, `cancelled: true`, `error: "no_custom_ui"`). Its refusal
  wording is a second instance of the rule this change states about questions that died unseen: "The user never saw
  the questions — do NOT treat this as a decline" (`ask-user-question.ts:90-91`). `pi-goal-x`'s
  `extensions/goal-questionnaire.ts` (asked at :329 and :345, refusal built at :324, refusal read at :297-298) is
  installed and measured alongside it.
- [x] 0.2 Verify which branch the goal extension takes: `goal-questionnaire.ts` requires `ctx.hasUI` (else cancelled at :377) and takes the rich `ctx.ui.custom` dialog whenever `custom` is a function - and in RPC mode it is a function that emits nothing (`rpc-mode.js:152`, docs list it as unsupported) - so the rich attempt resolves undefined and the extension falls back to one basic dialog per question (`runQuestionnaireWithBasicDialogs`), which is the `select`/`input` family this transport carries. Recorded rather than assumed; the live confirmation of both rows lands with task 4.1 on the installed daemon.
- [x] 1.1 Write the failing adapter test: a child emitting a `select` request yields a question in the centre with its id, prompt, options and recommended option - and the test fails while the record is ignored.
- [x] 1.2 Implement the request decoding in the agent adapter: `select`, `confirm`, `input`, and the fire-and-forget `notify`/`setStatus` family, without the adapter composing a single reader-facing sentence.
- [x] 1.3 Write the failing test for the answer direction: choosing an option writes one `extension_ui_response` with the request's id and the chosen value to the child's stdin, and exactly one.
- [x] 1.4 Implement the answer encoding, including the refusal form (`cancelled: true`) and the rule that a timeout-owned question is never answered by this daemon.
- [ ] 2.1 Write the failing centre test for open-question state: two open dialogs in one chat, answering one leaves the other open and answerable; an answer for a closed question is refused with a reason.
- [x] 2.2 Implement the open-question state in the centre and the routing rule, reusing the run bookkeeping rather than adding a parallel one.
- [x] 2.3 Write the failing test that an answer arriving after the run ended reaches neither the child nor a draft edit, and says why in that chat.
- [x] 3.1 Render the dialog in the interface adapter: one control per option, the recommended one marked, the prompt composed from the wording table.
- [ ] 3.2 Key the controls by index through the callback-key index from row 4.3, with a test that an option longer than the transport cap is still answerable and never truncated; if row 4.3 has not landed, record the dependency here rather than duplicating the index.
  **Recorded 2026-11-02:** the key space that landed is dlg:&lt;handle the centre issued&gt;:&lt;index&gt; plus one refusal index no option can take (internal/ui/telegram/question.go), measured against the existing splitCallbackData convention (internal/bot/bot.go:2369, nav: at bot.go:1546) so a tap that answers is never read as a tap that navigates. It does not reuse row 4.3 own index and does not duplicate it; the ceiling is enforced before sending. What landed instead keys by a handle the centre issues plus the position of the option (dlg: namespace, one refusal index no option can take), measured against the existing splitCallbackData convention (internal/bot/bot.go:2369, nav: at bot.go:1546) so a tap that answers is never read as a tap that navigates; a key Telegram would drop is refused out loud, tested in internal/ui/telegram/question_test.go.
- [ ] 3.3 Implement the text-answer path: while exactly one text question is open, the chat's next message answers it and the chat is told so; with more than one open, the bridge asks which question the message answers instead of guessing.
- [ ] 3.4 Write the test for an uncarried dialog: the chat names that the question cannot be answered from the chat, and no answer is ever sent for it.
- [ ] 4.1 Reinstall with `./install.sh` and verify live: a dialog asked by the agent appears in the chat, an option tap resumes the run, a refusal continues along the asking side's refusal path, and a timed-out question closes without this daemon answering. The asking side for the live proof is the one the daemon's child actually has today: `ask_user_question` from `@juicesharp/rpiv-ask-user-question` 2.15.0, which under an RPC child takes the dialog-primitive path — `hasDialogUI` then `runRpcQuestionnaire` (`ask-user-question.ts:342-343`, `rpc-fallback.ts:88`) — so the agent asks, the run pauses on a `select` or `input` record, and the chat answer is what resumes it. `pi-goal-x`'s questionnaire (`extensions/goal-questionnaire.ts`, asked at :329 and :345) is the second asking side the same proof can use. What the fallback path cannot carry is stated rather than assumed: no side-by-side preview pane, one dialog per question instead of a tabbed review, and multi-select as free-text option numbers (`rpc-fallback.ts:12-16`) — the chat side inherits exactly those limits, so a chat rendering that drops a preview drops what the harness already folded into the prompt title.
- [ ] 4.2 Verify the pump is not blocked: while a dialog is open, a run already streaming draft edits keeps streaming, measured by the timestamps of the draft updates.
- [ ] 4.3 Verify option text is treated as untrusted: an option containing control characters or markup is encoded as text and is never part of a callback key.