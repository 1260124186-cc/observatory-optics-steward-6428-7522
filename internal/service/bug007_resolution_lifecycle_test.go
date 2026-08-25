package service_test

import (
	"testing"
	"time"

	"observatory-optics-steward/internal/app"
	"observatory-optics-steward/internal/domain"
)

func TestResolvedIncidentRestoresOperationalAvailability(t *testing.T) {
	now := time.Date(2026, 8, 25, 12, 0, 0, 0, time.UTC)
	a := app.New(func() time.Time { return now })
	if _, err := a.Catalog.Register(domain.Instrument{ID: "filter-resolution", Name: "Filter wheel", Zone: "dome-b", Kind: "filter"}); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Inspections.Record(domain.Inspection{ID: "inspect-resolution", InstrumentID: "filter-resolution", Inspector: "rui", Result: "coating offset", Severity: domain.SeverityMajor, Detail: "needs review"}); err != nil {
		t.Fatal(err)
	}
	incidentID := "incident-inspect-resolution"
	if _, err := a.Incidents.Acknowledge(incidentID, "rui"); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Incidents.Resolve(incidentID, "rui", "coating alignment verified"); err != nil {
		t.Fatal(err)
	}
	instrument, err := a.LookupInstrument("filter-resolution")
	if err != nil {
		t.Fatal(err)
	}
	if instrument.Status != domain.InstrumentReady {
		t.Fatalf("status=%s, want ready after resolution", instrument.Status)
	}
	if got := a.Summary.Build().OpenIncidents; got != 0 {
		t.Fatalf("open incidents=%d, want 0", got)
	}
	if _, err := a.Catalog.Retire("filter-resolution", "service life complete"); err != nil {
		t.Fatalf("resolved incident must not block later lifecycle action: %v", err)
	}
}

func TestAcknowledgedIncidentRemainsOutstanding(t *testing.T) {
	now := time.Date(2026, 8, 25, 12, 0, 0, 0, time.UTC)
	a := app.New(func() time.Time { return now })
	if _, err := a.Catalog.Register(domain.Instrument{ID: "filter-ack", Name: "Filter mount", Zone: "dome-b", Kind: "filter"}); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Inspections.Record(domain.Inspection{ID: "inspect-ack", InstrumentID: "filter-ack", Inspector: "rui", Result: "coating offset", Severity: domain.SeverityMajor, Detail: "pending"}); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Incidents.Acknowledge("incident-inspect-ack", "rui"); err != nil {
		t.Fatal(err)
	}
	if got := a.Summary.Build().OpenIncidents; got != 1 {
		t.Fatalf("open incidents=%d, want acknowledged risk to remain outstanding", got)
	}
}
