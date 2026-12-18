package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/brom/pibot/internal/mermaid"
)

func main() {
	src := "flowchart TD\n A[Выбор] --> B[Действие]\n B --> C[Итог]\n C -- повтор --> B\n C --> D[Конец]\n"
	art, err := mermaid.Render(src)
	if err != nil {
		panic(err)
	}
	if err := os.WriteFile("/tmp/halo-art.txt", []byte(art), 0o644); err != nil {
		panic(err)
	}
	lines := strings.Split(art, "\n")
	for i, ln := range lines {
		j := strings.Index(ln, "│ Действие │")
		if j < 0 {
			continue
		}
		fmt.Printf("row %d j=%d len(row-2)=%d ", i, j, len([]rune(lines[i-2])))
		if i >= 2 {
			r := []rune(lines[i-2])
			if j-1 < len(r) {
				fmt.Printf("char j-1=%q\n", string(r[j-1]))
			} else {
				fmt.Printf("OOR\n")
			}
		} else {
			fmt.Printf("(i<2)\n")
		}
	}
}
