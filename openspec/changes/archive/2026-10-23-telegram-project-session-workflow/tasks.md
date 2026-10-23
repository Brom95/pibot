# Tasks

## 1. Session lifecycle management

- [x] 1.1 Add managed session lifecycle handling to the Telegram bridge (attach/detach/create).
- [x] 1.2 Implement detach semantics: keep manager alive, wait for agent_settled, routing → null.
- [x] 1.3 Implement busy handling: let run, wait for agent_settled, cleanup after completion.
- [x] 1.4 Add configurable idle timeout (default 10 min) for cleanup.

## 2. Bot-side marking and re-attach

- [x] 2.1 Add bot-side busy marking via emoji without touching real session names.
- [x] 2.2 Implement re-attach via routing change within idle TTL.
