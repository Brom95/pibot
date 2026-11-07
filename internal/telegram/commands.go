package telegram

import (
	"fmt"
	"regexp"
	"strings"
)

// This file is the interface's own advertised vocabulary: the command names a Telegram reader
// is offered, declared where the Telegram shape of a command is owned. The bridge that calls
// setMyCommands asks for these sets; it does not carry them, because a name the bridge wrote
// down by hand is a name it invented - either one no loaded extension ever registered, which
// the reader can tap and the agent cannot serve, or one an extension did register and the
// bridge hardcoded instead of asking the agent about. The agent's own commands, which only
// the live agent can name, reach the menu through the agent adapter and are not declared here.
//
// Telegram's own rules for what such an entry may look like are declared in limits.go and
// enforced by AdvertRefusal, so a declaration the transport cannot carry is named at the
// declaration rather than at the send.

// declaredHomeCommands is the contextual set offered to a chat with no bound session.
var declaredHomeCommands = []Command{
	{Command: "start", Description: "Start the bot"},
	{Command: "help", Description: "Show help"},
	{Command: "new", Description: "Start a new session"},
	{Command: "project", Description: "Manage projects"},
	{Command: "info", Description: "Show working directory info"},
	{Command: "logs", Description: "Show logs tail"},
	// The two restart doors are described by what each one does with a run in flight, because that is the
	// only thing a reader can still get wrong from a menu: `/restart` waits for the answer, `/reboot` cuts
	// it. Two entries with the same words would be one door the reader has to guess at.
	{Command: "restart", Description: "Restart the service once the answer in flight is delivered"},
	{Command: "reboot", Description: "Stop the run and restart the service now"},
}

// declaredSessionCommands is the contextual set offered while a session is bound. The two
// sets overlap on purpose: the menu the daemon registers while a session is bound is the home
// set with these commands added, and the names they share carry the same description.
var declaredSessionCommands = []Command{
	{Command: "new", Description: "Start a new session"},
	{Command: "status", Description: "Show agent status"},
	{Command: "compact", Description: "Compact context"},
	{Command: "stop", Description: "Stop the agent"},
	{Command: "detach", Description: "Detach session"},
	{Command: "name", Description: "Name this session so its button reads as a session"},
	{Command: "logs", Description: "Show logs tail"},
	// Described by what each door does with a run in flight, because that is the one thing a reader can
	// still get wrong from a menu: /restart waits for the answer, /reboot cuts it.
	{Command: "restart", Description: "Restart the service once the answer in flight is delivered"},
	{Command: "reboot", Description: "Stop the run and restart the service now"},
}

// HomeCommands returns the declared home set. The copy is the point: a caller that appends to
// what it gets - which is exactly how a contextual menu is assembled - must not be able to
// write into the declaration and leave a later reader of this package holding the damage.
func HomeCommands() []Command { return copyCommands(declaredHomeCommands) }

// SessionCommands returns the declared session set, likewise a copy.
func SessionCommands() []Command { return copyCommands(declaredSessionCommands) }

func copyCommands(in []Command) []Command {
	out := make([]Command, len(in))
	copy(out, in)
	return out
}

// DedupeCommands keeps the first entry for each command name and drops the later ones, in the
// order they were given. Two contextual sets share names by design, and Telegram is asked about
// a name once - a repeated name is a wasted slot and, past the limit, it can cost the menu.
func DedupeCommands(in []Command) []Command {
	seen := map[string]bool{}
	out := make([]Command, 0, len(in))
	for _, c := range in {
		if seen[c.Command] {
			continue
		}
		seen[c.Command] = true
		out = append(out, c)
	}
	return out
}

// commandNamePattern is Telegram's rule for a BotCommand name: lowercase English letters,
// digits and underscores. The length bounds are declared in limits.go.
var commandNamePattern = regexp.MustCompile(`^[a-z0-9_]+$`)

// AdvertRefusal says whether Telegram could carry this command entry at all, naming the entry
// it refused. An empty answer means the entry is advertisable. This is asked before a menu is
// sent, because a list Telegram rejects outright is not a partial menu - it is no menu, and a
// refusal at the send leaves the reader with a menu that silently stayed the old one.
func AdvertRefusal(c Command) string {
	if c.Command == "" {
		return "a declared command entry names nothing"
	}
	if !commandNamePattern.MatchString(c.Command) {
		return fmt.Sprintf("command %q is not made only of lowercase letters, digits and underscores", c.Command)
	}
	if Characters(c.Command) > CommandNameMaxLen {
		return fmt.Sprintf("command %q runs past Telegram's %d-character name", c.Command, CommandNameMaxLen)
	}
	if strings.TrimSpace(c.Description) == "" {
		return fmt.Sprintf("command %q is declared with no description to advertise", c.Command)
	}
	if n := Characters(c.Description); n > CommandDescriptionMaxLen {
		return fmt.Sprintf("command %q carries a %d-character description, past Telegram's %d-character one", c.Command, n, CommandDescriptionMaxLen)
	}
	return ""
}
