package manager

// The self-restart the reader asks for with a tap ends the agent host of one conversation and nothing else:
// the bridge keeps serving, its unit is not restarted, every other chat keeps its process. What the act leaves
// behind is a conversation whose work is unfinished and a reader who is not going to type "continue" - the
// measured act of 2026-11-14 20:42:05 left that chat silent for 2 min 45 s, until its reader wrote «from my
// point of view you simply froze» at 20:44:50. So the exit of a host that ended that way owes its conversation
// two facts: one line in the chat saying the host ended, and a wake-up that starts a run of its own from the
// ask the marker carries.
//
// The marker is the only artefact both sides can read. The asking process writes it before it ends, precisely
// because the process that ends must not be the thing that remembers; the bridge reads it at the exit, and the
// window it carries is the bound - one accepted ask per project directory, so one wake-up per ask.

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/contract"
)

// selfRestartMarkerFile is the path the extension wrote, derived the way the extension derived it: the XDG
// cache home, then pibot/self-restart, then the first 16 hex digits of sha256 over the directory pi runs in.
// The bridge starts that process with its working directory set to the conversation's project directory
// (internal/agent/pi/client.go:282, guarded by that package's own test), so the conversation's directory is
// what was hashed. The pair the live act left - the directory /media/brom/storage/Projects/personal/pibot and
// the file 74f158241a1ea1ac.json - is what the marker test re-derives rather than trusts.
func selfRestartMarkerFile(dir string) string {
	root := os.Getenv("XDG_CACHE_HOME")
	if root == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return ""
		}
		root = filepath.Join(home, ".cache")
	}
	if dir == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(dir))
	return filepath.Join(root, "pibot", "self-restart", hex.EncodeToString(sum[:])[:16]+".json")
}

// selfRestartAsk reads that marker and answers whether it says an ask is still standing: the marker's own
// `at` moment, no older than the window the same marker wrote. Everything about the answer is the marker's -
// the bridge does not invent a window it was not given, and `PIBOT_SELF_RESTART_WINDOW_MS` is honoured
// because the asking side wrote the value it used into the file it left.
//
// A missing file, a file that cannot be read or parsed, and an ask whose window has closed are all the same
// answer: nothing is owed. An ordinary process death is seen exactly this way, and the bridge says nothing
// about a restart it was never asked for.
func selfRestartAsk(dir string, now time.Time) (ask string, at time.Time, owed bool) {
	path := selfRestartMarkerFile(dir)
	if path == "" {
		return "", time.Time{}, false
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", time.Time{}, false
	}
	var marker struct {
		At       int64  `json:"at"`
		WindowMs int64  `json:"windowMs"`
		Note     string `json:"note"`
	}
	if err := json.Unmarshal(raw, &marker); err != nil || marker.At <= 0 {
		return "", time.Time{}, false
	}
	at = time.UnixMilli(marker.At)
	window := time.Duration(marker.WindowMs) * time.Millisecond
	if window <= 0 {
		window = 10 * time.Minute
	}
	if now.Before(at) || now.Sub(at) >= window {
		return "", time.Time{}, false
	}
	return marker.Note, at, true
}

// owedSelfWake is the debt one conversation's exit leaves for its next process: the ask to wake it with, the
// moment that ask was accepted, and the project directory the conversation works in - which is the name the
// marker, and the debt record written beside it, are keyed by.
type owedSelfWake struct {
	Ask string
	At  time.Time
	Dir string
}

// selfRestartWakeFile is where the debt itself lives, next to the marker and named after the same directory.
// Row 8.5 of this change is the reason it is a file and not only a map: the marker outlives the process that
// wrote it, and a debt that lives only in the memory of the bridge is lost if the bridge is restarted between
// the host's exit and the wake-up. The record is written when the exit is seen and marked spent when the
// wake-up is handed over, so one accepted ask wakes one process - and a second bridge process reading the same
// directory reads the same truth.
func selfRestartWakeFile(dir string) string {
	marker := selfRestartMarkerFile(dir)
	if marker == "" {
		return ""
	}
	return strings.TrimSuffix(marker, ".json") + ".wake.json"
}

