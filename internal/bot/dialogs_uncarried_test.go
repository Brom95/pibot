package bot

import (
	"context"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/contract"
	tui "github.com/brom/pibot/internal/ui/telegram"
)

// TestAQuestionThatCannotBeAnsweredFromTheChatIsNamedToTheChat is row 3.4: the notice reaches the reader
// through the same report a run travels on, it says what cannot be answered here, and it offers no
// control - because answering such a question from the chat would be this daemon inventing what the
// reader meant.
func TestAQuestionThatCannotBeAnsweredFromTheChatIsNamedToTheChat(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{tg: ft}
	b.handleStreamEvent(context.Background(), contract.Event{
		Kind:         contract.QuestionUncarried,
		Conversation: contract.ConversationIDFromInt64(42),
		Text:         "Set this as your working text",
	})

	if len(ft.sentTexts) != 1 {
		t.Fatalf("the chat was sent %v, want one notice naming the question that cannot be answered here", ft.sentTexts)
	}
	said := ft.sentTexts[0]
	if !strings.Contains(said, tui.Sentence(tui.QuestionUncarried)) {
		t.Fatalf("the notice is %q, and it never says that this chat is not the place to answer", said)
	}
	if !strings.Contains(said, "Set this as your working text") {
		t.Fatalf("the asking side own words were dropped: %q", said)
	}
	if ft.lastMarkup != nil {
		t.Fatalf("controls were offered for a question that cannot be answered from the chat: %v", ft.lastMarkup)
	}
}
