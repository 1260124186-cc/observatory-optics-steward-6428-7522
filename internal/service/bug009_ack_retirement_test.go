package service_test

import (
	"testing"
	"time"

	"observatory-optics-steward/internal/app"
	"observatory-optics-steward/internal/domain"
)

func TestAcknowledgedIncidentStillBlocksRetirement(t *testing.T) {
	now := time.Date(2026, 8, 25, 12, 0, 0, 0, time.UTC)
	a := app.New(func() time.Time { return now })
	if _, err := a.Catalog.Register(domain.Instrument{ID: "mirror-retirement", Name: "Secondary mirror", Zone: "dome-d", Kind: "mirror"}); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Inspections.Record(domain.Inspection{ID: "inspect-retirement", InstrumentID: "mirror-retirement", Inspector: "mei", Result: "alignment drift", Severity: domain.SeverityMajor, Detail: "resolution pending"}); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Incidents.Acknowledge("incident-inspect-retirement", "mei"); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Catalog.Retire("mirror-retirement", "decommission request"); err == nil {
		t.Fatal("acknowledged but unresolved incident must block retirement")
	}
	instrument, err := a.LookupInstrument("mirror-retirement")
	if err != nil {
		t.Fatal(err)
	}
	if instrument.Status == domain.InstrumentRetired {
		t.Fatalf("retirement bypassed unresolved incident: %+v", instrument)
	}
	if got := a.Summary.Build().OpenIncidents; got != 1 {
		t.Fatalf("open incidents=%d, want 1 while only acknowledged", got)
	}
}

func TestResolvedIncidentAllowsRetirement(t *testing.T) {
	now := time.Date(2026, 8, 25, 12, 0, 0, 0, time.UTC)
	a := app.New(func() time.Time { return now })
	if _, err := a.Catalog.Register(domain.Instrument{ID: "mirror-resolved", Name: "Relay mirror", Zone: "dome-d", Kind: "mirror"}); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Inspections.Record(domain.Inspection{ID: "inspect-resolved", InstrumentID: "mirror-resolved", Inspector: "mei", Result: "alignment drift", Severity: domain.SeverityMajor, Detail: "pending"}); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Incidents.Acknowledge("incident-inspect-resolved", "mei"); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Incidents.Resolve("incident-inspect-resolved", "mei", "alignment corrected"); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Catalog.Retire("mirror-resolved", "decommissioned"); err != nil {
		t.Fatalf("resolved incident should allow retirement: %v", err)
	}
}
