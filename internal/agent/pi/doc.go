// Package pi is the adapter for one agent implementation: pi, reached over its
// mode-rpc protocol. It is the package that may know pi at all.
//
// The layering rule is about who is allowed to hold knowledge, and this package
// is the only place in the tree where pi-specific knowledge lives: the rpc
// client and the command line it is started with, the decoding of pi's events
// into typed values, the reconstruction of one run's output from pi's
// incremental deltas, the composition of the message pi is given, and the
// rendering of pi's tool calls. None of it is a policy decision about what a
// reader sees: the centre owns which streams are surfaced and how (internal's
// verbosity policy), and this package answers what pi said and what asking pi
// costs.
//
// The vocabulary is split the other way from the centre's. internal/agent
// declares what a centre may ask an agent to be without naming an agent; this
// package declares what pi's protocol actually is — its wire fields, its event
// type spellings, its stop-reason words, its session JSON — because the only
// job left is to be faithful to one implementation. The two vocabularies are
// pinned not to overlap by the tests that guard the abstraction.
//
// What lives here is decided by direction of ask, not by convention: a request
// this package answers describes a conversation or a run inside one
// (startPrompt, abortRun, listSessions, readSessionTokens), while a request it
// cannot answer describes a conversation or a project it has never heard of
// (ensureSession, registerProject, removeSessions). The boundary is a
// compile-time fact — a centre that wanted an operation this package cannot
// answer would have to write it, and writing it here is impossible without
// importing something this package is not allowed to import.
//
// The package may import internal/contract and internal/agent, whose ports it
// implements, and the standard library. It does not import internal/pi,
// internal/bot, internal/manager or internal/telegramui, and it is not a
// compatibility layer: internal/agent/pi is where the adapter's real work lives
// as it is written, and it is where internal/agent's ports are implemented when
// the manager is deleted.
package pi
