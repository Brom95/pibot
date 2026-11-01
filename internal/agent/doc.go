// Package agent holds the concepts and the ports of the agent abstraction: what a
// centre needs in order to drive some coding agent without knowing which one it is.
//
// It is an abstraction module, not an implementation. It declares no process, no
// protocol record, no file format and no client; the pi implementation lives in
// internal/agent/pi and is the only place that may name pi's wire, pi's session
// files and pi's command spellings.
//
// What may enter this package is a concept the centre and the adapter must share in
// order to talk at all: an identity the agent answers to (SessionMeta, ModelRef), a
// request the centre can make (Prompt, ResumeRequest), a value the adapter answers
// with (RunResult, Usage, TokenStats, CommandSpec), the reason an agent gave for
// ending (StopReason), and the ports themselves. What must not enter is either
// layer's private vocabulary: no Telegram spelling (that belongs to internal/ui), no
// wire record type, no JSON field name, no command string, no transport identity —
// internal/contract owns those. agent_test.go enforces the rule, and it checks
// constant values as well as names, because a value smuggles a foreign word as
// easily as a name does.
//
// The dependency rule this package lives under: it may import internal/contract and
// the standard library, and nothing else in this project. internal/agent/pi imports
// this package; this package never imports its own adapter, and never imports the
// centre.
package agent
