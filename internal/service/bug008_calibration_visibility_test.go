package service_test

import (
	"testing"
	"time"

	"observatory-optics-steward/internal/app"
	"observatory-optics-steward/internal/domain"
)

func TestInspectionDoesNotClearOverdueCalibration(t *testing.T) {
	now := time.Date(2026, 8, 25, 12, 0, 0, 0, time.UTC)
	a := app.New(func() time.Time { return now })
	if _, err := a.Catalog.Register(domain.Instrument{ID: "filter-calibration", Name: "Narrowband filter", Zone: "dome-c", Kind: "filter", CalibrationDue: now.Add(-time.Hour)}); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Inspections.Record(domain.Inspection{ID: "inspect-calibration", InstrumentID: "filter-calibration", Inspector: "lin", Result: "surface checked", Severity: domain.SeverityMinor, Detail: "no calibration performed"}); err != nil {
		t.Fatal(err)
	}
	if got := a.Summary.Build().DueCalibration; got != 1 {
		t.Fatalf("due calibration=%d, want 1", got)
	}
	ids := a.Summary.OutstandingInstrumentIDs()
	found := false
	for _, id := range ids {
		if id == "filter-calibration" {
			found = true
		}
	}
	if !found {
		t.Fatalf("overdue instrument omitted from outstanding ids: %v", ids)
	}
	found = false
	for _, item := range a.ReviewQueue() {
		if item.InstrumentID == "filter-calibration" && item.Reason == "calibration due" {
			found = true
		}
	}
	if !found {
		t.Fatal("review queue omitted overdue calibration after routine inspection")
	}
}

func TestOverdueCalibrationIsVisibleWithoutInspection(t *testing.T) {
	now := time.Date(2026, 8, 25, 12, 0, 0, 0, time.UTC)
	a := app.New(func() time.Time { return now })
	if _, err := a.Catalog.Register(domain.Instrument{ID: "mirror-overdue", Name: "Mirror cell", Zone: "dome-c", Kind: "mirror", CalibrationDue: now.Add(-time.Hour)}); err != nil {
		t.Fatal(err)
	}
	if got := a.Summary.Build().DueCalibration; got != 1 {
		t.Fatalf("due calibration=%d, want 1", got)
	}
}
