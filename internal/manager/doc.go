// Package manager is the centre of the design: the single place that holds the
// conversation and decides what happens to it.
//
// It is created now, by task 5.1, and it grows one policy at a time. Each policy
// arrives with the decision it makes, not with the machinery that carries it out:
// the adapter still runs the timer, still owns the session, still talks to the
// concrete agent client, and the centre tells it how long a rule waits and when
// the rule says the wait is over. A policy is moved before the loop that applies
// it, because the loop is what a test can watch while it runs, and the rule is
// what a reader cannot see without a name.
//
// What the centre owns today, named exactly: the idle window (IdlePolicy), the run
// records and their store, the delivery windows, the drafts, and the ending an exit
// publishes for a draft its process left open. What 5.1 says belongs here and has not
// arrived yet: conversation bindings, the queue, the detail policy, the project
// registry, settings and their overrides, and the context window. The gap is recorded
// in tasks.md under 5.1 rather than hidden by a package named as though it were
// finished. (The inventory above was brought up to date on 2026-11-18 by row 5.2 of
// run-ending-policy-belongs-to-the-extension; the paragraph above it still speaks in the
// tense of task 5.1, and the row that retunes this note owes rewriting that paragraph too.)
//
// It is the centre that decides a draft is closed, and it decides by asking three
// questions in order, all three of them answered without opening the agent's record:
// has this bridge already published an ending for that draft; does the agent side's own
// statement cover this run; and if nobody stated anything, what name covers that absence
// — a name (contract.RunEndingUndeclaredDeath), not a blank. exitAnswerClause and
// exitPublishedEnding in manager.go carry the decision, and the journal line they write
// says which of the three answers acted. What the agent side stated is asked of the agent
// side, through agent.SessionRecords.EndingStatement.
package manager
