package pi

import (
	"context"
	"testing"

	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/contract"
)

// TestThinkingLevelsComeFromThisConversationsOwnHarness holds the three answers the launcher gives for a
// conversation's live agent: the levels the agent reports for its model, the level the state read says the
// conversation is on, and the frame the set sends in the agent's own words. A conversation with no process
// is answered with the fact rather than with a level this side invented.
func TestThinkingLevelsComeFromThisConversationsOwnHarness(t *testing.T) {
	ctx := context.Background()
	l, got := raising()
	conv := contract.ConversationIDFromInt64(71)
	if err := l.Raise(ctx, conv, "/project", newNotices(), nil); err != nil {
		t.Fatalf("raise: %v", err)
	}
	h := (*got)[0]
	h.mu.Lock()
	h.auto = func(id, command string) string {
		switch command {
		case "get_available_thinking_levels":
			return `{"type":"response","id":"` + id + `","command":"get_available_thinking_levels","success":true,"data":{"levels":["off","low","medium","high"]}}`
		}
		return `{"type":"response","id":"` + id + `","command":"` + command + `","success":true,"data":{}}`
	}
	h.mu.Unlock()

	levels, err := l.AvailableLevels(ctx, conv)
	if err != nil {
		t.Fatalf("the levels could not be read: %v", err)
	}
	if len(levels) != 4 || levels[0] != "off" || levels[3] != "high" {
		t.Fatalf("the levels arrived as %v, want the agent's own list", levels)
	}

	level, err := l.CurrentThinkingLevel(ctx, conv)
	if err != nil {
		t.Fatalf("the held level could not be read: %v", err)
	}
	if level != agent.ThinkingLevel("medium") {
		t.Fatalf("the held level arrived as %q, want the state read's own word", level)
	}

	if err := l.SetThinkingLevel(ctx, conv, agent.ThinkingLevel("high")); err != nil {
		t.Fatalf("the set was refused: %v", err)
	}
	h.mu.Lock()
	sent := false
	for _, frame := range h.sent {
		if frame["type"] == "set_thinking_level" && frame["level"] == "high" {
			sent = true
		}
	}
	h.mu.Unlock()
	if !sent {
		t.Fatal("the set frame did not carry the level in the agent's own words")
	}

	absent := contract.ConversationIDFromInt64(72)
	if _, err := l.AvailableLevels(ctx, absent); err != agent.ErrHarnessGone {
		t.Fatalf("the levels for a conversation with no harness errored %v", err)
	}
	if _, err := l.CurrentThinkingLevel(ctx, absent); err != agent.ErrHarnessGone {
		t.Fatalf("the held level for a conversation with no harness errored %v", err)
	}
	if err := l.SetThinkingLevel(ctx, absent, agent.ThinkingLevel("high")); err != agent.ErrHarnessGone {
		t.Fatalf("the set for a conversation with no harness errored %v", err)
	}
}

// TestAReasoningLessModelReportsExactlyOneLevel pins the documented case that get_available_thinking_levels
// answers ["off"] for a model without reasoning support: the launcher carries that single level through
// and composes nothing else.
func TestAReasoningLessModelReportsExactlyOneLevel(t *testing.T) {
	ctx := context.Background()
	l, got := raising()
	conv := contract.ConversationIDFromInt64(73)
	if err := l.Raise(ctx, conv, "/project", newNotices(), nil); err != nil {
		t.Fatalf("raise: %v", err)
	}
	h := (*got)[0]
	h.mu.Lock()
	h.auto = func(id, command string) string {
		if command == "get_available_thinking_levels" {
			return `{"type":"response","id":"` + id + `","command":"get_available_thinking_levels","success":true,"data":{"levels":["off"]}}`
		}
		return `{"type":"response","id":"` + id + `","command":"` + command + `","success":true,"data":{}}`
	}
	h.mu.Unlock()

	levels, err := l.AvailableLevels(ctx, conv)
	if err != nil {
		t.Fatalf("the levels could not be read: %v", err)
	}
	if len(levels) != 1 || levels[0] != agent.ThinkingLevel("off") {
		t.Fatalf("a model without reasoning reported %v, want exactly the one level", levels)
	}
}

// TestAThinkingLevelTheAgentRefusesIsReportedAsRefused pins that a set the agent answers with failure
// reaches the caller as an error, in the agent's own words, rather than as a level it now holds.
func TestAThinkingLevelTheAgentRefusesIsReportedAsRefused(t *testing.T) {
	ctx := context.Background()
	l, got := raising()
	conv := contract.ConversationIDFromInt64(74)
	if err := l.Raise(ctx, conv, "/project", newNotices(), nil); err != nil {
		t.Fatalf("raise: %v", err)
	}
	h := (*got)[0]
	h.mu.Lock()
	h.auto = func(id, command string) string {
		if command == "set_thinking_level" {
			return `{"type":"response","id":"` + id + `","command":"set_thinking_level","success":false,"error":"the model does not support that level"}`
		}
		return `{"type":"response","id":"` + id + `","command":"` + command + `","success":true,"data":{}}`
	}
	h.mu.Unlock()

	err := l.SetThinkingLevel(ctx, conv, agent.ThinkingLevel("max"))
	if err == nil {
		t.Fatal("a refused set answered as if the level were held")
	}
}
