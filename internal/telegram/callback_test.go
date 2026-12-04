package telegram

import (
	"strconv"

	"strings"

	"testing"
)

// TestCheckCallbackKeyRefusesAKeyTelegramWillNotDeliver pins the transport rule to the API wording
// quoted in callback.go: a key over the limit is refused, one exactly at it passes, and the unit is
// bytes rather than characters.
func TestCheckCallbackKeyRefusesAKeyTelegramWillNotDeliver(t *testing.T) {

	long := strings.Repeat("x", CallbackDataMaxBytes+1)

	err := CheckCallbackKey(long)

	if err == nil {

		t.Fatalf("a %d byte key was accepted, the limit is %d", len(long), CallbackDataMaxBytes)

	}

	if !strings.Contains(err.Error(), strconv.Itoa(CallbackDataMaxBytes)) || !strings.Contains(err.Error(), strconv.Itoa(len(long))) {

		t.Fatalf("the refusal names neither the limit nor the byte count: %v", err)

	}

	if err := CheckCallbackKey(strings.Repeat("x", CallbackDataMaxBytes)); err != nil {

		t.Fatalf("a key exactly at the limit was refused: %v", err)

	}

	multiByte := strings.Repeat("é", 40)

	if len([]byte(multiByte)) <= CallbackDataMaxBytes {

		t.Fatalf("the test no longer builds a key short in runes and long in bytes")

	}

	if err := CheckCallbackKey(multiByte); err == nil {

		t.Fatalf("a key of %d runes and %d bytes was accepted, the limit is in bytes", len([]rune(multiByte)), len([]byte(multiByte)))

	}

}
