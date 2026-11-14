package telegram

import (
	"strconv"
	"strings"
)

// This file holds what the Telegram interface decides about a command menu: which agent
// commands it is willing to advertise, what a command is called in the reader's menu and
// what its description may say, how the interface's own commands and the agent's are put
// together without shadowing each other, how an offer is fitted into a description budget,
// and what counts as the same menu twice. None of it is the bridge's business beyond asking
// for it, and none of it names a command of its own: the interface's own commands are
// declared by the caller and the agent's arrive as answers from the agent side.
//
// The numbers this layer works against - how long a command name may be, how long a
// description may be, how many descriptions one registration may carry in total, how many
// entries one registration accepts, and how Telegram counts a character - are not repeated
// here: they are what the transport measured, and they arrive as a Rules value. That is the
// same shape this package already uses for a callback key, where the transport's check is
// handed in rather than imported.
//
// The decision bodies here are the ones internal/bot had, moved unchanged: a move of this
// row is a relocation, not a rewrite, and the tests that pinned them stay green on the same
// rules.

// Rules are the bounds this layer composes a menu within, carried in by whoever knows them.
type Rules struct {
	// MaxCommandNameLen is the longest command name the transport will register.
	MaxCommandNameLen int
	// MaxDescriptionLen is the longest description the transport will register for one
	// command.
	MaxDescriptionLen int
	// MaxTotalDescription is the largest sum of descriptions one registration may carry.
	MaxTotalDescription int
	// MaxEntries is the largest number of entries one registration accepts.
	MaxEntries int
	// DescriptionFloor is the shortest description this layer cuts to while fitting an
	// offer. The transport itself would accept less; this is a choice made here so a
	// command that stays in the menu still says something to the reader.
	DescriptionFloor int
	// CountCharacters is how the transport counts the characters of a string, measured
	// against the Bot API rather than assumed.
	CountCharacters func(text string) int
}

// Entry is one menu entry this layer composed: the name the reader sees and the description
// shown beside it. It is this layer's own shape on purpose - the caller turns it into
// whatever the transport registers.
type Entry struct {
	Command     string
	Description string
}

// AgentCommandInput is one command the agent side answered, in the shape this interface
// reads it. It is deliberately not the centre's type: what the reader is offered is a name,
// a description, and where the command came from.
type AgentCommandInput struct {
	Name        string
	Description string
	Source      string
}

// Presentation is one agent command as this interface will show it: the name the menu and the
// sessions screen present, the description the transport accepts, and the agent's own command
// name that an invocation resolves back to.
type Presentation struct {
	Name        string
	Description string
	AgentName   string
}

// CommandName normalizes an agent command name into a Telegram bot command name: lowercase
// a-z0-9_, at most the length the transport states, and never beginning or ending with a
// separator. It returns an empty string when no safe name can be derived - a name without a
// letter or digit is not a command the transport would accept.
func CommandName(name string, rules Rules) string {
	var sb strings.Builder
	lastUnderscore := false
	for _, r := range strings.ToLower(name) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '_' {
			sb.WriteRune(r)
			lastUnderscore = r == '_'
			continue
		}
		// A separator only joins usable characters: it is never written first,
		// so "/deploy" is "deploy" rather than "_deploy".
		if !lastUnderscore && sb.Len() > 0 {
			sb.WriteByte('_')
			lastUnderscore = true
		}
	}
	out := strings.Trim(sb.String(), "_")
	if len(out) > rules.MaxCommandNameLen {
		out = strings.Trim(out[:rules.MaxCommandNameLen], "_")
	}
	return out
}

