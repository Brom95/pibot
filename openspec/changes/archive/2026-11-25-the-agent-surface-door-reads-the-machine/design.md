# Design

## 1. Widen the door that already answers the surface; add no tool

`agent_surface` already owns the subject - where the installed files came from, how many doors a process
registers. Adding a second tool for the same subject would cost every request the context its description
occupies, which is the failure mode the tool-review checklist names outright. The new action is named for the
question it answers, not for the mechanism that answers it.

Rejected: a separate `surface_fresh_reading` tool; a shell script the agent is told to run (a script is a
habit, not a door, and it answers no question back).

## 2. The fresh reading is asked in a scratch directory, never in a project

Measured on 2026-11-25: a `pi -p` started inside this repository was handed this repository's doors and its
work loop, and its own loop printed "openspec-work-loop: continue - row 4.1 ... is still open ... one further
turn asked for". A measurement of the surface had become an agent working on the change. So the door owns the
directory it starts in - a scratch one - and the timeout, and the caller gets no argument that would move
either.

## 3. Every reading in the answer names where it came from, and a failed reading says it failed

The measured cost of silence: a grep form that returns nothing at all (not even a zero) was read four times
as a fact about the tree rather than as a refused call. Each line of the answer carries the source it read -
a settings file, the installer's own line, the fresh process's own surface notice - and an unread reading
prints the command it asked, the status it got, and the words "nothing was read".

## 4. Seams a test can drive

The door takes three seams from its deps, each faked in the tests and none of them a wall clock: where the
harness binary is, how the installer's check is run and what it answered, and what the started reading printed
and in which directory it was started. The tests name the directory the starter was given and the timeout it
was given, so the scratch-directory rule is a test fact rather than a comment.