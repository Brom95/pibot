package pi

import (
	"context"
	"log"
)

// traceContextKey is the context key type used to carry the delivery
// correlation id of a Telegram-delivered prompt through the run.
type traceContextKey struct{}

// WithTraceID returns ctx carrying the correlation id of the Telegram
// update that delivered the prompt currently in flight. The id is the
// Telegram update id, so a prompt is traceable from the update receipt all the
// way to its final answer delivery.
func WithTraceID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, traceContextKey{}, id)
}

// TraceID returns the correlation id carried by ctx, or "" when absent.
func TraceID(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	v, ok := ctx.Value(traceContextKey{}).(string)
	if !ok {
		return ""
	}
	return v
}

// Trace emits one delivery-stage trace line for the prompt in flight, keyed by
// the correlation id carried in ctx (the Telegram update id of the prompt).
// Stages used along the delivery chain: dispatch, park, handoff, finalise,
// deliver. An absent correlation id falls back to a chat-keyed line so the
// stage is still observable.
func Trace(ctx context.Context, chatID int64, stage string, detail string) {
	id := TraceID(ctx)
	if id == "" {
		log.Printf("pibot: trace chat=%d stage=%s detail=%q", chatID, stage, detail)
		return
	}
	log.Printf("pibot: trace update=%s chat=%d stage=%s detail=%q", id, chatID, stage, detail)
}
