package harness

import (
	"fmt"
	"strings"
)

type Adapter struct {
	ID        string
	RootName  string
	Budget    int
	TitleName string
}

var catalog = []Adapter{
	{
		ID:        "codex",
		RootName:  "AGENTS.md",
		Budget:    32 * 1024,
		TitleName: "Codex",
	},
	{
		ID:        "claude-code",
		RootName:  "CLAUDE.md",
		Budget:    32 * 1024,
		TitleName: "Claude Code",
	},
	{
		ID:        "deepseek-harness",
		RootName:  "AGENTS.md",
		Budget:    64 * 1024,
		TitleName: "DeepSeek Harness",
	},
	{
		ID:        "opencode",
		RootName:  "AGENTS.md",
		Budget:    32 * 1024,
		TitleName: "OpenCode",
	},
}

func All() []Adapter {
	return append([]Adapter{}, catalog...)
}

func Resolve(spec string) ([]Adapter, error) {
	value := strings.TrimSpace(spec)
	if value == "" || strings.EqualFold(value, "all") {
		return All(), nil
	}
	requested := make(map[string]bool)
	for _, rawID := range strings.Split(value, ",") {
		id := strings.TrimSpace(rawID)
		if id != "" {
			requested[id] = true
		}
	}
	if len(requested) == 0 {
		return nil, fmt.Errorf("no harness selected")
	}
	selected := make([]Adapter, 0, len(requested))
	known := make(map[string]bool, len(catalog))
	for _, adapter := range catalog {
		known[adapter.ID] = true
		if requested[adapter.ID] {
			selected = append(selected, adapter)
		}
	}
	for id := range requested {
		if !known[id] {
			return nil, fmt.Errorf("unknown harness: %s", id)
		}
	}
	return selected, nil
}

func IDs() []string {
	ids := make([]string, 0, len(catalog))
	for _, adapter := range catalog {
		ids = append(ids, adapter.ID)
	}
	return ids
}
