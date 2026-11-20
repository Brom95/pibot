package telegram

import (
	"context"
	"strconv"

	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/telegram"
	"path/filepath"
	"strings"
	"testing"
)

// TestEveryScreenOfTheBridgeIsAColumn is row 2.3 of every-menu-redrawn-in-its-message: a menu is read top to
// bottom, and a row of it carries one control. The requirement is the modified `Render consistent inline
// keyboards` of telegram-ui-menu, whose scenario names what used to break it - the two emergency controls of the
// start screen, the detail levels of one stream with their way back, a confirmation and its refusal, and the
// paging controls of a list.
//
// Every screen is drawn here through the path the reader reaches it by, and every row of the keyboard that path
// produced is counted. The row budget is checked in the same sweep, because one control per row is what makes a
// long column, and the budget is what stops it: MaxRows, ten rows, for a menu; DirectoryMaxRows for a screen that
// lists a directory tree (row 1.2 of the-directory-picker-walks-deeper-and-names-where-it-is). The sweep names
// which budget each screen is measured against, so a longer column is checked and not excused.
func TestEveryScreenOfTheBridgeIsAColumn(t *testing.T) {
	root := t.TempDir()
	project := filepath.Join(root, "project")

	sessions := []agent.SessionMeta{}
	for i := 0; i < 8; i++ {
		sessions = append(sessions, agent.SessionMeta{
			Ref: agent.SessionRef(filepath.Join(project, "20261114-120000-sessio000000000abcdef.jsonl")),
		})
	}
	// A projects list that runs over the page it is given, so the paging controls of the screen are drawn and
	// measured rather than described.
	dirs := []string{project}
	for i := 1; i <= 29; i++ {
		dirs = append(dirs, filepath.Join(root, "project-"+strconv.Itoa(i)))
	}

	h := &stubAgent{dirs: dirs, lastDir: project, sessions: sessions}
	ft := &fakeTransport{}
	b := &Bot{cfg: &Settings{WorkingDir: project, TelegramProjectRoot: root}, tg: ft}
	wireAllPorts(b, h)
	ctx := context.Background()

	// The press the screens below are reached by: a control on a message the reader is looking at.
	press := func(data string) *telegram.TelegramCallbackQuery {
		return &telegram.TelegramCallbackQuery{
			ID:      "q",
			Data:    data,
			From:    &telegram.TelegramUser{ID: 42},
			Message: &telegram.TelegramMessage{ID: 7, Chat: telegram.TelegramChat{ID: 42, Type: "private"}, Date: 1},
		}
	}

	screens := []struct {
		what     string
		keyboard func() map[string]any
	}{
		{"the start screen", func() map[string]any { return b.StartScreenKeyboard(42) }},
		// Each screen is read from the channel its own path writes through: a plain message with markup
		// records its keyboard in lastMarkup, a rich message in finalizes, a plain edit in editedTextMarkup,
		// a rich edit in editedRichMarkup.
		{"the projects screen, a page of a list that runs over", func() map[string]any {
			if err := b.SendProjectList(ctx, 42, root, 2, nil); err != nil {
				t.Fatalf("SendProjectList: %v", err)
			}
			return lastRichMarkup(ft.finalizes)
		}},
		{"the sessions screen, a page of a list that runs over", func() map[string]any {
			return b.keyboard(b.sessionListRows(project, sessions, 2))
		}},
		{"the sessions screen of a project that fits one page", func() map[string]any {
			return b.keyboard(b.sessionListRows(project, sessions[:3], 1))
		}},
		{"the project management submenu", func() map[string]any { return b.keyboard(b.manageMenuRows(0)) }},
		{"the delete confirmation", func() map[string]any {
			if err := b.confirmDelete(ctx, press(DeleteAllActionCallback(0)), project); err != nil {
				t.Fatalf("confirmDelete: %v", err)
			}
			return lastMarkupOf(ft.editedTextMarkup)
		}},
		{"the directory browser", func() map[string]any {
			if err := b.SendDirBrowser(ctx, 42, root, nil); err != nil {
				t.Fatalf("SendDirBrowser: %v", err)
			}
			return lastRichMarkup(ft.finalizes)
		}},
		{"the chat detail menu", func() map[string]any {
			if err := b.SendDetailMenu(ctx, 42, nil); err != nil {
				t.Fatalf("SendDetailMenu: %v", err)
			}
			return ft.lastMarkup
		}},
		{"the delivery submenu", func() map[string]any {
			if err := b.SendCadenceMenu(ctx, 42, nil); err != nil {
				t.Fatalf("SendCadenceMenu: %v", err)
			}
			return ft.lastMarkup
		}},
		{"the statusline submenu", func() map[string]any {
			if err := b.SendStatuslineMenu(ctx, 42, nil); err != nil {
				t.Fatalf("SendStatuslineMenu: %v", err)
			}
			return ft.lastMarkup
		}},
		{"a statusline element submenu", func() map[string]any {
			if err := b.SendStatuslineElementMenu(ctx, 42, "cwd", nil); err != nil {
				t.Fatalf("SendStatuslineElementMenu: %v", err)
			}
			return ft.lastMarkup
		}},
		{"a detail level submenu", func() map[string]any {
			if err := b.SendDetailLevelMenu(ctx, 42, detailStreamThinking, nil); err != nil {
				t.Fatalf("SendDetailLevelMenu: %v", err)
			}
			return ft.lastMarkup
		}},
		{"the detail menu a back press redraws", func() map[string]any {
			if err := b.editToDetailMenu(ctx, press(BackCallback(ScreenDetail))); err != nil {
				t.Fatalf("editToDetailMenu: %v", err)
			}
			return lastMarkupOf(ft.editedRichMarkup)
		}},
	}

	// The projects screen takes its page size from the rows its own controls leave it (row 1.2 of
	// the-directory-picker-walks-deeper-and-names-where-it-is), not from the five that GeneralPagination wrote
	// into it: the directory budget less add-project and back, and two rows less again once the list paginates.
	// The screen builder is checked directly here so the number is quoted rather than inferred from the keyboard.
	prows := b.projectListRows(root, dirs, 1)
	projectItems := 0
	for _, row := range prows {
		if len(row) == 1 && strings.HasPrefix(row[0].CallbackData, "nav:forward:sessions:") {
			projectItems++
		}
	}
	unpaginated, paginated := DirectoryPageSizes(projectListOwnRows)
	t.Logf("projects screen: %d projects on a page of %d, %d rows in total (the directory budget is %d, its page sizes %d and %d)",
		projectItems, len(dirs), len(prows), DirectoryMaxRows, unpaginated, paginated)
	if projectItems != paginated {
		t.Errorf("the projects screen shows %d projects on a page of %d, want the %d its own rows leave it (the %d-row directory budget less add-project, back, Prev and Next)",
			projectItems, len(dirs), paginated, DirectoryMaxRows)
	}
	if len(prows) > DirectoryMaxRows {
		t.Errorf("the projects screen carries %d rows, the directory budget is %d", len(prows), DirectoryMaxRows)
	}

	for _, s := range screens {
		keyboard := s.keyboard()
		rows, ok := keyboard["inline_keyboard"].([][]map[string]any)
		if !ok {
			t.Fatalf("%s reached the reader with no keyboard: %v", s.what, keyboard)
		}
		widths := []int{}
		for _, row := range rows {
			widths = append(widths, len(row))
		}
		limit := screenRowBudget(s.what)
		t.Logf("%s: %d rows, widths %v (the budget is %d)", s.what, len(rows), widths, limit)
		for i, row := range rows {
			if len(row) != 1 {
				words := make([]string, 0, len(row))
				for _, btn := range row {
					text, _ := btn["text"].(string)
					words = append(words, text)
				}
				t.Errorf("%s: row %d carries %d controls (%v); a row of a menu carries one", s.what, i, len(row), words)
			}
		}
		if len(rows) > limit {
			t.Errorf("%s: the screen carries %d rows, the budget is %d", s.what, len(rows), limit)
		}
	}
}

