package rules

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadDirIgnoresReadme(t *testing.T) {
	dir := t.TempDir()
	writeTestFile(t, dir, "README.md", "not a rule")
	writeTestFile(t, dir, "temp.md", validRule("temp", "always", ""))
	writeTestFile(
		t,
		dir,
		"plan.md",
		validRule("plan", "conditional", "planning"),
	)
	items, err := LoadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 {
		t.Fatalf("expected 2 rules, got %d", len(items))
	}
	if items[0].ID != "plan" || items[1].ID != "temp" {
		t.Fatalf("unexpected order: %s, %s", items[0].ID, items[1].ID)
	}
}

func TestLoadDirIgnoresReadmeWithFrontMatter(t *testing.T) {
	dir := t.TempDir()
	readme := validRule("doc", "always", "")
	writeTestFile(t, dir, "README.md", readme)
	items, err := LoadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 0 {
		t.Fatalf("README was loaded as a rule")
	}
}

func TestLoadDirRejectsMissingFrontMatter(t *testing.T) {
	dir := t.TempDir()
	writeTestFile(t, dir, "bad.md", "# Bad")
	_, err := LoadDir(dir)
	if err == nil || !strings.Contains(err.Error(), "front matter") {
		t.Fatalf("expected front matter error, got %v", err)
	}
}

func TestLoadDirValidation(t *testing.T) {
	tests := map[string]string{
		"bad-yaml": `---
id: [
---
body`,
		"id-mismatch": validRule("other", "always", ""),
		"bad-mode": strings.Replace(
			validRule("good", "always", ""),
			"mode: always",
			"mode: sometimes",
			1,
		),
		"missing-when": strings.Replace(
			validRule("good", "conditional", ""),
			"  when:\n    - condition\n",
			"",
			1,
		),
		"always-with-when": strings.Replace(
			validRule("good", "always", ""),
			"  mode: always",
			"  mode: always\n  when:\n    - condition",
			1,
		),
		"missing-priority": strings.Replace(
			validRule("good", "always", ""),
			"priority: 500\n",
			"",
			1,
		),
		"empty-tags": strings.Replace(
			validRule("good", "always", ""),
			"tags:\n  - test",
			"tags: []",
			1,
		),
		"empty-body": strings.Replace(
			validRule("good", "always", ""),
			"# Title\n\nRule body.\n",
			"",
			1,
		),
		"unknown-field": strings.Replace(
			validRule("good", "always", ""),
			"priority: 500",
			"priority: 500\nunknown: true",
			1,
		),
	}
	for name, content := range tests {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			writeTestFile(t, dir, "good.md", content)
			if _, err := LoadDir(dir); err == nil {
				t.Fatalf("expected validation error")
			}
		})
	}
}

func TestSelectKeepsAlwaysWhenIDIsExplicit(t *testing.T) {
	items := []Rule{
		{ID: "temp", Activation: Activation{Mode: ModeAlways}},
		{
			ID: "plan",
			Activation: Activation{
				Mode: ModeConditional,
				When: []string{"planning"},
			},
		},
	}
	selected, err := Select(items, "temp,plan")
	if err != nil {
		t.Fatal(err)
	}
	if len(selected) != 2 {
		t.Fatalf("expected always and conditional rules")
	}
}

func validRule(id, mode, condition string) string {
	when := ""
	if condition != "" {
		when = "  when:\n    - " + condition + "\n"
	}
	return "---\n" +
		"id: " + id + "\n" +
		"title: Title\n" +
		"description: Description.\n" +
		"activation:\n" +
		"  mode: " + mode + "\n" +
		when +
		"priority: 500\n" +
		"tags:\n" +
		"  - test\n" +
		"---\n\n" +
		"# Title\n\nRule body.\n"
}

func writeTestFile(t *testing.T, dir, name, content string) {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
