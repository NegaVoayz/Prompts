package rules

import (
	"fmt"
	"strings"
)

func validateIdentity(path, filenameID, id string) error {
	if !ruleIDPattern.MatchString(id) {
		return fmt.Errorf("%s: id must use kebab-case", path)
	}
	if id != filenameID {
		return fmt.Errorf(
			"%s: id %q must match filename %q",
			path,
			id,
			filenameID,
		)
	}
	return nil
}

func validateActivation(
	path string,
	raw rawActivation,
) (Activation, error) {
	mode := ActivationMode(strings.TrimSpace(raw.Mode))
	switch mode {
	case ModeAlways:
		return validateAlways(path, raw.When)
	case ModeConditional:
		return validateConditional(path, raw.When)
	default:
		return Activation{}, fmt.Errorf(
			"%s: activation.mode must be always or conditional",
			path,
		)
	}
}

func validateAlways(path string, conditions []string) (Activation, error) {
	if len(conditions) != 0 {
		return Activation{}, fmt.Errorf(
			"%s: always rules must not define activation.when",
			path,
		)
	}
	return Activation{Mode: ModeAlways}, nil
}

func validateConditional(
	path string,
	conditions []string,
) (Activation, error) {
	if len(conditions) == 0 {
		return Activation{}, fmt.Errorf(
			"%s: conditional rules require activation.when",
			path,
		)
	}
	cleaned, err := cleanList(
		path,
		"activation.when",
		conditions,
		true,
	)
	if err != nil {
		return Activation{}, err
	}
	return Activation{
		Mode: ModeConditional,
		When: cleaned,
	}, nil
}

func cleanList(
	path, field string,
	values []string,
	required bool,
) ([]string, error) {
	if required && len(values) == 0 {
		return nil, fmt.Errorf("%s: %s must not be empty", path, field)
	}
	cleaned := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			return nil, fmt.Errorf(
				"%s: %s contains an empty value",
				path,
				field,
			)
		}
		cleaned = append(cleaned, value)
	}
	return cleaned, nil
}
