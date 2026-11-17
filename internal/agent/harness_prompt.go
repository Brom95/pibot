package agent

// HarnessPromptTag is the name every prompt this bridge writes to an agent puts at its own start.
//
// It exists because the extension on the other side of that pipe has one question about the run it is met with:
// whose hand opened it? A prompt the human typed and a prompt the bridge drove arrive through the same path and look
// the same, and the cost of not telling them apart is recorded in row 3.4 of work-resumes-on-the-readers-word. At
// 13:12:49 on 2026-11-17 the bridge drove a self-restart wake-up, a fresh host began, and the extension lifted a
// block the agent had set on its own judgement fourteen minutes earlier - the journal read "openspec-work-cleared:
// work-resumes-on-the-readers-word - the goal was blocked (...)" for a run whose reader never wrote a word.
//
// The tag is a contract between two files of this repository: the bridge says its own name here, and the extension
// reads it as HARNESS_PROMPT_TAG in tools/agent-extensions/workbench.ts. Two tests hold the contract from its two
// ends - TestEveryPromptThisBridgeWritesNamesItself beside the prompts in internal/agent/pi, and the wiring case
// "the harness notice is not the reader's word (3.4)" in tools/agent-extensions/workbench.wiring.test.mjs - so a
// notice written later without the tag fails a test rather than arriving as somebody else's words. The space that
// follows the tag belongs to the contract too: the extension asks whether a prompt begins with the tag, and every
// notice this bridge writes goes on to say a sentence after it.
const HarnessPromptTag = "[pibot]"
