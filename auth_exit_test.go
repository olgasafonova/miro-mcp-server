package main

import (
	"bytes"
	"context"
	"errors"
	"log"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/olgasafonova/miro-mcp-server/miro/oauth"
)

// =============================================================================
// auth subcommands: exit codes and outcomes
// =============================================================================

// stubFlow is an OAuth flow with a fixed outcome.
type stubFlow struct {
	tokens *oauth.TokenSet
	err    error
}

func (s stubFlow) Login(context.Context) (*oauth.TokenSet, error)  { return s.tokens, s.err }
func (s stubFlow) Status(context.Context) (*oauth.TokenSet, error) { return s.tokens, s.err }
func (s stubFlow) Logout(context.Context) error                    { return s.err }

func TestRunAuthCommand_ExitCodes(t *testing.T) {
	tests := []struct {
		name       string
		configured bool
		args       []string
		wantCode   int
		wantOutput string
	}{
		{"OAuth is not set up", false, []string{"login"}, 1, "OAuth not configured"},
		{"no subcommand", true, nil, 0, "Usage: miro-mcp-server auth"},
		{"unknown subcommand", true, []string{"logon"}, 1, "Unknown auth command: logon"},
		{"status without a login", true, []string{"status"}, 1, "Not logged in"},
		{"logout", true, []string{"logout"}, 0, "Logged out successfully."},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isolateEnvironment(t)
			if tt.configured {
				t.Setenv("MIRO_CLIENT_ID", clientIDFixture)
				t.Setenv("MIRO_CLIENT_SECRET", clientSecretFixture)
				t.Setenv("MIRO_TOKEN_PATH", t.TempDir()+"/tokens.json")
			}

			var code int
			printed := captureStdout(t, func() { code = runAuthCommand(tt.args) })
			if code != tt.wantCode || !strings.Contains(printed, tt.wantOutput) {
				t.Errorf("exit code %d, printed %q; want %d and %q", code, printed, tt.wantCode, tt.wantOutput)
			}
		})
	}
}

func TestRunAuthCommand_LogsWhyItFailed(t *testing.T) {
	isolateEnvironment(t)
	t.Setenv("MIRO_CLIENT_ID", clientIDFixture)
	t.Setenv("MIRO_CLIENT_SECRET", clientSecretFixture)
	logout := authCommands["logout"]
	authCommands["logout"] = func(ctx context.Context, _ authFlow, cfg *oauth.Config) error {
		return runAuthLogout(ctx, stubFlow{err: errors.New("file is locked")}, cfg)
	}
	t.Cleanup(func() { authCommands["logout"] = logout })
	var logged bytes.Buffer
	log.SetOutput(&logged)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })

	if code := runAuthCommand([]string{"logout"}); code != 1 {
		t.Errorf("exit code = %d, want 1", code)
	}
	if !strings.Contains(logged.String(), "logout failed: file is locked") {
		t.Errorf("the reason was not logged: %q", logged.String())
	}
}

func TestRunAuthLogin_ShowsWhoLoggedInButNotTheTokens(t *testing.T) {
	cfg := authTestConfig(t)
	flow := stubFlow{tokens: &oauth.TokenSet{
		AccessToken: tokenFixture, UserID: "user-42", TeamID: "team-7", ExpiresAt: time.Now().Add(time.Hour),
	}}

	var err error
	printed := captureStdout(t, func() { err = runAuthLogin(t.Context(), flow, cfg) })
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Logged in successfully!", "User ID: user-42", "Team ID: team-7", "Tokens saved to: " + cfg.TokenStorePath} {
		if !strings.Contains(printed, want) {
			t.Errorf("output lacks %q:\n%s", want, printed)
		}
	}
	if strings.Contains(printed, tokenFixture) {
		t.Error("the access token was printed to the terminal")
	}
}

func TestRunAuthStatus_ExpiredToken(t *testing.T) {
	flow := stubFlow{tokens: &oauth.TokenSet{UserID: "user-42", ExpiresAt: time.Now().Add(-time.Hour)}}

	printed := captureStdout(t, func() {
		if err := runAuthStatus(t.Context(), flow, nil); err != nil {
			t.Error(err)
		}
	})
	if !strings.Contains(printed, "Token status: Expired") {
		t.Errorf("output does not say the token expired:\n%s", printed)
	}
}
