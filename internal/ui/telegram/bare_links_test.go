package telegram

// Row 2.3 of openspec/changes/telegram-rich-surfaces: an answer whose text is dominated by bare
// addresses, mentions or hashtags travels with automatic entity detection skipped, so the addresses
// reach the reader unaltered; an ordinary answer beside its links keeps detection.

import (
	"context"
	"testing"
)

func TestAWallOfBareLinksSkipsEntityDetection(t *testing.T) {
	blocks := RichBlocksFromMarkdown("https://one.example\nhttps://two.example\nhttps://three.example", true, 4096)
	if !dominatedByBareLinks(blocks) {
		t.Fatalf("a wall of bare links was not recognised: %#v", blocks)
	}
	ft := &fakeTransport{}
	b := &Bot{tg: ft}
	if err := b.sendRichOnce(context.Background(), 42, blocks, true, false, 0); err != nil {
		t.Fatalf("sendRichOnce: %v", err)
	}
	last := ft.finalizes[len(ft.finalizes)-1]
	if skip, _ := last.rm["skip_entity_detection"].(bool); !skip {
		t.Errorf("the send did not skip entity detection: %#v", last.rm)
	}
}

func TestAnOrdinaryAnswerKeepsEntityDetection(t *testing.T) {
	blocks := RichBlocksFromMarkdown("Here is the report:\n\nhttps://one.example\n\nand some closing words.", true, 4096)
	if dominatedByBareLinks(blocks) {
		t.Fatalf("an ordinary answer with one link was read as a wall of bare links")
	}
	ft := &fakeTransport{}
	b := &Bot{tg: ft}
	if err := b.sendRichOnce(context.Background(), 42, blocks, true, false, 0); err != nil {
		t.Fatalf("sendRichOnce: %v", err)
	}
	last := ft.finalizes[len(ft.finalizes)-1]
	if _, held := last.rm["skip_entity_detection"]; held {
		t.Errorf("an ordinary answer carried skip_entity_detection: %#v", last.rm)
	}
}
