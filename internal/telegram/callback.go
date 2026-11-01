package telegram

import (
	"errors"

	"fmt"
)

// ErrCallbackTooLong is what a key over the Telegram byte limit is refused with. It is exported so
// the centre can report a refusal rather than discover it as a dead button in chat.
var ErrCallbackTooLong = errors.New("callback data over Telegram's limit")

// CheckCallbackKey refuses a key Telegram will not deliver, naming the key and its byte length.
// core.telegram.org/bots/api states the rule in bytes: "Data to be sent in a callback query to
// the bot when the button is pressed, 1-64 bytes". A button carrying a longer key sends fine
// and answers nothing, which is why the check is a refusal and not a truncation.
func CheckCallbackKey(key string) error {

	if n := len([]byte(key)); n > CallbackDataMaxBytes {

		return fmt.Errorf("%w: %d bytes for %q, limit %d", ErrCallbackTooLong, n, key, CallbackDataMaxBytes)

	}

	return nil

}
