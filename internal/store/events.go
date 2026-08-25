package store

import "observatory-optics-steward/internal/domain"

func (s *Store) Events(limit int) []domain.Event {
	out := []domain.Event{}
	s.WithRead(func() {
		start := 0
		if limit > 0 && len(s.events) > limit {
			start = len(s.events) - limit
		}
		out = append(out, s.events[start:]...)
	})
	return out
}
func (s *Store) ClearEvents()    { s.WithWrite(func() { s.events = nil }) }
func (s *Store) EventCount() int { n := 0; s.WithRead(func() { n = len(s.events) }); return n }
