package validate

import (
	"fmt"
	"strings"

	"evaltask/model"
)

// NormalizeSeverity validates and canonicalizes incident severity values.
func NormalizeSeverity(raw string) (model.Severity, error) {
	sev := model.Severity(strings.ToLower(strings.TrimSpace(raw)))
	switch sev {
	case model.SeveritySev1, model.SeveritySev2, model.SeveritySev3, model.SeveritySev4:
		return sev, nil
	default:
		return "", fmt.Errorf("%w: unsupported severity %q", model.ErrInvalidIncident, raw)
	}
}

// ValidateTitle ensures an incident has a concise non-empty title.
func ValidateTitle(raw string) (string, error) {
	title := strings.TrimSpace(raw)
	if title == "" {
		return "", fmt.Errorf("%w: title is required", model.ErrInvalidIncident)
	}

	if len(title) > 140 {
		return "", fmt.Errorf("%w: title exceeds 140 characters", model.ErrInvalidIncident)
	}

	return title, nil
}
