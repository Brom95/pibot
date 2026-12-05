package telegram

import (
	"context"
	"testing"
)

// TestTheManageMenuCarriesTheDeletionOfTheProject states the reader's ask for a whole deletion
// (delete-a-project-with-its-sessions, row 3.1): the management submenu carries a control that starts
// the deletion of the project itself, a second explicit confirmation names what is lost, and the
// confirmed press removes the project through the centre's door and answers with a word on the message
// that was pressed on - its controls leading to the projects browser, because the manage menu would
// name a project that no longer exists.
func TestTheManageMenuCarriesTheDeletionOfTheProject(t *testing.T) {
	dir := t.TempDir()
	h := &stubAgent{dirs: []string{dir}, lastDir: dir}
	ft := &fakeTransport{}
	b := &Bot{cfg: &Settings{WorkingDir: dir}, tg: ft}
	wireAllPorts(b, h)
	ctx := context.Background()

	// The submenu carries the deletion of the project, beside the deletion of the finished sessions.
	carried := false
	for _, row := range b.manageMenuRows(0) {
		for _, btn := range row {
			if btn.CallbackData == DeleteProjectActionCallback(0) {
				carried = true
			}
		}
	}
	if !carried {
		t.Fatal("the project management submenu carries no control that deletes the project itself")
	}

	// The press asks the confirmation on the message it was made on, and the question names both losses.
	if err := b.HandleCallbackQuery(ctx, pressedOn(731, DeleteProjectActionCallback(0))); err != nil {
		t.Fatalf("HandleCallbackQuery(delete-project): %v", err)
	}
	ft.mu.Lock()
	asked := ""
	if len(ft.editedTexts) > 0 {
		asked = ft.editedTexts[len(ft.editedTexts)-1]
	}
	var askMarkup map[string]any
	if len(ft.editedTextMarkup) > 0 {
		askMarkup = ft.editedTextMarkup[len(ft.editedTextMarkup)-1]
	}
	ft.mu.Unlock()
	if asked != Sentence(ConfirmDeleteProjectText) {
		t.Fatalf("the confirmation asked %q, want the words that name both losses: %q", asked, Sentence(ConfirmDeleteProjectText))
	}
	// The confirmation control carries the project the way the deletion of the finished sessions carries
	// it: the short index the manage menu was drawn with, resolved back to the directory when pressed.
	if data := keyboardCallbackData(askMarkup); !containsString(data, ConfirmDeleteProjectCallback("0")) {
		t.Fatalf("the confirmation carries %v, want the confirm control %q", data, ConfirmDeleteProjectCallback("0"))
	}
	// Nothing is removed until the deletion is confirmed a second time: the press that asked the question
	// reached the centre for no project.
	if len(h.deletedProjects) != 0 {
		t.Fatalf("the deletion reached the centre before the confirmation: %v", h.deletedProjects)
	}

	// The confirmed press removes the project through the door and answers with a word, not a menu.
	if err := b.HandleCallbackQuery(ctx, pressedOn(731, ConfirmDeleteProjectCallback("0"))); err != nil {
		t.Fatalf("HandleCallbackQuery(confirm-delete-project): %v", err)
	}
	if len(h.deletedProjects) != 1 || h.deletedProjects[0] != dir {
		t.Fatalf("the deletion reached the centre for %v, want exactly the project %q", h.deletedProjects, dir)
	}
	ft.mu.Lock()
	answered := ""
	if len(ft.editedTexts) > 0 {
		answered = ft.editedTexts[len(ft.editedTexts)-1]
	}
	var answeredMarkup map[string]any
	if len(ft.editedTextMarkup) > 0 {
		answeredMarkup = ft.editedTextMarkup[len(ft.editedTextMarkup)-1]
	}
	ft.mu.Unlock()
	if answered != Sentence(ProjectDeleted) {
		t.Fatalf("the answer word was %q, want %q", answered, Sentence(ProjectDeleted))
	}
	if data := keyboardCallbackData(answeredMarkup); !containsString(data, BackCallback(ScreenProjects)) {
		t.Fatalf("the answer left the controls %v, want the way back to the projects browser", data)
	}
}

func containsString(list []string, want string) bool {
	for _, s := range list {
		if s == want {
			return true
		}
	}
	return false
}
