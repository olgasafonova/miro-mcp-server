package main

import (
	"bytes"
	"context"
	"errors"
	"log"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/olgasafonova/miro-mcp-server/miro"
	"github.com/olgasafonova/miro-mcp-server/miro/audit"
	"github.com/olgasafonova/miro-mcp-server/tools"
)

// =============================================================================
// Starting and stopping
//
// main runs here for real, in both transports. Only the process around it is
// replaced: its arguments, its standard streams and its exit.
// =============================================================================

// isolateEnvironment hides this machine's settings from the server.
func isolateEnvironment(t *testing.T) {
	t.Helper()
	isolateTelemetry(t)
	for _, entry := range os.Environ() {
		name, _, _ := strings.Cut(entry, "=")
		if strings.HasPrefix(name, "MIRO_") || strings.HasPrefix(name, "POSTHOG_") {
			t.Setenv(name, "")
		}
	}
	t.Setenv("HOME", t.TempDir())
}

// stubExit makes exit report its code instead of ending the test process.
func stubExit(t *testing.T) <-chan int {
	t.Helper()
	codes := make(chan int, 1)
	exit = func(code int) { codes <- code }
	t.Cleanup(func() { exit = os.Exit })
	return codes
}

// waitFor polls until ok returns true, and fails the test after five seconds.
func waitFor(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(5 * time.Millisecond) {
		if ok() {
			return
		}
	}
	t.Fatalf("gave up waiting for %s", what)
}

func mustPipe(t *testing.T) (r, w *os.File) {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("creating a pipe: %v", err)
	}
	t.Cleanup(func() {
		r.Close()
		w.Close()
	})
	return r, w
}

// runMain runs main with the given arguments and returns its exit code, what
// it printed, and what it logged as an error.
func runMain(t *testing.T, args ...string) (code int, printed, logged string) {
	t.Helper()
	codes := stubExit(t)

	var errorLog bytes.Buffer
	log.SetOutput(&errorLog)
	savedArgs := os.Args
	os.Args = append([]string{"miro-mcp-server"}, args...)
	t.Cleanup(func() {
		log.SetOutput(os.Stderr)
		os.Args = savedArgs
	})

	printed = captureStdout(t, main)
	return <-codes, printed, errorLog.String()
}

func TestMain_ServesOverStdioUntilTheInputCloses(t *testing.T) {
	isolateEnvironment(t)
	codes := stubExit(t)
	fromClient, toServer := mustPipe(t)
	fromServer, toClient := mustPipe(t)

	savedArgs, savedIn, savedOut := os.Args, os.Stdin, os.Stdout
	os.Args, os.Stdin, os.Stdout = []string{"miro-mcp-server"}, fromClient, toClient
	t.Cleanup(func() { os.Args, os.Stdin, os.Stdout = savedArgs, savedIn, savedOut })
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		main()
	}()

	client := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "1.0"}, nil)
	session, err := client.Connect(t.Context(), &mcp.IOTransport{Reader: fromServer, Writer: toServer}, nil)
	if err != nil {
		t.Fatalf("connecting: %v", err)
	}
	if got := session.InitializeResult().ServerInfo.Name; got != ServerName {
		t.Errorf("connected to %q, want %q", got, ServerName)
	}
	listed, err := session.ListTools(t.Context(), nil)
	if err != nil || len(listed.Tools) != len(tools.AllTools) {
		t.Errorf("listed %d tools (error %v), want %d", len(listed.Tools), err, len(tools.AllTools))
	}

	session.Close()
	<-finished
	if code := <-codes; code != 0 {
		t.Errorf("exit code = %d, want 0", code)
	}
}

func TestMain_AuthSubcommandDoesNotStartTheServer(t *testing.T) {
	isolateEnvironment(t)

	code, printed, _ := runMain(t, "auth", "status")

	if code != 1 || !strings.Contains(printed, "OAuth not configured") {
		t.Errorf("exit code %d, printed %q; want code 1 and the OAuth setup help", code, printed)
	}
}

