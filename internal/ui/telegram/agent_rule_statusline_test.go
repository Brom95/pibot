package telegram

// The boundary the statusline draws is read by position, and a rule the agent wrote is content.
//
// Row 5.2 of openspec/changes/render-agent-markdown-whole-in-telegram mints a divider block for a horizontal rule
// the agent wrote on a line of its own. The statusline header is a paragraph with a divider directly under it, and
// the split that takes the decoration off a refused message used to identify that header by finding the first
// divider in the list - which was safe only while no answer could carry a divider of its own. That guard is what
// this file replaces: the header is the leading paragraph plus the divider that follows it, and it is recognised
// as a header because the bridge laid it, not because the content happens to hold no rule.

import (
	"testing"
)

const agentRuleMarkdown = "para one\n\n---\n\npara two"

func TestABoundaryIsRecognisedByPositionNotByBeingTheOnlyDivider(t *testing.T) {
	content := RichBlocksFromMarkdown(agentRuleMarkdown, true, richTextLimit)
	if n := countBlocksOfType(content, "divider"); n != 1 {
		t.Fatalf("the agent's rule minted %d dividers, wanted its own one: %#v", n, content)
	}

	// No statusline was laid for this chat: nothing may be taken off the front of the answer, and the rule the
	// agent wrote stays where the agent wrote it.
	bare := StripStatusLineWhen(content, false)
	if n := countBlocksOfType(bare, "divider"); n != 1 {
		t.Errorf("an answer with no statusline header lost its rule: %d divider(s) left in %#v", n, bare)
	}
	if len(bare) != len(content) {
		t.Errorf("an answer with no statusline header was cut: %d blocks from %d", len(bare), len(content))
	}

	// A header was laid: its paragraph and its own divider go, and the answer's rule survives them.
	parts := StatusLineParts{
		Header: []map[string]any{RichBlockParagraph("idle · ~/pibot"), RichBlockDivider()},
		Footer: []map[string]any{RichBlockFooter("tokens")},
	}
	composed := parts.Compose(content)
	stripped := StripStatusLineWhen(composed, true)
	if n := countBlocksOfType(stripped, "divider"); n != 1 {
		t.Errorf("stripping the header took the answer's own rule too: %d divider(s) in %#v", n, stripped)
	}
	if n := countBlocksOfType(stripped, "footer"); n != 0 {
		t.Errorf("the footer survived the strip: %d", n)
	}
	if RichTextPlain(stripped[0]) != "para one" {
		t.Errorf("the stripped answer does not begin with the run's own first block: %#v", stripped[0])
	}
}
