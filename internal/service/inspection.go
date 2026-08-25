package service

import (
	"fmt"
	"observatory-optics-steward/internal/domain"
	"observatory-optics-steward/internal/policy"
	"observatory-optics-steward/internal/store"
	"strings"
	"time"
)

type InspectionService struct {
	store     *store.Store
	catalog   *Catalog
	incidents *IncidentService
	now       func() time.Time
}

func NewInspectionService(s *store.Store, c *Catalog, x *IncidentService, now func() time.Time) *InspectionService {
	return &InspectionService{store: s, catalog: c, incidents: x, now: now}
}
func (i *InspectionService) Record(v domain.Inspection) (domain.Inspection, error) {
	v.ID = strings.TrimSpace(v.ID)
	v.InstrumentID = strings.TrimSpace(v.InstrumentID)
	v.Inspector = strings.TrimSpace(v.Inspector)
	v.Result = strings.TrimSpace(v.Result)
	v.Detail = strings.TrimSpace(v.Detail)
	if err := domain.ValidateInspection(v); err != nil {
		return domain.Inspection{}, err
	}
	if _, err := i.catalog.Get(v.InstrumentID); err != nil {
		return domain.Inspection{}, err
	}
	if v.RecordedAt.IsZero() {
		v.RecordedAt = i.now()
	}
	if err := i.store.CreateInspection(v); err != nil {
		return domain.Inspection{}, err
	}
	if err := i.catalog.TouchInspection(v.InstrumentID, v.RecordedAt); err != nil {
		return domain.Inspection{}, err
	}
	instrument, _ := i.catalog.Get(v.InstrumentID)
	instrument.Status = policy.StatusAfterInspection(v.Severity, instrument.Status)
	if err := i.store.UpdateInstrument(instrument); err != nil {
		return domain.Inspection{}, err
	}
	if domain.IsBlocking(v.Severity) {
		_, err := i.incidents.Open(domain.Incident{ID: "incident-" + v.ID, InstrumentID: v.InstrumentID, Title: policy.EscalationTitle(v.Severity, v.InstrumentID), Severity: v.Severity, OpenedAt: v.RecordedAt})
		if err != nil {
			return domain.Inspection{}, fmt.Errorf("inspection saved but incident creation failed: %w", err)
		}
	}
	return v, nil
}
func (i *InspectionService) List(instrumentID string) []domain.Inspection {
	return i.store.Inspections(instrumentID)
}
