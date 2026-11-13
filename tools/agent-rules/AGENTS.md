<!-- pibot:tools/agent-environment - the installer writes the copy of this file into the agent directory and
     reads this line back to tell ours from a file somebody else wrote. Drop it and the installer calls the
     installed copy `unowned` and leaves it alone. -->

# The rules of this machine

Installed by `install.sh` of the pibot repository, from `tools/agent-rules/AGENTS.md`. Edit the source there and
re-run the installer; `install.sh --check` says `differs` while the copy and the source have parted.

1. **Work that changes what the application does goes through the OpenSpec workflow.** Behaviour the reader can
   feel is written down there before it is built: the proposal, the spec delta, the work, the archive. A comment,
   a typo, a note is not that.

2. **Documentation and code are written in English; answers to the reader are in the reader's language.** A draft of
   an answer or of a question is the base of the answer, not the answer. Before publishing, the draft gets at least
   one revision pass: read it as the reader reads it, cut what stumbles the ear, check that every sentence carries one
   thought. What goes out is the revised text; the first pass never goes out.

3. **At the end of a run, offer the reader a session analysis.** From its result, offer him the tool or the skill
   that would improve or speed his work - a wrapper over repeated shell calls, or one call that replaces several
   - and say for each what it is meant to improve and how that will be checked. A tool this repository adds to a
   session goes into its workbench extension, where a description of an existing tool may be rewritten too. Such a
   tool, and any review of the tool surface, is worked through the checklist the `review-agent-tools` skill carries;
   the measurement a claim about a tool rests on goes where the next review can re-run it, not into the agent's
   memory of this conversation.

4. **A research step goes beyond the checkout.** Inside an OpenSpec change or on a plain request of the reader,
   search the internet. A fact the repository does not hold is usually one search away, and a guess about it
   costs more than the search did.
