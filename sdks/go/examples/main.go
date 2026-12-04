// b4n1-net: ask the engine its version and run the offline demo. No network.
//
// Run from the module root: `go run ./examples`.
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
	if err != nil {
		fail(err)
	}
	version = strings.TrimSpace(version)
	if version == "" {
		fail(fmt.Errorf("the engine did not report a version"))
	}

	demo, err := client.Demo(false)
	if err != nil {
		fail(err)
	}
	if strings.TrimSpace(demo) == "" {
		fail(fmt.Errorf("the offline demo returned nothing"))
	}

	fields := strings.Fields(version)
	fmt.Println("b4n1-net SDK", b4n1net.Version, "engine", fields[len(fields)-1])
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "example failed:", err)
	os.Exit(1)
}
