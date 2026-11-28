package mcp

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"
)

// crash is a bugfix field (README, CLI --crash): the other save tools must
// not offer it.
func TestMCP_CrashOnlyOnTheBugfixTool(t *testing.T) {
	client, _, cleanup := setupClient(t)
	defer cleanup()
	tools, err := client.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	props := map[string]map[string]any{}
	for _, tool := range tools.Tools {
		data, _ := json.Marshal(tool.InputSchema)
		var schema struct {
			Properties map[string]any `json:"properties"`
		}
		_ = json.Unmarshal(data, &schema)
		props[tool.Name] = schema.Properties
	}
	for _, name := range []string{"mobile_save_decision", "mobile_save_testing", "mobile_save_knowledge"} {
		if _, ok := props[name]["title"]; !ok {
			t.Errorf("%s lost its fields: %v", name, props[name])
		}
		if _, ok := props[name]["crash"]; ok {
			t.Errorf("%s must not offer crash", name)
		}
	}
	for _, field := range []string{"title", "body", "until", "crash"} {
		if _, ok := props["mobile_save_bugfix"][field]; !ok {
			t.Errorf("mobile_save_bugfix must offer %s: %v", field, props["mobile_save_bugfix"])
		}
	}
}

func TestMCP_SaveKnowledge(t *testing.T) {
	client, paths, cleanup := setupClient(t)
	defer cleanup()
	res, err := client.CallTool(context.Background(), &sdkmcp.CallToolParams{
		Name: "mobile_save_knowledge",
		Arguments: map[string]any{
			"title": "Server returns 409 when the order is closed",
			"body":  "POST /orders/{id}/items answers 409 once the order is closed.",
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.IsError {
		t.Fatalf("save failed: %s", firstTextContent(res))
	}
	got, err := readSectionCards(paths.MemoriesDir, "knowledge")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(got), "- type: knowledge") {
		t.Errorf("card:\n%s", got)
	}

	tools, err := client.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, tool := range tools.Tools {
		if tool.Name == "mobile_save_knowledge" && !strings.Contains(tool.Description, "can't learn by reading the code") {
			t.Errorf("tool description must state the rule: %s", tool.Description)
		}
	}
}
