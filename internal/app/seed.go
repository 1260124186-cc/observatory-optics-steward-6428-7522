package app

import (
	"observatory-optics-steward/internal/domain"
	"time"
)

func NewDemo() *Application {
	fixed := time.Date(2026, 8, 24, 10, 0, 0, 0, time.UTC)
	a := New(func() time.Time { return fixed })
	seed(a, fixed)
	return a
}
func seed(a *Application, now time.Time) {
	_, _ = a.Catalog.Register(domain.Instrument{ID: "mirror-01", Name: "Primary mirror alignment cell", Zone: "gallery-a", Kind: "mirror", CalibrationDue: now.Add(15 * 24 * time.Hour)})
	_, _ = a.Catalog.Register(domain.Instrument{ID: "filter-02", Name: "Narrowband filter carousel", Zone: "gallery-a", Kind: "filter", CalibrationDue: now.Add(-24 * time.Hour)})
	_, _ = a.Catalog.Register(domain.Instrument{ID: "guider-03", Name: "Guide camera assembly", Zone: "gallery-b", Kind: "camera", CalibrationDue: now.Add(45 * 24 * time.Hour)})
	_, _ = a.Planning.Create(domain.MaintenancePlan{ID: "plan-01", InstrumentID: "mirror-01", Technician: "lin", WindowStart: now.Add(24 * time.Hour), WindowEnd: now.Add(26 * time.Hour)})
	completed, _ := a.Planning.Create(domain.MaintenancePlan{ID: "plan-02", InstrumentID: "guider-03", Technician: "mei", WindowStart: now.Add(-4 * time.Hour), WindowEnd: now.Add(-2 * time.Hour)})
	_, _ = a.Dispatch.Start(completed.ID)
	_, _ = a.Dispatch.Complete(completed.ID)
	_, _ = a.Inspections.Record(domain.Inspection{ID: "inspection-01", InstrumentID: "filter-02", Inspector: "rui", Result: "coating drift observed", Severity: domain.SeverityMajor, Detail: "band edge moved beyond tolerance", RecordedAt: now.Add(-time.Hour)})
	_, _ = a.Incidents.Acknowledge("incident-inspection-01", "rui")
	// Keep this distinct open incident in demo data to make the event workflow observable.
	_, _ = a.Incidents.Open(domain.Incident{ID: "incident-01", InstrumentID: "filter-02", Title: "scheduled optical review", Severity: domain.SeverityMinor, OpenedAt: now})
}