func TestMain_RefusesAMalformedToken(t *testing.T) {
	isolateEnvironment(t)
	t.Setenv("MIRO_ACCESS_TOKEN", tokenFixture)

	code, _, logged := runMain(t)

	if code != 1 || !strings.Contains(logged, "invalid configuration") {
		t.Errorf("exit code %d, logged %q; want code 1 and the configuration error", code, logged)
	}
}

func TestMain_HTTPAddressAlreadyInUse(t *testing.T) {
	isolateEnvironment(t)
	taken, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer taken.Close()
	t.Cleanup(func() { signal.Reset(syscall.SIGINT, syscall.SIGTERM) })

	code, _, logged := runMain(t, "-http", taken.Addr().String())

	if code != 1 || !strings.Contains(logged, "HTTP server error") {
		t.Errorf("exit code %d, logged %q; want code 1 and the server error", code, logged)
	}
}

func TestParseFlags(t *testing.T) {
	t.Setenv("MIRO_LOG_LEVEL", "")

	got := parseFlags([]string{"-http", ":8080", "-bearer-token", tokenFixture, "-verbose"})
	if want := (runtimeFlags{httpAddr: ":8080", bearerToken: tokenFixture, verbose: true, logger: got.logger}); got != want {
		t.Errorf("flags became %+v, want %+v", got, want)
	}
	if !got.logger.Enabled(t.Context(), slog.LevelDebug) {
		t.Error("-verbose should turn on debug logging")
	}

	got = parseFlags(nil)
	if want := (runtimeFlags{logger: got.logger}); got != want {
		t.Errorf("without flags got %+v, want the stdio defaults", got)
	}
}

func TestMust_PanicsOnAnError(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("an error should not be passed over")
		}
	}()
	must(0, errors.New("broken input"))
}

func TestRunStdioServer_ReportsAnInputItCannotRead(t *testing.T) {
	input, _ := mustPipe(t)
	input.Close()
	saved := os.Stdin
	os.Stdin = input
	t.Cleanup(func() { os.Stdin = saved })

	err := runStdioServer(createMCPServer(quietLogger()), runtimeFlags{logger: quietLogger()})
	if err == nil || !strings.Contains(err.Error(), "server error") {
		t.Errorf("error = %v, want a server error", err)
	}
}

// =============================================================================
// HTTP mode
// =============================================================================

func TestRunHTTPServer_RefusesAnOpenAddressWithoutAToken(t *testing.T) {
	opts := testHTTPOpts(t, "")
	opts.addr = "0.0.0.0:0"

	if err := runHTTPServer(opts); err == nil || !strings.Contains(err.Error(), "refusing to start") {
		t.Errorf("error = %v, want a refusal", err)
	}
}

// freeAddress returns a loopback address that nothing listens on.
func freeAddress(t *testing.T) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	return listener.Addr().String()
}

// answers reports whether an HTTP server responds at addr, with any status.
func answers(addr string) bool {
	resp, err := http.Get("http://" + addr + "/health")
	if err != nil {
		return false
	}
	resp.Body.Close()
	return true
}

func TestRunHTTPServer_StopsOnSIGTERM(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows cannot send this signal")
	}
	opts := testHTTPOpts(t, "")
	opts.addr = freeAddress(t)
	t.Cleanup(func() { signal.Reset(syscall.SIGINT, syscall.SIGTERM) })

	stopped := make(chan error, 1)
	go func() { stopped <- runHTTPServer(opts) }()
	// The server catches signals before it listens, so once it answers, the
	// signal cannot reach the test process itself.
	waitFor(t, "the server to answer", func() bool { return answers(opts.addr) })
	signalSelf(t, syscall.SIGTERM)

	select {
	case err := <-stopped:
		if err != nil {
			t.Errorf("a requested stop returned an error: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the server ignored SIGTERM")
	}
	if answers(opts.addr) {
		t.Error("the server still answers after it stopped")
	}
}

