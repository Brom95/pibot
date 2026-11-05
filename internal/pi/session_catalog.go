package pi

import (
	"context"
	"fmt"
	"log"

	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/contract"
)

// Manager is the answerer of the declared agent.SessionCatalog port. The half of it that reads a
// record comes from the agent side through agent.SessionRecords, handed to this centre at wiring
// (row 14.5 of layered-module-architecture). The half that needs a conversation - what this
// conversation is on, and switching it onto another session - comes from the bindings and the
// session machinery only the centre holds. That is why the port is answered here and not in the
// adapter: neither side alone has both halves.
var _ agent.SessionCatalog = (*Manager)(nil)

// conversationChatID reads the numeric identity out of a conversation identity. The port is
// addressed by conversation, and this bridge identifies a conversation by its chat number.
func conversationChatID(conv contract.ConversationID) (int64, error) {
	chatID, ok := conv.Int64()
	if !ok || chatID <= 0 {
		return 0, fmt.Errorf("session catalog: conversation %q carries no usable chat identity", conv)
	}
	return chatID, nil
}

// chatIDNumber is the number-reading half of the one conversion above, for the places that have no error
// path to carry one: a log line, a sort, or a hand-off to machinery keyed by a chat number. Row 14.5 step
// 2a-2 is the row that removes it. Each call of this helper is a place where this centre still hands a
// conversation to such machinery, and the row names the count. An identity with no usable chat number is a
// caller bug, and it is named in the log rather than answered with a chat that does not exist.
func chatIDNumber(conv contract.ConversationID) int64 {
	number, err := conversationChatID(conv)
	if err != nil {
		log.Printf("pibot: %v", err)
		return 0
	}
	return number
}

// markCurrent states which record a live conversation is on. The agent side answers every record it
// reports with Current=false, because which conversations are live is knowledge about conversations
// and only this centre holds them; this is the one place allowed to turn it on.
func markCurrent(meta agent.SessionMeta, active map[string]struct{}) agent.SessionMeta {
	_, live := active[string(meta.Ref)]
	meta.Current = live
	return meta
}

// Sessions lists the agent sessions of one project directory. A session a live conversation is on now
// is reported as current: that is the only currency of "current" a listing not addressed to one
// conversation can honestly carry.
func (m *Manager) Sessions(ctx context.Context, dir string) ([]agent.SessionMeta, error) {
	records, err := m.recordReading().RecordsIn(ctx, dir)
	if err != nil {
		return nil, err
	}
	active := m.activeSessionPaths()
	out := make([]agent.SessionMeta, 0, len(records))
	for _, record := range records {
		out = append(out, markCurrent(record, active))
	}
	return out, nil
}

// CurrentSession reports the session this conversation is on. A conversation with nothing bound to it
// is said so: an empty SessionMeta would read as a session that exists and has no name.
func (m *Manager) CurrentSession(ctx context.Context, conv contract.ConversationID) (agent.SessionMeta, error) {
	chatID, err := conversationChatID(conv)
	if err != nil {
		return agent.SessionMeta{}, err
	}
	path := m.LastSession(chatID)
	if path == "" {
		return agent.SessionMeta{}, fmt.Errorf("session catalog: conversation %s has no session bound to it", conv)
	}
	return m.SessionByRef(ctx, agent.SessionRef(path))
}

// SessionByRef reports one session by the identity the agent side gives it, which for this agent is
// the path of its record. A record the agent does not hold is refused rather than answered with a blank.
func (m *Manager) SessionByRef(ctx context.Context, ref agent.SessionRef) (agent.SessionMeta, error) {
	meta, held, err := m.recordReading().RecordByRef(ctx, ref)
	if err != nil {
		return agent.SessionMeta{}, err
	}
	if !held {
		return agent.SessionMeta{}, fmt.Errorf("session catalog: the agent holds no session %s", ref)
	}
	return markCurrent(meta, m.activeSessionPaths()), nil
}

