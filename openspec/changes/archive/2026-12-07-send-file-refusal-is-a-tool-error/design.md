# Design

## 1. The refusal is marked, not thrown

pi's own documentation names the shape (docs/extensions.md): "To report a failure that still
carries data, return the result with `isError: true` instead of throwing: the model sees an
error, and scripts still receive structuredContent". Throwing would drop the details payload the
scripts and the journal read (`ok:false`, `reason`), so the three refusal returns of the tool
keep their words and details and gain the mark. Rejected: throwing - it loses the data half.

## 2. Every refusal of the tool carries the mark, not only the path refusal

The reader's ask names the missing file, and his confirmation was of refusals as a class ("Да,
отказ = ошибка"). The tool refuses in three shapes - path, session, write - and one shape of
answer for all three is the convention that survives the next tool added beside this one. The
success result stays unmarked: the mark says the call failed, and a written ask is not a failure.

## 3. The details and the words do not move

The refusal text and `details: { ok: false, reason }` stay as they stand: the journal line and
the scripts read them, and the mark is what the transcript, the chat's call block and the model
read. Adding the mark changes nothing any other reader consumes.

## 4. The delivery side is not part of this change

The bridge already re-stats the file at delivery and tells the chat when it went away
(internal/ui/telegram/file_delivery.go, FileAgentSendGone). This change is about what the tool
call answers in the session that made it; the chat-side refusal stands as it stands.
