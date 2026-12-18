// dumpmmd prints the laid-out ASCII structure of a .mmd file via mermaid.Render, so the node
// and edge layout can be checked. Usage: go run ./scratch/dumpmmd <in.mmd>
package main

import (
	"fmt"
	"os"

	"github.com/brom/pibot/internal/mermaid"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: dumpmmd <in.mmd>")
		os.Exit(2)
	}
	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		die("read", err)
	}
	art, err := mermaid.Render(string(data))
	if err != nil {
		die("render", err)
	}
	fmt.Println(art)
}

func die(what string, err error) {
	fmt.Fprintln(os.Stderr, what+":", err)
	os.Exit(1)
}
