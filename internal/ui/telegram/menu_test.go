package telegram

import (
	"strings"
	"testing"
	"unicode/utf16"
)

// The menu rules moved here from the bridge under row 4.3, and row 16.14 (Decision 18) moved the
// bridge itself under this package. These tests are written here
// rather than only inherited from the bridge's tests, because the decisions they pin - what
// is advertised, in which order, and what counts as the same menu twice - belong to this
// layer. The bounds are supplied as a Rules value with numbers invented for the test: this
// layer is not allowed to know the transport's measured numbers, and a test that hard-codes
// 64 or 256 here would be exactly the duplication the row is moving out.

func testRules() Rules {
	return Rules{
		MaxCommandNameLen:   12,
		MaxDescriptionLen:   40,
		MaxTotalDescription: 60,
		MaxEntries:          5,
		DescriptionFloor:    8,
		CountCharacters:     countForTest,
	}
}

// countForTest counts the way Telegram counts a character - UTF-16 code units, so an astral
// character takes two - which is the measurement internal/telegram recorded.
func countForTest(text string) int { return len(utf16.Encode([]rune(text))) }

func TestAComposedMenuCutsAtTheStatedEntryLimitAndDropsOnlyAgentEntries(t *testing.T) {
	base := []Entry{{Command: "status"}, {Command: "logs"}}
	presented := make([]Presentation, 0, 6)
	for i := 0; i < 6; i++ {
		presented = append(presented, Presentation{Name: "tool_" + itoaForTest(i), Description: "d", AgentName: "tool" + itoaForTest(i)})
	}
	lookup := map[string]string{}
	commands := ComposeMenu(base, presented, lookup, testRules())
	if len(commands) != 5 {
		t.Fatalf("a composed menu carries %d entries against a limit of 5: %v", len(commands), commands)
	}
	if commands[0].Command != "status" || commands[1].Command != "logs" {
		t.Fatalf("an agent command took a place in front of the interface's own commands: %v", commands)
	}
	agent := 0
	for _, c := range commands {
		if strings.HasPrefix(c.Command, "tool_") {
			agent++
		}
	}
	if agent != 3 {
		t.Fatalf("a cut at the limit kept %d agent entries where it should keep 3: %v", agent, commands)
	}
	if len(lookup) != 3 {
		t.Fatalf("the menu entries that stand for an agent command recorded %d mappings, expected 3: %v", len(lookup), lookup)
	}
}

func TestAnAgentCommandCannotShadowACommandTheInterfaceDeclares(t *testing.T) {
	presented := []Presentation{{Name: "status", Description: "the agent's own status", AgentName: "status_tool"}}
	lookup := map[string]string{}
	commands := ComposeMenu([]Entry{{Command: "status", Description: "the bridge's own"}}, presented, lookup, testRules())
	if len(commands) != 1 || commands[0].Description != "the bridge's own" {
		t.Fatalf("an agent command shadowed what the interface declares: %v", commands)
	}
	if _, ok := lookup["status"]; ok {
		t.Fatalf("a menu entry the interface declared was mapped to an agent command, so a press would invoke the agent: %v", lookup)
	}
}

func TestFitDescriptionsShortensToTheBudgetAndRefusesWhenEvenTheFloorIsTooMuch(t *testing.T) {
	rules := testRules()
	commands := []Entry{{Command: "a", Description: strings.Repeat("x", 40)}, {Command: "b", Description: strings.Repeat("y", 40)}}
	fitted, shortened, ceiling, fits := FitDescriptions(commands, rules)
	if !fits {
		t.Fatalf("two 40-character descriptions against a budget of %d were declared impossible", rules.MaxTotalDescription)
	}
	if shortened != 2 || ceiling == 0 {
		t.Fatalf("the offer was not fitted by shortening descriptions: shortened=%d ceiling=%d", shortened, ceiling)
	}
	if total := DescriptionTotal(fitted, rules); total > rules.MaxTotalDescription {
		t.Fatalf("a fitted offer still carries %d characters of description against a budget of %d", total, rules.MaxTotalDescription)
	}

	// Ten entries at the floor each: no shorter description this layer is willing to show
	// fits the budget, so the answer must be that the offer does not fit - that is where the
	// caller drops the agent half instead of silently registering a menu Telegram refuses.
	rules.MaxEntries = 10
	many := make([]Entry, 0, 10)
	for i := 0; i < 10; i++ {
		many = append(many, Entry{Command: "c" + itoaForTest(i), Description: strings.Repeat("z", 40)})
	}
	if _, _, _, fits := FitDescriptions(many, rules); fits {
		t.Fatalf("10 descriptions at the floor of %d characters were said to fit a budget of %d", rules.DescriptionFloor, rules.MaxTotalDescription)
	}
}

func TestAMenuSignatureCannotBeForgedByAnotherCommandsText(t *testing.T) {
	first := Signature([]Entry{{Command: "ab", Description: "c"}})
	forged := Signature([]Entry{{Command: "a", Description: "bc"}})
	if first == forged {
		t.Fatalf("two different menus carry the same signature %q, so an unchanged menu could be claimed without re-registering it", first)
	}
	same := Signature([]Entry{{Command: "ab", Description: "c"}, {Command: "d", Description: "e"}})
	if again := Signature([]Entry{{Command: "ab", Description: "c"}, {Command: "d", Description: "e"}}); again != same {
		t.Fatal("the same menu twice produced two signatures, so an unchanged menu would be re-registered every time")
	}
}

func itoaForTest(n int) string {
	if n == 0 {
		return "0"
	}
	digits := ""
	for n > 0 {
		digits = string(rune('0'+n%10)) + digits
		n /= 10
	}
	return digits
}
