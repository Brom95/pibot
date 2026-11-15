package manager

import (
	"context"
	"log"

	"github.com/brom/pibot/internal/contract"
)

// The delivery correlation id itself is contract.TraceID and travels through the
// context via contract.WithTraceID / contract.TraceIDFrom: it is shared plumbing, not
// the agent layer's to define. What stays here is the centre's own trace *logging*,
// which is a stage log of one chat's delivery chain.

// Trace emits one delivery-stage trace line for the prompt in flight, keyed by
// the correlation id carried in ctx (the Telegram update id of the prompt).
// Stages used along the delivery chain: dispatch, park, handoff, finalise,
// deliver. An absent correlation id falls back to a chat-keyed line so the
// stage is still observable.
func Trace(ctx context.Context, chatID int64, stage string, detail string) {
	id := contract.TraceIDFrom(ctx)
	if id == "" {
		log.Printf("pibot: trace chat=%d stage=%s detail=%q", chatID, stage, detail)
		return
	}
	log.Printf("pibot: trace update=%s chat=%d stage=%s detail=%q", id, chatID, stage, detail)
}