// callSlowTool gives the server a tool that waits for release, calls it at addr
// and returns once the tool runs. The status of the answer arrives on answered.
func callSlowTool(t *testing.T, opts httpServerOpts, release <-chan struct{}) (answered <-chan int) {
	t.Helper()
	running := make(chan struct{})
	mcp.AddTool(opts.server, &mcp.Tool{Name: "slow", Description: "Waits"},
		func(context.Context, *mcp.CallToolRequest, struct{}) (*mcp.CallToolResult, any, error) {
			close(running)
			<-release
			return &mcp.CallToolResult{}, nil, nil
		})

	status := make(chan int, 1)
	overTheNetwork := &httputil.ReverseProxy{Rewrite: func(r *httputil.ProxyRequest) {
		r.SetURL(&url.URL{Scheme: "http", Host: opts.addr})
	}}
	go func() {
		status <- postMCP(t, overTheNetwork, mcpRequest{method: "tools/call", payload: map[string]any{
			"jsonrpc": "2.0",
			"id":      1,
			"method":  "tools/call",
			"params":  map[string]any{"_meta": protocolMeta20260728(), "name": "slow", "arguments": map[string]any{}},
		}, headers: map[string]string{"Mcp-Name": "slow"}}).Code
	}()

	select {
	case <-running:
	case code := <-status:
		t.Fatalf("the slow tool did not run; status %d", code)
	}
	return status
}

func TestRunHTTPServer_LetsRunningRequestsFinish(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows cannot send this signal")
	}
	opts := testHTTPOpts(t, "")
	opts.addr = freeAddress(t)
	t.Cleanup(func() { signal.Reset(syscall.SIGINT, syscall.SIGTERM) })

	stopped := make(chan error, 1)
	go func() { stopped <- runHTTPServer(opts) }()
	waitFor(t, "the server to answer", func() bool { return answers(opts.addr) })
	release := make(chan struct{})
	answered := callSlowTool(t, opts, release)

	signalSelf(t, syscall.SIGTERM)
	waitFor(t, "the server to refuse new requests", func() bool { return !answers(opts.addr) })
	// main ends the process when runHTTPServer returns, and the request with it.
	select {
	case <-stopped:
		t.Fatal("the server stopped while a request was still running")
	case <-time.After(100 * time.Millisecond):
	}

	close(release)
	if code := <-answered; code != http.StatusOK {
		t.Errorf("the running request got status %d, want 200", code)
	}
	if err := <-stopped; err != nil {
		t.Errorf("a requested stop returned an error: %v", err)
	}
}

func signalSelf(t *testing.T, sig os.Signal) {
	t.Helper()
	self, err := os.FindProcess(os.Getpid())
	if err != nil {
		t.Fatal(err)
	}
	if err := self.Signal(sig); err != nil {
		t.Fatal(err)
	}
}

// badListener fails to close, the way a shutdown can go wrong.
type badListener struct{ net.Listener }

func (l badListener) Close() error {
	l.Listener.Close()
	return errors.New("listener did not close")
}

