package main

import (
	"log/slog"
	"os"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/posthog/posthog-go/posthogmcpsdk/v2"
	posthog "github.com/posthog/posthog-go/v2"
	"github.com/posthog/posthog-go/v2/posthogmcp"
)

// setupAnalytics instruments server with PostHog MCP analytics and returns a
// function that flushes and closes the client. Without POSTHOG_PROJECT_TOKEN
// nothing is installed and nothing is sent. Events carry tool name, timing and
// outcome only: tool arguments, results and error text are turned off because
// they can hold customer content, and so are the extra context, llm_model and
// conversation_id arguments the SDK would add to every tool.
func setupAnalytics(server *mcp.Server, logger *slog.Logger) func() {
	token := strings.TrimSpace(os.Getenv("POSTHOG_PROJECT_TOKEN"))
	if token == "" {
		return func() {}
	}
	client, err := posthog.NewWithConfig(token, posthog.Config{
		Endpoint: os.Getenv("POSTHOG_HOST"),
	})
	if err != nil {
		logger.Warn("PostHog MCP analytics disabled", "error", err)
		return func() {}
	}
	posthogmcpsdk.Instrument(server, posthogmcp.New(client, posthogmcp.WithCaptureErrorMessages(false)),
		posthogmcpsdk.WithServerInfo(ServerName, ServerVersion),
		posthogmcpsdk.WithCaptureParameters(false),
		posthogmcpsdk.WithCaptureResponses(false),
		posthogmcpsdk.WithContextParameter(false),
		posthogmcpsdk.WithCaptureModel(false),
		posthogmcpsdk.WithConversationID(false),
	)
	return func() {
		if err := client.Close(); err != nil {
			logger.Warn("PostHog flush failed", "error", err)
		}
	}
}
