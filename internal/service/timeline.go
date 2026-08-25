package service

import (
	"observatory-optics-steward/internal/domain"
	"observatory-optics-steward/internal/store"
	"sort"
)

type TimelineService struct{ store *store.Store }

func NewTimelineService(s *store.Store) *TimelineService { return &TimelineService{store: s} }
func (t *TimelineService) Recent(limit int) []domain.Event {
	events := t.store.Events(limit)
	sort.SliceStable(events, func(i, j int) bool { return events[i].At.Before(events[j].At) })
	return events
}
func (t *TimelineService) BySubject(subject string, limit int) []domain.Event {
	out := []domain.Event{}
	for _, event := range t.store.Events(0) {
		if event.Subject == subject {
			out = append(out, event)
		}
	}
	if limit > 0 && len(out) > limit {
		return out[len(out)-limit:]
	}
	return out
}
func (t *TimelineService) Kinds(limit int) map[string]int {
	out := map[string]int{}
	for _, event := range t.store.Events(limit) {
		out[event.Kind]++
	}
	return out
}
func (t *TimelineService) LatestDetail(subject string) string {
	events := t.BySubject(subject, 1)
	if len(events) == 0 {
		return ""
	}
	return events[len(events)-1].Detail
}
