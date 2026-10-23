package main

import (
	"context"

	"github.com/brom/pibot/internal/bot"
	"github.com/brom/pibot/internal/config"
)

func main() {
	cfg := config.Load()
	b, err := bot.New(cfg)
	if err != nil {
		panic(err)
	}
	ctx := context.Background()
	if err := b.Run(ctx); err != nil {
		panic(err)
	}
}
