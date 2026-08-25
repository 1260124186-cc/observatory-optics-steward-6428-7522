package domain

type InstrumentStatus string

const (
	InstrumentReady       InstrumentStatus = "ready"
	InstrumentMaintenance InstrumentStatus = "maintenance"
	InstrumentRestricted  InstrumentStatus = "restricted"
	InstrumentRetired     InstrumentStatus = "retired"
)

type PlanState string

const (
	PlanPlanned   PlanState = "planned"
	PlanActive    PlanState = "active"
	PlanCompleted PlanState = "completed"
	PlanCancelled PlanState = "cancelled"
)

type IncidentState string

const (
	IncidentOpen         IncidentState = "open"
	IncidentAcknowledged IncidentState = "acknowledged"
	IncidentResolved     IncidentState = "resolved"
)

type Severity string

const (
	SeverityInfo     Severity = "info"
	SeverityMinor    Severity = "minor"
	SeverityMajor    Severity = "major"
	SeverityCritical Severity = "critical"
)

func (s InstrumentStatus) String() string { return string(s) }
func (s PlanState) String() string        { return string(s) }
func (s IncidentState) String() string    { return string(s) }
func (s Severity) String() string         { return string(s) }
