package main

import (
	"fmt"
	"os"

	"github.com/brom/pibot/internal/mermaid"
)

func main() {
	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, "read:", err)
		os.Exit(1)
	}
	art, err := mermaid.Render(string(data))
	if err != nil {
		fmt.Fprintln(os.Stderr, "render:", err)
		os.Exit(1)
	}
	fmt.Println(art)
}
