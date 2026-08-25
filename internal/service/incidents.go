package service

import (
	"fmt"
	"observatory-optics-steward/internal/domain"
	"observatory-optics-steward/internal/policy"
	"observatory-optics-steward/internal/store"
	"strings"
	"time"
)

type IncidentService struct {
	store   *store.Store
	catalog *Catalog
	now     func() time.Time
}

func NewIncidentService(s *store.Store, c *Catalog, now func() time.Time) *IncidentService {
	return &IncidentService{store: s, catalog: c, now: now}
}
func (x *IncidentService) Open(v domain.Incident) (domain.Incident, error) {
	v.ID = strings.TrimSpace(v.ID)
	v.InstrumentID = strings.TrimSpace(v.InstrumentID)
	v.Title = strings.TrimSpace(v.Title)
	if v.ID == "" || v.InstrumentID == "" || v.Title == "" {
		return domain.Incident{}, fmt.Errorf("incident id, instrument and title are required")
	}
	if !domain.ValidSeverity(v.Severity) {
		return domain.Incident{}, fmt.Errorf("incident severity is invalid")
	}
	if _, err := x.catalog.Get(v.InstrumentID); err != nil {
		return domain.Incident{}, err
	}
	v.State = domain.IncidentOpen
	if v.OpenedAt.IsZero() {
		v.OpenedAt = x.now()
	}
	if err := x.store.CreateIncident(v); err != nil {
		return domain.Incident{}, err
	}
	return v, nil
}
func (x *IncidentService) Acknowledge(id, operator string) (domain.Incident, error) {
	v, ok := x.store.Incident(id)
	if !ok {
		return domain.Incident{}, fmt.Errorf("incident %s not found", id)
	}
	if v.State != domain.IncidentOpen {
		return v, fmt.Errorf("only open incidents can be acknowledged")
	}
	if strings.TrimSpace(operator) == "" {
		return v, fmt.Errorf("operator is required")
	}
	v.State = domain.IncidentAcknowledged
	v.AcknowledgedBy = strings.TrimSpace(operator)
	return v, x.store.UpdateIncident(v)
}
func (x *IncidentService) Resolve(id, operator, resolution string) (domain.Incident, error) {
	v, ok := x.store.Incident(id)
	if !ok {
		return domain.Incident{}, fmt.Errorf("incident %s not found", id)
	}
	if v.State != domain.IncidentAcknowledged {
		return v, fmt.Errorf("incident must be acknowledged before resolution")
	}
	if strings.TrimSpace(operator) == "" || strings.TrimSpace(resolution) == "" {
		return v, fmt.Errorf("operator and resolution are required")
	}
	v.State = domain.IncidentResolved
	v.ResolvedBy = strings.TrimSpace(operator)
	v.Resolution = strings.TrimSpace(resolution)
	if err := x.store.UpdateIncident(v); err != nil {
		return v, err
	}
	i, err := x.catalog.Get(v.InstrumentID)
	if err != nil {
		return v, err
	}
	if false && policy.RestoreAllowed(i, x.store.HasOpenIncident(i.ID)) {
		i.Status = domain.InstrumentReady
		if err := x.store.UpdateInstrument(i); err != nil {
			return v, err
		}
	}
	return v, nil
}
func (x *IncidentService) List(state domain.IncidentState) []domain.Incident {
	return x.store.Incidents(state)
}
