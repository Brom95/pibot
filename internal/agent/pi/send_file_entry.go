package pi

import (
	"strings"

	"github.com/brom/pibot/internal/contract"
)

// SendFileEntryType is the customType of the entry the bridge unit of the agent's extension surface appends
// into the agent's own session record when the send_file tool asks for one file to be delivered to the
// reader's chat. It is spelled exactly as tools/agent-extensions/send-file-core.js spells it
// (SEND_FILE_ENTRY_TYPE), and the guard row of agent-sends-a-file-to-the-chat names both files so a drift
// between the two is caught where it happens: an entry the adapter cannot recognise is a file the agent
// asked to send and the reader never sees, answered as an ordinary entry.
const SendFileEntryType = "pibot:send-file"

// FileSendAskOf reads one event of the live stream as the file send ask the agent side wrote. It answers
// false rather than guessing for every event that is not that ask, the way RunEndingStatementOf and
// HandoffOrderOf do: reading a run-ending entry as an ask would send the reader a file nobody asked for.
func FileSendAskOf(ev map[string]any) (contract.FileSendAsk, bool) {
	var ask contract.FileSendAsk
	if ev == nil {
		return ask, false
	}
	if t, _ := ev["type"].(string); t != "entry_appended" {
		return ask, false
	}
	entry, _ := ev["entry"].(map[string]any)
	if entry == nil {
		return ask, false
	}
	if et, _ := entry["type"].(string); et != "custom" {
		return ask, false
	}
	if ct, _ := entry["customType"].(string); ct != SendFileEntryType {
		return ask, false
	}
	data, _ := entry["data"].(map[string]any)
	if data == nil {
		return ask, false
	}
	path, _ := data["path"].(string)
	if strings.TrimSpace(path) == "" {
		// An ask with no path names no file: the door that arms one refuses exactly this, and a reading
		// that filled the gap would send the reader whatever the delivery happened to stat.
		return ask, false
	}
	ask.Path = path
	if caption, ok := data["caption"].(string); ok {
		ask.Caption = caption
	}
	return ask, true
}
