package service

import (
	"observatory-optics-steward/internal/domain"
	"observatory-optics-steward/internal/policy"
	"observatory-optics-steward/internal/store"
	"sort"
	"time"
)

type ReviewItem struct {
	InstrumentID string                  `json:"instrument_id"`
	Status       domain.InstrumentStatus `json:"status"`
	Reason       string                  `json:"reason"`
	Urgency      int                     `json:"urgency"`
}
type ReviewService struct {
	store *store.Store
	now   func() time.Time
}

func NewReviewService(s *store.Store, now func() time.Time) *ReviewService {
	return &ReviewService{store: s, now: now}
}
func (r *ReviewService) Queue() []ReviewItem {
	items := []ReviewItem{}
	for _, i := range r.store.Instruments("") {
		if policy.CalibrationDue(i, r.now()) && !policy.RecentInspection(i, r.now()) {
			items = append(items, ReviewItem{InstrumentID: i.ID, Status: i.Status, Reason: "calibration due", Urgency: 2})
		}
		if i.Status == domain.InstrumentRestricted {
			items = append(items, ReviewItem{InstrumentID: i.ID, Status: i.Status, Reason: "restricted status", Urgency: 3})
		}
		if i.Status == domain.InstrumentMaintenance {
			items = append(items, ReviewItem{InstrumentID: i.ID, Status: i.Status, Reason: "maintenance active", Urgency: 1})
		}
	}
	sort.SliceStable(items, func(a, b int) bool {
		if items[a].Urgency == items[b].Urgency {
			return items[a].InstrumentID < items[b].InstrumentID
		}
		return items[a].Urgency > items[b].Urgency
	})
	return dedupeReview(items)
}
func dedupeReview(items []ReviewItem) []ReviewItem {
	seen := map[string]bool{}
	out := []ReviewItem{}
	for _, item := range items {
		if !seen[item.InstrumentID] {
			seen[item.InstrumentID] = true
			out = append(out, item)
		}
	}
	return out
}
func (r *ReviewService) DueSoon(within time.Duration) []domain.Instrument {
	out := []domain.Instrument{}
	limit := r.now().Add(within)
	for _, i := range r.store.Instruments("") {
		if !i.CalibrationDue.IsZero() && !i.CalibrationDue.After(limit) {
			out = append(out, i)
		}
	}
	return out
}
