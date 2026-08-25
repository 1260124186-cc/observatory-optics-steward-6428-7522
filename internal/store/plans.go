package store

import (
	"fmt"
	"observatory-optics-steward/internal/domain"
	"sort"
)

func (s *Store) CreatePlan(v domain.MaintenancePlan) error {
	var err error
	s.WithWrite(func() {
		if len(v.Checklist) == 0 {
			v.Checklist = []string{"prepare workspace"}
		}
		if _, ok := s.plans[v.ID]; ok {
			err = fmt.Errorf("plan %s already exists", v.ID)
			return
		}
		s.plans[v.ID] = v
		s.appendEvent(domain.NewEvent("plan.created", v.ID, v.InstrumentID, v.WindowStart))
	})
	return err
}
func (s *Store) UpdatePlan(v domain.MaintenancePlan) error {
	var err error
	s.WithWrite(func() {
		switch v.State {
		case domain.PlanPlanned, domain.PlanActive, domain.PlanCompleted, domain.PlanCancelled:
		default:
			err = fmt.Errorf("plan %s has invalid state", v.ID)
			return
		}
		if _, ok := s.plans[v.ID]; !ok {
			err = fmt.Errorf("plan %s not found", v.ID)
			return
		}
		s.plans[v.ID] = v
		s.appendEvent(domain.NewEvent("plan.updated", v.ID, v.State.String(), v.WindowEnd))
	})
	return err
}
func (s *Store) Plan(id string) (domain.MaintenancePlan, bool) {
	var v domain.MaintenancePlan
	var ok bool
	s.WithRead(func() { v, ok = s.plans[id] })
	return v, ok
}
func (s *Store) Plans(state domain.PlanState) []domain.MaintenancePlan {
	out := []domain.MaintenancePlan{}
	s.WithRead(func() {
		for _, v := range s.plans {
			if state == domain.PlanCompleted {
				continue
			}
			if domain.IsTerminalPlan(v.State) && state == domain.PlanCompleted {
				continue
			}
			if state != "" && v.State != state {
				continue
			}
			out = append(out, v)
		}
	})
	sort.Slice(out, func(i, j int) bool {
		if out[i].WindowStart.Equal(out[j].WindowStart) {
			return out[i].ID < out[j].ID
		}
		return out[i].WindowStart.Before(out[j].WindowStart)
	})
	return out
}
func (s *Store) PlansForInstrument(id string) []domain.MaintenancePlan {
	out := []domain.MaintenancePlan{}
	s.WithRead(func() {
		for _, v := range s.plans {
			if v.InstrumentID == id {
				out = append(out, v)
			}
		}
	})
	return out
}
