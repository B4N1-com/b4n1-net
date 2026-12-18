package b4n1net

import (
	"os"
	"strings"
	"testing"
)

// engineGuard skips when no engine can be resolved: the package no longer ships
// binaries, so the engine comes from B4N1_NET_BIN or from the release asset (verified by
// SHA-256 and cached). A skip here is loud, never a silent pass.
func engineGuard(t *testing.T) {
	t.Helper()
	if os.Getenv("B4N1_NET_BIN") != "" {
		return
	}
	if _, err := resolveEngine(); err != nil {
		t.Skipf("no engine available (set B4N1_NET_BIN): %v", err)
	}
}

// These tests are offline: they exercise the resolved engine, never the network.
// The package ships no binaries, so a run without an engine skips (loudly).

func newClient(t *testing.T) *Client {
	t.Helper()
	engineGuard(t)
	client, err := New()
	if err != nil {
		t.Fatalf("engine should resolve (B4N1_NET_BIN or the release asset): %v", err)
	}
	return client
}

func TestVersionMatchesEngine(t *testing.T) {
	engineGuard(t)
	out, err := newClient(t).Version()
	if err != nil {
		t.Fatalf("version: %v", err)
	}
	if !strings.Contains(out, "v"+Version) {
		t.Fatalf("engine banner %q does not mention the SDK version %q", out, Version)
	}
}

func TestStatusIsReadableWhenStopped(t *testing.T) {
	engineGuard(t)
	out, _ := newClient(t).Status(true)
	if out == "" {
		t.Fatal("status produced no output; not running is still a valid state")
	}
}

func TestDemoDoesARealRoundTrip(t *testing.T) {
	engineGuard(t)
	out, err := newClient(t).Demo(false)
	if err != nil {
		t.Fatalf("demo: %v", err)
	}
	if !strings.Contains(out, "acknowledged") {
		t.Fatalf("demo did not acknowledge frames: %q", out)
	}
}

func TestManualIsBundled(t *testing.T) {
	engineGuard(t)
	out, err := newClient(t).Docs("")
	if err != nil {
		t.Fatalf("docs: %v", err)
	}
	if !strings.Contains(strings.ToLower(out), "quickstart") {
		t.Fatalf("manual missing its quickstart section: %q", out)
	}
}

func TestLicensesNeedNoKey(t *testing.T) {
	engineGuard(t)
	out, err := newClient(t).Licenses()
	if err != nil || out == "" {
		t.Fatalf("licenses must print without a key: %v", err)
	}
}
