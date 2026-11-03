package pi

import (
	"context"
	"fmt"

	"github.com/brom/pibot/internal/agent"
	agentpi "github.com/brom/pibot/internal/agent/pi"
	"github.com/brom/pibot/internal/contract"
)

// Manager is the answerer of the declared agent.SessionCatalog port. The store half of it
// comes from the adapter store this centre already reaches (sessionStore), and the half that
// needs a conversation - what this conversation is on, and switching it onto another session -
// comes from the bindings and the session machinery only the centre holds. That is why the
// port is answered here and not in the adapter: neither side alone has both halves.
var _ agent.SessionCatalog = (*Manager)(nil)

// SetSessionsDir names the agent session store this manager reads the catalog from. SetState
// derives a default next to the state file; this names it explicitly, which is also the seam
// a test uses to point the catalog at a store it wrote itself.
func (m *Manager) SetSessionsDir(dir string) {
	m.stateMu.Lock()
	defer m.stateMu.Unlock()
	m.sessionsDir = dir
}

// conversationChatID reads the numeric identity out of a conversation identity. The port is
// addressed by conversation, and this bridge identifies a conversation by its chat number.
func conversationChatID(conv contract.ConversationID) (int64, error) {
	chatID, ok := conv.Int64()
	if !ok || chatID <= 0 {
		return 0, fmt.Errorf("session catalog: conversation %q carries no usable chat identity", conv)
	}
	return chatID, nil
}

// agentSessionMeta turns one store record into what the port reports about it. Turns and
// Waiting stay at zero: no path through this store counts them today, and a zero the port
// reports is the adapter saying it does not know, not the agent saying the session is empty.
func agentSessionMeta(record agentpi.SessionRecord, current bool) agent.SessionMeta {
	return agent.SessionMeta{
		Ref:          agent.SessionRef(record.Path),
		Name:         record.Name,
		Dir:          record.Dir,
		Current:      current,
		FirstPrompt:  record.FirstMsg,
		LastActiveAt: record.LastMsgTime,
	}
}

// Sessions lists the agent sessions of one project directory. A session a live conversation
// is on now is reported as current: that is the only currency of "current" a listing not
// addressed to one conversation can honestly carry.
func (m *Manager) Sessions(ctx context.Context, dir string) ([]agent.SessionMeta, error) {
	records, err := m.sessionStore().Sessions(dir)
	if err != nil {
		return nil, err
	}
	active := m.activeSessionPaths()
	out := make([]agent.SessionMeta, 0, len(records))
	for _, record := range records {
		_, live := active[record.Path]
		out = append(out, agentSessionMeta(record, live))
	}
	return out, nil
}

// CurrentSession reports the session this conversation is on. A conversation with nothing
// bound to it is said so: an empty SessionMeta would read as a session that exists and has
// no name.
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

// SessionByRef reports one session by the identity the store gives it, which is the path of
// its record. A record the store does not hold is refused rather than answered with a blank.
func (m *Manager) SessionByRef(ctx context.Context, ref agent.SessionRef) (agent.SessionMeta, error) {
	record, err := m.sessionStore().SessionByPath(string(ref))
	if err != nil {
		return agent.SessionMeta{}, err
	}
	if record == nil {
		return agent.SessionMeta{}, fmt.Errorf("session catalog: the agent store holds no session %s", ref)
	}
	_, live := m.activeSessionPaths()[record.Path]
	return agentSessionMeta(*record, live), nil
}

// SetSession switches this conversation onto the named session. The switch itself is the
// centre operation it has always been: reopening a session means replacing the machinery
// behind a conversation, which is what SwitchSession does.
func (m *Manager) SetSession(ctx context.Context, conv contract.ConversationID, ref agent.SessionRef) error {
	chatID, err := conversationChatID(conv)
	if err != nil {
		return err
	}
	record, err := m.sessionStore().SessionByPath(string(ref))
	if err != nil {
		return err
	}
	if record == nil {
		return fmt.Errorf("session catalog: cannot switch conversation %s onto %s: the agent store holds no such session", conv, ref)
	}
	return m.SwitchSession(ctx, chatID, record.Path)
}

