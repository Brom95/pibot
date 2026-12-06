package manager

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/brom/pibot/internal/contract"
)

// A status an extension publishes is a fact about a chat: the centre holds it and the interface draws it. The
// record that carries it (setStatus) arrives through the same one-way pipeline as a notice, and it stops here
// rather than travelling on as a message - decision 1 and decision 5 of
// the-status-an-extension-publishes-reaches-the-one-live-line.

const (
	// PublishedStatusKeyBound is how many keys one chat holds at once. A status line is one line, and four is the
	// number this bridge can draw without the line becoming a paragraph. The bound is stated where the value lives
	// so a quoted measurement can move it.
	PublishedStatusKeyBound = 4
	// PublishedStatusTextBound is how long one published text may be, measured in runes. The footer already carries
	// up to seven parts, so a published text longer than this pushes the rest of the line out of view.
	PublishedStatusTextBound = 80
	// PublishedStatusKeyLengthBound names a key the interface may refuse rather than a key drawn in the line.
	PublishedStatusKeyLengthBound = 32
)

// PublishedStatus is one part an extension published for a chat's status line.
type PublishedStatus struct {
	Key  string
	Text string
}

// ValidPublishedStatusKey reports whether a name an extension chose is one this bridge will hold: lower-case
// a chat's line exactly as an extension spelled it, and two keys differing only by case would read as one.
func ValidPublishedStatusKey(key string) bool {
	if key == "" || len(key) > PublishedStatusKeyLengthBound {
		return false
	}
	for _, r := range key {
		switch {
		case r >= 'a' && r <= 'z':
		case r >= '0' && r <= '9':
		case r == '-':
		default:
			return false
		}
	}
	return true
}

// PublishStatus stores what an extension published for one chat under one key. An empty text clears that key.
// A restatement replaces the part rather than adding another. A fifth key is refused with the keys named, so the
// extension author learns the bound from the answer rather than from silence.
func (m *Manager) PublishStatus(conv contract.ConversationID, key, text string) error {
	if !ValidPublishedStatusKey(key) {
		return fmt.Errorf("published status key %q is not a name this bridge holds: lower-case letters, digits and dash, at most %d characters", key, PublishedStatusKeyLengthBound)
	}
	m.publishedMu.Lock()
	defer m.publishedMu.Unlock()
	if m.publishedStatus == nil {
		m.publishedStatus = map[contract.ConversationID]map[string]string{}
	}
	held := m.publishedStatus[conv]
	if text == "" {
		delete(held, key)
		if len(held) == 0 {
			delete(m.publishedStatus, conv)
		}
		return nil
	}
	if _, stands := held[key]; !stands && len(held) >= PublishedStatusKeyBound {
		names := make([]string, 0, len(held))
		for name := range held {
			names = append(names, name)
		}
		sort.Strings(names)
		return fmt.Errorf("chat %s already holds %d published status keys (%s); a status line is one line", conv, len(held), strings.Join(names, ", "))
	}
	if held == nil {
		held = map[string]string{}
		m.publishedStatus[conv] = held
	}
	runes := []rune(text)
	if len(runes) > PublishedStatusTextBound {
		runes = append(runes[:PublishedStatusTextBound-1], '…')
	}
	held[key] = string(runes)
	return nil
}

// PublishedStatusForChat answers what the chat's status line carries from the extensions that published, in the
// order the keys sort: a reader configuring a setting cannot know which keys an extension used, so the drawn text
// has to be stable between two messages rather than ordered by how a map happens to iterate.
func (m *Manager) PublishedStatus(_ context.Context, conv contract.ConversationID) ([]PublishedStatus, error) {
	m.publishedMu.Lock()
	defer m.publishedMu.Unlock()
	held := m.publishedStatus[conv]
	if len(held) == 0 {
		return nil, nil
	}
	names := make([]string, 0, len(held))
	for name := range held {
		names = append(names, name)
	}
	sort.Strings(names)
	out := make([]PublishedStatus, 0, len(names))
	for _, name := range names {
		out = append(out, PublishedStatus{Key: name, Text: held[name]})
	}
	return out, nil
}

// ClearPublishedStatus takes every published part out of a chat. A run start calls it: a status carried from a
// finished run would claim work that is not happening (decision 4).
func (m *Manager) ClearPublishedStatus(conv contract.ConversationID) {
	m.publishedMu.Lock()
	defer m.publishedMu.Unlock()
	delete(m.publishedStatus, conv)
}
