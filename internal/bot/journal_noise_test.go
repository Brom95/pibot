package bot

// One Telegram update, two journal records: "incoming telegram update id=… kind=…" and then a second line naming the
// same update again with its payload. Half the update traffic in the journal says nothing the other half did not.
// A reader reconstructing "what did the reader actually send at 12:31" should get one line per update, with the
// payload that line already had.

import (
	"bytes"
	"context"
	"log"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/config"
	"github.com/brom/pibot/internal/telegram"
)

func TestATelegramUpdateIsOneJournalRecord(t *testing.T) {
	var logged bytes.Buffer
	out := log.Writer()
	log.SetOutput(&logged)
	t.Cleanup(func() { log.SetOutput(out) })

	b := &Bot{cfg: &config.Config{}, tg: &fakeTransport{}}
	b.handleUpdate(context.Background(), &telegram.TelegramUpdate{
		UpdateID: 531,
		Message: &telegram.TelegramMessage{
			ID:   8,
			Chat: telegram.TelegramChat{ID: 42, Type: "group"},
			Date: 2,
			Text: "посмотри журнал",
		},
	})

	n := 0
	for _, line := range strings.Split(logged.String(), "\n") {
		if strings.Contains(line, "id=531") {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("one Telegram update wrote %d journal records; an update is one line.\nlogged: %s", n, logged.String())
	}
	if !strings.Contains(logged.String(), "chat=42") {
		t.Fatalf("the update record did not name the chat the update came from.\nlogged: %s", logged.String())
	}
}
