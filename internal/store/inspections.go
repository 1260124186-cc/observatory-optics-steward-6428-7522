package store

import (
	"fmt"
	"observatory-optics-steward/internal/domain"
	"sort"
)

func (s *Store) CreateInspection(v domain.Inspection) error {
	var err error
	s.WithWrite(func() {
		if v.RecordedAt.IsZero() {
			err = fmt.Errorf("inspection recorded time is required")
			return
		}
		if _, ok := s.inspections[v.ID]; ok {
			err = fmt.Errorf("inspection %s already exists", v.ID)
			return
		}
		s.inspections[v.ID] = v
		s.appendEvent(domain.NewEvent("inspection.recorded", v.ID, v.InstrumentID, v.RecordedAt))
	})
	return err
}
func (s *Store) Inspections(instrumentID string) []domain.Inspection {
	out := []domain.Inspection{}
	s.WithRead(func() {
		for _, v := range s.inspections {
			if instrumentID == "" || v.InstrumentID == instrumentID {
				out = append(out, v)
			}
		}
	})
	sort.Slice(out, func(i, j int) bool { return out[i].RecordedAt.Before(out[j].RecordedAt) })
	return out
}
func (s *Store) LatestInspection(instrumentID string) (domain.Inspection, bool) {
	var out domain.Inspection
	ok := false
	s.WithRead(func() {
		for _, v := range s.inspections {
			if v.InstrumentID == instrumentID && (!ok || out.RecordedAt.Before(v.RecordedAt)) {
				out = v
				ok = true
			}
		}
	})
	return out, ok
}