// selfWakeRecord is the debt on disk. SpentMs is set the moment the wake-up is handed to an agent, which is what
// keeps a spent act from being owed again to a third process inside the same window.
type selfWakeRecord struct {
	Ask     string `json:"ask"`
	AtMs    int64  `json:"atMs"`
	SpentMs int64  `json:"spentMs,omitempty"`
	// ClaimedMs and Attempt are what a claim leaves on disk instead of a spent stamp. A wake-up handed to an
	// agent is not yet a wake-up the conversation was given: the process the 2026-11-16 16:29:31 drive raised
	// died in the second it began with an empty ending, and the record beside its marker already said spent -
	// which is how the machine came to owe nothing to the next process of that conversation. Attempt is what
	// bounds the re-offering, so a wake-up that keeps reaching nothing cannot loop inside the ask's window.
	ClaimedMs int64 `json:"claimedMs,omitempty"`
	Attempt   int   `json:"attempt,omitempty"`
}

func readSelfWakeRecord(dir string) (selfWakeRecord, bool) {
	path := selfRestartWakeFile(dir)
	if path == "" {
		return selfWakeRecord{}, false
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return selfWakeRecord{}, false
	}
	var rec selfWakeRecord
	if err := json.Unmarshal(raw, &rec); err != nil || rec.AtMs <= 0 {
		return selfWakeRecord{}, false
	}
	return rec, true
}

func writeSelfWakeRecord(dir string, rec selfWakeRecord) bool {
	path := selfRestartWakeFile(dir)
	if path == "" {
		return false
	}
	body, err := json.Marshal(rec)
	if err != nil {
		return false
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return false
	}
	if err := os.WriteFile(path, body, 0o600); err != nil {
		return false
	}
	return true
}

// oweFromTheWakeFile loads a debt this bridge process inherited - written by an earlier process of the same
// installation, or by this one before a restart - and holds it in memory for the drive to spend. A record that
// already says spent is not a debt, whatever window the marker still stands in.
func (m *Manager) oweFromTheWakeFile(conv contract.ConversationID, dir string) {
	if dir == "" || m.selfWakeOwedFor(conv) {
		return
	}
	rec, ok := readSelfWakeRecord(dir)
	if !ok || rec.SpentMs != 0 {
		return
	}
	m.noteSelfWake(conv, owedSelfWake{Ask: rec.Ask, At: time.UnixMilli(rec.AtMs), Dir: dir})
	log.Printf("pibot: self-restart wake-up for chat=%s is owed from the record of a bridge that did not live to drive it", conv)
}

func (m *Manager) noteSelfWake(conv contract.ConversationID, wake owedSelfWake) {
	m.stateMu.Lock()
	if m.selfWake == nil {
		m.selfWake = map[contract.ConversationID]owedSelfWake{}
	}
	if _, held := m.selfWake[conv]; held {
		m.stateMu.Unlock()
		return
	}
	m.stateMu.Unlock()
	// The bound and the count are read from the record rather than from memory, because the claims of one
	// accepted ask may be made by more than one bridge process, and the marker directory is the one thing they
	// share. Re-owing an ask rewrites its record, and that rewrite carries the attempts already made: a count
	// that a rewrite dropped would let one accepted tap be handed out again without end.
	var prev selfWakeRecord
	hadRecord := false
	// sameAsk is what ties a carried count to the ask it counted. The count belongs to an accepted ask, and the
	// record beside the marker is the one place the asks of one conversation share a file: a count left by an ask
	// already given up on must not speak for a fresh one. Measured live on 2026-11-16 at 20:39:08 - the reader
	// accepted a self-restart at 20:38:43, and in the second that ask was noted the bridge said it had been given
	// up on after "2 wake-up(s) ... reached the conversation with nothing", quoting two claims of the earlier ask
	// of 20:18:47 against an ask that had never been offered once. The ask's own moment is the tie: the claims of
	// one ask carry it, and a new tap writes a new one.
	sameAsk := false
	if wake.Dir != "" {
		prev, hadRecord = readSelfWakeRecord(wake.Dir)
		sameAsk = hadRecord && prev.AtMs == wake.At.UnixMilli()
		if sameAsk && prev.SpentMs == 0 && prev.Attempt >= maxSelfWakeClaims {
			unit, control := selfWakeUnitNames()
			log.Printf("pibot: the self-restart wake-up of chat=%s is given up on: %d wake-up(s) of the ask of %s reached the conversation with nothing, the marker is %s; unit %s, the control is %s",
				conv, prev.Attempt, wake.At.Format(time.RFC3339), selfRestartMarkerFile(wake.Dir), unit, control)
			return
		}
	}
	m.selfWake[conv] = wake
	rec := selfWakeRecord{Ask: wake.Ask, AtMs: wake.At.UnixMilli()}
	if sameAsk {
		rec.Attempt = prev.Attempt
	}
	if wake.Dir != "" && !writeSelfWakeRecord(wake.Dir, rec) {
		log.Printf("pibot: the self-restart wake-up of chat=%s could not be written to %s: a restart of this bridge before the wake-up would lose it", conv, selfRestartWakeFile(wake.Dir))
	}
}

