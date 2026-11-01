package telegram

// Code names a sentence the bridge shows a reader of Telegram. The centre carries the code;
// this package carries the words. A wording change is then an edit in one table instead of a
// hunt through the code that decides what happens, and a test can assert what a user is told
// without running a daemon.
type Code string

const (
	// RunInterrupted is the outcome line when the stream ended before the answer did.
	RunInterrupted Code = "run-interrupted"
	// DaemonRestarted is the outcome line of a run the drain ended by asking the manager to
	// finish it. It names the daemon restart: a chat watching a reinstall is not served by an
	// unexplained interruption.
	DaemonRestarted Code = "daemon-restarted"
	// GenerationStopped is the system line the agent harness writes into the streamed text when
	// it cut a run. It is harness bookkeeping, not answer text, and it never reaches a reader as
	// part of an answer — the centre strips it, and it is named here because it is still wording.
	GenerationStopped Code = "generation-stopped"
)

var sentences = map[Code]string{
	RunInterrupted:    "⚠️ The run was interrupted before its answer finished. Send your message again to continue.",
	DaemonRestarted:   "⚠️ The daemon restarted while this run was working, so its turn was ended. What the run had already written is above; the rest of that answer is not coming. Send your message again to continue.",
	GenerationStopped: "Generation stopped",
}

// Sentence returns the wording for a code. An unknown code yields an empty string rather than
// an invented one: a caller that meant to tell a reader something has to notice it did not.
func Sentence(code Code) string { return sentences[code] }
