package manager

import (
	"context"
	"fmt"

	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/contract"
	"log"
	"sort"
)

// agentCommandsKey is the identity of an agent command answer in this centre's
// knowledge: the agent kind it came from together with the project directory it was
// resolved for. The project half is not decoration - pi answers get_commands with a
// sourceInfo carrying the scope each command came from (user or project, local or
// project), so a list resolved while a reader was working in one project says nothing
// about a chat bound to another, and serving it there is how one project's extensions
// leak into another reader's menu.
type agentCommandsKey struct {
	kind string
	dir  string
}

// PersistedChat is what the centre's state file remembers about a reader's chat across a
// restart: the chat, the project it was bound to, and the agent session file it was
// working in. The bridge's own memory of which chat to serve is a field that dies with
// the process, so this is the only list a restarting daemon can act on.
type PersistedChat struct {
	ConvID  contract.ConversationID
	Dir     string
	Session string
}

// PersistedChats lists what the centre remembers from its state file, ordered by chat so
// the journal reads the same way every start. It reaches no agent and caches nothing.
func (m *Manager) PersistedChats() []PersistedChat {
	m.stateMu.Lock()
	defer m.stateMu.Unlock()
	stored := m.bindings.All()
	chats := make([]PersistedChat, 0, len(stored))
	for chatID, state := range stored {
		if state == nil {
			continue
		}
		chats = append(chats, PersistedChat{ConvID: contract.ConversationIDFromInt64(chatID), Dir: state.BoundDir(), Session: state.BoundSession()})
	}
	sort.Slice(chats, func(i, j int) bool { return chatIDNumber(chats[i].ConvID) < chatIDNumber(chats[j].ConvID) })
	return chats
}

// HasAgentCommands reports whether this centre holds a real command answer for the
// project the chat is bound to - an answer the agent actually gave for that project, not
// the absence of one. A menu application consults it before dropping the cached answer,
// so the answer a startup warm carried in survives the menu built from it.
func (m *Manager) HasAgentCommands(chatID int64) bool {
	dir := m.LastDir(chatID)
	m.agentCommandsMu.Lock()
	defer m.agentCommandsMu.Unlock()
	kind := m.selectedAgentKind
	if kind == "" {
		kind = AgentKindPi
	}
	commands, ok := m.agentCommands[agentCommandsKey{kind: kind, dir: dir}]
	return ok && len(commands) > 0
}

// WarmAgentCommands asks the agent of the project a chat is bound to for the answer that
// fills the reader's menu, and caches only an answer that really arrived. It exists
// because of what a restart measured on 2026-11-03: the menu came up as
// "total=11 bot=11 agent=0" since the only menu application a restart performs happens
// before any agent process exists for the chat, and AgentCommands answers empty in that
// state on purpose - which is right about a question never asked and wrong about a menu
// that could have been filled.
//
// Three rules keep this from becoming the bug it replaces. A chat the state file
// remembers with no session is not warmed at all: there is nothing to resume and no
// agent to raise for it. A warm that reached no agent, or that was answered with
// nothing, caches nothing - an answer that was never given is not an answer that there
// is nothing to answer with, and caching one is what froze a menu for the life of a
// process. And the answer is kept under the project it came from, so it is never
// handed to a chat bound to a different one.
func (m *Manager) WarmAgentCommands(ctx context.Context, chatID int64) error {
	dir := m.LastDir(chatID)
	session := m.LastSession(chatID)
	if dir == "" || session == "" {
		return nil
	}
	m.agentCommandsMu.Lock()
	kind := m.selectedAgentKind
	if kind == "" {
		kind = AgentKindPi
	}
	_, cached := m.agentCommands[agentCommandsKey{kind: kind, dir: dir}]
	m.agentCommandsMu.Unlock()
	if cached {
		return nil
	}
	s, err := m.GetSession(ctx, chatID, dir)
	if err != nil {
		log.Printf("pibot: the command warm for chat=%d reached no agent in %s: %v", chatID, dir, err)
		return fmt.Errorf("the command warm for chat %d reached no agent: %w", chatID, err)
	}
	if s == nil || !s.live {
		log.Printf("pibot: the command warm for chat=%d found no agent session in %s and cached nothing", chatID, dir)
		return fmt.Errorf("the command warm for chat %d found no agent session in %s", chatID, dir)
	}
	// Row 12.12, the Master own shape (почему бы не сделать это уведомление частью прогрева): the sentence that
	// tells an agent its process was restarted rides the warm that already raised that session, instead of
	// running beside it as a second visitor. Measured on 2026-11-03 in the live journal: two loops over the same
	// remembered chats collided on one freshly started process - startLocked and command warm at 17:08:45 from
	// the startup warm, reboot announced at 17:08:46 from a separate announcement goroutine, and
	// onProcessExit for that session in the same second. One owner doing both jobs in order is what the
	// measurements leave standing. The sentence comes before the command query and is conditioned on nothing:
	// a warm that fails afterwards still told its agent it was restarted.
	m.announceReboot(chatID, dir)
	specs, err := m.commander.Commands(ctx, s.ConvID)
	if err != nil {
		log.Printf("pibot: the command warm for chat=%d was refused by the agent in %s: %v", chatID, dir, err)
		return fmt.Errorf("the command warm for chat %d was refused by the agent: %w", chatID, err)
	}
	commands := specs
	if len(commands) == 0 {
		log.Printf("pibot: the command warm for chat=%d answered no commands and cached nothing", chatID)
		return nil
	}
	m.agentCommandsMu.Lock()
	if m.agentCommands == nil {
		m.agentCommands = map[agentCommandsKey][]agent.CommandSpec{}
	}
	m.agentCommands[agentCommandsKey{kind: kind, dir: dir}] = commands
	m.agentCommandsMu.Unlock()
	log.Printf("pibot: command warm for chat=%d cached %d agent command(s) from %s", chatID, len(commands), dir)
	return nil
}
