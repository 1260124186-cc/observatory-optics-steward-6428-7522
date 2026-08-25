package store

import (
	"observatory-optics-steward/internal/domain"
	"sync"
)

type Store struct {
	mu          sync.RWMutex
	instruments map[string]domain.Instrument
	plans       map[string]domain.MaintenancePlan
	inspections map[string]domain.Inspection
	incidents   map[string]domain.Incident
	events      []domain.Event
}

func New() *Store {
	return &Store{instruments: map[string]domain.Instrument{}, plans: map[string]domain.MaintenancePlan{}, inspections: map[string]domain.Inspection{}, incidents: map[string]domain.Incident{}}
}
func (s *Store) WithWrite(fn func()) { s.mu.Lock(); defer s.mu.Unlock(); fn() }
func (s *Store) WithRead(fn func())  { s.mu.RLock(); defer s.mu.RUnlock(); fn() }
func (s *Store) appendEvent(e domain.Event) {
	s.events = append(s.events, e)
	if len(s.events) > 500 {
		s.events = append([]domain.Event(nil), s.events[len(s.events)-500:]...)
	}
}
