package manager

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/contract"
)

// fakePrompt is the prompt path recorded rather than served. The interface is embedded so that an ask
// reaching anything other than SendPrompt hits the nil embedded value: a centre that drove the prompt
// path through some other door would fail the test instead of being quietly answered.
type fakePrompt struct {
	promptPath

	calls     int
	chatID    int64
	dir       string
	text      string
	images    []agent.Image
	attach    []string
	returnErr error
}

func (f *fakePrompt) SendPrompt(_ context.Context, chatID int64, dir, text string, images []agent.Image, attachments []string) error {
	f.calls++
	f.chatID, f.dir, f.text, f.images, f.attach = chatID, dir, text, images, attachments
	return f.returnErr
}

// TestASubmittedPromptTravelsTheOrchestrationsOwnPromptPathWithTheBoundDirectory is row 5.2's submit ask
// for the case the tree can actually mean: what a reader said reaches the agent side through the one
// prompt path this package declares, with the project taken from the conversation's binding and nothing
// else attached.
//
// Fails when: the prompt goes to a second path, the directory is taken from the caller rather than the
// binding, the chat identity is lost on the way through, or the centre starts inventing media.
func TestASubmittedPromptTravelsTheOrchestrationsOwnPromptPathWithTheBoundDirectory(t *testing.T) {
	bindings := NewBindings()
	bindings.Ensure(42).Dir = "/srv/project"
	prompt := &fakePrompt{}
	centre := NewCentre(bindings, mustDetailStore(t), &recordingReporter{})
	centre.doors = Doors{Prompts: prompt}

	if err := centre.Submit(context.Background(), contract.ConversationIDFromInt64(42), "what to do next", nil); err != nil {
		t.Fatalf("Submit refused a bound conversation with a prompt: %v", err)
	}
	if prompt.calls != 1 {
		t.Fatalf("the prompt path was asked %d times, want once", prompt.calls)
	}
	if prompt.chatID != 42 {
		t.Errorf("the prompt reached the path keyed by %d, want the chat the conversation identity carries", prompt.chatID)
	}
	if prompt.dir != "/srv/project" {
		t.Errorf("the prompt runs in %q, want the directory this conversation is bound to", prompt.dir)
	}
	if prompt.text != "what to do next" {
		t.Errorf("the prompt reached the agent side as %q, want the reader's words carried unchanged", prompt.text)
	}
	if prompt.images != nil || prompt.attach != nil {
		t.Errorf("the centre attached things the reader never sent: images=%v attachments=%v", prompt.images, prompt.attach)
	}
}

// TestAPromptCarryingMediaHandlesIsRefusedWithTheMissingCoreAskNamed is the half of this ask the core
// cannot serve yet, and the refusal has to say which ask is missing: a handle the centre cannot resolve
// is not a thing it should pass along and hope.
//
// Fails when: media handles reach the prompt path as attachments, or the refusal stops naming the absent
// core ask, or the prompt path is entered before the refusal.
func TestAPromptCarryingMediaHandlesIsRefusedWithTheMissingCoreAskNamed(t *testing.T) {
	bindings := NewBindings()
	bindings.Ensure(42).Dir = "/srv/project"
	prompt := &fakePrompt{}
	centre := NewCentre(bindings, mustDetailStore(t), &recordingReporter{})
	centre.doors = Doors{Prompts: prompt}

	err := centre.Submit(context.Background(), contract.ConversationIDFromInt64(42), "look at the picture too", []contract.MediaRef{"handle-1", "handle-2"})
	if err == nil {
		t.Fatal("Submit answered a prompt carrying media handles, which is the centre guessing what a handle holds")
	}
	if prompt.calls != 0 {
		t.Errorf("the prompt path was entered %d times for an ask that should have been refused first", prompt.calls)
	}
	text := err.Error()
	for _, want := range []string{"Submit", "2 media handles", "no ask that resolves a handle"} {
		if !strings.Contains(text, want) {
			t.Errorf("the refusal %q does not name %q", text, want)
		}
	}
}

// TestASubmitForAnUnboundConversationRefusesRatherThanRunningInTheWrongDirectory guards the shape of
// failure the change forbids: a centre that had to invent a working directory would run the reader's
// prompt somewhere they never pointed at.
//
// Fails when: an unbound conversation's prompt reaches the path with an empty or guessed directory.
func TestASubmitForAnUnboundConversationRefusesRatherThanRunningInTheWrongDirectory(t *testing.T) {
	prompt := &fakePrompt{}
	centre := NewCentre(NewBindings(), mustDetailStore(t), &recordingReporter{})
	centre.doors = Doors{Prompts: prompt}

	if err := centre.Submit(context.Background(), contract.ConversationIDFromInt64(777), "the text", nil); err == nil {
		t.Fatal("Submit answered for a conversation bound to no project")
	}
	if prompt.calls != 0 {
		t.Errorf("the prompt path ran %d times for an unbound conversation: dir=%q", prompt.calls, prompt.dir)
	}
}

// TestACentreWithoutThePromptDoorRefusesSubmitAndNamesTheDoor, and TestAFailingPromptPathTravelsAsAFailure:
// the two remaining ways this ask can go wrong, held so a centre raised without the door, or met by a
// path that fails, never answers with success.
func TestACentreWithoutThePromptDoorRefusesSubmitAndNamesTheDoor(t *testing.T) {
	bindings := NewBindings()
	bindings.Ensure(42).Dir = "/srv/project"
	centre := NewCentre(bindings, mustDetailStore(t), &recordingReporter{})

	err := centre.Submit(context.Background(), contract.ConversationIDFromInt64(42), "the text", nil)
	if err == nil {
		t.Fatal("Submit answered without a prompt door")
	}
	if !strings.Contains(err.Error(), "Doors.Prompts") {
		t.Errorf("the refusal %q does not name the door the caller has to hand", err.Error())
	}
}

func TestAFailingPromptPathTravelsAsAFailureRatherThanSilentSuccess(t *testing.T) {
	bindings := NewBindings()
	bindings.Ensure(42).Dir = "/srv/project"
	centre := NewCentre(bindings, mustDetailStore(t), &recordingReporter{})
	centre.doors = Doors{Prompts: &fakePrompt{returnErr: errors.New("the agent side is not answering")}}

	err := centre.Submit(context.Background(), contract.ConversationIDFromInt64(42), "the text", nil)
	if err == nil {
		t.Fatal("Submit reported success over a prompt path that failed")
	}
	if !strings.Contains(err.Error(), "the agent side is not answering") {
		t.Errorf("the failure did not travel: %v", err)
	}
}
