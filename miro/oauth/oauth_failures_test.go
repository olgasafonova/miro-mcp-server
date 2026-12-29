package oauth

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// Failures around the OAuth flow: the network, the token file, the callback
// server and the browser. Success paths live next to each type's own tests.

var errOffline = errors.New("network is down")

// brokenBody fails when it is read, like a connection dropped mid-response.
type brokenBody struct{}

func (brokenBody) Read([]byte) (int, error) { return 0, errOffline }
func (brokenBody) Close() error             { return nil }

// roundTrip is a transport that, unlike mockRoundTripper, can fail.
type roundTrip func(*http.Request) (*http.Response, error)

func (rt roundTrip) RoundTrip(req *http.Request) (*http.Response, error) { return rt(req) }

func providerOver(rt roundTrip) *Provider {
	p := NewProvider(exchangeTestConfig())
	p.httpClient = &http.Client{Transport: rt}
	return p
}

func wantErr(t *testing.T, err error, text string) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), text) {
		t.Errorf("got %v, want an error containing %q", err, text)
	}
}

// providerCall is one of the three requests the provider can make.
type providerCall struct {
	name string
	call func(ctx context.Context, p *Provider) error
}

func providerCalls() []providerCall {
	return []providerCall{
		{"exchange", func(ctx context.Context, p *Provider) error {
			_, err := p.ExchangeCode(ctx, "code", "verifier")
			return err
		}},
		{"refresh", func(ctx context.Context, p *Provider) error {
			_, err := p.RefreshToken(ctx, "refresh")
			return err
		}},
		{"revoke", func(ctx context.Context, p *Provider) error {
			return p.RevokeToken(ctx, "token")
		}},
	}
}

func TestProvider_NetworkFailure(t *testing.T) {
	for _, c := range providerCalls() {
		t.Run(c.name, func(t *testing.T) {
			p := providerOver(func(*http.Request) (*http.Response, error) { return nil, errOffline })
			if err := c.call(context.Background(), p); !errors.Is(err, errOffline) {
				t.Errorf("got %v, want it to wrap the network error", err)
			}
		})
	}
}

func TestProvider_NilContextIsAnErrorNotAPanic(t *testing.T) {
	for _, c := range providerCalls() {
		t.Run(c.name, func(t *testing.T) {
			var noContext context.Context
			wantErr(t, c.call(noContext, newStubProvider(http.StatusOK, "{}")), "failed to create request")
		})
	}
}

func TestProvider_UnreadableResponses(t *testing.T) {
	for _, c := range providerCalls()[:2] { // revoke doesn't read a successful body
		t.Run(c.name, func(t *testing.T) {
			dropped := providerOver(func(*http.Request) (*http.Response, error) {
				return &http.Response{StatusCode: http.StatusOK, Body: brokenBody{}, Header: http.Header{}}, nil
			})
			wantErr(t, c.call(context.Background(), dropped), "failed to read response")

			wantErr(t, c.call(context.Background(), newStubProvider(http.StatusOK, "<html>")), "failed to parse token response")

			// A gateway error page, not Miro's own JSON error.
			wantErr(t, c.call(context.Background(), newStubProvider(http.StatusBadGateway, "<html>")), "status 502")
		})
	}
}

