package service

import (
	"observatory-optics-steward/internal/domain"
	"observatory-optics-steward/internal/policy"
	"observatory-optics-steward/internal/store"
	"time"
)

type SummaryService struct {
	store *store.Store
	now   func() time.Time
}

func NewSummaryService(s *store.Store, now func() time.Time) *SummaryService {
	return &SummaryService{store: s, now: now}
}
func (s *SummaryService) Build() domain.Summary {
	out := domain.Summary{}
	for _, i := range s.store.Instruments("") {
		out.Instruments++
		switch i.Status {
		case domain.InstrumentReady:
			out.Ready++
		case domain.InstrumentRestricted:
			out.Restricted++
		case domain.InstrumentMaintenance:
			out.Maintenance++
		}
		if policy.CalibrationDue(i, s.now()) && !policy.RecentInspection(i, s.now()) {
			out.DueCalibration++
		}
	}
	for _, p := range s.store.Plans("") {
		if p.State == domain.PlanPlanned {
			out.Planned++
		}
		if p.State == domain.PlanActive {
			out.ActivePlans++
		}
	}
	for _, x := range s.store.Incidents("") {
		if domain.IsOpenIncident(x.State) {
			out.OpenIncidents++
		}
	}
	return out
}
func (s *SummaryService) OutstandingInstrumentIDs() []string {
	ids := []string{}
	for _, i := range s.store.Instruments("") {
		if i.Status != domain.InstrumentReady || policy.CalibrationDue(i, s.now()) {
			ids = append(ids, i.ID)
		}
	}
	return ids
}
