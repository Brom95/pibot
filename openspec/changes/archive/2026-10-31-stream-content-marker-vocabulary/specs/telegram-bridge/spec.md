# Spec Delta

## REMOVED Requirements

### Requirement: Mark run sections with headings

**Reason**: The draft of a run no longer uses `heading` rich blocks for its internal structure. After `statusline-plain-paragraph-header` made the statusline header a `paragraph` delimited by a `divider`, a `heading` block in the draft can only ever be agent content, and the Master's marker decision makes content legible by a per-kind marker at body size instead of by a loud size-2 `heading` anchor. Keeping the requirement would mandate a rendering that the `agent-message-streaming` capability now forbids for the draft.

**Migration**: The behaviour is replaced by the `agent-message-streaming` requirement "Draft section anchors are marked paragraphs": each agent-authored section heading inside a run is delivered as a `paragraph` block marked with `🔖` at body size. Markdown headings in the final answer keep rendering as `heading` blocks sized from their markdown level, as already required by "Send rich messages", "Final answer paragraphs render as paragraph blocks" and "List numbering and heading rendering". No user setting changes, and no callback or menu behaviour changes.
