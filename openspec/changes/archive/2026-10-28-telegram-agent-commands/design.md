# Design

## Context

The Telegram bridge relays prompts to a pi agent and renders answers back
through drafts. The agent itself can expose capabilities as commands: pi
extension commands, prompt templates and skills are aggregated by the agent
harness behind the `get_commands` RPC. The bridge currently presents only a fixed
command set (`homeCommands` / `sessionCommands`) and has no mechanism to learn
about, store or present the agent-provided commands, tools and skills.

The harness adapter boundary (`Harness`) already carries `Client.GetCommands`,
but the manager does not surface agent commands and the dependency direction
leaves the Telegram UI as the initiator of agent-knowledge queries.

## Goals / Non-Goals

**Goals:**

- Let the UI layer learn about the agent commands (tools and skills) and use
  them on its own layer.
- Present agent commands in the Telegram command menu and sessions screen with
  descriptions.
- Route agent command invocations to the selected agent.

**Non-Goals:**

- Changing the agent harness itself (the `get_commands` RPC surface is owned by
  the agent runtime).
- Adding new Telegram transport capabilities.

## Decisions

### D1: The manager owns agent command knowledge

The manager is the single owner of the agent-commands knowledge: it requests
the set from the agent harness and stores it. The UI no longer queries the
harness directly.

### D2: The manager fetches and stores the set per agent kind

The manager resolves the command set for an agent kind via the harness
(`get_commands`) and caches it per agent kind. Only one agent kind exists today;
the per-kind cache keeps the structure correct for future agent kinds.

### D3: The manager exposes a setter for the currently selected agent

The manager provides a method that lets the UI set / refresh the commands for
the currently selected agent, and it owns the resulting flow.

### D4: Dependency inversion — manager is the UI entry point

The UI (Telegram bot) is now initiated by the manager: agent-command flows go
through manager methods instead of the bot reaching into the harness. This
inverts the dependency and makes the manager the single entry point.

## Risks / Trade-offs

- [Risk] Cached agent command sets can go stale. → Mitigation: refresh on
  session/agent selection and expose a refresh path.
- [Risk] RPC failures when resolving commands. → Mitigation: degrade to the fixed
  command set on failure.

## Migration Plan

Additive manager surface plus UI consumption; no change to delivered behaviour
for existing commands.
