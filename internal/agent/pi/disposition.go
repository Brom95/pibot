package pi

// Handled reports whether the agent answered a prompt by saying it handled the prompt itself.
//
// pi answers a "prompt" command with data.disposition, and docs/rpc.md:67 states the rule: "handled" means the
// text was consumed by a command or an extension and "no run started for this prompt, so don't wait for
// agent_settled"; "started" means the agent opened a run, which it ends with its own terminal event. The bridge
// clears the mark of a run by waiting for that terminal event, so "handled" is the one answer it has to act on
// by itself: a reader message that comes after a handled prompt otherwise waits behind a run that never was.
//
// Measured live against the managed release 1.5.0 on this machine on 2026-11-06: "/model" answered
// {"disposition": "started"} and followed it with agent_start; "/search-config", a command the reader installed
// as an extension and which needs interactive mode, answered {"disposition": "handled"} and sent no run events.
//
// An answer the bridge cannot read is not treated as handled, and that is deliberate: an older pi that sends no
// such field, or a response with no data, keeps the behaviour the bridge had before the field existed — it waits
// for the agent own ending. Clearing the mark on an unread answer would let the next reader message pile onto a
// run that is going.
func (r *RpcResponse) Handled() bool {
	return r.disposition() == "handled"
}

// SteerQueued reports whether the agent answered a steer by putting the text in its own steering queue.
//
// docs/rpc-commands.md:63-66 gives the answer shape ({"disposition": "queued"}) and its two meanings, and it
// warns that the answer "does not guarantee this message remains queued": the kernel says it took the text,
// not that a model read it. Row 1.1 of reader-text-steers-the-run measured both answers on this machine on
// 2026-11-07 against the managed release 1.5.0: a steer written 4.4 s into a run answered
// {"disposition": "queued"} and became model-visible at the turn boundary; a second steer, which that probe's
// own input handler consumed with {action: "handled"}, answered {"disposition": "handled"} one millisecond
// later with no queue event behind it, and no model ever saw that text.
//
// So the disposition, not success, is the fact the bridge acts on: an answer this bridge cannot read - no
// data, no disposition, an older pi - is not "queued", and a prompt the agent never said it queued goes to the
// park. A reader's words are never reported as joined to a run on an answer nobody gave.
func (r *RpcResponse) SteerQueued() bool {
	return r.disposition() == "queued"
}

// disposition reads the one field both answers above live in, so the two readers cannot drift apart. An
// answer with no data, or with that field spelled some other way, reads as the empty string, which belongs to
// neither of them - and both readers act as they did before the field existed rather than guessing.
func (r *RpcResponse) disposition() string {
	if r == nil || r.Data == nil {
		return ""
	}
	got, _ := r.Data["disposition"].(string)
	return got
}
