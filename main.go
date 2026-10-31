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
		panic(err)
	}

	var shutdownOnce sync.Once
	shutdown := func() {
		log.Printf("pibot: shutdown signal received, exiting")
		cancel()
	}

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		for s := range sig {
			log.Printf("pibot: received signal %v", s)
			shutdownOnce.Do(shutdown)
		}
	}()

	if err := b.Run(ctx); err != nil {
		cancel()
		panic(err)
	}
	log.Printf("pibot: run loop exited gracefully")
}
