package service_test

import (
	"observatory-optics-steward/internal/app"
	"observatory-optics-steward/internal/domain"
	"testing"
	"time"
)

func TestPlanLifecycleRestoresReadyInstrument(t *testing.T) {
	now := time.Date(2026, 8, 24, 10, 0, 0, 0, time.UTC)
	a := app.New(func() time.Time { return now })
	_, err := a.Catalog.Register(domain.Instrument{ID: "m-1", Name: "Mirror", Zone: "north", Kind: "mirror"})
	if err != nil {
		t.Fatal(err)
	}
	p, err := a.Planning.Create(domain.MaintenancePlan{ID: "p-1", InstrumentID: "m-1", Technician: "kai", WindowStart: now.Add(time.Hour), WindowEnd: now.Add(2 * time.Hour)})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.StartPlan(p.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := a.CompletePlan(p.ID); err != nil {
		t.Fatal(err)
	}
	i, err := a.LookupInstrument("m-1")
	if err != nil {
		t.Fatal(err)
	}
	if i.Status != domain.InstrumentReady {
		t.Fatalf("status=%s", i.Status)
	}
}
func TestPlanningRejectsOverlap(t *testing.T) {
	now := time.Date(2026, 8, 24, 10, 0, 0, 0, time.UTC)
	a := app.New(func() time.Time { return now })
	_, _ = a.Catalog.Register(domain.Instrument{ID: "m-2", Name: "Filter", Zone: "south", Kind: "filter"})
	_, err := a.Planning.Create(domain.MaintenancePlan{ID: "p-2", InstrumentID: "m-2", Technician: "kai", WindowStart: now.Add(time.Hour), WindowEnd: now.Add(2 * time.Hour)})
	if err != nil {
		t.Fatal(err)
	}
	_, err = a.Planning.Create(domain.MaintenancePlan{ID: "p-3", InstrumentID: "m-2", Technician: "rui", WindowStart: now.Add(90 * time.Minute), WindowEnd: now.Add(3 * time.Hour)})
	if err == nil {
		t.Fatal("expected overlapping maintenance window to fail")
	}
}
