package mcpbridge

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"reflect"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestMCPSkills(t *testing.T) {
	ctx := t.Context()
	server, err := NewServer("test", 1, nil, executorFunc(nil))
	if err != nil {
		t.Fatal(err)
	}
	a, b := mcp.NewInMemoryTransports()
	ss, err := server.SDKServer().Connect(ctx, a, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer ss.Close()
	client := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, nil)
	if err := mcp.AddSendingCustomMethod[*mcp.ListResourcesParams, *skillResult](client, "skills/list"); err != nil {
		t.Fatal(err)
	}
	if err := mcp.AddSendingCustomMethod[*mcp.ReadResourceParams, *skillResult](client, "skills/get"); err != nil {
		t.Fatal(err)
	}
	cs, err := client.Connect(ctx, b, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer cs.Close()
	// Direct lookup works before listing.
	get := func(uri string) (*skillResult, error) {
		return mcp.CallCustomMethod[*mcp.ReadResourceParams, *skillResult](ctx, cs, "skills/get", &mcp.ReadResourceParams{URI: uri})
	}
	known, err := get("skill://note-synthesis/SKILL.md")
	if err != nil || known.Skill == nil {
		t.Fatalf("direct lookup: %+v, %v", known, err)
	}
	list, err := mcp.CallCustomMethod[*mcp.ListResourcesParams, *skillResult](ctx, cs, "skills/list", &mcp.ListResourcesParams{})
	if err != nil || len(list.Skills) != 3 || list.ResultType != "complete" || list.CacheScope != "public" {
		t.Fatalf("skills/list: %+v, %v", list, err)
	}
	for _, entry := range list.Skills {
		got, err := get(entry.URI)
		if err != nil || got.ResultType != "complete" || got.CacheScope != "public" || !reflect.DeepEqual(got.Skill, &entry) {
			t.Fatalf("skills/get(%q): %+v, %v", entry.URI, got, err)
		}
		description, _ := entry.Frontmatter["description"].(string)
		if len(entry.Resources) != 1 || description == "" ||
			entry.URI != fmt.Sprintf("skill://%s/SKILL.md", entry.Frontmatter["name"]) {
			t.Fatalf("invalid bundled workflow: %+v", entry)
		}
		digest := entry.Resources[0]
		res, err := cs.ReadResource(ctx, &mcp.ReadResourceParams{URI: digest.URI})
		if err != nil || len(res.Contents) != 1 {
			t.Fatalf("resources/read(%q): %+v, %v", digest.URI, res, err)
		}
		file := res.Contents[0]
		if digest.URI != entry.URI || file.URI != entry.URI || file.MIMEType != "text/markdown" ||
			digest.Size != len(file.Text) || digest.Digest != fmt.Sprintf("sha256:%x", sha256.Sum256([]byte(file.Text))) {
			t.Fatalf("manifest does not describe served bytes: %+v", entry)
		}
	}
	const unknown = "skill://unpublished/SKILL.md"
	_, getErr := get(unknown)
	_, readErr := cs.ReadResource(ctx, &mcp.ReadResourceParams{URI: unknown})
	for _, err := range []error{getErr, readErr} {
		var rpcErr *jsonrpc.Error
		if !errors.As(err, &rpcErr) || rpcErr.Code != jsonrpc.CodeInvalidParams {
			t.Errorf("unknown URI: want InvalidParams, got %v", err)
		}
	}
}
