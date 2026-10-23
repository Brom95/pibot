# Design

## Context

The bridge relays agent responses to a Telegram chat with Telegram MarkdownV2 formatting, and the implementation already handles inbound prompts from Telegram chats plus exposes Telegram bot commands for project and session management. The formalized requirements, however, captured only the outbound relay and formatting behaviors, leaving the inbound routing and the command surface implicit.

## Goals / Non-Goals

**Goals:**

- Codify inbound prompt relay as an explicit requirement.
- Codify the Telegram bot command surface as explicit requirements.

**Non-Goals:**

- Change the implemented behavior.
- Add new bot features beyond the discussed set.

## Decisions

### Decision: Codify inbound relay as a routing requirement

Telegram chat prompts are forwarded to the agent session that owns the chat context, preferring an attached session.

### Decision: Codify bot commands as requirements

The /start, /new, /stop, /status, /compact, /dir and /project commands are captured as requirements with scenarios.

## Risks / Trade-offs

- [Risk] Inbound relay overlaps with the existing session attach/detach requirements. -> Mitigation: keep the relay requirement focused on forwarding behavior.

## Migration Plan

- No migration required; spec-only change.
