// Command texd serves a single-site blog from one static binary.
package main

import (
	"fmt"
	"os"

	"github.com/nkrasnov/texd/internal/app"
	"github.com/nkrasnov/texd/internal/config"
)

func main() {
	cfg, err := config.Parse(os.Args[1:])
	if err != nil {
		fmt.Fprintf(os.Stderr, "texd: %v\n\n%s", err, config.Usage())
		os.Exit(2)
	}
	if err := app.Run(cfg); err != nil {
		fmt.Fprintf(os.Stderr, "texd: %v\n", err)
		os.Exit(1)
	}
}
