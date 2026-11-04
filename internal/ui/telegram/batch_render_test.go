package telegram

// The batch cadence and its rendering, tested in the package that owns them: what a batch is
// made of, which of its blocks this interface shows and which it declines, and when a live
// stream still delivers so that a batch message would only duplicate it.

import (
	"testing"
	"time"

	"github.com/brom/pibot/internal/contract"
)

func TestBatchStartsAtItsFirstBlockAndKeepsArrivalOrder(t *testing.T) {
	now := time.Date(2026, 11, 4, 12, 0, 0, 0, time.UTC)
	batch := &BatchRun{}
	batch.Add(&contract.Block{Kind: contract.BlockAnswer, Text: "the answer"}, now)
	batch.Add(&contract.Block{Kind: contract.BlockThinking, Text: "first thought"}, now.Add(3*time.Second))
	if !batch.Start.Equal(now) {
		t.Fatalf("the batch started at %v, want the moment its first block arrived (%v)", batch.Start, now)
	}
	if len(batch.Blocks) != 2 {
		t.Fatalf("the batch holds %d blocks, want two: %v", len(batch.Blocks), batch.Blocks)
	}
	if batch.ExpiredBatch(now.Add(29*time.Second), 30*time.Second) {
		t.Fatalf("a batch 29 seconds old is not due")
	}
	if !batch.ExpiredBatch(now.Add(30*time.Second), 30*time.Second) {
		t.Fatalf("a batch 30 seconds old is due")
	}
}

func TestBatchRenderingShowsRunContentAndDeclinesWhatTheInterfaceDoesNotRender(t *testing.T) {
	declined := &contract.Block{Kind: contract.BlockReport, Report: contract.ReportInfo{Kind: contract.ReportKind("pibot.test.declined-concept")}}
	batch := &BatchRun{}
	batch.Add(&contract.Block{Kind: contract.BlockAnswer, Text: "the answer"}, time.Unix(0, 0))
	batch.Add(declined, time.Unix(1, 0))
	batch.Add(&contract.Block{Kind: contract.BlockThinking, Text: "first thought"}, time.Unix(2, 0))
	blocks := batch.Render(60)
	if len(blocks) != 2 {
		t.Fatalf("the batch rendered %d blocks, want two (the declined report is dropped): %v", len(blocks), blocks)
	}
	if blocks[0]["type"] != "paragraph" {
		t.Fatalf("the answer rendered as %v, want a paragraph", blocks[0]["type"])
	}
	if blocks[1]["type"] != "details" {
		t.Fatalf("the thinking rendered as %v, want a collapsible details block", blocks[1]["type"])
	}
	if _, shown := RenderBatchBlock(declined, 60); shown {
		t.Fatalf("a report whose concept this interface declines must not render")
	}
}

func TestBatchDeliveryDefersToTheStreamThatStillDelivers(t *testing.T) {
	now := time.Date(2026, 11, 4, 12, 0, 0, 0, time.UTC)
	window := 30 * time.Second
	streamed := &Draft{LastUpdated: now.Add(-5 * time.Second)}
	if !streamed.StreamedRecently(now, window) {
		t.Fatalf("a draft pushed 5 seconds ago is still delivering")
	}
	quiet := &Draft{LastUpdated: now.Add(-31 * time.Second)}
	if quiet.StreamedRecently(now, window) {
		t.Fatalf("a draft last pushed 31 seconds ago is not delivering")
	}
	var none *Draft
	if none.StreamedRecently(now, window) {
		t.Fatalf("a chat with no draft is not delivering")
	}
	fresh := &Draft{}
	if fresh.StreamedRecently(now, window) {
		t.Fatalf("a draft with no push yet is not delivering")
	}
}
