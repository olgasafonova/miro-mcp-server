package main

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

func TestRun_PrintsBothProfilesAndWritesTheBadge(t *testing.T) {
	chdirTemp(t)
	if err := os.Mkdir("badges", 0o750); err != nil {
		t.Fatal(err)
	}

	var out, errOut bytes.Buffer
	if code := run(&out, &errOut); code != 0 {
		t.Fatalf("exit code = %d, want 0 (stderr %q)", code, errOut.String())
	}
	for _, want := range []string{"\nfull ", "\nessentials ", "Savings (essentials vs full):", "badges/mcp-tokens.svg"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("output lacks %q:\n%s", want, out.String())
		}
	}
	if _, err := os.Stat("badges/mcp-tokens.svg"); err != nil {
		t.Errorf("the badge was not written: %v", err)
	}
}

func TestMain_FailsOutsideTheRepository(t *testing.T) {
	chdirTemp(t) // no badges folder here
	got := -1
	exit = func(code int) { got = code }
	t.Cleanup(func() { exit = os.Exit })

	main()
	if got != 1 {
		t.Errorf("exit code = %d, want 1", got)
	}
}
