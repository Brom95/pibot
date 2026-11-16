package telegram

import (
	"context"
	"errors"
	"log"

	"github.com/brom/pibot/internal/contract"
	"github.com/brom/pibot/internal/manager"
)

// restartCommandName is the command the operator types. Telegram's own rules apply to it:
// lowercase letters, digits and underscores, 1-32 characters, and it counts against the
// menu's entry limit like every other bridge command.
const restartCommandName = "restart"

// operatorRestartCause names why a restart is being issued whenever the operator asked for one. The
// centre carries it to the door it eventually reaches, so a restart issued after a run settled is
// issued for the reason it was asked for and not for whatever the settle happened to be.
const operatorRestartCause = contract.StopCause("the operator asked for the service to be brought back up on the code it now has")

// rebootCommandName is the emergency twin of restartCommandName. Two commands rather than one command
// with a flag, because the difference between them is not a setting: `/restart` is held behind the run in
// flight and issued at that run's settle, which is the right order for an answer that is nearly finished
// and never arrives at all when the run will not end; `/reboot` cuts that run, gives up on the record the
// cut did not close, and asks the door in the same pass. A reader who has to remember which of two
// controls forces a stubborn run to end is a reader who will type the wrong one while a run stands still.
const rebootCommandName = "reboot"

// emergencyRebootCause names why a restart is issued when the reader asked for the emergency path. Like
// operatorRestartCause it travels to the door, so the record of the restart says who asked and for what,
// and the line the drain sends about the run it gave up on is not left guessing who decided.
const emergencyRebootCause = contract.StopCause("the reader asked for the daemon to come back up now, run in flight and all")

// handleRebootCommand answers the reader's emergency restart. It hands the request to the centre the same
// way /restart does, and the centre — not this layer — decides the order the states are reached in: the
// run named, its turn asked to end, its record given up on, the door asked. What this layer owns is the
// sentence.
//
// The refusals are the same refusals /restart reports, because they are the same fact about the process:
// nothing was wired to bring it back up, or the root that started it never declared it restartable. The
// door's own reason travels in the refusal, which is the part a reader can act on.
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

// handleRestartCommand handles the operator's restart command. It is a request, not an action taken
// where it stands: the bridge hands it to the centre's drain, which holds it behind the run in flight
// and answers with the outcome the chat should be told. Nothing is ever issued into a live run, which
// is what keeps the drain window out of the picture -- the drain stays the last resort it was
// specified to be, instead of the mechanism a restart request happens to travel through.
//
// The restart power is not in the bridge either. The bridge holds a door it was handed (SetRestartDoor)
// and never performs a restart itself, and no part of what a run is offered carries it.
//
// What the bridge says out loud about each outcome is not spelled here either: it names which outcome
// the centre reported and asks the wording table for the sentence. The reader-visible text is the same
// one this daemon has always sent.
func (b *Bot) handleRestartCommand(ctx context.Context, chatID int64) error {
	drain := b.drainState()
	if drain == nil {
		log.Printf("pibot: chat %d asked for a restart, but this bridge holds no records a restart can be held behind", chatID)
		return b.Send(ctx, chatID, Sentence(RestartNoDoor))
	}
	outcome, err := drain.RequestRestart(ctx, contract.ConversationIDFromInt64(chatID), operatorRestartCause)
	switch outcome {
	case manager.RestartIssued:
		return b.Send(ctx, chatID, Sentence(RestartIssued))
	case manager.RestartHeld:
		// A run is in flight. Its answer goes out, its record closes, and the settle is where the
		// restart is issued -- see firePendingRestart.
		log.Printf("pibot: restart pending, it will be issued when the run in flight settles")
		return b.Send(ctx, chatID, Sentence(RestartScheduled))
	case manager.RestartAlreadyPending:
		log.Printf("pibot: restart request collapsed, one is already pending")
		return b.Send(ctx, chatID, Sentence(RestartAlreadyUnderway))
	case manager.RestartDuringShutdown:
		log.Printf("pibot: restart request dropped, the service is already shutting down")
		return b.Send(ctx, chatID, Sentence(RestartDuringShutdown))
	case manager.RestartRefused:
		if errors.Is(err, manager.ErrNoRestartDoor) {
			log.Printf("pibot: restart requested but no restart door is wired to this bridge")
			return b.Send(ctx, chatID, Sentence(RestartNoDoor))
		}
		log.Printf("pibot: restart could not be issued: %v", err)
		return b.Send(ctx, chatID, Failure(RestartFailed, err.Error()))
	}
	// An outcome the centre named and this wording table has no sentence for is reported as a refusal
	// rather than guessed at, because the chat is the one that would otherwise believe a restart was
	// coming. The refusal says what this layer could not do; it does not invent what the centre meant.
	log.Printf("pibot: restart request returned an outcome this layer cannot report: %v", outcome)
	return b.Send(ctx, chatID, Sentence(RestartUnreportable))
}

// firePendingRestart reports a settle point to the centre: a run's record has just closed, with that
// run's chat, so a restart that was waiting behind it is issued there and never overtakes the delivery
// it was waiting behind. A request the centre was holding is consumed whether or not issuing it
// succeeded: a restart that could not be issued is reported to the chat once, not retried on every
// settled run.
func (b *Bot) firePendingRestart(ctx context.Context, chatID int64) {
	drain := b.drainState()
	if drain == nil {
		return
	}
	outcome, err := drain.RunSettled(ctx, contract.ConversationIDFromInt64(chatID))
	if outcome != manager.RestartRefused {
		return
	}
	if sendErr := b.Send(ctx, chatID, Failure(RestartFailed, err.Error())); sendErr != nil {
		log.Printf("pibot: reporting the failed restart failed: %v", sendErr)
	}
}
