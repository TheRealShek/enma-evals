package validate

import (
	"fmt"
	"strings"
	"unicode"

	"evaltask/model"
)

const maxLabelLen = 48

// NormalizeLabel validates and normalizes a single incident label.
func NormalizeLabel(raw string) (string, error) {
	if raw == "" {
		return "", fmt.Errorf("%w: label cannot be empty", model.ErrInvalidIncident)
	}

	if err := checkLabelChars(raw); err != nil {
		return "", err
	}

	cleaned := strings.ToLower(strings.TrimSpace(raw))
	if cleaned == "" {
		return "", fmt.Errorf("%w: label cannot be empty", model.ErrInvalidIncident)
	}

	if len(cleaned) > maxLabelLen {
		return "", fmt.Errorf("%w: label %q exceeds %d characters", model.ErrInvalidIncident, cleaned, maxLabelLen)
	}

	return cleaned, nil
}

// NormalizeLabels validates, normalizes, and deduplicates a slice of incident labels.
func NormalizeLabels(labels []string) ([]string, error) {
	if len(labels) == 0 {
		return nil, nil
	}

	seen := make(map[string]struct{}, len(labels))
	out := make([]string, 0, len(labels))

	for _, raw := range labels {
		norm, err := NormalizeLabel(raw)
		if err != nil {
			return nil, err
		}

		if _, exists := seen[norm]; exists {
			continue
		}

		seen[norm] = struct{}{}
		out = append(out, norm)
	}

	return out, nil
}

func checkLabelChars(s string) error {
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' || r == '_' || r == ':' {
			continue
		}

		return fmt.Errorf("%w: label %q contains invalid character %q", model.ErrInvalidIncident, s, r)
	}

	return nil
}
