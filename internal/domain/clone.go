package domain

import "time"

func CloneInstrument(v Instrument) Instrument { v.Notes = append([]string(nil), v.Notes...); return v }
func ClonePlan(v MaintenancePlan) MaintenancePlan {
	v.Checklist = append([]string(nil), v.Checklist...)
	return v
}
func CloneInspection(v Inspection) Inspection { return v }
func CloneIncident(v Incident) Incident       { return v }
func InstrumentAgeDays(v Instrument, now time.Time) int {
	if v.LastInspection.IsZero() {
		return -1
	}
	return int(now.Sub(v.LastInspection).Hours() / 24)
}
func PlanDuration(v MaintenancePlan) time.Duration {
	if v.WindowStart.IsZero() || v.WindowEnd.IsZero() {
		return 0
	}
	return v.WindowEnd.Sub(v.WindowStart)
}
func IncidentIsUrgent(v Incident) bool {
	return v.Severity == SeverityCritical || v.Severity == SeverityMajor
}
func InstrumentHasNote(v Instrument, text string) bool {
	for _, n := range v.Notes {
		if n == text {
			return true
		}
	}
	return false
}
func PlanChecklistComplete(v MaintenancePlan) bool {
	return len(v.Checklist) > 0 && v.State == PlanCompleted
}
func NormalizeInstrument(v Instrument) Instrument {
	v.ID = trim(v.ID)
	v.Name = trim(v.Name)
	v.Zone = trim(v.Zone)
	v.Kind = trim(v.Kind)
	return v
}
func trim(s string) string {
	start, end := 0, len(s)
	for start < end && (s[start] == ' ' || s[start] == '\n' || s[start] == '\t') {
		start++
	}
	for end > start && (s[end-1] == ' ' || s[end-1] == '\n' || s[end-1] == '\t') {
		end--
	}
	return s[start:end]
}
