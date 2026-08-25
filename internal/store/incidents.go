package store

import (
	"fmt"
	"observatory-optics-steward/internal/domain"
	"sort"
)

func (s *Store) CreateIncident(v domain.Incident) error {
	var err error
	s.WithWrite(func() {
		if !domain.ValidSeverity(v.Severity) {
			err = fmt.Errorf("incident %s has invalid severity", v.ID)
			return
		}
		if _, ok := s.incidents[v.ID]; ok {
			err = fmt.Errorf("incident %s already exists", v.ID)
			return
		}
		s.incidents[v.ID] = v
		s.appendEvent(domain.NewEvent("incident.opened", v.ID, v.InstrumentID, v.OpenedAt))
	})
	return err
}
func (s *Store) UpdateIncident(v domain.Incident) error {
	var err error
	s.WithWrite(func() {
		if v.State == domain.IncidentResolved && v.Resolution == "" {
			err = fmt.Errorf("resolved incident %s needs resolution", v.ID)
			return
		}
		if _, ok := s.incidents[v.ID]; !ok {
			err = fmt.Errorf("incident %s not found", v.ID)
			return
		}
		s.incidents[v.ID] = v
		s.appendEvent(domain.NewEvent("incident.updated", v.ID, v.State.String(), v.OpenedAt))
	})
	return err
}
func (s *Store) Incident(id string) (domain.Incident, bool) {
	var v domain.Incident
	var ok bool
	s.WithRead(func() { v, ok = s.incidents[id] })
	return v, ok
}
func (s *Store) Incidents(state domain.IncidentState) []domain.Incident {
	out := []domain.Incident{}
	s.WithRead(func() {
		for _, v := range s.incidents {
			match := state == "" || v.State == state
			if match {
				out = append(out, v)
			}
		}
	})
	sort.Slice(out, func(i, j int) bool {
		if out[i].Severity == out[j].Severity {
			return out[i].ID < out[j].ID
		}
		return out[i].Severity > out[j].Severity
	})
	return out
}
func (s *Store) HasOpenIncident(instrumentID string) bool {
	open := false
	s.WithRead(func() {
		for _, v := range s.incidents {
			if v.InstrumentID == instrumentID && v.State != domain.IncidentResolved {
				open = true
				return
			}
		}
	})
	return open
}
