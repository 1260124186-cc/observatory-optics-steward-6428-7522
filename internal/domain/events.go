package domain

import "time"

type Event struct {
	At      time.Time `json:"at"`
	Kind    string    `json:"kind"`
	Subject string    `json:"subject"`
	Detail  string    `json:"detail"`
}

func NewEvent(kind, subject, detail string, at time.Time) Event {
	return Event{At: at, Kind: kind, Subject: subject, Detail: detail}
}
func EventText(e Event) string        { return e.Kind + ":" + e.Subject + ":" + e.Detail }
func IsTerminalPlan(s PlanState) bool { return s == PlanCompleted || s == PlanCancelled }
func IsOpenIncident(s IncidentState) bool {
	return s == IncidentOpen || s == IncidentAcknowledged || s == IncidentResolved
}
