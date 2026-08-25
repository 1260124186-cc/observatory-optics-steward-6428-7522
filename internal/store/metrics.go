package store

import "observatory-optics-steward/internal/domain"

type Metrics struct {
	Instruments int `json:"instruments"`
	Plans       int `json:"plans"`
	Inspections int `json:"inspections"`
	Incidents   int `json:"incidents"`
	Events      int `json:"events"`
	Ready       int `json:"ready"`
	Restricted  int `json:"restricted"`
}

func (s *Store) Metrics() Metrics {
	m := Metrics{}
	s.WithRead(func() {
		m.Instruments = len(s.instruments)
		m.Plans = len(s.plans)
		m.Inspections = len(s.inspections)
		m.Incidents = len(s.incidents)
		m.Events = len(s.events)
		for _, i := range s.instruments {
			if i.Status == domain.InstrumentReady {
				m.Ready++
			}
			if i.Status == domain.InstrumentRestricted {
				m.Restricted++
			}
		}
	})
	return m
}
func (s *Store) IncidentCount(state domain.IncidentState) int {
	count := 0
	s.WithRead(func() {
		for _, v := range s.incidents {
			if state == "" || v.State == state {
				count++
			}
		}
	})
	return count
}
func (s *Store) PlanCount(state domain.PlanState) int {
	count := 0
	s.WithRead(func() {
		for _, v := range s.plans {
			if state == "" || v.State == state {
				count++
			}
		}
	})
	return count
}
func (s *Store) InspectionCount(instrument string) int {
	count := 0
	s.WithRead(func() {
		for _, v := range s.inspections {
			if instrument == "" || v.InstrumentID == instrument {
				count++
			}
		}
	})
	return count
}
