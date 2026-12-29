package miro

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Configuration as it arrives from the environment and the tokens file.

// homeWithTokens points the home directory at a fresh one with the given
// tokens file, or none when content is empty.
func homeWithTokens(t *testing.T, content string) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	if content == "" {
		return
	}
	if err := os.Mkdir(filepath.Join(home, ".miro"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, ".miro", "tokens.json"), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestLoadConfigOrUnconfigured(t *testing.T) {
	homeWithTokens(t, "")

	t.Setenv("MIRO_ACCESS_TOKEN", "")
	got := LoadConfigOrUnconfigured()
	if got.IsConfigured() {
		t.Errorf("configured without a token: %+v", got)
	}
	if got.Timeout != DefaultTimeout || got.UserAgent == "" {
		t.Errorf("without a token got %+v, want the defaults", got)
	}

	t.Setenv("MIRO_ACCESS_TOKEN", tokenFixture)
	if got := LoadConfigOrUnconfigured(); got.AccessToken != tokenFixture {
		t.Errorf("the token was not loaded: %+v", got)
	}
}

func TestLoadConfigFromEnv_TeamIDFromTheTokensFile(t *testing.T) {
	t.Setenv("MIRO_ACCESS_TOKEN", tokenFixture)
	t.Setenv("MIRO_TEAM_ID", "")
	tests := map[string]struct{ file, want string }{
		"no file":       {"", ""},
		"not JSON":      {"{", ""},
		"after a login": {`{"team_id":"3074457345600000000"}`, "3074457345600000000"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			homeWithTokens(t, tt.file)
			got, err := LoadConfigFromEnv()
			if err != nil || got.TeamID != tt.want {
				t.Errorf("got team %q, %v; want %q", got.TeamID, err, tt.want)
			}
		})
	}
}

func TestLoadTeamID_WithoutAHomeDirectory(t *testing.T) {
	t.Setenv("HOME", "")
	t.Setenv("USERPROFILE", "")

	if got := loadTeamIDFromTokensFile(); got != "" {
		t.Errorf("got %q, want no team", got)
	}
}

func TestConfigValidate_Limits(t *testing.T) {
	tests := []struct {
		name   string
		change func(*Config)
		want   string // empty means valid
	}{
		{"negative timeout", func(c *Config) { c.Timeout = -time.Second }, "timeout cannot be negative"},
		{"token cut off mid-way", func(c *Config) { c.AccessToken = "header-of-a-jwt..signature" }, "token format"},
		{"API token", func(c *Config) { c.AccessToken = "eyJ" + strings.Repeat("a", 20) }, ""},
		{"opaque token", func(c *Config) { c.AccessToken = strings.Repeat("a", 27) }, ""},
		{"token too long", func(c *Config) { c.AccessToken = strings.Repeat("a", 4097) }, "token format"},
		{"blank team", func(c *Config) { c.TeamID = " " }, "team ID format"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := testConfig()
			cfg.AccessToken = strings.Repeat("a", 27)
			tt.change(cfg)
			err := cfg.Validate()
			if tt.want == "" && err != nil {
				t.Errorf("got %v, want it accepted", err)
			}
			if tt.want != "" {
				wantErr(t, err, tt.want)
			}
		})
	}
}
