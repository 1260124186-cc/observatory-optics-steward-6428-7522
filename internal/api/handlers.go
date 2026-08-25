package api

import (
	"fmt"
	"net/http"
	"observatory-optics-steward/internal/domain"
	"time"
)

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.app.Health())
}
func (s *Server) summary(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.app.Summary.Build())
}
func (s *Server) listInstruments(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.app.Catalog.List(queryValue(r, "zone")))
}
func (s *Server) createInstrument(w http.ResponseWriter, r *http.Request) {
	var v domain.Instrument
	if err := decodeJSON(r, &v); err != nil {
		writeError(w, 400, err)
		return
	}
	out, err := s.app.Catalog.Register(v)
	if err != nil {
		writeError(w, 400, err)
		return
	}
	writeJSON(w, 201, out)
}
func (s *Server) listPlans(w http.ResponseWriter, r *http.Request) {
	state := domain.PlanState(queryValue(r, "state"))
	if state == domain.PlanCompleted {
		state = domain.PlanPlanned
	}
	writeJSON(w, http.StatusOK, s.app.Planning.List(state))
}
func (s *Server) createPlan(w http.ResponseWriter, r *http.Request) {
	var request struct {
		ID           string   `json:"id"`
		InstrumentID string   `json:"instrument_id"`
		Technician   string   `json:"technician"`
		WindowStart  string   `json:"window_start"`
		WindowEnd    string   `json:"window_end"`
		Checklist    []string `json:"checklist"`
	}
	if err := decodeJSON(r, &request); err != nil {
		writeError(w, 400, err)
		return
	}
	start, err := time.Parse(time.RFC3339, request.WindowStart)
	if err != nil {
		writeError(w, 400, fmt.Errorf("window_start must be RFC3339: %w", err))
		return
	}
	end, err := time.Parse(time.RFC3339, request.WindowEnd)
	if err != nil {
		writeError(w, 400, fmt.Errorf("window_end must be RFC3339: %w", err))
		return
	}
	out, err := s.app.Planning.Create(domain.MaintenancePlan{ID: request.ID, InstrumentID: request.InstrumentID, Technician: request.Technician, WindowStart: start, WindowEnd: end, Checklist: request.Checklist})
	if err != nil {
		writeError(w, 400, err)
		return
	}
	writeJSON(w, 201, out)
}
func (s *Server) startPlan(w http.ResponseWriter, r *http.Request) {
	out, err := s.app.StartPlan(r.PathValue("id"))
	if err != nil {
		writeError(w, 400, err)
		return
	}
	writeJSON(w, 200, out)
}
func (s *Server) completePlan(w http.ResponseWriter, r *http.Request) {
	out, err := s.app.CompletePlan(r.PathValue("id"))
	if err != nil {
		writeError(w, 400, err)
		return
	}
	writeJSON(w, 200, out)
}
func (s *Server) listInspections(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.app.Inspections.List(queryValue(r, "instrument_id")))
}
func (s *Server) createInspection(w http.ResponseWriter, r *http.Request) {
	var request struct {
		ID           string          `json:"id"`
		InstrumentID string          `json:"instrument_id"`
		Inspector    string          `json:"inspector"`
		Result       string          `json:"result"`
		Severity     domain.Severity `json:"severity"`
		Detail       string          `json:"detail"`
	}
	if err := decodeJSON(r, &request); err != nil {
		writeError(w, 400, err)
		return
	}
	out, err := s.app.Inspections.Record(domain.Inspection{ID: request.ID, InstrumentID: request.InstrumentID, Inspector: request.Inspector, Result: request.Result, Severity: request.Severity, Detail: request.Detail})
	if err != nil {
		writeError(w, 400, err)
		return
	}
	writeJSON(w, 201, out)
}
func (s *Server) listIncidents(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.app.Incidents.List(domain.IncidentState(queryValue(r, "status"))))
}
func (s *Server) ackIncident(w http.ResponseWriter, r *http.Request) {
	operator, err := decodeActor(r)
	if err != nil {
		writeError(w, 400, err)
		return
	}
	out, err := s.app.AcknowledgeIncident(r.PathValue("id"), operator)
	if err != nil {
		writeError(w, 400, err)
		return
	}
	writeJSON(w, 200, out)
}
func (s *Server) resolveIncident(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Operator   string `json:"operator"`
		Resolution string `json:"resolution"`
	}
	if err := decodeJSON(r, &request); err != nil {
		writeError(w, 400, err)
		return
	}
	out, err := s.app.ResolveIncident(r.PathValue("id"), request.Operator, request.Resolution)
	if err != nil {
		writeError(w, 400, err)
		return
	}
	writeJSON(w, 200, out)
}
