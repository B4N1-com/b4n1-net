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
	demo, err := client.Demo(true)
	if err != nil { fail(err) }
	demo = strings.TrimSpace(demo)
	fmt.Println(demo[:min(200, len(demo))])
	if demo == "" { fail(fmt.Errorf("empty demo json")) }
	fmt.Println("OK")
}

func min(a, b int) int { if a < b { return a }; return b }
func fail(err error) { fmt.Fprintln(os.Stderr, "example failed:", err); os.Exit(1) }