// NameSession names a session the agent is working in, or clears the name when name is empty.
// The agent names a session through the session it is live in, so a record no live
// conversation holds cannot be renamed through this port, and the refusal says why rather than
// pretending success.
func (m *Manager) NameSession(ctx context.Context, ref agent.SessionRef, name string) error {
	chatID, found := m.chatHoldingSession(string(ref))
	if !found {
		return fmt.Errorf("session catalog: no live conversation holds %s, and the agent names a session only through the session it is working in: a finished record cannot be named through this port", ref)
	}
	return m.withFreshClient(ctx, chatID, func(cli *Client) error {
		_, err := cli.SetSessionName(ctx, name)
		return err
	})
}

// NameChatSession is the reader door for the same rule (row 13.4): the interface layer holds a chat, not a
// record path, so the centre resolves the chat to the session it works in and names it through NameSession.
// The rule travels unchanged - a name is put on a session by the agent that is live in it - and both halves of
// "there is nothing to name" are said plainly: a chat with no session bound to it, and a session no live
// conversation holds. The name reported back is what the reader asked for, because pi records a naming as a
// session_info entry in the session record as it takes it, and the store reads that entry back out again.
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

// ChatSessionName answers the other half of the reader door (row 13.4): what this session is called, when it
// is called at all. Only the name the record carries is reported - an unnamed session answers empty rather
// than borrowing its first message, because a reader who is told a first message is a name learns nothing
// about whether the session has one.
func (m *Manager) ChatSessionName(chatID int64) string {
	ref := m.LastSession(chatID)
	if ref == "" {
		return ""
	}
	entry, err := m.SessionEntryByPath(ref)
	if err != nil || entry == nil {
		return ""
	}
	return entry.Name
}

// chatHoldingSession reports which conversation, if any, is on this session record right now.
func (m *Manager) chatHoldingSession(path string) (int64, bool) {
	m.mu.Lock()
	chats := make([]int64, 0, len(m.sessions))
	for chatID := range m.sessions {
		chats = append(chats, chatID)
	}
	m.mu.Unlock()
	for _, chatID := range chats {
		if m.LastSession(chatID) == path {
			return chatID, true
		}
	}
	return 0, false
}

// ClearSettled deletes the finished sessions of the project this conversation works in and
// reports how many went. A session any live conversation is on is never one of them, and a
// conversation with no bound project has no sessions of its own to clear.
func (m *Manager) ClearSettled(ctx context.Context, conv contract.ConversationID) (int, error) {
	chatID, err := conversationChatID(conv)
	if err != nil {
		return 0, err
	}
	dir := m.LastDir(chatID)
	if dir == "" {
		return 0, nil
	}
	records, err := m.sessionStore().Sessions(dir)
	if err != nil {
		return 0, err
	}
	active := m.activeSessionPaths()
	settled := 0
	for _, record := range records {
		if _, live := active[record.Path]; !live {
			settled++
		}
	}
	if settled == 0 {
		return 0, nil
	}
	if err := m.DeleteCompletedSessions(dir, active); err != nil {
		return 0, err
	}
	return settled, nil
}

// History returns the exchanges a recorded session holds, oldest first. The port carries the
// pair as two values because how a past exchange is laid out for a reader is the interface
// layer's decision, not the adapter's string.
func (m *Manager) History(ctx context.Context, ref agent.SessionRef, limit int) ([]agent.QAExchange, error) {
	exchanges, err := m.sessionStore().History(string(ref), limit)
	if err != nil {
		return nil, err
	}
	out := make([]agent.QAExchange, 0, len(exchanges))
	for _, exchange := range exchanges {
		out = append(out, agent.QAExchange{Question: exchange.Question, Answer: exchange.Answer})
	}
	return out, nil
}
