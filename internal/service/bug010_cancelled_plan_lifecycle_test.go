package service_test

import (
	"testing"
	"time"

	"observatory-optics-steward/internal/app"
	"observatory-optics-steward/internal/domain"
	"observatory-optics-steward/internal/service"
)

func TestCancelledMaintenanceLeavesNoSchedulingOrOperationalResidue(t *testing.T) {
	now := time.Date(2026, 8, 25, 12, 0, 0, 0, time.UTC)
	a := app.New(func() time.Time { return now })
	if _, err := a.Catalog.Register(domain.Instrument{ID: "spectro-cancel", Name: "Spectrograph slit assembly", Zone: "gallery-c", Kind: "spectrograph"}); err != nil {
		t.Fatal(err)
	}
	cancelled, err := a.Planning.Create(domain.MaintenancePlan{
		ID: "plan-cancelled", InstrumentID: "spectro-cancel", Technician: "mika",
		WindowStart: now.Add(-48 * time.Hour), WindowEnd: now.Add(-47 * time.Hour),
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.Planning.Cancel(cancelled.ID, "weather closure"); err != nil {
		t.Fatal(err)
	}
	planned := a.Planning.List(domain.PlanPlanned)
	for _, plan := range planned {
		if plan.ID == cancelled.ID {
			t.Errorf("cancelled plan %s leaked into planned query", cancelled.ID)
		}
	}
	if got := a.Summary.Build().Planned; got != 0 {
		t.Errorf("planned summary = %d after cancellation, want no planned residue", got)
	}
	stalled := service.NewAuditService(a.Store, a.Now).StalledPlans()
	for _, plan := range stalled {
		if plan.ID == cancelled.ID {
			t.Errorf("cancelled plan %s must not remain in stalled audit", cancelled.ID)
		}
	}
	if _, err := a.Planning.Create(domain.MaintenancePlan{
		ID: "plan-replacement", InstrumentID: "spectro-cancel", Technician: "mika",
		WindowStart: now.Add(-48 * time.Hour), WindowEnd: now.Add(-47 * time.Hour),
	}); err != nil {
		t.Errorf("cancelled window must no longer block a replacement: %v", err)
	}
}
