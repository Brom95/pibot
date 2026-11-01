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
// What the centre owns today, named exactly: the idle window (IdlePolicy). What
// 5.1 says belongs here and has not arrived yet: conversation bindings, the queue,
// the detail policy, the project registry, settings and their overrides, and the
// context window. The gap is recorded in tasks.md under 5.1 rather than hidden by
// a package named as though it were finished.
package manager
