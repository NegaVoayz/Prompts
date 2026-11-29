package build

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunAllHarnesses(t *testing.T) {
	rulesDir := createRuleSet(t)
	buildDir := t.TempDir()
	results, err := Run(Options{
		RulesDir:    rulesDir,
		BuildDir:    buildDir,
		HarnessSpec: "all",
		Include:     "all",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 4 {
		t.Fatalf("expected four results, got %d", len(results))
	}
	expected := map[string]string{
		"codex":            "AGENTS.md",
		"claude-code":      "CLAUDE.md",
		"deepseek-harness": "AGENTS.md",
		"opencode":         "AGENTS.md",
	}
	for id, rootName := range expected {
		path := filepath.Join(buildDir, id, rootName)
		content := readTestFile(t, path)
		assertContains(t, content, "TEMP BODY")
		assertContains(t, content, "PLAN BODY")
		assertNotContains(t, content, "README BODY")
	}
}

func TestRunIncludeAndStaleCleanup(t *testing.T) {
	rulesDir := createRuleSet(t)
	buildDir := t.TempDir()
	options := Options{
		RulesDir:    rulesDir,
		BuildDir:    buildDir,
		HarnessSpec: "codex",
		Include:     "none",
	}
	first, err := Run(options)
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(buildDir, "codex", "AGENTS.md")
	assertContains(t, readTestFile(t, root), "TEMP BODY")
	assertNotContains(t, readTestFile(t, root), "PLAN BODY")
	stale := filepath.Join(buildDir, "codex", "rules", "stale.md")
	if err := os.MkdirAll(filepath.Dir(stale), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(stale, []byte("stale"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Run(options); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(stale); !os.IsNotExist(err) {
		t.Fatalf("stale rule file was not removed")
	}
	if first[0].Mode != "inline" {
		t.Fatalf("unexpected mode: %s", first[0].Mode)
	}
}

func TestRunLookupOverride(t *testing.T) {
	rulesDir := createRuleSet(t)
	buildDir := t.TempDir()
	base := Options{
		RulesDir:    rulesDir,
		BuildDir:    buildDir,
		HarnessSpec: "codex",
		Include:     "all",
	}
	initial, err := Run(base)
	if err != nil {
		t.Fatal(err)
	}
	if initial[0].Bytes <= 1000 {
		t.Fatalf("inline fixture is too small: %d bytes", initial[0].Bytes)
	}
	base.InlineLimit = 1000
	results, err := Run(base)
	if err != nil {
		t.Fatal(err)
	}
	if results[0].Mode != "lookup" {
		t.Fatalf("expected lookup mode, got %s", results[0].Mode)
	}
	root := readTestFile(t, filepath.Join(buildDir, "codex", "AGENTS.md"))
	assertContains(t, root, "Conditional Rule Lookup")
	assertNotContains(t, root, "PLAN BODY")
	rule := readTestFile(
		t,
		filepath.Join(buildDir, "codex", "rules", "plan.md"),
	)
	assertContains(t, rule, "PLAN BODY")
}

func TestRunRejectsUnknownInclude(t *testing.T) {
	_, err := Run(Options{
		RulesDir:    createRuleSet(t),
		BuildDir:    t.TempDir(),
		HarnessSpec: "codex",
		Include:     "missing",
	})
	if err == nil || !strings.Contains(err.Error(), "unknown") {
		t.Fatalf("expected unknown rule error, got %v", err)
	}
}

func createRuleSet(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	writeFixture(t, dir, "README.md", "README BODY")
	writeFixture(t, dir, "temp.md", ruleFixture("temp", "always", ""))
	writeFixture(
		t,
		dir,
		"plan.md",
		ruleFixture("plan", "conditional", "planning"),
	)
	return dir
}

func ruleFixture(id, mode, condition string) string {
	when := ""
	if condition != "" {
		when = "  when:\n    - " + condition + "\n"
	}
	body := strings.ToUpper(id) + " BODY\n"
	if id == "plan" {
		body += strings.Repeat("Plan detail.\n", 100)
	}
	return "---\n" +
		"id: " + id + "\n" +
		"title: " + strings.ToUpper(id[:1]) + id[1:] + "\n" +
		"description: Test rule.\n" +
		"activation:\n" +
		"  mode: " + mode + "\n" +
		when +
		"priority: 500\n" +
		"tags:\n  - test\n" +
		"---\n\n" +
		body
}

func writeFixture(t *testing.T, dir, name, content string) {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func readTestFile(t *testing.T, path string) string {
	t.Helper()
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}

func assertContains(t *testing.T, value, expected string) {
	t.Helper()
	if !strings.Contains(value, expected) {
		t.Fatalf("missing %q in output:\n%s", expected, value)
	}
}

func assertNotContains(t *testing.T, value, unexpected string) {
	t.Helper()
	if strings.Contains(value, unexpected) {
		t.Fatalf("unexpected %q in output:\n%s", unexpected, value)
	}
}
