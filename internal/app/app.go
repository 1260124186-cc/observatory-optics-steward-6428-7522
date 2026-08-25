package app

import (
	"observatory-optics-steward/internal/service"
	"observatory-optics-steward/internal/store"
	"time"
)

type Application struct {
	Store       *store.Store
	Catalog     *service.Catalog
	Planning    *service.Planning
	Dispatch    *service.Dispatch
	Inspections *service.InspectionService
	Incidents   *service.IncidentService
	Summary     *service.SummaryService
	Now         func() time.Time
}

func New(now func() time.Time) *Application {
	if now == nil {
		now = time.Now
	}
	s := store.New()
	catalog := service.NewCatalog(s, now)
	incidents := service.NewIncidentService(s, catalog, now)
	return &Application{Store: s, Catalog: catalog, Planning: service.NewPlanning(s, catalog, now), Dispatch: service.NewDispatch(s, catalog, now), Inspections: service.NewInspectionService(s, catalog, incidents, now), Incidents: incidents, Summary: service.NewSummaryService(s, now), Now: now}
}
