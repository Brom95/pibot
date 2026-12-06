package manager

// This file holds the centre's side of steering a run that is already going: the fact the centre keeps
// about where the reader's last text went, the rule about which texts may travel that way at all, and the
// send that asks the agent to take them. Rows 2.2 and 2.3 of reader-text-steers-the-run.
//
// The reading this rests on is row 1.1, measured on this machine on 2026-11-07 against pi 1.5.0: a `steer`
// written while a run streams answers {"disposition": "queued"} in a millisecond and the kernel delivers the
// text at the boundary of its own turn ("after the current assistant turn finishes executing its tool calls,
// before the next LLM call", docs/rpc-commands.md:48); a `steer` whose text an input handler consumed
// answers {"disposition": "handled"} and never reaches a model; and a `steer` written to an idle session is
// accepted and queued rather than refused, which is why the bridge never steers a session it does not
// believe is running - a queue nobody started a run over is the same lost message under a better name.

import (
	"context"
	"errors"
	"log"
	"strings"
	"time"

	"github.com/brom/pibot/internal/contract"

	"github.com/brom/pibot/internal/agent"
)

// PromptArrival is what became of the last reader text this centre was asked to hand over while his chat
// already had a run going. It is a fact, spelled as a name and not as a sentence: the centre states which
// of the two happened, and the interface that shows it to the reader chooses the words (row 3.2).
type PromptArrival int

const (
	// ArrivalNone means no reader text of this chat stands in either place - the chat started its run with
	// the message, or the run's answer closed what was in flight. An interface shows nothing for it.
	ArrivalNone PromptArrival = iota
	// ArrivalJoined means the agent said it queued the text into the run that was already going. The kernel
	// answer says the text was taken, not that a model read it; the interface word for that is "joined".
	ArrivalJoined
	// ArrivalWaiting means the text stands in the per-chat park and travels when the run in flight ends.
	ArrivalWaiting
)

// steerableText is the rule about what may be handed to `steer` at all.
//
// docs/rpc-commands.md:48 draws the line for the agent's own sake: "Skill commands and prompt templates are
// expanded. Extension commands are not allowed (use prompt instead)". This centre cannot tell a command the
// reader installed as an extension from one pi expands itself - that knowledge lives in the agent - so it
// keeps to the side of the line that is always allowed: the reader's plain text steers, and a text that
// starts with "/" travels the way it always did, to the park or to a prompt of its own.
//
// The rule also keeps a bridge command out of the steering queue. A reader tapping "/stop" is answered by
// the bridge before this point, and a text that reaches here still looking like a command is the agent's
// command to expand or to refuse - not something to push into a run in flight.
func steerableText(text string) bool {
	return !strings.HasPrefix(text, "/") && strings.TrimSpace(text) != ""
}

// defaultSteerWait is how long this centre waits for the agent to say whether it took the reader's text into
// the run that is going. The answer is measured in a millisecond (row 1.1: 4463ms send, 4464ms answer), so
// this bound is not a budget for honest work; it is the wall between an unanswered frame and the park.
//
// It is not agentWait. The prompt wait may sit for half an hour because its response waits for preflight,
// which can be an automatic compaction of 11 minutes (AGENTS.md, the measured compaction). A steer answers
// before any of that, and it answers while this centre holds the session lock: leaving that lock to a
// 30-minute backstop would freeze the chat over a frame, which is what the park exists to absorb. A bound a
// test cannot state is a bound a test sits through, so it is a field (setSteerWait), like agentWait.
const defaultSteerWait = AwaitingBound(30 * time.Second)

// steerWaitBound answers how long a steer send may wait for the agent's answer.
func (m *Manager) steerWaitBound() AwaitingBound {
	if m == nil || m.steerWait == 0 {
		return defaultSteerWait
	}
	return m.steerWait
}

// setSteerWait states that bound for this manager. A test writes Milliseconds(n) and watches the park take
// the prompt without sitting through thirty seconds.
func (m *Manager) setSteerWait(b AwaitingBound) { m.steerWait = b }

// sendSteer puts one text into the run this chat already has going and waits for the agent's answer about
// it. It replaces no agent, whatever the ending was. A prompt whose send was released by an agent that
// answers no more is evidence about that agent (see Manager.sendPrompt); a steer that came back
// unanswered says nothing of the kind - the run this centre was steering into may be streaming its answer
// right now. The prompt goes to the park, and the agent is left alone.
func (m *Manager) sendSteer(ctx context.Context, s *Session, prompt agent.Prompt) (*sendAnswer, error) {
	send := m.sendSteerFn
	if send == nil {
		send = m.steerOverAgent
	}
	return send(ctx, s, prompt)
}

