package manager

import (
	"log"
	"time"

	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/contract"
)

// This file is the centre's side of row 16.2 of layered-module-architecture: the small types a send
// through the agent's ports comes back in, and the way this centre says what a text it is sending is
// for. The commands themselves - what pi calls a prompt, a steer, a closing ask - belong to the
// concrete agent side (internal/agent/pi/report.go and live.go frame them), and this centre states a
// purpose and a patience instead.
//
// sendAnswer is what this centre keeps about one send it made. It used to be the harness's response
// value reaching this package unchanged; now the adapter answers a run in the generalized vocabulary of
// internal/agent and this is where that answer is bound to the words the centre's own decisions read -
// whether the run opened, whether the agent took the text and answered it itself, whether a steer was
// queued behind the turn already running.
type sendAnswer struct {
	// Success says the agent did not refuse the send.
	Success bool
	// Error is the agent's own word about a refusal, empty when there was none.
	Error string
	// Trace is the correlation this send carries, so the run it opened is findable afterwards.
	Trace contract.TraceID
	// Disposition is the agent's word about what it did with the text.
	Disposition agent.PromptDisposition
	// Refusal is why a send was refused, when it was.
	Refusal agent.PromptRefusal
	// Carried says a notice this centre owed the agent travelled in front of the text.
	Carried bool
}

// answerOf binds what the run driver answered into the shape this centre's decisions read.
func answerOf(res agent.RunResult) *sendAnswer {
	return &sendAnswer{
		Success:     res.Refusal == agent.RefusalNone,
		Error:       res.Reason,
		Trace:       res.Trace,
		Disposition: res.Disposition,
		Refusal:     res.Refusal,
		Carried:     res.CutRunNoticeCarried,
	}
}

// Handled reports that the agent took the text and answered it itself, so no run opened and no terminal
// event is coming to clear the run mark this centre raised. The adapter's own reading of pi's word for
// this (internal/agent/pi/disposition.go:19) is the only place that knows it; this is the binding.
func (a *sendAnswer) Handled() bool {
	return a.Disposition == agent.DispositionConsumed
}

// SteerQueued reports that a steer went behind the turn already running rather than opening a run.
func (a *sendAnswer) SteerQueued() bool {
	return a.Disposition == agent.DispositionQueued
}

// promptImages carries the pictures a reader attached into what the agent is sent. The bytes stay the
// centre's to hold - they arrive from Telegram as base64 - and the adapter is the side that knows what
// form its agent takes them in (internal/agent/pi/live.go imagesOf turns these bytes back into the form
// that side's protocol wants). A picture whose bytes cannot be decoded is not sent: a damaged attachment
// reaching the agent as its own bytes would be a different picture from the one the reader attached.
// imagesForPrompt keeps the images a reader's prompt really carries: an entry with no bytes behind it is
// not an image, and sending it would tell the agent to look for something that is not there. The shape is
// the generalized agent's own (agent.Image), and which wire shape that becomes is the concrete side's
// affair - the adapter encodes the bytes it is handed (row 16.5, and the image half of 16.9).
func imagesForPrompt(images []agent.Image) []agent.Image {
	out := make([]agent.Image, 0, len(images))
	for _, im := range images {
		if len(im.Bytes) == 0 {
			log.Printf("pibot: a reader's attachment carried no bytes and was not sent (mime=%q)", im.MimeType)
			continue
		}
		out = append(out, im)
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// readerPrompt is a text the reader wrote, put in front of the agent as his own words. Patience is the
// centre's bound for how long it will wait to learn whether the agent took the text - a rule about
// readers and their waiting, not about pi - and carrying the notice about a turn a restart cut is asked
// for here and answered by the adapter, which is the side that knows whether those words can travel in
// front of a command.
func (m *Manager) readerPrompt(text string, images []agent.Image, files []string, carryNotice bool) agent.Prompt {
	return agent.Prompt{
		Text:              text,
		Images:            imagesForPrompt(images),
		Files:             files,
		Purpose:           agent.PurposeReader,
		Patience:          time.Duration(m.agentWaitBound()),
		CarryCutRunNotice: carryNotice,
	}
}
