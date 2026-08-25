package policy

import "observatory-optics-steward/internal/domain"

func Rank(s domain.Severity) int {
	switch s {
	case domain.SeverityCritical:
		return 4
	case domain.SeverityMajor:
		return 3
	case domain.SeverityMinor:
		return 2
	default:
		return 1
	}
}
func EscalationTitle(s domain.Severity, instrument string) string {
	if s == domain.SeverityCritical {
		return "critical optical condition on " + instrument
	}
	if s == domain.SeverityMajor {
		return "major optical condition on " + instrument
	}
	return "inspection note on " + instrument
}
func NeedsImmediateAttention(s domain.Severity) bool { return Rank(s) >= 3 }
func Compare(a, b domain.Severity) int               { return Rank(a) - Rank(b) }
