package manager

import (
	"context"
	"fmt"
	"log"

	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/contract"
)

// The session, catalogue and naming asks the interface side makes through the seam (row 1.5 of
// the-bridge-asks-the-centre-where-it-asks-the-orchestration): which session a conversation works in, how it came
// to be on one, what the agent's store holds, and what the reader called the live one. Every one of them is
// answered from state this orchestration already keeps - the chat-to-session registry, the agent store's
// catalogue, the live agent behind a binding - so the move took the bridge's doors, not the capability.

// chatSessionBinding is the shape of the registry as the orchestration spells it, and the door the centre
// reaches it through. The value a binding hands back is a session the interface cannot hold: only the centre
// knows which agent is live on it, so the seam asks for the fact (the session started, or the reason it did
// not) rather than for the handle.
type chatSessionBinding interface {
	GetOrCreate(ctx context.Context, chatID int64, dir string) (*Session, error)
	Create(ctx context.Context, chatID int64, dir string) (*Session, error)
	SetDir(ctx context.Context, chatID int64, dir string) error
	LastDir(chatID int64) string
	Detach(ctx context.Context, chatID int64) error
	Reattach(ctx context.Context, chatID int64, dir string) (*Session, error)
	SetRegistered(chatID int64, dir string) error
	SwitchSession(ctx context.Context, chatID int64, sessionPath string) error
	PersistedChats() []PersistedChat
	SessionCount() int
}

// sessionStoreReader is the shape of what the agent store answers about a conversation's own session - the
// record it stands on and what the reader called it - and of the sweep of settled records a project screen asks
// for. sessionNamerDoor is the shape of the naming pair. Both were ports of the bridge until row 1.6 and row 1.5
// of the-bridge-asks-the-centre-where-it-asks-the-orchestration moved those asks onto the centre, and they are
// declared here because a door of the centre is not a capability the interface side is handed.
type sessionStoreReader interface {
	LastSession(chatID int64) string
	SessionName(chatID int64) string
	DeleteCompletedSessions(projectDir string) (int, error)
	DeleteProject(projectDir string) (int, error)
}

// sessionNamerDoor is the naming pair. It stays keyed by a chat rather than by a conversation because the
// chat-to-session registry is the orchestration's own state; the seam does the conversation half, here.
type sessionNamerDoor interface {
	NameChatSession(ctx context.Context, chatID int64, name string) (string, error)
	ChatSessionName(chatID int64) string
}

var (
	_ chatSessionBinding = (*Manager)(nil)
	_ sessionStoreReader = (*Manager)(nil)
	_ sessionNamerDoor   = (*Manager)(nil)
)

// StartChatSession puts this conversation onto a session of the working directory it names, making one when
// there is none to go onto.
func (c *Centre) StartChatSession(ctx context.Context, conv contract.ConversationID, dir string) error {
	door, err := c.bindingDoor("StartChatSession")
	if err != nil {
		return err
	}
	chatID, err := chatOf(conv, "StartChatSession")
	if err != nil {
		return err
	}
	_, err = door.GetOrCreate(ctx, chatID, dir)
	return err
}

// NewChatSession starts a session of this conversation's own, beside any it was on.
func (c *Centre) NewChatSession(ctx context.Context, conv contract.ConversationID, dir string) error {
	door, err := c.bindingDoor("NewChatSession")
	if err != nil {
		return err
	}
	chatID, err := chatOf(conv, "NewChatSession")
	if err != nil {
		return err
	}
	_, err = door.Create(ctx, chatID, dir)
	return err
}

// ReattachChatSession puts a conversation back onto the session it was working in, which is what a restart or
// a new project directory asks for.
func (c *Centre) ReattachChatSession(ctx context.Context, conv contract.ConversationID, dir string) error {
	door, err := c.bindingDoor("ReattachChatSession")
	if err != nil {
		return err
	}
	chatID, err := chatOf(conv, "ReattachChatSession")
	if err != nil {
		return err
	}
	_, err = door.Reattach(ctx, chatID, dir)
	return err
}

// ReleaseChatSession takes a conversation off its session without destroying the session.
func (c *Centre) ReleaseChatSession(ctx context.Context, conv contract.ConversationID) error {
	door, err := c.bindingDoor("ReleaseChatSession")
	if err != nil {
		return err
	}
	chatID, err := chatOf(conv, "ReleaseChatSession")
	if err != nil {
		return err
	}
	return door.Detach(ctx, chatID)
}

