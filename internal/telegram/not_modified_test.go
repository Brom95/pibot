package telegram

import (
	"errors"
	"net/http"
	"testing"
)

// TestTheTransportRecognisesAnEditThatChangedNothing is what the bridge needs from its transport: when
// Telegram answers 400 with "message is not modified", the message already sits in exactly the state the
// bridge asked for - which is not a failure to report to a chat, and not a reason to say the same word
// a second time. Measured live 2026-11-02 21:26:28 on a stale tap whose controls had already been taken
// off by the tap before it: the daemon read this answer as a failure and sent the closing word again.
func TestTheTransportRecognisesAnEditThatChangedNothing(t *testing.T) {
	notModified := &APIError{
		Method:      "editMessageText",
		Code:        http.StatusBadRequest,
		Description: "Bad Request: message is not modified: specified new message content and reply markup are exactly the same as a current content and reply markup of the message",
	}
	if !IsMessageNotModified(notModified) {
		t.Fatalf("the transport did not recognise the answer it produced itself: %v", notModified)
	}
	// The other 400 the same method answers with must stay a real failure: a message that is gone is not
	// a message already in the wanted state, and the chat has to be told the cleanup could not happen.
	for _, other := range []error{
		&APIError{Method: "editMessageText", Code: http.StatusBadRequest, Description: "Bad Request: message to edit not found"},
		&APIError{Method: "editMessageText", Code: http.StatusBadRequest, Description: "Bad Request: can't parse entities"},
		errors.New("some other failure"),
		nil,
	} {
		if IsMessageNotModified(other) {
			t.Fatalf("%v was read as an edit that changed nothing; it is not one", other)
		}
	}
}
