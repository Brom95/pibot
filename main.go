package main

import (
	"context"
	"os"

	"github.com/brom/pibot/internal/app"
	"github.com/brom/pibot/internal/config"
)

// main is configuration plus one call into the composition root. It names no adapter, no centre and no
// bridge: what this process is made of, what it is allowed to do to itself, and the window a drain gets
// are decided in internal/app, and a launcher that decided them would be a second root.
func main() {
	cfg := config.Load()
	if err := app.Run(context.Background(), cfg); err != nil {
		os.Exit(1)
	}
}
