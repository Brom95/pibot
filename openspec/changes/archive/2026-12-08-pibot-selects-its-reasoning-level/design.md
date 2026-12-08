# Design

## Constraints this design works under

- The reader scoped the work: «Только уровень размышлений (рекомендую)» - model selection stays out (tap, 2026-12-08). The command is `/thinking`, «как в оригинальном pi» (his words).
- Layering the repository already holds: `internal/agent` carries ports and value shapes and no machinery (`TestAbstractionModuleCarriesNoMachinery`), the pi adapter answers them, the centre carries the asks and refuses what it cannot answer, the bridge renders.
- The bridge holds the capabilities it asks through, not one god-seam (row 3.5 of the-bridge-asks-the-centre-where-it-asks-the-orchestration): a new ask gets its own narrow door.
- The levels and their names are the agent's own: `agent.ThinkingLevel` is a name in the agent's words, and no layer orders or compares levels (`internal/agent/model.go`).

## D1. A narrow port beside ModelCatalog

`internal/agent/ports.go` declares a new capability next to `AnsweringModel`:

```go
type ThinkingLevels interface {
    // AvailableLevels reports the reasoning levels the conversation's model accepts.
    // A model that cannot reason reports exactly one level.
    AvailableLevels(ctx context.Context, conv contract.ConversationID) ([]ThinkingLevel, error)
    // CurrentThinkingLevel reports the level this conversation's model is on.
    CurrentThinkingLevel(ctx context.Context, conv contract.ConversationID) (ThinkingLevel, error)
    // SetThinkingLevel puts this conversation on the named level.
    SetThinkingLevel(ctx context.Context, conv contract.ConversationID, level ThinkingLevel) error
}
```

Why not `ModelCatalog`: it bundles the model question too (`AvailableModels`, `SetModel`), and the reader scoped the work to the level. An adapter implementing methods nobody asks is the dead-code shape row 5.5 refused; `AnsweringModel` set the precedent of a narrow capability for the one question a reader is answered. `ModelCatalog` stays declared as it is, for a later model-selection feature; a launcher holding both ports satisfies both.

## D2. The pi adapter answers it over the RPCs it already sends

`internal/agent/pi`: the `Launcher` implements `ThinkingLevels`, and its compile-time assertion joins the port table in `live.go`:

- `AvailableLevels` sends `get_available_thinking_levels`; the agent answers the list, `["off"]` for a model without reasoning support (docs/rpc-commands.md of the installed release, read 2026-12-08).
- `SetThinkingLevel` sends `set_thinking_level` with the level in the agent's own words.
- `CurrentThinkingLevel` reads the same state the `AnsweringModel` answer already reads: its response carries `thinkingLevel` (the measured shape `stats_test.go` feeds the suite).

The `cycle_thinking_level` RPC is not used: the screen lists the levels explicitly, and cycling is the terminal's Shift+Tab, not a chat control.

## D3. The centre carries the choice and refuses what it cannot answer

The centre's live-agent seam (`SetLiveAgent`, where `answering` is bound today) binds `ThinkingLevels` by type assertion when the raised launcher holds it, and leaves it unbound when it does not - omp's launcher holds no such capability. The two asks the bridge needs (the level list with the held level; the set) are centre methods that refuse with their reason when the port is unbound, through the refusal shape the centre already gives its other asks (`centre.refuse` names what stands in the way). `centreHoldsNoAgent` answers the port's refusal name (`ErrHarnessGone`), the way it answers every live-agent ask today.

## D4. The bridge answers /thinking

`internal/ui/telegram`:

- A new narrow door the bridge holds for this ask, declared beside the other doors (`promptDoor`, `detailDoor` and their kind) - the bridge asks the capability, not a god-seam.
- `/thinking` joins `bridgeCommands` (the bridge answers it on the controls side) and `declaredSessionCommands` (it is a session command: the ask goes to the conversation's live agent), and the help text (`startMenuText`) names it.
- The screen: a typed command draws its own message (`telegram-ui-menu`: a screen asked for by a typed command has no message to rewrite); one control per level, the held one marked `☑` (the state-mark rule); a tap carries `thinking:<level>`, applies the level and redraws the pressed message with the mark moved (`EditMessageTextWithMarkup`, the detail menu's shape).
- `/thinking <level>` sets the named level directly and confirms in words; a level the agent does not report is refused with the accepted levels named.
- Refusals reach the chat once, naming what stands in the way: no live agent (`sessionCapabilityAbsent`'s rule on a reader's ask), or a harness holding no thinking-level capability.

## D5. No record of the level in the bridge

pi records model and thinking-level changes in the session itself and restores them when the session is resumed (docs/models.md of the installed release, read 2026-12-08), so pibot writes the level into no settings or state file. The `thinking_level_changed` event is not consumed by this change: the level is read on demand when the reader asks. A statusline element showing the level is a later feature, not this change's.

## Alternatives considered

- **Implement the full `ModelCatalog` on the launcher now.** Rejected: the reader scoped the work to the level; the model methods would be an adapter answering questions nobody asks.
- **Persist the chosen level bridge-side and re-send it on raise.** Rejected: the agent already restores it from the session record; a second record is a second truth.
- **A settings-menu row instead of a command.** Rejected by the reader's word: «пусть как в оригинальном pi это будет /thinking». The settings menu stays about what the bridge itself keeps.
