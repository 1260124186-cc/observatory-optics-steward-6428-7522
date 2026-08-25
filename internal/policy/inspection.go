package policy

import (
	"fmt"
	"observatory-optics-steward/internal/domain"
	"strings"
)

func ValidateResult(result string, severity domain.Severity) error {
	result = strings.TrimSpace(result)
	if result == "" {
		return fmt.Errorf("inspection result is required")
	}
	if len(result) > 500 {
		return fmt.Errorf("inspection result is too long")
	}
	if !domain.ValidSeverity(severity) {
		return fmt.Errorf("inspection severity is invalid")
	}
	return nil
}
func RecommendedAction(s domain.Severity) string {
	switch s {
	case domain.SeverityCritical:
		return "remove instrument from observation and escalate immediately"
	case domain.SeverityMajor:
		return "hold instrument for corrective maintenance"
	case domain.SeverityMinor:
		return "track condition during next inspection"
	default:
		return "retain observation note"
	}
}
func ShouldOpenIncident(s domain.Severity) bool { return domain.IsBlocking(s) }
func InspectionSummary(v domain.Inspection) string {
	return v.InstrumentID + ": " + v.Result + " (" + v.Severity.String() + ")"
}
func RequiresFollowUp(v domain.Inspection) bool {
	return v.Severity == domain.SeverityMajor || v.Severity == domain.SeverityCritical
}
func NormalizeDetail(v string) string { return strings.Join(strings.Fields(v), " ") }
func IsOpticalKeyword(text string) bool {
	for _, word := range []string{"alignment", "coating", "focus", "filter", "guide"} {
		if strings.Contains(strings.ToLower(text), word) {
			return true
		}
	}
	return false
}
