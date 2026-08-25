package policy

import "observatory-optics-steward/internal/domain"

func CanPlan(i domain.Instrument) bool {
	return i.Status != domain.InstrumentRetired && i.Status != domain.InstrumentMaintenance
}
func CanStartPlan(p domain.MaintenancePlan, i domain.Instrument) bool {
	return p.State == domain.PlanPlanned && p.Technician != "" && i.Status != domain.InstrumentRetired
}
func StatusAfterCompletion(open bool) domain.InstrumentStatus {
	if open {
		return domain.InstrumentRestricted
	}
	return domain.InstrumentReady
}
func StatusAfterInspection(severity domain.Severity, current domain.InstrumentStatus) domain.InstrumentStatus {
	if domain.IsBlocking(severity) {
		return domain.InstrumentRestricted
	}
	return current
}
func RestoreAllowed(i domain.Instrument, open bool) bool {
	return i.Status == domain.InstrumentRestricted && !open
}
func CanRetire(open bool) bool { return !open }
