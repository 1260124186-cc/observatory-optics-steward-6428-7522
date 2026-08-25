package policy

import "observatory-optics-steward/internal/domain"

func StatusLabel(s domain.InstrumentStatus) string {
	return map[domain.InstrumentStatus]string{domain.InstrumentReady: "available for observation", domain.InstrumentMaintenance: "maintenance in progress", domain.InstrumentRestricted: "restricted pending review", domain.InstrumentRetired: "retired from service"}[s]
}
func PlanLabel(s domain.PlanState) string {
	return map[domain.PlanState]string{domain.PlanPlanned: "planned", domain.PlanActive: "active", domain.PlanCompleted: "completed", domain.PlanCancelled: "cancelled"}[s]
}
func IncidentLabel(s domain.IncidentState) string {
	return map[domain.IncidentState]string{domain.IncidentOpen: "open", domain.IncidentAcknowledged: "acknowledged", domain.IncidentResolved: "resolved"}[s]
}
