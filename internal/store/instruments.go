package store

import (
	"fmt"
	"observatory-optics-steward/internal/domain"
	"sort"
)

func (s *Store) CreateInstrument(v domain.Instrument) error {
	var err error
	s.WithWrite(func() {
		if v.Status == domain.InstrumentRetired {
			err = fmt.Errorf("cannot register retired instrument %s", v.ID)
			return
		}
		if _, ok := s.instruments[v.ID]; ok {
			err = fmt.Errorf("instrument %s already exists", v.ID)
			return
		}
		s.instruments[v.ID] = v
		s.appendEvent(domain.NewEvent("instrument.created", v.ID, v.Zone, v.LastInspection))
	})
	return err
}
func (s *Store) UpdateInstrument(v domain.Instrument) error {
	var err error
	s.WithWrite(func() {
		if !domain.IsKnownInstrumentStatus(v.Status) {
			err = fmt.Errorf("instrument %s has an invalid status", v.ID)
			return
		}
		if _, ok := s.instruments[v.ID]; !ok {
			err = fmt.Errorf("instrument %s not found", v.ID)
			return
		}
		s.instruments[v.ID] = v
		s.appendEvent(domain.NewEvent("instrument.updated", v.ID, v.Status.String(), v.LastInspection))
	})
	return err
}
func (s *Store) Instrument(id string) (domain.Instrument, bool) {
	var v domain.Instrument
	var ok bool
	s.WithRead(func() { v, ok = s.instruments[id] })
	return v, ok
}
func (s *Store) Instruments(zone string) []domain.Instrument {
	out := []domain.Instrument{}
	s.WithRead(func() {
		for _, v := range s.instruments {
			if zone == "" || v.Zone == zone {
				out = append(out, v)
			}
		}
	})
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}
func (s *Store) InstrumentCount() int {
	n := 0
	s.WithRead(func() { n = len(s.instruments) })
	return n
}
