package bot

import (
	"bytes"
	"context"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/manager"
	"github.com/brom/pibot/internal/telegram"
)

// What poisoned the live menu refusal of 2026-11-03 (total=59 bot=11 agent=48,
// BOT_COMMANDS_TOO_MUCH) was measured against the Bot API by the end of that day, and it
// was not the number of commands: Telegram accepts a list of 100 and refuses the 101st,
// and it accepts a list of 59. What it refuses is the sum of the description lengths in
// one call. Probed with descriptions of 250 characters each: twenty of them - five
// thousand characters in total - were accepted, and adding one more character to one of
// them (five thousand and one) was refused. The unit is the one Telegram states its
// bounds in, Unicode code points, not bytes and not UTF-16 units: the same five thousand
// characters built of Cyrillic (ten thousand bytes) and of emoji (ten thousand UTF-16
// units) were both accepted. The captured answer for this project adds up to 5206
// characters of description, which is why the declared half plus the agent's commands
// was refused while the declared half alone never was.
//
// The bridge therefore has to fit the offer before Telegram sees it: the longest
// descriptions are shortened first, so every command the reader can press stays in the
// menu, and dropping agent commands is what happens only when no shortening left above
// the floor can make the offer fit.
func TestTheMenuOfferIsFittedToTelegramsDescriptionBudgetBeforeItIsSent(t *testing.T) {
	var buf bytes.Buffer
	log.SetOutput(&buf)
	defer log.SetOutput(os.Stderr)

	// Since the offer rule of command-menu-carries-this-project curates the offer before fitting, the
	// captured answer of 2026-11-03 no longer reaches this step whole: the foreign commands it was filled
	// with are held out upstream, and what survives for one project sits far below the budget. The pressure
	// the fitting runs under is built here instead, in the measured shape of that day's refusal: this
	// project's own commands (source paths under the bound root, the kind the bridge keeps) carrying
	// descriptions at the per-command bound, the probe length Telegram was pushed to on 2026-11-03.
	long := strings.Repeat("Описание ", 32) // 256 characters, at the per-command bound
	captured := make([]manager.AgentCommand, 0, 24)
	untouched := 0
	for i := 0; i < 24; i++ {
		c := manager.AgentCommand{Name: fmt.Sprintf("proj%02d", i), Description: long, Source: "prompt",
			SourcePath: fmt.Sprintf("/tmp/some-project/.pi/prompts/proj%02d.md", i)}
		captured = append(captured, c)
		untouched += telegram.Characters(c.Description)
	}
	if untouched <= telegram.MenuDescriptionTotalMax {
		t.Fatalf("the stress fixture carries only %d characters of description, below the refusal measured on 2026-11-03", untouched)
	}

	ft := &fakeTransport{}
	b := menuBot(t, ft, captured...)
	if err := b.applyMenuCommands(context.Background(), 42); err != nil {
		t.Fatalf("fitting the menu to the description budget was reported as a failure: %v", err)
	}
	if menuOffers(ft) != 1 {
		t.Fatalf("the bridge offered the menu %d times: it had to be refused before it offered something Telegram takes", menuOffers(ft))
	}
	offer := ft.setCommands[0]
	total := 0
	for _, c := range offer {
		total += telegram.Characters(c.Description)
		if reason := telegram.AdvertRefusal(c); reason != "" {
			t.Fatalf("the offer carries a command Telegram cannot take: %s", reason)
		}
	}
	if total > telegram.MenuDescriptionTotalMax {
		t.Fatalf("the offer carries %d characters of description, over the measured budget of %d", total, telegram.MenuDescriptionTotalMax)
	}
	if len(offer) < len(captured) {
		t.Fatalf("the offer kept %d of the %d agent commands it was given, though shortening descriptions was enough", len(offer), len(captured))
	}
	recorded := buf.String()
	if !strings.Contains(recorded, "menu shortened") {
		t.Fatalf("the journal must say that descriptions were shortened and what they were shortened to, got %q", recorded)
	}
	if !strings.Contains(recorded, "budget="+strconv.Itoa(telegram.MenuDescriptionTotalMax)) {
		t.Fatalf("the journal does not name the budget it fitted the menu to, got %q", recorded)
	}
	if strings.Contains(recorded, "menu refused") {
		t.Fatalf("the bridge still offered a menu Telegram refuses: %q", recorded)
	}
}
