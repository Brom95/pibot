# Proposal

## Why

The reader cannot tell the agent how much to reason. The agent itself carries the choice - pi's `/thinking` selects a thinking level, limited to the levels the current model supports (docs/models.md of the installed release, read 2026-12-08) - but the bridge has never offered it: `agent.ModelCatalog` stands declared with zero callers (row 14.7 of the layered-module-architecture record), and no chat door asks the model question. The reader asked for exactly this door: «Добавь в pibot поддержку выбора уровня размышлений», «пусть как в оригинальном pi это будет /thinking», and scoped it to the level only - model selection stays out.

## What Changes

- A new chat command `/thinking`: with no argument it shows the reasoning levels the current model accepts as buttons, the held one marked; `/thinking <level>` sets the level directly and confirms in words.
- A new narrow agent capability for thinking levels (list the levels the conversation's model accepts, report the level it is on, set it), answered by the pi adapter over the RPC commands it already sends (`get_available_thinking_levels`, `set_thinking_level`). `ModelCatalog` stays as it is for a later model-selection feature.
- The centre carries the capability and answers the two asks; a conversation with no live agent, or a harness that holds no such capability, is refused with its reason named - the same refusal shape the centre already gives its other asks.
- The bridge answers `/thinking` on the controls side: the command joins the session command set and the bridge command list, and the help text names it.
- No level record in the bridge: the agent records the level in the session itself and restores it on resume (docs/models.md of the installed release), so pibot persists nothing new.

## Capabilities

### New Capabilities
- `thinking-level-selection`: the reader chooses how much the current model reasons, through the chat; the levels and their names are the agent's own, and every refusal names its reason.

### Modified Capabilities
- `telegram-bridge`: the session command set gains `/thinking` - the requirement "Present a contextual command set" changes to name it.

## Impact

- `internal/agent`: one new narrow port beside `ModelCatalog`, in the shape `AnsweringModel` set.
- `internal/agent/pi`: the launcher answers the new port over its existing RPC client methods; a compile-time assertion joins the port table.
- `internal/manager`: the centre holds the port, answers the level list and the set, refuses with its reason when no agent stands behind the conversation; `centreHoldsNoAgent` gains the refusal.
- `internal/ui/telegram`: the `/thinking` command, its level screen and its tap handling; `internal/telegram/commands.go`: the session set and the bridge command list.
- `internal/app`: the wiring names the new port where it names the other agent ports.
