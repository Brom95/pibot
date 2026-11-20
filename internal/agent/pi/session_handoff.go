package pi

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/brom/pibot/internal/agent"
)

// SessionHandoffEntryType is the customType of the entry the bridge unit of the agent's extension surface
// appends into the agent's own session record when a run orders its next session. It is spelled exactly as
// tools/agent-extensions/pibot-integration.ts spells it (HANDOFF_ENTRY_TYPE), and the case row 3.3 of
// bridge-doors-and-session-handoff names is what notices when the two have parted: that case opens this file
// as text and compares the bytes, because an entry the adapter cannot recognise is a run that ordered a
// session and got none, answered as an ordinary finish.
//
// Reading an order out of the record - the tail of a session, its command and its moment - is the next row of
// the same change (4.1), which is where this constant starts being used rather than only pinned.
const SessionHandoffEntryType = "pibot:session-handoff"

// HandoffOrder reads the order one record's run placed for its own next session, out of the record the agent
// keeps (row 4.1 of bridge-doors-and-session-handoff). It joins the two reads that already answer what a
// process cannot say about a run once that process is gone - TurnEnding and EndingStatement - because it asks
// the same kind of question of the same bounded tail, and it is answered from the record rather than from any
// memory of the process now asking.
//
// The walk starts at the end of the record for the reason the other two walks do: the entries a run leaves
// behind it say nothing about the order being asked for, and where more than one order is held, the newer one
// is the answer. Position decides whose order it is - the same rule the stated ending follows, and the reason
// the extension writes at agent_end rather than from the tool call.
func (s SessionStore) HandoffOrder(ctx context.Context, ref agent.SessionRef) (agent.SessionHandoffOrder, bool, error) {
	if err := ctx.Err(); err != nil {
		return agent.SessionHandoffOrder{}, false, err
	}
	lines, held, err := recordTailLines(string(ref))
	if err != nil || !held {
		return agent.SessionHandoffOrder{}, held, err
	}
	messageNewer := false
	for i := len(lines) - 1; i >= 0; i-- {
		line := strings.TrimSpace(lines[i])
		if line == "" {
			continue
		}
		var entry map[string]any
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			continue
		}
		if kind, _ := entry["type"].(string); kind == "message" {
			messageNewer = true
			continue
		}
		order, placed := recordHandoffOrder(entry)
		if !placed {
			continue
		}
		if messageNewer {
			// Every older order stands behind this turn's messages as well, so this turn placed none.
			return agent.SessionHandoffOrder{}, true, nil
		}
		return order, true, nil
	}
	return agent.SessionHandoffOrder{}, true, nil
}

// recordHandoffOrder reads one line of the record as an order. The live pipe hands the same entry inside an
// entry_appended event, so the wrapping is shared with the ending statement's reading: one parser for both
// shapes, rather than a second one that drifts the first time either side changes a slot.
func recordHandoffOrder(entry map[string]any) (agent.SessionHandoffOrder, bool) {
	return HandoffOrderOf(map[string]any{"type": "entry_appended", "entry": entry})
}

// HandoffOrderOf reads an event of the live stream as the order the agent side wrote. It answers false rather
// than guessing for every event that is not that order, the way RunEndingStatementOf does: reading a
// run-ending entry as an order would tell the bridge to open a session nobody asked for.
func HandoffOrderOf(ev map[string]any) (agent.SessionHandoffOrder, bool) {
	var order agent.SessionHandoffOrder
	if ev == nil {
		return order, false
	}
	if t, _ := ev["type"].(string); t != "entry_appended" {
		return order, false
	}
	entry, _ := ev["entry"].(map[string]any)
	if entry == nil {
		return order, false
	}
	if et, _ := entry["type"].(string); et != "custom" {
		return order, false
	}
	if ct, _ := entry["customType"].(string); ct != SessionHandoffEntryType {
		return order, false
	}
	data, _ := entry["data"].(map[string]any)
	if data == nil {
		return order, false
	}
	command, _ := data["command"].(string)
	if strings.TrimSpace(command) == "" {
		// An order with no command is not an order: the door that arms one refuses it for exactly this reason.
		return order, false
	}
	order.Ordered = true
	order.Command = command
	if id, ok := entry["id"].(string); ok {
		order.EntryID = id
	}
	if reason, ok := data["reason"].(string); ok {
		order.Reason = reason
	}
	order.AtMs = statementStamp(data["at"])
	return order, true
}

