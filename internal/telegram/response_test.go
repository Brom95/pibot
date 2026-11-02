package telegram

// Delivery identity is read once, here, because it is the transport's own answer shape that is
// being read. The bridge used to carry its own reader of the same field (task 5.4 of
// layered-module-architecture removed it along with the run record it sat in), which meant two
// packages decoded the same Telegram response field with two rule sets.

import "testing"

func TestMessageIDOfReadsTheIdentityADeliveryMethodReturns(t *testing.T) {
	// A send method returns the sent Message object; a JSON decoder hands the number over as a
	// float64, which is the shape the daemon actually sees.
	fromJSON := map[string]any{"message_id": float64(14184), "date": float64(1762000000)}
	if got := MessageIDOf(fromJSON); got != "14184" {
		t.Errorf("map[string]any with a float64 = %q, want 14184", got)
	}
	for _, fields := range []map[string]any{
		{"message_id": int64(14184)},
		{"message_id": 14184},
		{"message_id": "14184"},
	} {
		if got := MessageIDOf(fields); got != "14184" {
			t.Errorf("%v = %q, want 14184", fields, got)
		}
	}
	// A hand-built response, which is the shape a test transport writes.
	if got := MessageIDOf(map[string]string{"message_id": "14184"}); got != "14184" {
		t.Errorf("map[string]string = %q, want 14184", got)
	}
	// A decoded incoming message object is the same Message object a send method answers with.
	if got := MessageIDOf(&TelegramMessage{ID: 14184}); got != "14184" {
		t.Errorf("*TelegramMessage = %q, want 14184", got)
	}
}

// TestMessageIDOfReportsNothingWhenTheAnswerCarriesNoIdentity is the edge case the API states
// rather than the library inventing: editMessageText answers True when there was nothing to
// change, so no identity is a legitimate answer and not a failure. A caller that treated it as a
// failure would report a delivery error for a message that is sitting in the chat unchanged.
func TestMessageIDOfReportsNothingWhenTheAnswerCarriesNoIdentity(t *testing.T) {
	for _, answer := range []any{
		true,
		false,
		nil,
		"true",
		map[string]any{},
		map[string]any{"message_id": nil},
		map[string]string{},
		&TelegramMessage{},
		(*TelegramMessage)(nil),
	} {
		if got := MessageIDOf(answer); got != "" {
			t.Errorf("MessageIDOf(%v) = %q, want the empty string", answer, got)
		}
	}
}
