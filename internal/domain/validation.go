package domain

import (
	"fmt"
	"strings"
	"time"
)

func ValidateInstrument(v Instrument) error {
	if strings.TrimSpace(v.ID) == "" {
		return fmt.Errorf("instrument id is required")
	}
	if strings.TrimSpace(v.Name) == "" {
		return fmt.Errorf("instrument name is required")
	}
	if strings.TrimSpace(v.Zone) == "" {
		return fmt.Errorf("instrument zone is required")
	}
	if strings.TrimSpace(v.Kind) == "" {
		return fmt.Errorf("instrument kind is required")
	}
	return nil
}
func ValidatePlan(v MaintenancePlan) error {
	if strings.TrimSpace(v.ID) == "" || strings.TrimSpace(v.InstrumentID) == "" {
		return fmt.Errorf("plan and instrument ids are required")
	}
	if strings.TrimSpace(v.Technician) == "" {
		return fmt.Errorf("technician is required")
	}
	if v.WindowStart.IsZero() || v.WindowEnd.IsZero() || !v.WindowEnd.After(v.WindowStart) {
		return fmt.Errorf("plan window is invalid")
	}
	if v.WindowEnd.Sub(v.WindowStart) > 12*time.Hour {
		return fmt.Errorf("plan window exceeds twelve hours")
	}
	return nil
}
func ValidateInspection(v Inspection) error {
	if strings.TrimSpace(v.ID) == "" || strings.TrimSpace(v.InstrumentID) == "" {
		return fmt.Errorf("inspection and instrument ids are required")
	}
	if strings.TrimSpace(v.Inspector) == "" || strings.TrimSpace(v.Result) == "" {
		return fmt.Errorf("inspector and result are required")
	}
	if !ValidSeverity(v.Severity) {
		return fmt.Errorf("inspection severity is invalid")
	}
	return nil
}
func ValidSeverity(v Severity) bool {
	return v == SeverityInfo || v == SeverityMinor || v == SeverityMajor || v == SeverityCritical
}
func IsBlocking(v Severity) bool { return v == SeverityMajor || v == SeverityCritical }