func TestFileTokenStore_Failures(t *testing.T) {
	ctx := context.Background()
	tokens := &TokenSet{AccessToken: accessTokenFixture}

	t.Run("parent is a file", func(t *testing.T) {
		file := filepath.Join(t.TempDir(), "file")
		if err := os.WriteFile(file, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		store := NewFileTokenStore(filepath.Join(file, "tokens.json"))
		wantErr(t, store.Save(ctx, tokens), "failed to create directory")
		_, err := store.Load(ctx)
		wantErr(t, err, "failed to read tokens")
		wantErr(t, store.Delete(ctx), "failed to delete tokens")
	})
	t.Run("file is not JSON", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "tokens.json")
		if err := os.WriteFile(path, []byte("{"), 0o600); err != nil {
			t.Fatal(err)
		}
		_, err := NewFileTokenStore(path).Load(ctx)
		wantErr(t, err, "failed to parse tokens")
	})
	t.Run("expiry date JSON cannot hold", func(t *testing.T) {
		store := NewFileTokenStore(filepath.Join(t.TempDir(), "tokens.json"))
		far := &TokenSet{ExpiresAt: time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC)}
		wantErr(t, store.Save(ctx, far), "failed to marshal tokens")
	})
	t.Run("temporary name is taken by a folder", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "tokens.json")
		if err := os.Mkdir(path+".tmp", 0o700); err != nil {
			t.Fatal(err)
		}
		wantErr(t, NewFileTokenStore(path).Save(ctx, tokens), "failed to write tokens")
	})
	t.Run("destination is a folder", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "tokens.json")
		if err := os.Mkdir(path, 0o700); err != nil {
			t.Fatal(err)
		}
		wantErr(t, NewFileTokenStore(path).Save(ctx, tokens), "failed to save tokens")
		if _, err := os.Stat(path + ".tmp"); !os.IsNotExist(err) {
			t.Errorf("the temporary file, which holds the tokens, was left behind: %v", err)
		}
	})
}

func TestMemoryTokenStore_LoadBeforeSave(t *testing.T) {
	_, err := NewMemoryTokenStore().Load(context.Background())
	wantErr(t, err, "no tokens stored")
}

// stubStore is a token store whose calls fail on demand.
type stubStore struct {
	*MemoryTokenStore
	loadErr, saveErr, deleteErr error
}

func (s stubStore) Load(ctx context.Context) (*TokenSet, error) {
	if s.loadErr != nil {
		return nil, s.loadErr
	}
	return s.MemoryTokenStore.Load(ctx)
}

func (s stubStore) Save(context.Context, *TokenSet) error { return s.saveErr }
func (s stubStore) Delete(context.Context) error          { return s.deleteErr }

func TestAuthFlow_TokenStoreFailures(t *testing.T) {
	ctx := context.Background()
	errStore := errors.New("store is broken")
	valid := &TokenSet{AccessToken: accessTokenFixture, ExpiresAt: time.Now().Add(time.Hour)}
	expired := &TokenSet{AccessToken: accessTokenFixture, RefreshToken: refreshTokenFixture, ExpiresAt: time.Now().Add(-time.Hour)}

	flowWith := func(t *testing.T, stored *TokenSet, broken stubStore) *AuthFlow {
		t.Helper()
		flow, store := newTestAuthFlow(t, stored, func(*http.Request) *http.Response {
			return jsonResponse(http.StatusOK, `{"access_token":"new","refresh_token":"r2","expires_in":3600}`)
		})
		broken.MemoryTokenStore = store
		flow.tokenStore = broken
		return flow
	}

	t.Run("status cannot load", func(t *testing.T) {
		if _, err := flowWith(t, valid, stubStore{loadErr: errStore}).Status(ctx); !errors.Is(err, errStore) {
			t.Errorf("got %v, want it to wrap the store error", err)
		}
	})
	t.Run("refreshed tokens are used even when they cannot be saved", func(t *testing.T) {
		got, err := flowWith(t, expired, stubStore{saveErr: errStore}).Status(ctx)
		if err != nil || got.AccessToken != "new" {
			t.Errorf("got %+v, %v; want the new token", got, err)
		}
	})
	t.Run("login cannot save", func(t *testing.T) {
		_, err := flowWith(t, valid, stubStore{saveErr: errStore}).exchangeAndStore(ctx, "code", &AuthorizationState{CodeVerifier: "v"})
		if !errors.Is(err, errStore) {
			t.Errorf("got %v, want it to wrap the store error", err)
		}
	})
	t.Run("logout cannot delete", func(t *testing.T) {
		if err := flowWith(t, valid, stubStore{deleteErr: errStore}).Logout(ctx); !errors.Is(err, errStore) {
			t.Errorf("got %v, want it to wrap the store error", err)
		}
	})
}

