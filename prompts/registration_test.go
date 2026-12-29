package prompts

import (
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// connect registers every prompt on a real server and returns a client session
// for it.
func connect(t *testing.T) *mcp.ClientSession {
	t.Helper()
	server := mcp.NewServer(&mcp.Implementation{Name: "test", Version: "1.0"}, nil)
	NewRegistry().RegisterAll(server)
	serverSide, clientSide := mcp.NewInMemoryTransports()
	if _, err := server.Connect(t.Context(), serverSide, nil); err != nil {
		t.Fatal(err)
	}
	session, err := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "1.0"}, nil).Connect(t.Context(), clientSide, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { session.Close() })
	return session
}

// TestRegisterAll_EveryPromptWorksWithItsRequiredArguments asks a real server
// for each prompt it lists, with only the arguments marked as required.
func TestRegisterAll_EveryPromptWorksWithItsRequiredArguments(t *testing.T) {
	session := connect(t)
	listed, err := session.ListPrompts(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(listed.Prompts) != 5 {
		t.Errorf("the server lists %d prompts, want 5", len(listed.Prompts))
	}
	for _, prompt := range listed.Prompts {
		t.Run(prompt.Name, func(t *testing.T) { checkPromptUsesItsArguments(t, session, prompt) })
	}
}

// requiredArguments fills in the arguments the prompt cannot do without.
func requiredArguments(prompt *mcp.Prompt) map[string]string {
	args := map[string]string{}
	for _, a := range prompt.Arguments {
		if a.Required {
			args[a.Name] = "value of " + a.Name
		}
	}
	return args
}

func checkPromptUsesItsArguments(t *testing.T, session *mcp.ClientSession, prompt *mcp.Prompt) {
	t.Helper()
	args := requiredArguments(prompt)
	result, err := session.GetPrompt(t.Context(), &mcp.GetPromptParams{Name: prompt.Name, Arguments: args})
	if err != nil {
		t.Fatal(err)
	}
	text := result.Messages[0].Content.(*mcp.TextContent).Text
	for name, value := range args {
		if !strings.Contains(text, value) {
			t.Errorf("the text does not use the argument %s", name)
		}
	}
}

func TestHandleStoryMap_ExistingBoardIsNotCreatedAgain(t *testing.T) {
	text := promptText(t, NewRegistry().handleStoryMap, "create-story-map", map[string]string{
		"product_name": "Atlas",
		"board_id":     "uXjVabc",
	})
	assertPromptContains(t, text, []string{"Atlas", `on board "uXjVabc"`})
	assertPromptOmits(t, text, []string{"miro_create_board"})
}
