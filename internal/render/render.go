package render

import (
	"fmt"
	"strings"

	"promptgen/internal/harness"
	"promptgen/internal/rules"
)

const (
	ModeInline = "inline"
	ModeLookup = "lookup"
)

type Package struct {
	Harness   string
	RootName  string
	Mode      string
	Root      []byte
	RuleFiles map[string][]byte
	RuleCount int
}

func Compose(
	adapter harness.Adapter,
	selected []rules.Rule,
	limit int,
) (Package, error) {
	budget := limit
	if budget <= 0 {
		budget = adapter.Budget
	}
	always, conditional := rules.Split(selected)
	inline := renderInline(adapter, always, conditional)
	if len(inline) <= budget {
		return makePackage(adapter, ModeInline, inline, nil, len(selected)), nil
	}
	if len(conditional) == 0 {
		return Package{}, budgetError(
			adapter,
			budget,
			len(inline),
			"always rules cannot be moved to the lookup table",
		)
	}
	lookup := renderLookup(adapter, always, conditional)
	if len(lookup) > budget {
		return Package{}, budgetError(
			adapter,
			budget,
			len(lookup),
			"always rules and lookup table exceed the budget",
		)
	}
	files := make(map[string][]byte, len(conditional))
	for _, item := range conditional {
		files[item.ID+".md"] = renderRuleFile(item)
	}
	return makePackage(
		adapter,
		ModeLookup,
		lookup,
		files,
		len(selected),
	), nil
}

func makePackage(
	adapter harness.Adapter,
	mode string,
	root []byte,
	files map[string][]byte,
	ruleCount int,
) Package {
	if files == nil {
		files = make(map[string][]byte)
	}
	return Package{
		Harness:   adapter.ID,
		RootName:  adapter.RootName,
		Mode:      mode,
		Root:      root,
		RuleFiles: files,
		RuleCount: ruleCount,
	}
}

func budgetError(
	adapter harness.Adapter,
	budget int,
	actual int,
	reason string,
) error {
	return fmt.Errorf(
		"%s: %s (%d bytes > %d byte budget)",
		adapter.ID,
		reason,
		actual,
		budget,
	)
}

func joinConditions(conditions []string) string {
	escaped := make([]string, 0, len(conditions))
	for _, condition := range conditions {
		escaped = append(escaped, tableCell(condition))
	}
	return strings.Join(escaped, "<br>")
}

func tableCell(value string) string {
	value = strings.ReplaceAll(value, "|", `\|`)
	return strings.ReplaceAll(value, "\n", "<br>")
}
