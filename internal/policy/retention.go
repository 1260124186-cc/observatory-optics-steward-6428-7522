package policy

import (
	"observatory-optics-steward/internal/domain"
	"time"
)

func CalibrationDue(i domain.Instrument, now time.Time) bool {
	return !i.CalibrationDue.IsZero() && !i.CalibrationDue.After(now) && i.LastInspection.IsZero()
}
func KeepNote(notes []string, note string, limit int) []string {
	if note == "" {
		return notes
	}
	notes = append(notes, note)
	if len(notes) > limit {
		return append([]string(nil), notes[len(notes)-limit:]...)
	}
	return notes
}
func RecentInspection(i domain.Instrument, now time.Time) bool {
	return !i.LastInspection.IsZero() && now.Sub(i.LastInspection) <= 30*24*time.Hour
}
func StalePlan(p domain.MaintenancePlan, now time.Time) bool {
	return p.State == domain.PlanPlanned && p.WindowEnd.Before(now)
}