// MoveChatToSession moves a conversation onto a session record the reader chose, named by the path the session
// listing handed out.
func (c *Centre) MoveChatToSession(ctx context.Context, conv contract.ConversationID, sessionPath string) error {
	door, err := c.bindingDoor("MoveChatToSession")
	if err != nil {
		return err
	}
	chatID, err := chatOf(conv, "MoveChatToSession")
	if err != nil {
		return err
	}
	return door.SwitchSession(ctx, chatID, sessionPath)
}

// SetChatSessionDir moves the working directory a conversation's session works in.
func (c *Centre) SetChatSessionDir(ctx context.Context, conv contract.ConversationID, dir string) error {
	door, err := c.bindingDoor("SetChatSessionDir")
	if err != nil {
		return err
	}
	chatID, err := chatOf(conv, "SetChatSessionDir")
	if err != nil {
		return err
	}
	return door.SetDir(ctx, chatID, dir)
}

// RememberChatSession stores which project directory a conversation is bound to, with or without a live session
// behind it - the fact a restart has to be able to read back.
func (c *Centre) RememberChatSession(conv contract.ConversationID, dir string) error {
	door, err := c.bindingDoor("RememberChatSession")
	if err != nil {
		return err
	}
	chatID, err := chatOf(conv, "RememberChatSession")
	if err != nil {
		return err
	}
	return door.SetRegistered(chatID, dir)
}

// ChatWorkingDir answers which project directory this conversation works in, and answers the empty string when
// it works in none - the same answer the delivery path reads when it decides whether the agent's own commands
// can be offered at all.
func (c *Centre) ChatWorkingDir(conv contract.ConversationID) string {
	door, err := c.bindingDoor("ChatWorkingDir")
	if err != nil {
		log.Printf("pibot: %v", err)
		return ""
	}
	chatID, err := chatOf(conv, "ChatWorkingDir")
	if err != nil {
		log.Printf("pibot: %v", err)
		return ""
	}
	return door.LastDir(chatID)
}

// ChatSessionBindings answers which conversations the centre still holds a session binding for, as the record
// states them.
func (c *Centre) ChatSessionBindings() []PersistedChat {
	door, err := c.bindingDoor("ChatSessionBindings")
	if err != nil {
		log.Printf("pibot: %v", err)
		return nil
	}
	return door.PersistedChats()
}

// LiveChatSessions answers how many sessions this orchestration is holding agents for.
func (c *Centre) LiveChatSessions() int {
	door, err := c.bindingDoor("LiveChatSessions")
	if err != nil {
		log.Printf("pibot: %v", err)
		return 0
	}
	return door.SessionCount()
}

// ChatSessionPath answers the record this conversation's session stands on, and ChatSessionTitle answers what
// the reader called it. Both read the catalogue the orchestration already reads.
func (c *Centre) ChatSessionPath(conv contract.ConversationID) string {
	store, err := c.storeDoor("ChatSessionPath")
	if err != nil {
		log.Printf("pibot: %v", err)
		return ""
	}
	chatID, err := chatOf(conv, "ChatSessionPath")
	if err != nil {
		log.Printf("pibot: %v", err)
		return ""
	}
	return store.LastSession(chatID)
}

func (c *Centre) ChatSessionTitle(conv contract.ConversationID) string {
	store, err := c.storeDoor("ChatSessionTitle")
	if err != nil {
		log.Printf("pibot: %v", err)
		return ""
	}
	chatID, err := chatOf(conv, "ChatSessionTitle")
	if err != nil {
		log.Printf("pibot: %v", err)
		return ""
	}
	return store.SessionName(chatID)
}

// ClearFinishedSessions takes the settled session records of one project directory out of the store and answers
// how many went.
func (c *Centre) ClearFinishedSessions(dir string) (int, error) {
	store, err := c.storeDoor("ClearFinishedSessions")
	if err != nil {
		return 0, err
	}
	return store.DeleteCompletedSessions(dir)
}

// DeleteProject removes a project whole through the store the centre already holds, and answers how many
// session records went. Which sessions are live and which chats are bound is the orchestration's own
// knowledge (Manager.DeleteProject), so the centre forwards rather than composing the deletion itself.
func (c *Centre) DeleteProject(dir string) (int, error) {
	store, err := c.storeDoor("DeleteProject")
	if err != nil {
		return 0, err
	}
	return store.DeleteProject(dir)
}

