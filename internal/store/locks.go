package store

import "observatory-optics-steward/internal/domain"

func (s *Store) Snapshot() (map[string]domain.Instrument, map[string]domain.MaintenancePlan, map[string]domain.Incident) {
	is := map[string]domain.Instrument{}
	ps := map[string]domain.MaintenancePlan{}
	xs := map[string]domain.Incident{}
	s.WithRead(func() {
		for k, v := range s.instruments {
			is[k] = v
		}
		for k, v := range s.plans {
			ps[k] = v
		}
		for k, v := range s.incidents {
			xs[k] = v
		}
	})
	return is, ps, xs
}
func (s *Store) ReplaceInstrumentStatus(id string, status domain.InstrumentStatus) bool {
	changed := false
	s.WithWrite(func() {
		v, ok := s.instruments[id]
		if !ok {
			return
		}
		v.Status = status
		s.instruments[id] = v
		changed = true
	})
	return changed
}