// UniqueCommandName returns a name not already in used, shortening the stem so the suffix
// still fits the length the transport states for a command name. An empty result means no
// distinct name could be derived.
func UniqueCommandName(name string, used map[string]bool, rules Rules) string {
	if !used[name] {
		return name
	}
	for n := 2; n <= 999; n++ {
		suffix := "_" + strconv.Itoa(n)
		room := rules.MaxCommandNameLen - len(suffix)
		if room < 2 {
			break
		}
		stem := name
		if len(stem) > room {
			stem = strings.Trim(stem[:room], "_")
		}
		if stem == "" {
			continue
		}
		candidate := stem + suffix
		if !used[candidate] {
			return candidate
		}
	}
	return ""
}

// PresentAgentCommands maps the commands the selected agent exposes onto command names in one
// place, so the command menu, the sessions screen and the routing lookup can never disagree
// about what a command is called. Two agent commands that normalize to the same name are both
// kept: the later one gets a numbered suffix instead of disappearing from the menu.
func PresentAgentCommands(commands []AgentCommandInput, rules Rules) []Presentation {
	presented := make([]Presentation, 0, len(commands))
	used := map[string]bool{}
	for _, c := range commands {
		name := CommandName(c.Name, rules)
		if name == "" {
			continue
		}
		name = UniqueCommandName(name, used, rules)
		if name == "" {
			// No distinct name left within the length limit; registering a
			// duplicate would cost the whole menu.
			continue
		}
		used[name] = true
		description := c.Description
		if description == "" {
			description = c.Source + " command"
		}
		presented = append(presented, Presentation{
			Name:        name,
			Description: CommandDescription(description, rules),
			AgentName:   c.Name,
		})
	}
	return presented
}

// CommandDescription shortens a description to the length the transport states for a command
// description, counted the way the transport counts.
func CommandDescription(description string, rules Rules) string {
	return ShortenDescriptionTo(description, rules.MaxDescriptionLen, rules)
}

// ShortenDescriptionTo cuts a description to limit characters and marks the cut with an
// ellipsis, counting the way the transport counts - by the characters the reader sees rather
// than by bytes, so a Cyrillic or emoji description is cut where the reader actually runs out
// of room.
func ShortenDescriptionTo(description string, limit int, rules Rules) string {
	if rules.CountCharacters(description) <= limit {
		return description
	}
	keep := limit - 1 // room for the ellipsis
	var sb strings.Builder
	counted := 0
	for _, r := range description {
		if counted+1 > keep {
			break
		}
		sb.WriteRune(r)
		counted++
	}
	return strings.TrimRight(sb.String(), " \t\n") + "…"
}

// FitDescriptions shortens the longest descriptions of an offer until its descriptions
// together fit Rules.MaxTotalDescription, the budget measured against the Bot API. It returns
// the fitted offer, how many descriptions were cut, the per-command ceiling it settled on
// (zero when nothing had to be cut) and whether the offer fits at all - false means even every
// description at the floor is still too much text for one registration, which is where the
// agent half of a menu has to be dropped instead.
func FitDescriptions(commands []Entry, rules Rules) ([]Entry, int, int, bool) {
	if DescriptionTotal(commands, rules) > rules.MaxTotalDescription {
		for ceiling := rules.MaxDescriptionLen; ceiling >= rules.DescriptionFloor; ceiling-- {
			fitted := make([]Entry, 0, len(commands))
			shortened := 0
			for _, c := range commands {
				description := c.Description
				if rules.CountCharacters(description) > ceiling {
					description = ShortenDescriptionTo(description, ceiling, rules)
					shortened++
				}
				fitted = append(fitted, Entry{Command: c.Command, Description: description})
			}
			if DescriptionTotal(fitted, rules) <= rules.MaxTotalDescription {
				return fitted, shortened, ceiling, true
			}
		}
		return commands, 0, 0, false
	}
	return commands, 0, 0, true
}

// DescriptionTotal adds up the descriptions of an offer the way the transport counts them.
func DescriptionTotal(commands []Entry, rules Rules) int {
	total := 0
	for _, c := range commands {
		total += rules.CountCharacters(c.Description)
	}
	return total
}