// SessionRecords answers which session records the agent's store holds for one project directory,
// SessionRecord answers one of them by the reference the listing handed out, and SessionExchanges answers what a
// finished one holds. These are the core's own reads (agent.SessionCatalog), reached through the door this centre
// already holds, so the interface side and the centre read one catalogue rather than two.
func (c *Centre) SessionRecords(ctx context.Context, dir string) ([]agent.SessionMeta, error) {
	if c.doors.Catalog == nil {
		return nil, c.refuse("SessionRecords", "this centre was handed no door onto the sessions the agent side holds", "the one that raises this centre hands Doors.Catalog (see NewCentreFor), which is the core's own session port")
	}
	return c.doors.Catalog.Sessions(ctx, dir)
}

func (c *Centre) SessionRecord(ctx context.Context, ref agent.SessionRef) (agent.SessionMeta, error) {
	if c.doors.Catalog == nil {
		return agent.SessionMeta{}, c.refuse("SessionRecord", "this centre was handed no door onto the sessions the agent side holds", "the one that raises this centre hands Doors.Catalog (see NewCentreFor), which is the core's own session port")
	}
	return c.doors.Catalog.SessionByRef(ctx, ref)
}

func (c *Centre) SessionExchanges(ctx context.Context, ref agent.SessionRef, limit int) ([]agent.QAExchange, error) {
	if c.doors.Catalog == nil {
		return nil, c.refuse("SessionExchanges", "this centre was handed no door onto the sessions the agent side holds", "the one that raises this centre hands Doors.Catalog (see NewCentreFor), which is the core's own session port")
	}
	return c.doors.Catalog.History(ctx, ref, limit)
}

// NameChatSession puts the reader's word on the session this conversation works in, or clears it when the word
// is empty, and answers the name that stands. It is a write through the live agent behind the binding, which is
// why the seam asks it of the centre rather than editing a record on disk.
func (c *Centre) NameChatSession(ctx context.Context, conv contract.ConversationID, name string) (string, error) {
	if c.doors.Namer == nil {
		return "", c.refuse("NameChatSession", "this centre was handed no door onto the name a reader gives a session", "the one that raises this centre hands Doors.Namer (see NewCentreFor), which is the orchestration's own naming door")
	}
	chatID, err := chatOf(conv, "NameChatSession")
	if err != nil {
		return "", err
	}
	return c.doors.Namer.NameChatSession(ctx, chatID, name)
}

// ChatSessionName answers the name the record of this conversation's session carries, and the empty string when
// it carries none: a reader asking whether a name exists is not told a first message is one.
func (c *Centre) ChatSessionName(conv contract.ConversationID) string {
	if c.doors.Namer == nil {
		log.Printf("pibot: %v", c.refuse("ChatSessionName", "this centre was handed no door onto the name a reader gives a session", "the one that raises this centre hands Doors.Namer (see NewCentreFor), which is the orchestration's own naming door"))
		return ""
	}
	chatID, err := chatOf(conv, "ChatSessionName")
	if err != nil {
		log.Printf("pibot: %v", err)
		return ""
	}
	return c.doors.Namer.ChatSessionName(chatID)
}

// bindingDoor and storeDoor are the two refusals this file states rather than answering a question nobody wired
// an answer for.
func (c *Centre) bindingDoor(ask string) (chatSessionBinding, error) {
	if c.doors.Bindings == nil {
		return nil, c.refuse(ask, "this centre was handed no door onto the registry that binds a conversation to a session", "the one that raises this centre hands Doors.Bindings (see NewCentreFor), which is the orchestration's own chat-to-session registry")
	}
	return c.doors.Bindings, nil
}

// chatOf is the identity half of every ask in this file: the registry the orchestration keeps is keyed by a
// chat, the seam is keyed by a conversation, and a conversation identity that carries no chat is refused rather
// than answered with a guess.
func chatOf(conv contract.ConversationID, ask string) (int64, error) {
	chatID, ok := conv.Int64()
	if !ok {
		return 0, fmt.Errorf("pibot: the centre cannot answer %s: the conversation identity %s does not carry a chat the session registry is keyed by", ask, conv)
	}
	return chatID, nil
}

func (c *Centre) storeDoor(ask string) (sessionStoreReader, error) {
	if c.doors.SessionStore == nil {
		return nil, c.refuse(ask, "this centre was handed no door onto the session store", "the one that raises this centre hands Doors.SessionStore (see NewCentreFor), which is the orchestration's own catalogue reader")
	}
	return c.doors.SessionStore, nil
}
