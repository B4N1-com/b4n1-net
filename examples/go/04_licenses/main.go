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
	lic, err := client.Licenses()
	if err != nil { fail(err) }
	lic = strings.TrimSpace(lic)
	fmt.Println(lic[:min(200, len(lic))])
	if lic == "" { fail(fmt.Errorf("empty licenses")) }
	fmt.Println("OK")
}

func min(a, b int) int { if a < b { return a }; return b }
func fail(err error) { fmt.Fprintln(os.Stderr, "example failed:", err); os.Exit(1) }
