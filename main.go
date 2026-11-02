package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"

	"github.com/brom/pibot/internal/bot"
	"github.com/brom/pibot/internal/config"
)

func main() {
	cfg := config.Load()

	ctx, cancel := context.WithCancel(context.Background())

	b, err := bot.Run(ctx, cfg)
	if err != nil {
		cancel()
		log.Printf("pibot: the bridge could not start: %v", err)
		os.Exit(1)
	}

	var shutdownOnce sync.Once
	// Before the poll loop starts: a run that never reported its end gets its agent
	// driven back to its session. Nothing is written to any chat here, and a bridge
	// with nothing open does nothing at all.
	// The restart door is wired here and nowhere else: this is the composition root, and a unit
	// inside a conversation never reaches it.
	wireRestartDoor(b)
	b.ReconcileRuns(ctx)
	// Drain, do not cancel: the poll loop stops fetching new updates, the run in
	// flight finishes writing its answer, and updates that were never acknowledged
	// stay in Telegram's queue for the process that starts next.
	shutdown := func() {
		log.Printf("pibot: shutdown signal received, draining the run in progress")
		b.BeginDrain()
	}

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)

	signals := 0
	go func() {
		for s := range sig {
			log.Printf("pibot: received signal %v", s)
			signals++
			if signals == 1 {
				shutdownOnce.Do(shutdown)
				continue
			}
			// A second signal stops waiting instead of draining twice.
			log.Printf("pibot: second signal, exiting without waiting for the drain")
			cancel()
		}
	}()

	if err := b.Run(ctx); err != nil {
		cancel()
		// A goroutine dump in the journal reads like a defect even when the cause is outside this
		// process. The bridge says why it ended, and systemd still sees a failing status.
		log.Printf("pibot: the bridge ended: %v", err)
		os.Exit(1)
	}
	log.Printf("pibot: run loop exited gracefully")
}
