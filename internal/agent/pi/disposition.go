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
	if r == nil || r.Data == nil {
		return false
	}
	return r.Data["disposition"] == "handled"
}
