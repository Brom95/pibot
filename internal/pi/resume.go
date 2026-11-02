package pi

import (
	"context"
	"fmt"

	"github.com/brom/pibot/internal/agent"
)

// resumeNoticeWords is what the agent is told when its side of a conversation was cut short:
// the adapter's own sentence about its own session. It states one fact, and it is built from the
// two values the centre is allowed to carry - which session was reopened, and the identity of the
// last message the interface delivered - so no prompt or answer can leak into it even by accident.
func resumeNotice(req agent.ResumeRequest) string {
	if req.LastDelivery == "" {
		return "[pibot] The bridge restarted while your run was in progress. " +
			"The bridge has no record of a delivered message in this chat."
	}
	return fmt.Sprintf("[pibot] The bridge restarted while your run was in progress. "+
		"The last message the bridge delivered in this chat carried the identity %s.", string(req.LastDelivery))
}

// ResumeRun returns this conversation to the session the request names and tells the agent the one
// fact, as the only new content in its context. It is the abstraction's own seam (agent.Resumer):
// the centre hands over an agent.ResumeRequest and nothing else, and this adapter decides how a
// session is reopened - which is why the seam carries no method for anything else.
//
// The order matters. After a crash the manager's live session map is empty while the persisted
// state still remembers the chat: switching onto a reference needs a session to switch, so the
// chat is given one first - attached from the persisted state when there is one, spawned otherwise -
// and only then rebound to the recorded reference.
//
// The working directory is this adapter's own binding (LastDir), not something the centre names:
// an agent.ResumeRequest arrives with its Dir empty, and it stays the adapter's business which
// directory a reopened session runs in.
func (m *Manager) ResumeRun(ctx context.Context, req agent.ResumeRequest) error {
	chatID, ok := req.Conversation.Int64()
	if !ok {
		return fmt.Errorf("conversation %q is not a chat this adapter can reach", req.Conversation)
	}
	if req.Session == "" {
		return fmt.Errorf("no session reference was given")
	}
	dir := m.LastDir(chatID)
	if dir == "" {
		return fmt.Errorf("no working directory is bound to chat %d", chatID)
	}
	if _, err := m.GetOrCreate(ctx, chatID, dir); err != nil {
		return err
	}
	if err := m.SwitchSession(ctx, chatID, string(req.Session)); err != nil {
		return err
	}
	return m.SendPrompt(ctx, chatID, dir, resumeNotice(req), nil, nil)
}

// The pi adapter implements the abstraction's resume capability, and it no longer declares a seam
// of its own: pi.Resumer and pi.RestartNotice are deleted, and agent.ResumeRequest is the value
// that crosses instead.
var _ agent.Resumer = (*Manager)(nil)