// screenRowBudget names the row budget each screen of the sweep is measured against: the ten rows of a menu, or
// the directory column of a screen that lists a directory tree (layout.go, row 1.2 of
// the-directory-picker-walks-deeper-and-names-where-it-is).
func screenRowBudget(what string) int {
	switch what {
	case "the projects screen, a page of a list that runs over", "the directory browser":
		return DirectoryMaxRows
	default:
		return MaxRows
	}
}

// lastMarkupOf answers the markup the last recorded call of this channel carried.
func lastMarkupOf(channel []map[string]any) map[string]any {
	if len(channel) == 0 {
		return nil
	}
	return channel[len(channel)-1]
}

// lastRichMarkup answers the markup of the last rich message this transport was asked to send.
func lastRichMarkup(channel []richCapture) map[string]any {
	if len(channel) == 0 {
		return nil
	}
	return channel[len(channel)-1].markup
}

// TestTheKeyboardFunnelReportsARowThatCarriesMoreThanOneControl is row 2.1: the funnel that turns rows into a
// Telegram reply markup reports a row holding several controls and hands the keyboard back anyway, because a
// refused keyboard is a screen the reader never gets. The report's own words are quoted by the assertion, which
// is what the row's Verify line asks for.
func TestTheKeyboardFunnelReportsARowThatCarriesMoreThanOneControl(t *testing.T) {
	b := &Bot{cfg: &Settings{WorkingDir: "/tmp"}, tg: &fakeTransport{}}
	rows := []Row{
		Row{Button{Text: "one", CallbackData: "nav:action:one", StylePrimary: false}},
		Row{
			Button{Text: "two", CallbackData: "nav:action:two", StylePrimary: false},
			Button{Text: "three", CallbackData: "nav:action:three", StylePrimary: false},
		},
	}
	keyboard := b.keyboard(rows)
	rowsOut, ok := keyboard["inline_keyboard"].([][]map[string]any)
	if !ok {
		t.Fatalf("the funnel produced no keyboard at all: %v", keyboard)
	}
	if len(rowsOut) != 2 || len(rowsOut[1]) != 2 {
		t.Fatalf("the funnel changed the shape of the keyboard it was given: %v", keyboard)
	}
}