// maxSelfWakeClaims is how often one accepted ask may hand its wake-up to an agent before the bridge gives up
// on it and says so. The row's own bound: two wake-ups that reached nothing are the end of this ask, because an
// ask that re-offers itself in a loop is a new defect wearing the reader's old one.
const maxSelfWakeClaims = 2

// takeSelfWake claims the debt, and answers whether there was one: the exit drives the wake-up, the wake-up of
// a session that starts by itself finds it owed, and only one of those paths may hand the agent a prompt. The
// record beside the marker says claimed, not spent: what spends it is the ending of a run that reached the
// conversation with something delivered (settleSelfWake), and the measured act of 2026-11-16 spent it in the
// second the woken process died with nothing to show for it.
func (m *Manager) takeSelfWake(conv contract.ConversationID) (owedSelfWake, bool) {
	m.stateMu.Lock()
	wake, held := m.selfWake[conv]
	if held {
		delete(m.selfWake, conv)
		if m.selfWakeClaimed == nil {
			m.selfWakeClaimed = map[contract.ConversationID]owedSelfWake{}
		}
		m.selfWakeClaimed[conv] = wake
	}
	m.stateMu.Unlock()
	if held && wake.Dir != "" {
		attempt := 1
		if prev, ok := readSelfWakeRecord(wake.Dir); ok && prev.Attempt > 0 {
			attempt = prev.Attempt + 1
		}
		writeSelfWakeRecord(wake.Dir, selfWakeRecord{Ask: wake.Ask, AtMs: wake.At.UnixMilli(), ClaimedMs: time.Now().UnixMilli(), Attempt: attempt})
	}
	return wake, held
}

// settleSelfWake answers what became of a wake-up that was claimed: an ending that carried something to the
// conversation spends it, and an ending that carried nothing - including the death of the process that was
// raised to carry it - puts it back owed, under the bound of maxSelfWakeClaims. A conversation with no claim
// standing is answered with nothing at all: ordinary runs end all the time, and none of them owns a wake-up.
func (m *Manager) settleSelfWake(conv contract.ConversationID, delivered bool) {
	m.stateMu.Lock()
	wake, held := m.selfWakeClaimed[conv]
	if held {
		delete(m.selfWakeClaimed, conv)
	}
	m.stateMu.Unlock()
	if !held {
		return
	}
	if delivered {
		if wake.Dir == "" {
			return
		}
		prev, _ := readSelfWakeRecord(wake.Dir)
		if writeSelfWakeRecord(wake.Dir, selfWakeRecord{Ask: wake.Ask, AtMs: wake.At.UnixMilli(), ClaimedMs: prev.ClaimedMs, Attempt: prev.Attempt, SpentMs: time.Now().UnixMilli()}) {
			log.Printf("pibot: self-restart wake-up of chat=%s is spent: the run it opened reached the conversation with an answer, %s after the ask of %s",
				conv, time.Since(wake.At).Round(time.Second), wake.At.Format(time.RFC3339))
		}
		return
	}
	unit, control := selfWakeUnitNames()
	log.Printf("pibot: self-restart wake-up of chat=%s is owed again: the run it opened reached the conversation with nothing, the ask of %s is %s old; unit %s, the control is %s",
		conv, wake.At.Format(time.RFC3339), time.Since(wake.At).Round(time.Second), unit, control)
	// The wait belongs where the reader looks: the conversation. Row 3.2, measured as 6m51s of standing in
	// front of a wake-up that had already been spent at the moment it was handed over.
	// The same two names the journal line above carries travel to the conversation as a value:
	// row 6.10 measured a reader who was sent to the journal for the control while the message could
	// carry it. The centre names the data it read from the unit record; the sentence stays the interface's.
	m.emitSelfWakeOwedReport(conv, wake, control)
	m.noteSelfWake(conv, wake)
}

