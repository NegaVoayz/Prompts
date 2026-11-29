package render

import (
	"bytes"
	"strings"
	"testing"

	"promptgen/internal/harness"
	"promptgen/internal/rules"
)

func TestComposeInline(t *testing.T) {
	selected := testRules()
	pkg, err := Compose(codexAdapter(), selected, 32*1024)
	if err != nil {
		t.Fatal(err)
	}
	if pkg.Mode != ModeInline {
		t.Fatalf("expected inline mode, got %s", pkg.Mode)
	}
	output := string(pkg.Root)
	assertContains(t, output, "TEMP BODY")
	assertContains(t, output, "PLAN BODY")
	assertContains(t, output, "task.\n\n## Always Rules")
	assertContains(t, output, "#### Plan Section")
	assertNotContains(t, output, "Conditional Rule Lookup")
	if strings.Count(output, "# Code Changes") != 1 {
		t.Fatalf("duplicate rule heading was not removed")
	}
	if len(pkg.RuleFiles) != 0 {
		t.Fatalf("inline mode wrote rule files")
	}
}

func TestCleanRuleBodyPreservesCodeFences(t *testing.T) {
	item := rules.Rule{
		Title: "Rule",
		Body:  "# Rule\n\n## Section\n\n```markdown\n# literal\n```",
	}
	output := cleanRuleBody(item, 3)
	assertContains(t, output, "#### Section")
	assertContains(t, output, "\n# literal\n")
}

func TestComposeLookup(t *testing.T) {
	selected := testRules()
	inline, err := Compose(codexAdapter(), selected, 32*1024)
	if err != nil {
		t.Fatal(err)
	}
	if len(inline.Root) <= 1000 {
		t.Fatalf("inline fixture is too small: %d bytes", len(inline.Root))
	}
	pkg, err := Compose(codexAdapter(), selected, 1000)
	if err != nil {
		t.Fatal(err)
	}
	if pkg.Mode != ModeLookup {
		t.Fatalf("expected lookup mode, got %s", pkg.Mode)
	}
	output := string(pkg.Root)
	assertContains(t, output, "TEMP BODY")
	assertContains(t, output, "Conditional Rule Lookup")
	assertContains(t, output, `rule \| condition`)
	assertNotContains(t, output, "PLAN BODY")
	if len(pkg.RuleFiles) != 1 {
		t.Fatalf("expected one lookup rule file")
	}
	assertContains(t, string(pkg.RuleFiles["plan.md"]), "PLAN BODY")
}

func TestComposeDeterministic(t *testing.T) {
	first, err := Compose(codexAdapter(), testRules(), 32*1024)
	if err != nil {
		t.Fatal(err)
	}
	second, err := Compose(codexAdapter(), testRules(), 32*1024)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(first.Root, second.Root) {
		t.Fatalf("rendering is not deterministic")
	}
}

func TestComposeRejectsImpossibleBudget(t *testing.T) {
	_, err := Compose(codexAdapter(), testRules(), 10)
	if err == nil || !strings.Contains(err.Error(), "budget") {
		t.Fatalf("expected budget error, got %v", err)
	}
}

func testRules() []rules.Rule {
	return []rules.Rule{
		{
			ID:          "plan",
			Title:       "Code Changes",
			Description: "Plans work.",
			Activation: rules.Activation{
				Mode: rules.ModeConditional,
				When: []string{"rule | condition"},
			},
			Priority: 500,
			Body: "# Code Changes\n\nPLAN BODY\n\n" +
				"## Plan Section\n\n" +
				strings.Repeat("Plan detail.\n", 100),
		},
		{
			ID:          "temp",
			Title:       "Temporary Files",
			Description: "Uses temporary files.",
			Activation:  rules.Activation{Mode: rules.ModeAlways},
			Priority:    1000,
			Body:        "# Temporary Files\n\nTEMP BODY",
		},
	}
}

func codexAdapter() harness.Adapter {
	for _, adapter := range harness.All() {
		if adapter.ID == "codex" {
			return adapter
		}
	}
	panic("codex adapter not found")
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
