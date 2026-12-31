package mcpbridge

import (
	"bytes"
	"context"
	"crypto/sha256"
	"embed"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"gopkg.in/yaml.v2"
)

const skillsExtension = "io.modelcontextprotocol/skills"

//go:embed skills/*/SKILL.md
var skillDocs embed.FS

type skillFile struct {
	URI    string `json:"uri"`
	Digest string `json:"digest"`
	Size   int    `json:"size"`
}

type skillEntry struct {
	URI         string         `json:"uri"`
	Frontmatter map[string]any `json:"frontmatter"`
	Resources   []skillFile    `json:"resources"`
}

type skillResult struct {
	mcp.ResultBase
	mcp.Cacheable
	ResultType string       `json:"resultType"`
	Skills     []skillEntry `json:"skills,omitempty"`
	Skill      *skillEntry  `json:"skill,omitempty"`
}

// Publish manifests from the very same embedded bytes served by resources/read.
func registerSkills(s *mcp.Server) error {
	dirs, err := skillDocs.ReadDir("skills")
	if err != nil {
		return err
	}
	var entries []skillEntry
	for _, dir := range dirs {
		name := dir.Name()
		data, err := skillDocs.ReadFile("skills/" + name + "/SKILL.md")
		if err != nil {
			return err
		}
		// The closing frontmatter fence starts a second YAML document.
		// Decode only the header, not the Markdown body.
		var fm map[string]any
		if err := yaml.NewDecoder(bytes.NewReader(data)).Decode(&fm); err != nil {
			return fmt.Errorf("%s frontmatter: %w", name, err)
		}
		uri := "skill://" + name + "/SKILL.md"
		description, _ := fm["description"].(string)
		entries = append(entries, skillEntry{
			URI: uri, Frontmatter: fm,
			Resources: []skillFile{{URI: uri, Digest: fmt.Sprintf("sha256:%x", sha256.Sum256(data)), Size: len(data)}},
		})
		body := string(data)
		s.AddResource(&mcp.Resource{URI: uri, Name: name, Description: description, MIMEType: "text/markdown"},
			func(context.Context, *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
				return &mcp.ReadResourceResult{Contents: []*mcp.ResourceContents{{URI: uri, MIMEType: "text/markdown", Text: body}}}, nil
			})
	}
	// A single page contains the entire bundled catalog; no cursors are issued.
	complete := skillResult{Cacheable: mcp.Cacheable{CacheScope: "public"}, ResultType: "complete"}
	if err := mcp.AddReceivingCustomMethod(s, "skills/list", func(_ context.Context, _ *mcp.ServerSession, p *mcp.ListResourcesParams) (*skillResult, error) {
		if p != nil && p.Cursor != "" {
			return nil, &jsonrpc.Error{Code: jsonrpc.CodeInvalidParams, Message: "unknown skills cursor"}
		}
		r := complete
		r.Skills = entries
		return &r, nil
	}); err != nil {
		return err
	}
	return mcp.AddReceivingCustomMethod(s, "skills/get", func(_ context.Context, _ *mcp.ServerSession, p *mcp.ReadResourceParams) (*skillResult, error) {
		if p != nil {
			for i := range entries {
				if p.URI == entries[i].URI {
					r := complete
					r.Skill = &entries[i]
					return &r, nil
				}
			}
		}
		return nil, &jsonrpc.Error{Code: jsonrpc.CodeInvalidParams, Message: "unknown skill URI"}
	})
}
