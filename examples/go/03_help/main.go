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
	fmt.Println(help[:min(300, len(help))])
	if help == "" { fail(fmt.Errorf("empty help")) }
	fmt.Println("OK")
}

func min(a, b int) int { if a < b { return a }; return b }
func fail(err error) { fmt.Fprintln(os.Stderr, "example failed:", err); os.Exit(1) }
