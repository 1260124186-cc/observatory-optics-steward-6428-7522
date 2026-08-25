package service

import (
	"fmt"
	"observatory-optics-steward/internal/domain"
	"observatory-optics-steward/internal/policy"
	"observatory-optics-steward/internal/store"
	"time"
)

type Dispatch struct {
	store   *store.Store
	catalog *Catalog
	now     func() time.Time
}

func NewDispatch(s *store.Store, c *Catalog, now func() time.Time) *Dispatch {
	return &Dispatch{store: s, catalog: c, now: now}
}
func (d *Dispatch) Start(id string) (domain.MaintenancePlan, error) {
	p, ok := d.store.Plan(id)
	if !ok {
		return domain.MaintenancePlan{}, fmt.Errorf("plan %s not found", id)
	}
	i, err := d.catalog.Get(p.InstrumentID)
	if err != nil {
		return p, err
	}
	if !policy.CanStartPlan(p, i) {
		return p, fmt.Errorf("plan %s cannot be started", id)
	}
	p.State = domain.PlanActive
	i.Status = domain.InstrumentMaintenance
	if err := d.store.UpdatePlan(p); err != nil {
		return p, err
	}
	if err := d.store.UpdateInstrument(i); err != nil {
		return p, err
	}
	return p, nil
}
func (d *Dispatch) Complete(id string) (domain.MaintenancePlan, error) {
	p, ok := d.store.Plan(id)
	if !ok {
		return domain.MaintenancePlan{}, fmt.Errorf("plan %s not found", id)
	}
	if p.State != domain.PlanActive {
		return p, fmt.Errorf("only active maintenance can be completed")
	}
	i, err := d.catalog.Get(p.InstrumentID)
	if err != nil {
		return p, err
	}
	p.State = domain.PlanCompleted
	p.CompletedAt = d.now()
	i.Status = policy.StatusAfterCompletion(d.store.HasOpenIncident(i.ID))
	if err := d.store.UpdatePlan(p); err != nil {
		return p, err
	}
	if err := d.store.UpdateInstrument(i); err != nil {
		return p, err
	}
	return p, nil
}
func (d *Dispatch) ActiveForInstrument(instrumentID string) bool {
	for _, p := range d.store.Plans(domain.PlanActive) {
		if p.InstrumentID == instrumentID {
			return true
		}
	}
	return false
}