// selfWakeOwedFor answers whether a conversation owes a wake-up, without spending it - the reading a test and a
// later drive both need, and neither may change what is owed.
func (m *Manager) selfWakeOwedFor(conv contract.ConversationID) bool {
	m.stateMu.Lock()
	defer m.stateMu.Unlock()
	_, held := m.selfWake[conv]
	return held
}

// endHostForSelfRestartAsk is the bridge's own end of an act the reader confirmed with a tap, for the case pi's
// RPC mode never reaches on its own.
//
// The ask is made by the extension of the running host, and pi keeps its side of it waiting: "Shut down if an
// extension requested it and nothing still needs the process: input is attached, no command (including a prompt
// that has not settled) is being handled, and the session is idle" (dist/modes/rpc/rpc-mode.js:610-620). Measured
// live 2026-11-17: the ask of 11:11:06 armed the marker and pi was asked to shut down at 11:11:35, and the host
// started at 10:03:52 was still answering the same chat at 11:26 (/proc/2125572, etimes 4502 s); the ask of
// 11:48:24 in a host started at 11:35:26 did the same again. A chat that keeps being used never offers that quiet
// moment, while the same shape did end a host at 10:03:53 when the conversation happened to fall silent. So the
// act belongs to whoever owns the process, and that is this bridge.
//
// What is read is the marker, and only by the name the asking process derived for this conversation's directory
// (selfRestartAsk). What is done is the harness port's Revive: the conversation's client is detached - Client.Stop,
// whose first signal is one SIGTERM to the child's process group, with the grace pi uses to close what it spawned
// - and a fresh process is raised in the same directory, so the code the machine has installed is the code the next
// message meets. One act per accepted ask, because pi's own handlers say a repeated signal is the forced exit: the
// ask's moment is remembered on the session, and an ending that carries the same ask does nothing. A Revive that
// fails leaves nothing ended, so the remembered moment is given back and a later ending answers the ask again.
//
// Two states keep their process, and both are readings the centre already holds elsewhere: a session inside its
// compaction clock, which holds minutes of local work nothing can resume (cutValveOpen's rule), and a detached
// session, whose process the reader is holding rather than the centre.
// selfRestartActedFile names the record of which accepted ask this bridge has already answered by ending a host and
// raising a fresh one. It sits beside the marker for the reason the wake debt sits there too: the fact has to outlive
// the process that learned it. Measured 2026-11-17, the ask of 13:25:27 ended one host at 13:26:05 and the fresh host
// raised by that very act at 13:29:35, because the only memory of the first act was a field of the Session object the
// act killed (selfRestartActedAt), and the process the act raised answers as a new Session with that field empty.
func selfRestartActedFile(dir string) string {
	marker := selfRestartMarkerFile(dir)
	if marker == "" {
		return ""
	}
	return strings.TrimSuffix(marker, ".json") + ".acted.json"
}

// selfRestartActedRecord is that fact: the ask's own stamp, and the moment the bridge answered it.
type selfRestartActedRecord struct {
	AskAtMs int64 `json:"askAtMs"`
	WhenMs  int64 `json:"whenMs"`
}

func readSelfRestartActed(dir string) (selfRestartActedRecord, bool) {
	path := selfRestartActedFile(dir)
	if path == "" {
		return selfRestartActedRecord{}, false
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return selfRestartActedRecord{}, false
	}
	var rec selfRestartActedRecord
	if err := json.Unmarshal(raw, &rec); err != nil || rec.AskAtMs <= 0 {
		return selfRestartActedRecord{}, false
	}
	return rec, true
}

func writeSelfRestartActed(dir string, rec selfRestartActedRecord) bool {
	path := selfRestartActedFile(dir)
	if path == "" {
		return false
	}
	body, err := json.Marshal(rec)
	if err != nil {
		return false
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return false
	}
	return os.WriteFile(path, body, 0o600) == nil
}

