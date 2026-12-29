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
	docs, err := client.Docs("")
	if err != nil { fail(err) }
	docs = strings.TrimSpace(docs)
	fmt.Println(docs[:min(300, len(docs))])
	if docs == "" { fail(fmt.Errorf("empty docs")) }
	fmt.Println("OK")
}

func min(a, b int) int { if a < b { return a }; return b }
func fail(err error) { fmt.Fprintln(os.Stderr, "example failed:", err); os.Exit(1) }
