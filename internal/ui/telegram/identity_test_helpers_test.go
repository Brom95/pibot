package telegram

import (
	"github.com/brom/pibot/internal/contract"
)

// convOf names the conversation identity a test means when it writes a chat number, for the tests that build a
// value the centre keys by conversation (row 14.5 step 2a of layered-module-architecture). It lives in a
// _test.go file: no production path reaches it, and no production code grows a dependency on it.
func convOf(chatID int64) contract.ConversationID {
	return contract.ConversationIDFromInt64(chatID)
}