// wakeAlreadySpentFor answers whether the wake-up an ask owes has already been handed to a run that reached the
// conversation. The debt sits beside the marker and carries its spent stamp; the marker's own window says only that
// the ask is recent. Measured at 13:29:36, the ask of 13:25:27 was named "owed to the next process" although its
// wake-up had been spent one second earlier on the answer the run it opened carried.
func wakeAlreadySpentFor(dir string, at time.Time) bool {
	rec, ok := readSelfWakeRecord(dir)
	return ok && rec.AtMs == at.UnixMilli() && rec.SpentMs != 0
}

func (s *Session) endHostForSelfRestartAsk(now time.Time) bool {
	s.mu.Lock()
	dir, live, detached := s.Dir, s.live, s.detached
	resting := !s.compactionStarted.IsZero()
	s.mu.Unlock()
	if dir == "" || !live || detached || resting || s.Manager == nil {
		return false
	}
	ask, at, owed := selfRestartAsk(dir, now)
	if !owed {
		return false
	}
	s.mu.Lock()
	if !s.selfRestartActedAt.IsZero() && !s.selfRestartActedAt.Before(at) {
		s.mu.Unlock()
		return false
	}
	s.selfRestartActedAt = at
	s.mu.Unlock()
	// The Session-level guard above only reaches the process that holds it. The record beside the marker is what the
	// next host reads, and it is the whole of the answer to "has this ask already ended a host?".
	if acted, ok := readSelfRestartActed(dir); ok && acted.AskAtMs == at.UnixMilli() {
		log.Printf("pibot: self-restart ask chat=%s of %s was answered already, at %s, and the process now serving this conversation was raised by that act: one accepted ask ends one host",
			s.ConvID, at.Format(time.RFC3339), time.UnixMilli(acted.WhenMs).Format(time.RFC3339))
		return false
	}
	named := ""
	if ask != "" {
		named = ", the ask named: " + ask
	}
	log.Printf("pibot: self-restart act chat=%s: the accepted ask of %s still stands when its run ended and this conversation's host is still answering, so the process this bridge owns is ended with one signal and a fresh one raised in %s%s",
		s.ConvID, at.Format(time.RFC3339), dir, named)
	if err := s.Manager.harness.Revive(s.ctx, s.ConvID); err != nil {
		log.Printf("pibot: self-restart act chat=%s: the fresh process refused to start: %v - nothing was ended and the ask stays standing", s.ConvID, err)
		s.mu.Lock()
		s.selfRestartActedAt = time.Time{}
		s.mu.Unlock()
		return false
	}
	if !writeSelfRestartActed(dir, selfRestartActedRecord{AskAtMs: at.UnixMilli(), WhenMs: now.UnixMilli()}) {
		log.Printf("pibot: self-restart act chat=%s: the act of %s could not be recorded beside the marker, so a later host may answer the same ask again",
			s.ConvID, at.Format(time.RFC3339))
	}
	return true
}

// selfRestartAskAtExit answers the question an exit poses, which is not "is this ask recent?" but "is the process
// that just ended the one that held this conversation's accepted ask?" Where the centre stamped the moment it
// raised the process (Session.hostStartedAt), an ask armed on or after that moment belongs to this host whenever
// it ends - seventeen minutes late included, because pi's own words (dist/modes/rpc/rpc-mode.js:610-620) say its
// end waits for a moment a busy chat may not offer for longer than any window this machine names. Where the stamp
// is absent, the marker's own window stays the whole of the bound, exactly as it was: the identity reading adds an
// answer where the fact is held and removes no bound where it is not. A marker older than this host is an act of
// an earlier process, and a wake-up spoken for it would be a run the reader never asked for.
func selfRestartAskAtExit(dir string, hostStartedAt, now time.Time) (ask string, at time.Time, owed bool) {
	if ask, at, owed = selfRestartAsk(dir, now); owed {
		if wakeAlreadySpentFor(dir, at) {
			return "", time.Time{}, false
		}
		return ask, at, true
	}
	if hostStartedAt.IsZero() {
		return "", time.Time{}, false
	}
	raw, err := os.ReadFile(selfRestartMarkerFile(dir))
	if err != nil {
		return "", time.Time{}, false
	}
	var marker struct {
		At   int64  `json:"at"`
		Note string `json:"note"`
	}
	if err := json.Unmarshal(raw, &marker); err != nil || marker.At <= 0 {
		return "", time.Time{}, false
	}
	at = time.UnixMilli(marker.At)
	if at.Before(hostStartedAt) {
		return "", time.Time{}, false
	}
	if wakeAlreadySpentFor(dir, at) {
		return "", time.Time{}, false
	}
	return marker.Note, at, true
}

