package telegram

import (
	"testing"
)

// recordingSettingsStore is the wiring's stand-in: it says what it was asked to remember, and can
// refuse the way the wiring refuses when the settings it holds came from no file.
type recordingSettingsStore struct {
	kept          []int64
	harnessesKept []string
	err           error
}

func (s *recordingSettingsStore) KeepAllowedUser(userID int64) error {
	s.kept = append(s.kept, userID)
	return s.err
}

func (s *recordingSettingsStore) KeepHarness(harness string) error {
	s.harnessesKept = append(s.harnessesKept, harness)
	return s.err
}

// pairingBot builds the bridge the pairing happens on - the same one the restart tests use, with the
// prompt ports and the transport in place - and hands it the store under test.
func pairingBot(t *testing.T, store SettingsStore) *Bot {
	b := restartBot(t, &restarterHarness{})
	b.cfg.TelegramAllowedUserID = 0
	b.store = store
	return b
}

// TestThePairingHandsTheIdToTheWiring holds the boundary row 16.14 of layered-module-architecture
// drew: the bridge learns the id of the user allowed to speak to it, and the write is asked for from
// the side that owns the settings file. The bridge keeps the gate itself - it is the side that reads
// the id on every later update - and states what it learned.
func TestThePairingHandsTheIdToTheWiring(t *testing.T) {
	store := &recordingSettingsStore{}
	b := pairingBot(t, store)
	if b.cfg.TelegramAllowedUserID != 0 {
		t.Fatal("the settings used by this test already name an allowed user")
	}

	dispatchChat(b, "the first message from the only user")

	if len(store.kept) != 1 || store.kept[0] != 42 {
		t.Fatalf("the settings store was asked %v, want the id 42 once", store.kept)
	}
	if b.cfg.TelegramAllowedUserID != 42 {
		t.Fatalf("the bridge holds %d after the pairing, want 42: it reads this value on every later update",
			b.cfg.TelegramAllowedUserID)
	}
}

// TestAWriteRefusalKeepsTheUpdateThatLearnedTheUser: a settings set that came from no file cannot be
// written, and that refusal is not a reason to drop the update that carried the pairing. The id stands
// for this process, and the sentence the operator reads is ErrNoSettingsFile's own.
func TestAWriteRefusalKeepsTheUpdateThatLearnedTheUser(t *testing.T) {
	store := &recordingSettingsStore{err: ErrNoSettingsFile}
	b := pairingBot(t, store)

	dispatchChat(b, "the first message from the only user")

	if len(store.kept) != 1 {
		t.Fatalf("the settings store was asked %v times, want one ask", len(store.kept))
	}
	if b.cfg.TelegramAllowedUserID != 42 {
		t.Fatalf("a refused write dropped the learned user: the bridge holds %d, want 42", b.cfg.TelegramAllowedUserID)
	}
}

// TestTheSecondUserDoesNotAskForAWrite: the pairing names one user, and a bridge that already holds an
// id does not trouble the wiring again.
func TestTheSecondUserDoesNotAskForAWrite(t *testing.T) {
	store := &recordingSettingsStore{}
	b := pairingBot(t, store)
	b.cfg.TelegramAllowedUserID = 7

	dispatchChat(b, "a message from a different user")

	if len(store.kept) != 0 {
		t.Fatalf("the settings store was asked %v for an already paired bridge, want no ask", store.kept)
	}
}
