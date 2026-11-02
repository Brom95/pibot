# Tasks

- [ ] 0.1 Measure before writing: read base pi's RPC extension-UI records against the running child and record which dialogs arrive as `extension_ui_request` and with which fields, including whether `timeout` is present. Write the numbers into this file before any code edit.
- [ ] 0.2 Verify which branch the goal extension takes when the host is RPC: carried (`select`/`input`) or uncarried (`custom`), and what its fallback produces in the chat today. Record the observation.
- [ ] 1.1 Write the failing adapter test: a child emitting a `select` request yields a question in the centre with its id, prompt, options and recommended option - and the test fails while the record is ignored.
- [ ] 1.2 Implement the request decoding in the agent adapter: `select`, `confirm`, `input`, and the fire-and-forget `notify`/`setStatus` family, without the adapter composing a single reader-facing sentence.
- [ ] 1.3 Write the failing test for the answer direction: choosing an option writes one `extension_ui_response` with the request's id and the chosen value to the child's stdin, and exactly one.
- [ ] 1.4 Implement the answer encoding, including the refusal form (`cancelled: true`) and the rule that a timeout-owned question is never answered by this daemon.
- [ ] 2.1 Write the failing centre test for open-question state: two open dialogs in one chat, answering one leaves the other open and answerable; an answer for a closed question is refused with a reason.
- [ ] 2.2 Implement the open-question state in the centre and the routing rule, reusing the run bookkeeping rather than adding a parallel one.
- [ ] 2.3 Write the failing test that an answer arriving after the run ended reaches neither the child nor a draft edit, and says why in that chat.
- [ ] 3.1 Render the dialog in the interface adapter: one control per option, the recommended one marked, the prompt composed from the wording table.
- [ ] 3.2 Key the controls by index through the callback-key index from row 4.3, with a test that an option longer than the transport cap is still answerable and never truncated; if row 4.3 has not landed, record the dependency here rather than duplicating the index.
- [ ] 3.3 Implement the text-answer path: while exactly one text question is open, the chat's next message answers it and the chat is told so; with more than one open, the bridge asks which question the message answers instead of guessing.
- [ ] 3.4 Write the test for an uncarried dialog: the chat names that the question cannot be answered from the chat, and no answer is ever sent for it.
- [ ] 4.1 Reinstall with `./install.sh` and verify live: a dialog asked by the agent appears in the chat, an option tap resumes the run, a refusal continues along the asking side's refusal path, and a timed-out question closes without this daemon answering.
- [ ] 4.2 Verify the pump is not blocked: while a dialog is open, a run already streaming draft edits keeps streaming, measured by the timestamps of the draft updates.
- [ ] 4.3 Verify option text is treated as untrusted: an option containing control characters or markup is encoded as text and is never part of a callback key.