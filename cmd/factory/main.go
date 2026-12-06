// Command factory is the factory's core tooling (ADR-001). Slice 1
// (factory#134) adds the module; `factory config` follows in this slice, and
// replaces scripts/factory-config.sh only once the differential shows both
// readers agree on every real config.
package main

import (
	"fmt"
	"os"
)

// version is stamped by `make install` (-ldflags "-X main.version=...").
var version = "dev"

func main() {
	if len(os.Args) == 2 && os.Args[1] == "version" {
		fmt.Println(version)
		return
	}
	fmt.Fprintln(os.Stderr, "usage: factory version")
	os.Exit(2)
}
