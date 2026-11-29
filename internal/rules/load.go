package rules

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

const rulesReadme = "README.md"

var ruleIDPattern = regexp.MustCompile(
	`^[a-z0-9]+(?:-[a-z0-9]+)*$`,
)

type rawRule struct {
	ID          string        `yaml:"id"`
	Title       string        `yaml:"title"`
	Description string        `yaml:"description"`
	Activation  rawActivation `yaml:"activation"`
	Priority    *int          `yaml:"priority"`
	Tags        []string      `yaml:"tags"`
	References  []string      `yaml:"references"`
}

type rawActivation struct {
	Mode string   `yaml:"mode"`
	When []string `yaml:"when"`
}

func LoadDir(dir string) ([]Rule, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("read rules directory: %w", err)
	}
	items := make([]Rule, 0, len(entries))
	seen := make(map[string]bool)
	for _, entry := range entries {
		if !isRuleFile(entry) {
			continue
		}
		item, err := loadRule(filepath.Join(dir, entry.Name()))
		if err != nil {
			return nil, err
		}
		if seen[item.ID] {
			return nil, fmt.Errorf("duplicate rule id: %s", item.ID)
		}
		seen[item.ID] = true
		items = append(items, item)
	}
	Sort(items)
	return items, nil
}

func isRuleFile(entry os.DirEntry) bool {
	return !entry.IsDir() &&
		entry.Name() != rulesReadme &&
		strings.EqualFold(filepath.Ext(entry.Name()), ".md")
}

func loadRule(path string) (Rule, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return Rule{}, fmt.Errorf("read rule %s: %w", path, err)
	}
	item, err := parseRule(path, string(content))
	if err != nil {
		return Rule{}, err
	}
	return item, nil
}

func parseRule(path, content string) (Rule, error) {
	yamlText, body, err := splitFrontMatter(content)
	if err != nil {
		return Rule{}, fmt.Errorf("%s: %w", path, err)
	}
	var raw rawRule
	if err := decodeYAML(yamlText, &raw); err != nil {
		return Rule{}, fmt.Errorf("%s: %w", path, err)
	}
	item, err := validateRule(path, raw, body)
	if err != nil {
		return Rule{}, err
	}
	return item, nil
}

func splitFrontMatter(content string) (string, string, error) {
	normalized := strings.TrimPrefix(content, "\uFEFF")
	normalized = strings.ReplaceAll(normalized, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")
	if len(lines) < 3 || strings.TrimSpace(lines[0]) != "---" {
		return "", "", errors.New("missing YAML front matter")
	}
	for index := 1; index < len(lines); index++ {
		if strings.TrimSpace(lines[index]) != "---" {
			continue
		}
		yamlText := strings.Join(lines[1:index], "\n")
		body := strings.Join(lines[index+1:], "\n")
		return yamlText, strings.TrimSpace(body), nil
	}
	return "", "", errors.New("unclosed YAML front matter")
}

func decodeYAML(content string, target any) error {
	decoder := yaml.NewDecoder(strings.NewReader(content))
	decoder.KnownFields(true)
	if err := decoder.Decode(target); err != nil {
		return fmt.Errorf("invalid YAML front matter: %w", err)
	}
	var extra any
	err := decoder.Decode(&extra)
	if err == nil {
		return errors.New("front matter must contain one YAML document")
	}
	if !errors.Is(err, io.EOF) {
		return fmt.Errorf("invalid YAML front matter: %w", err)
	}
	return nil
}

func validateRule(path string, raw rawRule, body string) (Rule, error) {
	filenameID := strings.TrimSuffix(
		filepath.Base(path),
		filepath.Ext(path),
	)
	if err := validateIdentity(path, filenameID, raw.ID); err != nil {
		return Rule{}, err
	}
	if strings.TrimSpace(raw.Title) == "" {
		return Rule{}, fmt.Errorf("%s: title is required", path)
	}
	if strings.TrimSpace(raw.Description) == "" {
		return Rule{}, fmt.Errorf("%s: description is required", path)
	}
	if raw.Priority == nil {
		return Rule{}, fmt.Errorf("%s: priority is required", path)
	}
	tags, err := cleanList(path, "tags", raw.Tags, true)
	if err != nil {
		return Rule{}, err
	}
	references, err := cleanList(
		path,
		"references",
		raw.References,
		false,
	)
	if err != nil {
		return Rule{}, err
	}
	activation, err := validateActivation(path, raw.Activation)
	if err != nil {
		return Rule{}, err
	}
	if strings.TrimSpace(body) == "" {
		return Rule{}, fmt.Errorf("%s: rule body is required", path)
	}
	return Rule{
		ID:          raw.ID,
		Title:       strings.TrimSpace(raw.Title),
		Description: strings.TrimSpace(raw.Description),
		Activation:  activation,
		Priority:    *raw.Priority,
		Tags:        tags,
		References:  references,
		Body:        strings.TrimSpace(body),
		SourcePath:  path,
	}, nil
}
