// Command factory is the factory's core tooling (ADR-001): wiring and exit
// codes only; each subcommand's logic is under internal/. Slice 1
// (factory#134): `factory config`, which replaces scripts/factory-config.sh
// only once the differential shows both readers agree on every real config.
package main

import (
	"fmt"
	"os"

	"github.com/ae-lexs/ai-software-factory/internal/config"
)

// version is stamped by `make install` (-ldflags "-X main.version=...").
var version = "dev"

type osEnv struct{}

func (osEnv) Getenv(k string) string { return os.Getenv(k) }

func main() {
	if len(os.Args) >= 2 {
		switch os.Args[1] {
		case "version":
			fmt.Println(version)
			return
		case "config":
			os.Exit(config.Run(os.Args[2:], osEnv{}, os.Stdout, os.Stderr))
		}
	}
	fmt.Fprintln(os.Stderr, "usage: factory version | factory config <subcommand>")
	os.Exit(2)
}