// noteSelfRestartExit is what the death of a host that ended by its own accepted ask leaves behind. It says the
// ending in the conversation - a run that settled and a host that died are two facts, and the chat has been
// left holding only the first of them - and marks the wake-up owed to the next process of that conversation.
//
// It is called from the exit handling of every non-detached session, and the marker is what decides whether
// anything is said at all: a process that died of any other cause is not a restart the reader asked for.
func (m *Manager) noteSelfRestartExit(s *Session) {
	s.mu.Lock()
	hostStart := s.hostStartedAt
	woken := s.selfRestartWokenAt
	s.mu.Unlock()
	ask, at, owed := selfRestartAskAtExit(s.Dir, hostStart, time.Now())
	if !owed {
		return
	}
	// One tap is answered once. The same death reaches this note more than once - the retirement of the session and
	// a request released with ErrProcessGone both end in onProcessExit - and answering it twice would speak a second
	// exit line and drive a second run for a wake-up the reader asked for once. The ask's own stamp is the identity
	// here: an ask armed afresh later carries a different stamp and is answered on its own terms.
	if !woken.IsZero() && woken.Equal(at) {
		return
	}
	s.mu.Lock()
	s.selfRestartWokenAt = at
	s.mu.Unlock()
	m.noteSelfWake(s.ConvID, owedSelfWake{Ask: ask, At: at, Dir: s.Dir})
	s.Manager.EmitAgentReport(s.ConvID, &contract.Block{Kind: contract.BlockReport,
		Report: contract.ReportInfo{Kind: contract.ReportSelfRestartHostEnded}}, contract.TraceIDFrom(s.ctx))
	log.Printf("pibot: self-restart exit chat=%s: the accepted ask of %s is owed to the next process of this conversation, the marker is %s",
		s.ConvID, at.Format(time.RFC3339), selfRestartMarkerFile(s.Dir))
	// The drive is not left for the next reader message: the reader's complaint of 20:42:05 was that nothing
	// happened until he typed. A goroutine, for the reason driveRestartNotice already uses one - the prompt
	// opens a run, and the helper that carries it has no business being the run's lifetime.
	go m.driveSelfWake(chatIDNumber(s.ConvID))
}

// driveSelfWake wakes the conversation's session and puts the ask in front of its agent as a prompt, then says
// the one line the reader of that conversation is owed. A session that will not open leaves the debt standing,
// so the wake-up of that session (announceReboot) spends it instead of losing it.
func (m *Manager) driveSelfWake(chatID int64) {
	conv := contract.ConversationIDFromInt64(chatID)
	dir := m.LastDir(chatID)
	// The debt may have been written by a bridge process that is gone: the record beside the marker is read
	// before the memory is asked, so a restart of the bridge between the exit and this drive does not lose it.
	m.oweFromTheWakeFile(conv, dir)
	wake, held := m.takeSelfWake(conv)
	if !held {
		return
	}
	if dir == "" {
		m.noteSelfWake(conv, wake)
		log.Printf("pibot: self-restart wake-up for chat=%d is kept owed: this centre has no working directory bound to that conversation", chatID)
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), driveNoticeTimeout)
	if _, err := m.GetOrCreate(ctx, chatID, dir); err != nil {
		cancel()
		m.noteSelfWake(conv, wake)
		unit, control := selfWakeUnitNames()
		m.emitSelfWakeBlockedReport(conv, wake, err.Error(), control)
		log.Printf("pibot: self-restart wake-up for chat=%d could not open its session (%v); the wake-up stays owed to the next wake-up of that session; unit %s, the control is %s", chatID, err, unit, control)
		return
	}
	cancel()
	// The wake-up says which fact it states and carries the reader's own words as the reason; the sentence
	// the agent reads is this agent's side's (row 16.5).
	prompt := agent.Prompt{Purpose: agent.PurposeSelfWake, Reason: wake.Ask}
	// The prompt travels on a context of its own, for the reason announceReboot spells out: a cancelled helper
	// context would end the wake-up the way the live journal recorded a session dying at 16:58:36.
	if err := m.sendPromptPath(context.Background(), chatID, dir, prompt); err != nil {
		m.noteSelfWake(conv, wake)
		log.Printf("pibot: self-restart wake-up for chat=%d did not reach the agent: %v; the wake-up stays owed", chatID, err)
		return
	}
	m.emitSelfWakeReport(conv, wake)
	log.Printf("pibot: self-restart wake-up driven to chat=%d: the ask was accepted %s ago, the window marker is %s, owed=%v",
		chatID, time.Since(wake.At).Round(time.Second), selfRestartMarkerFile(dir), false)
}

