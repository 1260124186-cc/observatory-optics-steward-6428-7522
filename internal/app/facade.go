package app

import (
	"fmt"
	"observatory-optics-steward/internal/domain"
)

func (a *Application) Health() map[string]string {
	return map[string]string{"status": "ok", "service": "observatory-optics-steward"}
}
func (a *Application) StartPlan(id string) (domain.MaintenancePlan, error) {
	return a.Dispatch.Start(id)
}
func (a *Application) CompletePlan(id string) (domain.MaintenancePlan, error) {
	return a.Dispatch.Complete(id)
}
func (a *Application) AcknowledgeIncident(id, operator string) (domain.Incident, error) {
	return a.Incidents.Acknowledge(id, operator)
}
func (a *Application) ResolveIncident(id, operator, resolution string) (domain.Incident, error) {
	return a.Incidents.Resolve(id, operator, resolution)
}
func (a *Application) LookupInstrument(id string) (domain.Instrument, error) {
	v, err := a.Catalog.Get(id)
	if err != nil {
		return v, fmt.Errorf("lookup instrument: %w", err)
	}
	return v, nil
}
