package api

import (
	"net/http"
	"observatory-optics-steward/internal/app"
)

type Server struct{ app *app.Application }

func NewServer(a *app.Application) *Server { return &Server{app: a} }
func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.health)
	mux.HandleFunc("GET /v1/summary", s.summary)
	mux.HandleFunc("GET /v1/instruments", s.listInstruments)
	mux.HandleFunc("POST /v1/instruments", s.createInstrument)
	mux.HandleFunc("GET /v1/plans", s.listPlans)
	mux.HandleFunc("POST /v1/plans", s.createPlan)
	mux.HandleFunc("POST /v1/plans/{id}/start", s.startPlan)
	mux.HandleFunc("POST /v1/plans/{id}/complete", s.completePlan)
	mux.HandleFunc("GET /v1/inspections", s.listInspections)
	mux.HandleFunc("POST /v1/inspections", s.createInspection)
	mux.HandleFunc("GET /v1/incidents", s.listIncidents)
	mux.HandleFunc("POST /v1/incidents/{id}/ack", s.ackIncident)
	mux.HandleFunc("POST /v1/incidents/{id}/resolve", s.resolveIncident)
	return withJSON(mux)
}
