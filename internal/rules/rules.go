package rules

import (
	"sort"
	"strings"
)

type ActivationMode string

const (
	ModeAlways      ActivationMode = "always"
	ModeConditional ActivationMode = "conditional"
)

type Activation struct {
	Mode ActivationMode
	When []string
}

type Rule struct {
	ID          string
	Title       string
	Description string
	Activation  Activation
	Priority    int
	Tags        []string
	References  []string
	Body        string
	SourcePath  string
}

func (r Rule) IsAlways() bool {
	return r.Activation.Mode == ModeAlways
}

func Sort(items []Rule) {
	sort.Slice(items, func(i, j int) bool {
		if items[i].Priority != items[j].Priority {
			return items[i].Priority > items[j].Priority
		}
		return items[i].ID < items[j].ID
	})
}

func Split(items []Rule) (always, conditional []Rule) {
	for _, item := range items {
		if item.IsAlways() {
			always = append(always, item)
			continue
		}
		conditional = append(conditional, item)
	}
	return always, conditional
}

func Select(all []Rule, include string) ([]Rule, error) {
	always, conditional := Split(all)
	spec := strings.TrimSpace(include)
	if spec == "" || strings.EqualFold(spec, "all") {
		selected := append(append([]Rule{}, always...), conditional...)
		Sort(selected)
		return selected, nil
	}
	if strings.EqualFold(spec, "none") {
		Sort(always)
		return always, nil
	}
	return selectIDs(always, conditional, spec)
}

func selectIDs(always, conditional []Rule, spec string) ([]Rule, error) {
	available := make(map[string]Rule, len(conditional))
	for _, item := range conditional {
		available[item.ID] = item
	}
	knownAlways := make(map[string]bool, len(always))
	for _, item := range always {
		knownAlways[item.ID] = true
	}
	selected := append([]Rule{}, always...)
	seen := make(map[string]bool)
	for _, rawID := range strings.Split(spec, ",") {
		id := strings.TrimSpace(rawID)
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		item, ok := available[id]
		if !ok {
			if knownAlways[id] {
				continue
			}
			return nil, &UnknownRuleError{ID: id}
		}
		selected = append(selected, item)
	}
	Sort(selected)
	return selected, nil
}

type UnknownRuleError struct {
	ID string
}

func (e *UnknownRuleError) Error() string {
	return "unknown conditional rule: " + e.ID
}
