# Design

## 1. The confirmed deletion redraws the project browser on the pressed message

The success path of doDeleteProject answers the pressed message with the project browser through
editToProjectList - the same call the Back control (nav:back:projects) makes - so the reader lands on
the browser without the deleted project without pressing anything. The browser without the deleted
project is the confirmation itself: the deletion was asked for twice (the control, then the
confirmation), and the project's absence from the browser says what the word said.

Rejected: keeping the "Project deleted." word with the Back control - the reader asked for the
return on its own, and the word is a step between the deletion and the list. Rejected: drawing the
word above the browser - one Telegram message carries one text, and the word would either displace
the browser or displace the list header; the browser is what the reader asked to see.

## 2. The failure path stays where it is

When the centre refuses the deletion the Failure word stays on the pressed message: nothing was
removed, the project still exists, and drawing the browser would claim a deletion that did not
happen. The reader's ask concerns the return after a deletion, not after a refusal.

## 3. The word leaves with its last user

Sentence(ProjectDeleted) loses its only user in the code; when no test pins the sentence any more it
leaves wording.go, because dead wording is wording the next change has to keep explaining. The
confirmation words (the question and its controls) are untouched.
