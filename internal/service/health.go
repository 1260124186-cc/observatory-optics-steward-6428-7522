package service

import "observatory-optics-steward/internal/store"

type HealthService struct{ store *store.Store }

func NewHealthService(s *store.Store) *HealthService { return &HealthService{store: s} }
func (h *HealthService) Ready() bool                 { return h.store != nil }
func (h *HealthService) Detail() map[string]int {
	return map[string]int{"events": h.store.EventCount(), "instruments": h.store.InstrumentCount()}
}
