// Command playtest helps with a playtest:
//
//	go run ./cmd/playtest page # one page of what was kept, see docs/playtest-journal.md
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/TysonLabs/emberkeep/internal/playtestpage"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "playtest:", err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer) error {
	if len(args) > 0 && args[0] == "page" {
		return playtestpage.Run(args[1:], playtestpage.Home(), time.Now(), os.Stdin, out)
	}
	return errors.New("say what to do: page")
}
