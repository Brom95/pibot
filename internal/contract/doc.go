// Package contract is the vocabulary the layers of pibot share.
//
// It is deliberately the innermost package in the system: it depends on the Go
// standard library and on nothing else in this repository. Everything in it answers
// one question -- what do the agent side, the interface side and the centre all have
// to agree on to talk at all -- and nothing in it may name a word that belongs to one
// side only. A name like `message_update`, `setMyCommands`, `agent_settled`, `chat_id`
// or `stop_reason` is not shared vocabulary, it is one layer's private dialect seen
// from outside, and the boundary test in this package fails when such a name appears.
//
// Three kinds of thing live here:
//
//   - identities (identity.go): who a conversation is, which run is being talked
//     about, which update a piece of work traces back to, where input came from. The
//     centre issues them; the layers translate them into their own handles at their
//     own boundary and never send those handles inward.
//   - content (content.go): the universal kinds of thing a run produces, and the
//     tool action a run performed. The interface decides how they look; the agent
//     side decides what they mean; neither's rendering words appear here.
//   - run output (events.go): what the centre tells an interface happened to a run.
//     The agent's own lifecycle events are not here: they belong to the agent layer,
//     because their names are the agent protocol's.
//
// Two identities are opaque tokens -- DeliveryRef and StopCause. They exist so a
// guarantee ("an answer already delivered is not delivered twice", "a run that was cut
// short is not treated as finished") can travel across the centre without the centre
// having to read a transport message id or an agent stop word. Only the layer that
// issued a token can read it.
package contract
