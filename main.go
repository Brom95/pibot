package main

import (
	"context"

	"github.com/brom/pibot/internal/bot"
	"github.com/brom/pibot/internal/config"
)

func main() {
	if err := bot.Run(context.Background(), config.Load()); err != nil {
		panic(err)
	}
}
