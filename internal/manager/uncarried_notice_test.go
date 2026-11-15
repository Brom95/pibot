package manager

import (
	"testing"

	"github.com/brom/pibot/internal/contract"
)

// TestAChatIsToldOncePerRunThatAQuestionCannotBeAnsweredFromIt: a notice a reader has to read is not a
// meter running. The first question this transport cannot answer is named, the ones after it in the same
// run are not, and a different chat still gets its own notice.
func TestAChatIsToldOncePerRunThatAQuestionCannotBeAnsweredFromIt(t *testing.T) {
	m := &Manager{}
	one := contract.ConversationIDFromInt64(11)
	second := contract.ConversationIDFromInt64(22)
	if !m.takeUncarriedNoticeSlot(one) {
		t.Fatalf("the first notice for a chat was turned away before anything was said")
	}
	if m.takeUncarriedNoticeSlot(one) {
		t.Fatalf("a second notice was allowed for the same chat in the same run")
	}
	if !m.takeUncarriedNoticeSlot(second) {
		t.Fatalf("chat %v was refused its notice because another chat spoke first", second)
	}
	m.clearUncarriedNoticeSlot(one)
	if !m.takeUncarriedNoticeSlot(one) {
		t.Fatalf("a new run was refused the notice the closed run gave back")
	}
}
