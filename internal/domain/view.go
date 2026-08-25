package domain

import (
	"sort"
	"strings"
	"time"
)

type InstrumentView struct {
	ID                string `json:"id"`
	Display           string `json:"display"`
	Zone              string `json:"zone"`
	Status            string `json:"status"`
	Calibration       string `json:"calibration"`
	InspectionAgeDays int    `json:"inspection_age_days"`
}

type PlanView struct {
	ID           string `json:"id"`
	InstrumentID string `json:"instrument_id"`
	Window       string `json:"window"`
	State        string `json:"state"`
	Technician   string `json:"technician"`
}

func ToInstrumentView(v Instrument, now time.Time) InstrumentView {
	age := -1
	if !v.LastInspection.IsZero() {
		age = int(now.Sub(v.LastInspection).Hours() / 24)
	}
	calibration := "unscheduled"
	if !v.CalibrationDue.IsZero() {
		calibration = v.CalibrationDue.UTC().Format(time.RFC3339)
	}
	return InstrumentView{ID: v.ID, Display: strings.TrimSpace(v.Name + " (" + v.Kind + ")"), Zone: v.Zone, Status: v.Status.String(), Calibration: calibration, InspectionAgeDays: age}
}
func ToPlanView(v MaintenancePlan) PlanView {
	return PlanView{ID: v.ID, InstrumentID: v.InstrumentID, Window: v.WindowStart.UTC().Format(time.RFC3339) + "/" + v.WindowEnd.UTC().Format(time.RFC3339), State: v.State.String(), Technician: v.Technician}
}
func SortInstruments(values []Instrument) {
	sort.Slice(values, func(i, j int) bool {
		if values[i].Zone == values[j].Zone {
			return values[i].ID < values[j].ID
		}
		return values[i].Zone < values[j].Zone
	})
}
func SortPlans(values []MaintenancePlan) {
	sort.Slice(values, func(i, j int) bool { return values[i].WindowStart.Before(values[j].WindowStart) })
}
func GroupInstrumentsByZone(values []Instrument) map[string][]Instrument {
	out := map[string][]Instrument{}
	for _, v := range values {
		out[v.Zone] = append(out[v.Zone], v)
	}
	for _, group := range out {
		SortInstruments(group)
	}
	return out
}
func NotesText(v Instrument) string          { return strings.Join(v.Notes, "; ") }
func ChecklistText(v MaintenancePlan) string { return strings.Join(v.Checklist, "; ") }
func HumanDuration(d time.Duration) string {
	if d <= 0 {
		return "0m"
	}
	if d%time.Hour == 0 {
		return d.String()
	}
	return d.Round(time.Minute).String()
}
