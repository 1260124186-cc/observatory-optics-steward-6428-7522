package service_test

import (
	"observatory-optics-steward/internal/app"
	"observatory-optics-steward/internal/domain"
	"testing"
	"time"
)

func TestInspectionCreatesRestrictingIncident(t *testing.T) {
	now := time.Date(2026, 8, 25, 9, 0, 0, 0, time.UTC)
	a := app.New(func() time.Time { return now })
	_, err := a.Catalog.Register(domain.Instrument{ID: "camera-a", Name: "Guide camera", Zone: "dome", Kind: "camera"})
	if err != nil {
		t.Fatal(err)
	}
	_, err = a.Inspections.Record(domain.Inspection{ID: "x-1", InstrumentID: "camera-a", Inspector: "kai", Result: "focus drift", Severity: domain.SeverityMajor})
	if err != nil {
		t.Fatal(err)
	}
	i, err := a.LookupInstrument("camera-a")
	if err != nil {
		t.Fatal(err)
	}
	if i.Status != domain.InstrumentRestricted {
		t.Fatalf("status=%s", i.Status)
	}
	if got := len(a.Incidents.List(domain.IncidentOpen)); got != 1 {
		t.Fatalf("open incidents=%d", got)
	}
}