// SetSession switches this conversation onto the named session. The switch itself is the centre
// operation it has always been: reopening a session means replacing the machinery behind a
// conversation, which is what SwitchSession does. The record is checked through the port first
// because a switch onto a record the agent does not hold is a bug to report, not a session to open.
func (m *Manager) SetSession(ctx context.Context, conv contract.ConversationID, ref agent.SessionRef) error {
	chatID, err := conversationChatID(conv)
	if err != nil {
		return err
	}
	_, held, err := m.recordReading().RecordByRef(ctx, ref)
	if err != nil {
		return err
	}
	if !held {
		return fmt.Errorf("session catalog: cannot switch conversation %s onto %s: the agent holds no such session", conv, ref)
	}
	return m.SwitchSession(ctx, chatID, string(ref))
}

// NameSession names a session the agent is working in, or clears the name when name is empty. The
// agent names a session through the session it is live in, so a record no live conversation holds
// cannot be renamed through this port, and the refusal says why rather than pretending success.
func (m *Manager) NameSession(ctx context.Context, ref agent.SessionRef, name string) error {
	conv, found := m.chatHoldingSession(string(ref))
	if !found {
		return fmt.Errorf("session catalog: no live conversation holds %s, and the agent names a session only through the session it is working in: a finished record cannot be named through this port", ref)
	}
	return m.withFreshClient(ctx, chatIDNumber(conv), func(cli *Client) error {
		_, err := cli.SetSessionName(ctx, name)
		return err
	})
}

// NameChatSession is the reader door for the same rule (row 13.4): the interface layer holds a chat, not
// a record path, so the centre resolves the chat to the session it works in and names it through
// NameSession. The rule travels unchanged - a name is put on a session by the agent that is live in it -
// and both halves of "there is nothing to name" are said plainly: a chat with no session bound to it,
// and a session no live conversation holds. The name reported back is what the reader asked for,
// because pi records a naming as a session_info entry in the session record as it takes it, and the
// agent side reads that entry back out again.
func (m *Manager) NameChatSession(ctx context.Context, chatID int64, name string) (string, error) {
	ref := m.LastSession(chatID)
	if ref == "" {
		return "", fmt.Errorf("session catalog: chat %d has no session bound to it, so there is nothing to name", chatID)
	}
	if err := m.NameSession(ctx, agent.SessionRef(ref), name); err != nil {
		return "", err
	}
	return name, nil
}

// ChatSessionName answers the other half of the reader door (row 13.4): what this session is called,
// when it is called at all. Only the name the agent recorded is reported - an unnamed session answers
// empty rather than borrowing its first message, because a reader who is told a first message is a name
// learns nothing about whether the session has one.
func (m *Manager) ChatSessionName(chatID int64) string {
	ref := m.LastSession(chatID)
	if ref == "" {
		return ""
	}
	meta, held, err := m.recordReading().RecordByRef(context.Background(), agent.SessionRef(ref))
	if err != nil || !held {
		return ""
	}
	return meta.Name
}

// chatHoldingSession reports which conversation, if any, is on this session record right now.
func (m *Manager) chatHoldingSession(path string) (contract.ConversationID, bool) {
	m.mu.Lock()
	convs := make([]contract.ConversationID, 0, len(m.sessions))
	for conv := range m.sessions {
		convs = append(convs, conv)
	}
	m.mu.Unlock()
	for _, conv := range convs {
		if m.LastSession(chatIDNumber(conv)) == path {
			return conv, true
		}
	}
	return "", false
}

// ClearSettled deletes the finished sessions of the project this conversation works in and reports how
// many went. A session any live conversation is on is never one of them, and a conversation with no
// bound project has no sessions of its own to clear. It reaches the same deletion the sessions screen
// asks for (Manager.DeleteCompletedSessions) rather than walking the agent side a second way, so the
// rule about a live session has one answer in this centre.
func (m *Manager) ClearSettled(ctx context.Context, conv contract.ConversationID) (int, error) {
	chatID, err := conversationChatID(conv)
	if err != nil {
		return 0, err
	}
	dir := m.LastDir(chatID)
	if dir == "" {
		return 0, nil
	}
	return m.DeleteCompletedSessions(dir)
}

// History returns the exchanges a recorded session holds, oldest first. The port carries the pair as
// two values because how a past exchange is laid out for a reader is the interface layer's decision,
// not the adapter's string.
func (m *Manager) History(ctx context.Context, ref agent.SessionRef, limit int) ([]agent.QAExchange, error) {
	return m.recordReading().RecordExchanges(ctx, ref, limit)
}
