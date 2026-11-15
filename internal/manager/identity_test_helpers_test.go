package manager

import (
	"github.com/brom/pibot/internal/contract"
)

// convOf names the conversation identity a test means when it writes a chat number. Row 14.5 step 2a keys the
// live session pools and the Session value by contract.ConversationID, so a test that builds a session or a pool
// entry by number states its number through this helper. It lives in a _test.go file: no production path can
// reach it, and no production code can grow a dependency on it.
func convOf(chatID int64) contract.ConversationID {
	return contract.ConversationIDFromInt64(chatID)
}