// steerOverAgent is the real send: the text is put in front of the run this conversation has in flight,
// and the purpose says it joins that run rather than opening a new one (agent.PurposeJoinsRun) - which
// command that becomes is the concrete agent side's answer, not this centre's.
func (m *Manager) steerOverAgent(ctx context.Context, s *Session, prompt agent.Prompt) (*sendAnswer, error) {
	if s == nil || !s.live {
		return nil, errors.New("no live agent answers this conversation")
	}
	res, err := m.runner.PromptRun(ctx, s.ConvID, prompt)
	return answerOf(res), err
}

// steerPromptLocked hands a prompt to the run this chat already has going, and answers
// whether the agent took it. The session lock is held for the whole call, as it is for every send.
//
// Three answers send the text to the park instead, and all three are facts about the agent's reply rather
// than troubles of the transport: the send failed or the agent said it was not successful; the agent said
// nothing this centre can read (no data, no disposition - an older pi); or the agent said `handled`, meaning
// an input handler of its own kernel consumed the text and no model will read it. The last one is the
// hazard row 1.1 measured, and the packages installed on this machine (rpiv-ask-user-question,
// pi-unsloth-webtools, pi-vcc) register handlers of their own: an accepted send is not a delivery.
//
// The text that joins is composed the same way a prompt is - the centre states the reader's words, his
// attachments and the purpose, and the side that speaks pi's protocol composes the frame - so the agent
// reads the same reader's words whichever way they arrived.
func (s *Session) steerPromptLocked(ctx context.Context, chatID int64, p agent.Prompt) bool {
	if !steerableText(p.Text) {
		return false
	}
	// The door is the centre's, the purpose is the sender's: the reader's words joining a run are the same
	// words he wrote, and a notice that could join keeps what it is a notice about.
	prompt := p
	if prompt.Purpose == agent.PurposeReader {
		prompt.Purpose = agent.PurposeJoinsRun
	}
	if prompt.Trace == "" {
		prompt.Trace = contract.TraceIDFrom(ctx)
	}
	prompt.Patience = time.Duration(s.Manager.steerWaitBound())
	resp, err := s.Manager.sendSteer(ctx, s, prompt)
	if err == nil && resp != nil && resp.Success && resp.SteerQueued() {
		// The reader spoke: his text joins the run in flight, and the chain of closing asks restarts
		// here exactly as it does when his text starts one (openspec/changes/the-call-as-text-ending-is-named-and-asked, D2).
		s.readerSpokeLocked()
		s.promptArrival = ArrivalJoined
		// The wait the reader cannot see starts here: pi reads queued steering at the opening of a turn,
		// and the record of that opening is what compares against this moment.
		s.promptArrivalAt = time.Now()
		Trace(ctx, chatID, "steer", firstLineOf(p.Text, 80))
		log.Printf("pibot: chat %d: the reader's text joined the run in flight (disposition=queued)", chatID)
		return true
	}
	// The reason is written out, because "the reader's text is waiting for the run" is a sentence this
	// centre has already said once, in the park, and a reader waiting on a queue deserves to know which of
	// the three answers put it there.
	why := "no answer this bridge can read"
	switch {
	case err != nil:
		why = "the send failed: " + err.Error()
	case resp == nil:
		why = "the agent answered with nothing"
	case !resp.Success:
		why = "the agent refused: " + resp.Error
	case resp.Handled():
		why = "an input handler of the agent consumed it (disposition=handled)"
	}
	log.Printf("pibot: chat %d: the reader's text does not join the run in flight, it waits for it: %s", chatID, why)
	return false
}

// recordReaderWait writes the one record of how long a reader's text waited between this centre putting it
// in front of the run and the turn of that run which read it. pi puts queued steering in front of the
// model when the current turn's tool calls have finished and the next model request has not been made
// (docs/rpc-commands.md of the installed release), so the opening of a turn is the boundary to compare
// the hand-over with - and the wait is not small: 22.6 s at the median, 91.9 s at p90 over 37 hand-overs
// of 7 days of pibot.service. The stamp goes with the record, so a run that opens five more turns after
// reading one text records one wait, not five.
func (s *Session) recordReaderWait() {
	s.mu.Lock()
	if s.promptArrival != ArrivalJoined || s.promptArrivalAt.IsZero() {
		s.mu.Unlock()
		return
	}
	waited := time.Since(s.promptArrivalAt)
	s.promptArrivalAt = time.Time{}
	s.mu.Unlock()
	log.Printf("pibot: chat=%s the reader's text was read at the opening of a turn, %s after it was handed over", s.ConvID, waited.Round(100*time.Millisecond))
}

// LastPromptArrival answers what became of the last reader text this centre was asked to hand over for a
// chat: it joined the run that was going, it waits for one, or nothing of the sort is in flight. It is the
// fact an interface puts under the run's status (rows 3.1 and 3.2), and the answer is one of three names,
// never a sentence.
func (m *Manager) LastPromptArrival(chatID int64) PromptArrival {
	if m == nil {
		return ArrivalNone
	}
	m.mu.Lock()
	s := m.sessions[contract.ConversationIDFromInt64(chatID)]
	m.mu.Unlock()
	if s == nil {
		return ArrivalNone
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.promptArrival
}
