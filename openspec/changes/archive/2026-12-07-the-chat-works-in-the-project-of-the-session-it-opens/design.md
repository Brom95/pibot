# Design

## 1. The chat's project follows the session it opens

Opening a session rebinds the chat's project directory to the directory that session belongs to. The rejected alternative was the narrow fix: teaching the file command to read the directory of the live session instead of the chat's record. It was rejected because the record is read by more than that command - `/status`, the status line, the warmed command offer, the resume and the hand-off paths all read it - and a command that answered for the project it works in while the record named another would leave every other answer wrong in the same way.

## 2. The write stands in the reattach path of the orchestration

`Manager.Reattach` is the door every path that puts a chat on a session of a directory goes through, and the bridge's screen for opening a session already calls it with the directory the session carries. The write therefore belongs there, beside the writes the create path, the detached-resume path and the explicit directory move already make. Writing it in the bridge screen instead was rejected: every other caller of the same door would stay stale, and the bridge holds no record of its own to write.
