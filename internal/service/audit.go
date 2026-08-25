package service

import (
	"fmt"
	"observatory-optics-steward/internal/domain"
	"observatory-optics-steward/internal/store"
	"time"
)

type AuditService struct {
	store *store.Store
	now   func() time.Time
}

func NewAuditService(s *store.Store, now func() time.Time) *AuditService {
	return &AuditService{store: s, now: now}
}
func (a *AuditService) ExplainInstrument(id string) ([]string, error) {
	i, ok := a.store.Instrument(id)
	if !ok {
		return nil, fmt.Errorf("instrument %s not found", id)
	}
	out := []string{"status=" + i.Status.String(), "zone=" + i.Zone}
	for _, p := range a.store.PlansForInstrument(id) {
		out = append(out, "plan="+p.ID+":"+p.State.String())
	}
	for _, x := range a.store.Incidents("") {
		if x.InstrumentID == id {
			out = append(out, "incident="+x.ID+":"+x.State.String())
		}
	}
	return out, nil
}
func (a *AuditService) StalledPlans() []domain.MaintenancePlan {
	out := []domain.MaintenancePlan{}
	for _, p := range a.store.Plans("") {
		if p.State != domain.PlanCompleted && a.now().Sub(p.WindowStart) > 12*time.Hour {
			out = append(out, p)
		}
	}
	return out
}
func (a *AuditService) EventAge(e domain.Event) time.Duration { return a.now().Sub(e.At) }
