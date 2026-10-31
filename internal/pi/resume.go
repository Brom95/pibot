package pi

import (
	"context"
	"fmt"
)

// RestartNotice is the data the bridge hands an adapter when it asks for a run to be
// continued. It is data only: the bridge owns the session reference it was given and
// the identity of the last message it delivered, and it owns nothing else about the
// run. No prompt copy, no answer text, no history.
type RestartNotice struct {
	ChatID       int64  `json:"chat_id"`
	SessionRef   string `json:"session_ref"`
	LastDelivery string `json:"last_delivery,omitempty"`
}

// Resumer is the capability seam an adapter opts into. The bridge asks for this seam
// and nothing more: it never names a command, a file format, or a way of talking to a
// particular agent. An adapter that does not implement it is simply unresumable.
type Resumer interface {
	ResumeSession(ctx context.Context, notice RestartNotice) error
}

// restartNoticeWords belongs to the adapter, not to the bridge: what the agent is told
// is the harness's own sentence about its own session. It states one fact, and it is
// built from data the bridge is allowed to hold, so no prompt or answer can leak into
// it even by accident.
func restartNotice(notice RestartNotice) string {
	if notice.LastDelivery == "" {
		return "[pibot] The bridge restarted while your run was in progress. " +
			"The bridge has no record of a delivered message in this chat."
	}
	return fmt.Sprintf("[pibot] The bridge restarted while your run was in progress. "+
		"The last message the bridge delivered in this chat carried the identity %s.", notice.LastDelivery)
}

// ResumeSession returns this chat to the session the recorded reference names and
// tells the agent the one fact, as the only new content in its context.
//
// The order matters. After a crash the manager's live session map is empty while the
// persisted state still remembers the chat: switching onto a reference needs a session
// to switch, so the chat is given one first -- attached from the persisted state when
// there is one, spawned otherwise -- and only then rebound to the recorded reference.
func (m *Manager) ResumeSession(ctx context.Context, notice RestartNotice) error {
	if notice.SessionRef == "" {
		return fmt.Errorf("no session reference was given")
	}
	dir := m.LastDir(notice.ChatID)
	if dir == "" {
		return fmt.Errorf("no working directory is bound to chat %d", notice.ChatID)
	}
	if _, err := m.GetOrCreate(ctx, notice.ChatID, dir); err != nil {
		return err
	}
	if err := m.SwitchSession(ctx, notice.ChatID, notice.SessionRef); err != nil {
		return err
	}
	return m.SendPrompt(ctx, notice.ChatID, dir, restartNotice(notice), nil, nil)
}

// The pi adapter implements the resume seam.
var _ Resumer = (*Manager)(nil)