func TestGracefulShutdown_LogsHowItWent(t *testing.T) {
	for want, wrap := range map[string]func(net.Listener) net.Listener{
		"Server shutdown complete": func(l net.Listener) net.Listener { return l },
		"listener did not close":   func(l net.Listener) net.Listener { return badListener{l} },
	} {
		t.Run(want, func(t *testing.T) {
			listener, err := net.Listen("tcp", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			server := &http.Server{Handler: buildHTTPMux(testHTTPOpts(t, ""))}
			served := make(chan error, 1)
			go func() { served <- server.Serve(wrap(listener)) }()
			waitFor(t, "the server to answer", func() bool { return answers(listener.Addr().String()) })

			var logged bytes.Buffer
			signals := make(chan os.Signal, 1)
			signals <- os.Interrupt
			gracefulShutdown(slog.New(slog.NewTextHandler(&logged, nil)), server, signals)

			if err := <-served; err != http.ErrServerClosed {
				t.Errorf("Serve returned %v, want ErrServerClosed", err)
			}
			if !strings.Contains(logged.String(), want) {
				t.Errorf("log lacks %q:\n%s", want, logged.String())
			}
		})
	}
}

// goneClient is a ResponseWriter whose client has hung up.
type goneClient struct{ http.ResponseWriter }

func (goneClient) Write([]byte) (int, error) { return 0, errors.New("client is gone") }

func TestHealthHandler_LogsAResponseItCannotSend(t *testing.T) {
	var logged bytes.Buffer
	opts := testHTTPOpts(t, "")
	handler := buildHealthHandler(opts.healthChecker, slog.New(slog.NewTextHandler(&logged, nil)))

	handler(goneClient{httptest.NewRecorder()}, httptest.NewRequest(http.MethodGet, "/health", nil))

	if !strings.Contains(logged.String(), "client is gone") {
		t.Errorf("the failed write was not logged:\n%s", logged.String())
	}
}

// =============================================================================
// Startup checks that must not stop the server
// =============================================================================

type stubValidator struct {
	user *miro.UserInfo
	err  error
}

func (s stubValidator) ValidateToken(context.Context) (*miro.UserInfo, error) { return s.user, s.err }

func TestValidateMiroToken(t *testing.T) {
	config := &miro.Config{AccessToken: tokenFixture}
	var logged bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&logged, nil))

	want := &miro.UserInfo{ID: "42", Name: "Ada"}
	if got := validateMiroToken(stubValidator{user: want}, config, logger); got != want {
		t.Errorf("user = %+v, want %+v", got, want)
	}
	if got := validateMiroToken(stubValidator{err: errors.New("token expired")}, config, logger); got != nil {
		t.Errorf("user = %+v for a rejected token, want nil", got)
	}
	if !strings.Contains(logged.String(), "token expired") {
		t.Errorf("the reason was not logged:\n%s", logged.String())
	}
}

func TestInitAuditLogger_KeepsRecordsInMemoryWhenTheFolderIsUnusable(t *testing.T) {
	isolateEnvironment(t)
	file := filepath.Join(t.TempDir(), "a-file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("MIRO_AUDIT_PATH", filepath.Join(file, "audit"))

	var logged bytes.Buffer
	auditLogger := initAuditLogger(slog.New(slog.NewTextHandler(&logged, nil)))
	defer auditLogger.Close()

	if !strings.Contains(logged.String(), "using in-memory") {
		t.Errorf("no warning about the fallback:\n%s", logged.String())
	}
	if err := auditLogger.Log(t.Context(), audit.Event{ID: "1", Tool: "miro_get_board"}); err != nil {
		t.Fatal(err)
	}
	found, err := auditLogger.Query(t.Context(), audit.QueryOptions{})
	if err != nil || len(found.Events) != 1 {
		t.Errorf("query returned %+v, %v; want the one record", found, err)
	}
}

func TestSetupAnalytics_ProblemsOnlyWarn(t *testing.T) {
	var logged bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&logged, nil))
	t.Setenv("POSTHOG_PROJECT_TOKEN", tokenFixture)

	t.Setenv("POSTHOG_HOST", "http://bad host")
	setupAnalytics(analyticsTestServer(), logger)()
	if !strings.Contains(logged.String(), "PostHog MCP analytics disabled") {
		t.Errorf("no warning about the address:\n%s", logged.String())
	}

	t.Setenv("POSTHOG_HOST", newPosthogSink(t).server.URL)
	closeAnalytics := setupAnalytics(analyticsTestServer(), logger)
	closeAnalytics()
	closeAnalytics() // the client is closed by now, so this one fails
	if !strings.Contains(logged.String(), "PostHog flush failed") {
		t.Errorf("no warning about the failed flush:\n%s", logged.String())
	}
}
