package domain

import "fmt"

func CanTransitionPlan(from, to PlanState) bool {
	switch from {
	case PlanPlanned:
		return to == PlanActive || to == PlanCancelled
	case PlanActive:
		return to == PlanCompleted
	default:
		return false
	}
}
func CanTransitionIncident(from, to IncidentState) bool {
	switch from {
	case IncidentOpen:
		return to == IncidentAcknowledged
	case IncidentAcknowledged:
		return to == IncidentResolved
	default:
		return false
	}
}
func ValidatePlanTransition(from, to PlanState) error {
	if !CanTransitionPlan(from, to) {
		return fmt.Errorf("cannot transition maintenance plan from %s to %s", from, to)
	}
	return nil
}
func ValidateIncidentTransition(from, to IncidentState) error {
	if !CanTransitionIncident(from, to) {
		return fmt.Errorf("cannot transition incident from %s to %s", from, to)
	}
	return nil
}
func IsWorkingStatus(s InstrumentStatus) bool {
	return s == InstrumentReady || s == InstrumentRestricted
}
func IsKnownInstrumentStatus(s InstrumentStatus) bool {
	return s == InstrumentReady || s == InstrumentMaintenance || s == InstrumentRestricted || s == InstrumentRetired
}
func IsKnownPlanState(s PlanState) bool {
	return s == PlanPlanned || s == PlanActive || s == PlanCompleted || s == PlanCancelled
}
func IsKnownIncidentState(s IncidentState) bool {
	return s == IncidentOpen || s == IncidentAcknowledged || s == IncidentResolved
}