// emitSelfWakeReport says in the conversation that the agent was woken by the ask, with the age of the window
// beside it. The age travels as a measured interval and the interface words it, so this package spells no
// sentence - the same rule the reports of a compaction follow.
func (m *Manager) emitSelfWakeReport(conv contract.ConversationID, wake owedSelfWake) {
	m.EmitAgentReport(conv, &contract.Block{Kind: contract.BlockReport,
		Report: contract.ReportInfo{Kind: contract.ReportSelfRestartWakeUp, Elapsed: time.Since(wake.At)}}, "")
}

// emitSelfWakeOwedReport says in the conversation that a wake-up is still owed, with the age of the ask beside
// it. The interface words the interval, exactly as it words the age of a wake-up that arrived: this package spells
// no sentence.
func (m *Manager) emitSelfWakeOwedReport(conv contract.ConversationID, wake owedSelfWake, control string) {
	m.EmitAgentReport(conv, &contract.Block{Kind: contract.BlockReport,
		Report: contract.ReportInfo{Kind: contract.ReportSelfRestartWakeOwed, Elapsed: time.Since(wake.At), Control: control}}, "")
}

// emitSelfWakeBlockedReport says in the conversation that the wake-up could not open its session at all,
// carrying the reason the raise gave and the control the reader can pull. Both are values the centre was
// handed or read from the unit record; the sentence is the interface to write.
func (m *Manager) emitSelfWakeBlockedReport(conv contract.ConversationID, wake owedSelfWake, reason string, control string) {
	m.EmitAgentReport(conv, &contract.Block{Kind: contract.BlockReport,
		Report: contract.ReportInfo{Kind: contract.ReportSelfRestartWakeBlocked, Detail: reason, Control: control, Elapsed: time.Since(wake.At)}}, "")
}

// selfWakeUnitNames answers what the reader can pull when he decides the wait has run long enough: the unit
// this bridge runs under and the control that restarts it. Both are read from what the installer recorded in the
// unit, never composed here: the guard TestNoRunIsOfferedTheRestartPath (internal/ui/telegram/restart_test.go)
// exists because the mechanism belongs to the door at the composition root, and it named my first version for
// spelling the command in the centre. What the centre may do is name the data it was handed, and say plainly when
// a deployment predates the record.
func selfWakeUnitNames() (unit, control string) {
	unit = os.Getenv("PIBOT_SYSTEMD_UNIT")
	if unit == "" {
		// The installer of 2026-11-16 did not record the unit name, so a running unit may not have it. This
		// default is the data the installer writes today, not a mechanism, and saying a unit the reader can
		// look up beats saying nothing he can act on.
		unit = "pibot.service"
	}
	control = os.Getenv("PIBOT_RESTART_CONTROL")
	if control == "" {
		control = "the restart of " + unit + " through the unit manager, which /reboot asks of the door"
	}
	return unit, control
}

// selfWakePromptFor hands the wake-up to a session that is starting for its own reasons - the reboot path of
// announceReboot - and answers the text to speak and whether anything was owed. The debt is spent here so a
// wake-up is not handed to the agent twice: once by the drive at the exit and again at the next session start.
func (m *Manager) selfWakePromptFor(chatID int64, dir string) (agent.Prompt, bool) {
	conv := contract.ConversationIDFromInt64(chatID)
	m.oweFromTheWakeFile(conv, dir)
	wake, held := m.takeSelfWake(conv)
	if !held {
		return agent.Prompt{}, false
	}
	defer m.emitSelfWakeReport(conv, wake)
	log.Printf("pibot: self-restart wake-up of chat=%d spent at its session wake-up: the ask was accepted %s ago", chatID, time.Since(wake.At).Round(time.Second))
	return agent.Prompt{Purpose: agent.PurposeSelfWake, Reason: wake.Ask}, true
}
