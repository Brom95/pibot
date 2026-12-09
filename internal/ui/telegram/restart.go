package telegram

import (
	"context"
	"errors"
	"log"

	"github.com/brom/pibot/internal/contract"
	"github.com/brom/pibot/internal/manager"
)

// rebootCommandName is the emergency restart door the reader types. What separates it from a setting is
// what it does: `/reboot` cuts the run in flight, gives up on the record the cut did not close, and asks
// the door in the same pass.
const rebootCommandName = "reboot"

// emergencyRebootCause names why a restart is issued when the reader asked for the emergency path. It
// travels to the door, so the record of the restart says who asked and for what, and the line the drain
// sends about the run it gave up on is not left guessing who decided.
const emergencyRebootCause = contract.StopCause("the reader asked for the daemon to come back up now, run in flight and all")

// handleRebootCommand answers the reader's emergency restart. It hands the request to the centre, and the
// centre — not this layer — decides the order the states are reached in: the run named, its turn asked to
// end, its record given up on, the door asked. What this layer owns is the sentence.
//
// The refusals are the same facts about the process: nothing was wired to bring it back up, or the root
// that started it never declared it restartable. The door's own reason travels in the refusal, which is
// the part a reader can act on.
func (b *Bot) handleRebootCommand(ctx context.Context, chatID int64) error {
	drain := b.drainState()
	if drain == nil {
		log.Printf("pibot: chat %d asked for an immediate restart, but this bridge holds no records a restart can be decided from", chatID)
		return b.Send(ctx, chatID, Sentence(RestartNoDoor))
	}
	outcome, err := drain.RequestReboot(ctx, contract.ConversationIDFromInt64(chatID), emergencyRebootCause)
	switch outcome {
	case manager.RestartIssued:
		// Row 6.3: the emergency path does not rebuild, so the reader is told which binary he is getting back.
		// The door answers for itself, the centre only carries the words, and this layer owns the sentence.
		if caveat := drain.RestartCaveat(); caveat != "" {
			log.Printf("pibot: reboot issued for chat %d with the door own caveat: %s", chatID, caveat)
			return b.Send(ctx, chatID, Sentence(RebootIssued)+"\n"+Failure(RebootBinaryNotRebuilt, caveat))
		}
		return b.Send(ctx, chatID, Sentence(RebootIssued))
	case manager.RestartAlreadyPending:
		log.Printf("pibot: reboot request collapsed, one restart is already underway")
		return b.Send(ctx, chatID, Sentence(RebootAlreadyUnderway))
	case manager.RestartDuringShutdown:
		log.Printf("pibot: reboot request dropped, the service is already shutting down")
		return b.Send(ctx, chatID, Sentence(RestartDuringShutdown))
	case manager.RestartRefused:
		if errors.Is(err, manager.ErrNoRestartDoor) {
			log.Printf("pibot: reboot requested but no restart door is wired to this bridge")
			return b.Send(ctx, chatID, Sentence(RestartNoDoor))
		}
		log.Printf("pibot: reboot could not be issued: %v", err)
		return b.Send(ctx, chatID, Failure(RestartFailed, err.Error()))
	}
	// An outcome the centre named that this table has no sentence for — a held or empty result from a
	// request that cannot be held — is reported as the refusal it is rather than guessed at, because the
	// chat is the one that would otherwise believe its daemon was on its way back up.
	log.Printf("pibot: reboot request returned an outcome this layer cannot report: %v", outcome)
	return b.Send(ctx, chatID, Sentence(RestartUnreportable))
}
