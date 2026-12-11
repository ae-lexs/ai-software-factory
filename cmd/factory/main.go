// Command factory is the factory's core tooling (ADR-001): wiring and exit
// codes only; each subcommand's logic is under internal/. Slice 1
// (factory#134): `factory config`, the reader behind scripts/factory-config.sh.
// factory#102: `factory session-check`, behind scripts/session-check.sh.
package main

import (
	"context"
	"fmt"
	"io"
	"os"

	"github.com/ae-lexs/ai-software-factory/internal/config"
	"github.com/ae-lexs/ai-software-factory/internal/pin"
	"github.com/ae-lexs/ai-software-factory/internal/sessioncheck"
)

// version is stamped by `make install` (-ldflags "-X main.version=..."), from
// the pin it read from factory.yaml with `factory pin` (ADR-001 D5).
var version = "dev"

const usage = `usage: factory version | factory pin FACTORY_YAML | factory config <subcommand> | factory session-check ...

  factory version            print this binary's version (no pin check)
  factory pin FACTORY_YAML   print tooling.factory.version from that file (make install
                             stamps the binary with it); exit 3 if it can't be read
  factory config ...         the local config; factory config --help
  factory session-check ...  the fresh-session check; factory session-check --help

With FACTORY_CLONE set (every wrapper in scripts/ sets it), every subcommand but
version and pin first reads $FACTORY_CLONE/factory.yaml and exits 3, naming both
versions, when its pin differs from this binary's or can't be read (ADR-001 D5).
`

type osEnv struct{}

func (osEnv) Getenv(k string) string { return os.Getenv(k) }

func main() {
	os.Exit(run(context.Background(), os.Args[1:], osEnv{}, os.Stdout, os.Stderr))
}

func run(ctx context.Context, args []string, env config.Env, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return config.Usage
	}
	switch args[0] {
	case "version":
		fmt.Fprintln(stdout, version)
		return config.OK
	case "pin":
		if len(args) != 2 {
			fmt.Fprint(stderr, usage)
			return config.Usage
		}
		v, err := pin.Read(ctx, args[1])
		if err != nil {
			fmt.Fprintf(stderr, "factory: REFUSED %v\n", err)
			return config.Refused
		}
		fmt.Fprintln(stdout, v)
		return config.OK
	case "config":
		// The pin check runs before the config is read, so a missing config
		// is still exit 2 only when the pin matches (ADR-001 D5).
		if clone := env.Getenv("FACTORY_CLONE"); clone != "" && !config.IsHelp(args[1:]) {
			if err := pin.Check(ctx, clone, version); err != nil {
				fmt.Fprintf(stderr, "factory: REFUSED %v\n", err)
				return config.Refused
			}
		}
		return config.Run(args[1:], env, stdout, stderr)
	case "session-check":
		// Same order as config: the pin first, so exit 3 means only "refused
		// pin"; session-check's own codes are 0, 1 and 2 (ADR-001 D2, D5).
		if clone := env.Getenv("FACTORY_CLONE"); clone != "" && !sessioncheck.IsHelp(args[1:]) {
			if err := pin.Check(ctx, clone, version); err != nil {
				fmt.Fprintf(stderr, "factory: REFUSED %v\n", err)
				return config.Refused
			}
		}
		return sessioncheck.Run(ctx, args[1:], env, stdout, stderr)
	case "-h", "--help", "help":
		fmt.Fprint(stdout, usage)
		return config.OK
	}
	fmt.Fprint(stderr, usage)
	return config.Usage
}