// logLines is a slog handler that passes each message to a channel, so a test
// can wait for one that is written from another goroutine.
type logLines chan string

func (l logLines) Enabled(context.Context, slog.Level) bool { return true }
func (l logLines) WithAttrs([]slog.Attr) slog.Handler       { return l }
func (l logLines) WithGroup(string) slog.Handler            { return l }
func (l logLines) Handle(_ context.Context, r slog.Record) error {
	l <- r.Message
	return nil
}

func (l logLines) waitFor(t *testing.T, want string) {
	t.Helper()
	timeout := time.After(5 * time.Second)
	for {
		select {
		case got := <-l:
			if got == want {
				return
			}
		case <-timeout:
			t.Fatalf("%q was never logged", want)
		}
	}
}

func TestAuthFlowLogin_CancelledWhileABrowserIsStillConnected(t *testing.T) {
	flow, _ := newLoginFlow(t, func(*http.Request) *http.Response { return nil })
	lines := make(logLines, 100)
	flow.logger = slog.New(lines)
	callback, err := url.Parse(flow.config.RedirectURI)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	flow.openURL = func(string) error {
		// A connection that never sends its request keeps the callback server
		// busy, so it can't stop before the context ends.
		conn, err := net.Dial("tcp", callback.Host)
		if err != nil {
			return err
		}
		t.Cleanup(func() { _ = conn.Close() })
		// Connections are accepted in order: once this second one is answered,
		// the server knows about the first.
		resp, err := http.Get("http://" + callback.Host + "/")
		if err != nil {
			return err
		}
		_ = resp.Body.Close()
		cancel() // the user gives up instead of approving
		return nil
	}

	_, err = flow.Login(ctx)

	wantErr(t, err, "authorization failed")
	lines.waitFor(t, "callback server shutdown failed")
}

func TestCallbackServer_LogsALostListener(t *testing.T) {
	lines := make(logLines, 10)
	server, err := NewCallbackServer("127.0.0.1:0", slog.New(lines))
	if err != nil {
		t.Fatal(err)
	}
	_ = server.listener.Close()

	server.Start()

	lines.waitFor(t, "Callback server error")
}

func TestOpenBrowser_RunsThePlatformCommand(t *testing.T) {
	opener, ok := browserCommands[runtime.GOOS]
	if !ok || runtime.GOOS == "windows" {
		t.Skipf("no shell-script stand-in for the browser on %s", runtime.GOOS)
	}
	// Put a stand-in first on PATH, so no real browser opens.
	dir := t.TempDir()
	seen := filepath.Join(dir, "seen")
	script := "#!/bin/sh\necho \"$1\" > '" + seen + ".tmp' && /bin/mv '" + seen + ".tmp' '" + seen + "'\n"
	if err := os.WriteFile(filepath.Join(dir, opener[0]), []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)

	if err := openBrowser("https://miro.com/oauth/authorize?state=1"); err != nil {
		t.Fatal(err)
	}

	if got, want := waitForFile(t, seen), "https://miro.com/oauth/authorize?state=1\n"; got != want {
		t.Errorf("the browser got %q, want %q", got, want)
	}
}

// waitForFile returns the content of a file that another process creates.
func waitForFile(t *testing.T, path string) string {
	t.Helper()
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(5 * time.Millisecond) {
		if content, err := os.ReadFile(path); err == nil {
			return string(content)
		}
	}
	t.Fatalf("%s was never written", path)
	return ""
}

func TestOpenBrowser_UnknownPlatform(t *testing.T) {
	wantErr(t, openBrowserOn("plan9", "https://miro.com"), "unsupported platform: plan9")
}
