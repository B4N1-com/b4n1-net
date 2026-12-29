package main

import (
	"fmt"
	"os"
	"strings"

	b4n1net "github.com/B4N1-com/b4n1-net/sdks/go"
)

func main() {
	client, err := b4n1net.New()
	if err != nil { fail(err) }
	help, err := client.Help()
	if err != nil { fail(err) }
	help = strings.TrimSpace(help)
	if !strings.Contains(help, "b4n1") && !strings.Contains(help, "version") {
		fail(fmt.Errorf("help missing expected content"))
	}
	fmt.Println("help ok, length=", len(help))
	fmt.Println("OK")
}

func fail(err error) { fmt.Fprintln(os.Stderr, "example failed:", err); os.Exit(1) }
