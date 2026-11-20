package pi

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
