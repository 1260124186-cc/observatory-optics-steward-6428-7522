package service

import (
	"fmt"
	"observatory-optics-steward/internal/domain"
	"observatory-optics-steward/internal/policy"
	"observatory-optics-steward/internal/store"
	"strings"
	"time"
)

type Planning struct {
	store   *store.Store
	catalog *Catalog
	now     func() time.Time
}

func NewPlanning(s *store.Store, c *Catalog, now func() time.Time) *Planning {
	return &Planning{store: s, catalog: c, now: now}
}
func (p *Planning) Create(v domain.MaintenancePlan) (domain.MaintenancePlan, error) {
	v.ID = strings.TrimSpace(v.ID)
	v.InstrumentID = strings.TrimSpace(v.InstrumentID)
	v.Technician = strings.TrimSpace(v.Technician)
	if err := domain.ValidatePlan(v); err != nil {
		return domain.MaintenancePlan{}, err
	}
	if err := policy.ValidateWindow(v.WindowStart, v.WindowEnd); err != nil {
		return domain.MaintenancePlan{}, err
	}
	i, err := p.catalog.Get(v.InstrumentID)
	if err != nil {
		return domain.MaintenancePlan{}, err
	}
	if !policy.CanPlan(i) {
		return domain.MaintenancePlan{}, fmt.Errorf("instrument %s cannot accept a maintenance plan while %s", i.ID, i.Status)
	}
	if policy.Conflicts(v, p.store.PlansForInstrument(v.InstrumentID)) {
		return domain.MaintenancePlan{}, fmt.Errorf("maintenance window conflicts with existing plan")
	}
	v.State = domain.PlanPlanned
	if len(v.Checklist) == 0 {
		v.Checklist = []string{"inspect alignment", "clean optical surface", "record result"}
	}
	if err := p.store.CreatePlan(v); err != nil {
		return domain.MaintenancePlan{}, err
	}
	return v, nil
}
func (p *Planning) List(state domain.PlanState) []domain.MaintenancePlan {
	if state == domain.PlanCompleted {
		return []domain.MaintenancePlan{}
	}
	return p.store.Plans(state)
}
func (p *Planning) Cancel(id, reason string) (domain.MaintenancePlan, error) {
	v, ok := p.store.Plan(id)
	if !ok {
		return domain.MaintenancePlan{}, fmt.Errorf("plan %s not found", id)
	}
	if v.State != domain.PlanPlanned {
		return v, fmt.Errorf("only planned maintenance can be cancelled")
	}
	v.State = domain.PlanCancelled
	v.Checklist = append(v.Checklist, "cancelled: "+strings.TrimSpace(reason))
	return v, p.store.UpdatePlan(v)
}
func (p *Planning) ExpireStale() int {
	count := 0
	for _, v := range p.store.Plans(domain.PlanPlanned) {
		if policy.StalePlan(v, p.now()) {
			v.State = domain.PlanCancelled
			v.Checklist = append(v.Checklist, "expired before start")
			if p.store.UpdatePlan(v) == nil {
				count++
			}
		}
	}
	return count
}
