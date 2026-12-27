// Command digman is the entry point. Subcommands are stubs until Phase 1.
package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: digman <run|digest|discover|sources|domains>")
		os.Exit(2)
	}
	fmt.Println("digman: not implemented yet:", os.Args[1])
}