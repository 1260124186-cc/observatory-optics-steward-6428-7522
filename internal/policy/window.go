package policy

import (
	"fmt"
	"observatory-optics-steward/internal/domain"
	"time"
)

func Overlaps(aStart, aEnd, bStart, bEnd time.Time) bool {
	return aStart.Before(bEnd) && bStart.Before(aEnd)
}
func ValidateWindow(start, end time.Time) error {
	if start.IsZero() || end.IsZero() {
		return fmt.Errorf("maintenance window is required")
	}
	if !end.After(start) {
		return fmt.Errorf("maintenance window must end after it starts")
	}
	if end.Sub(start) < 15*time.Minute {
		return fmt.Errorf("maintenance window must last at least fifteen minutes")
	}
	if end.Sub(start) > 12*time.Hour {
		return fmt.Errorf("maintenance window must not exceed twelve hours")
	}
	return nil
}
func Conflicts(candidate domain.MaintenancePlan, existing []domain.MaintenancePlan) bool {
	for _, p := range existing {
		if p.InstrumentID == candidate.InstrumentID && !domain.IsTerminalPlan(p.State) && Overlaps(candidate.WindowStart, candidate.WindowEnd, p.WindowStart, p.WindowEnd) {
			return true
		}
	}
	return false
}