// ComposeMenuReport composes the offer and names what it kept out: the interface's own commands sit above the
// agent's presented ones, an agent command that would shadow one of them is kept out, and the agent name each
// entry stands for is recorded in lookup so a press on that entry turns back into the agent's own name. The
// transport refuses an offer longer than Rules.MaxEntries outright, which would leave the reader with no menu
// at all, so the cut happens here, where the order is known, and it cuts agent commands only.
//
// What it cuts is reported, because since the Master's ruling of 2026-11-14 (change
// every-menu-redrawn-in-its-message) an agent command is kept out of the offer for a name or for the size of
// the offer, never for who ships it. The reason is therefore a fact the bridge writes into the journal rather
// than a curation the reader has to trust.
func ComposeMenuReport(base []Entry, presented []Presentation, lookup map[string]string, rules Rules) ([]Entry, []HeldBack) {
	commands := make([]Entry, 0, len(base)+len(presented))
	held := []HeldBack{}
	seen := map[string]bool{}
	interfaceName := map[string]bool{}
	add := func(c Entry) {
		if seen[c.Command] || len(commands) >= rules.MaxEntries {
			return
		}
		seen[c.Command] = true
		commands = append(commands, c)
	}
	for _, c := range base {
		add(c)
		interfaceName[c.Command] = true
	}
	for _, p := range presented {
		// The interface's own contextual commands keep their names: an agent command
		// that would collide with /logs or /status must not shadow it. Two of the agent's
		// own commands normalizing to one name is a different collision - both belong to
		// the reader, so both reach the menu, each resolving to its own command.
		name := p.Name
		if seen[name] {
			if interfaceName[name] {
				held = append(held, HeldBack{Command: p.AgentName, Reason: HeldForBridgeName})
				continue
			}
			name = UniqueCommandName(name, seen, rules)
			if name == "" {
				held = append(held, HeldBack{Command: p.AgentName, Reason: HeldForNoDistinctName})
				continue
			}
		}
		if len(commands) >= rules.MaxEntries {
			// The entry is not advertised, so it must not be recorded as one the reader
			// can press: a mapping for a command that never reached the menu is a routing
			// entry for something the reader was never shown.
			held = append(held, HeldBack{Command: p.AgentName, Reason: HeldForEntryLimit})
			continue
		}
		seen[name] = true
		if lookup != nil {
			lookup[name] = p.AgentName
		}
		commands = append(commands, Entry{Command: name, Description: p.Description})
	}
	return commands, held
}

// ComposeMenu is that same composition, for a caller that has no use for what was kept out.
func ComposeMenu(base []Entry, presented []Presentation, lookup map[string]string, rules Rules) []Entry {
	entries, _ := ComposeMenuReport(base, presented, lookup, rules)
	return entries
}

// HeldBack is one agent command this layer kept out of the offer, named as the agent named it.
type HeldBack struct {
	// Command is the agent's own name for the command the reader will not find in the menu list.
	Command string
	// Reason is one of the three below: a name, a name that could not be made distinct, or the size of the
	// offer. None of them asks who ships the command.
	Reason string
}

// The reasons an agent command is kept out of the offer.
const (
	HeldForBridgeName     = "the bridge answers to that name itself"
	HeldForNoDistinctName = "no distinct name fits the length the transport states for a command name"
	HeldForEntryLimit     = "the offer is longer than the entries one registration accepts"
)

// Signature is the identity of a resolved menu: each command name and each description with
// its own length, in registration order, so no command text can forge another command's
// boundary. Two resolutions with the same signature say the same thing to the transport and
// need no new registration.
func Signature(commands []Entry) string {
	var sb strings.Builder
	for _, c := range commands {
		sb.WriteString(strconv.Itoa(len(c.Command)))
		sb.WriteString(c.Command)
		sb.WriteString(strconv.Itoa(len(c.Description)))
		sb.WriteString(c.Description)
	}
	return sb.String()
}
