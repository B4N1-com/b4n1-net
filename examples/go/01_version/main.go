// b4n1-net example 1: ask the engine its version. No network.
package main

import (
	"fmt"
	"os"
	"strings"

	b4n1net "github.com/B4N1-com/b4n1-net/sdks/go"
)

func main() {
	client, err := b4n1net.New()
	if err != nil {
		fail(err)
	}
	version, err := client.Version()
	if err != nil { fail(err) }
	version = strings.TrimSpace(version)
	fmt.Println("version:", version)
	if version == "" {
		fail(fmt.Errorf("no version"))
	}
	fmt.Println("OK")
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "example failed:", err)
	os.Exit(1)
}
