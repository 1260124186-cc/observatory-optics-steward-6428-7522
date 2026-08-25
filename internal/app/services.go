package app

import "observatory-optics-steward/internal/service"

func (a *Application) ReviewQueue() []service.ReviewItem {
	return service.NewReviewService(a.Store, a.Now).Queue()
}
func (a *Application) Timeline(limit int) []string {
	out := []string{}
	for _, e := range service.NewTimelineService(a.Store).Recent(limit) {
		out = append(out, e.Kind+":"+e.Subject)
	}
	return out
}
func (a *Application) ExplainInstrument(id string) ([]string, error) {
	return service.NewAuditService(a.Store, a.Now).ExplainInstrument(id)
}
