package domain

import "time"

type Instrument struct {
	ID             string           `json:"id"`
	Name           string           `json:"name"`
	Zone           string           `json:"zone"`
	Kind           string           `json:"kind"`
	Status         InstrumentStatus `json:"status"`
	CalibrationDue time.Time        `json:"calibration_due"`
	LastInspection time.Time        `json:"last_inspection"`
	Notes          []string         `json:"notes"`
}

type MaintenancePlan struct {
	ID           string    `json:"id"`
	InstrumentID string    `json:"instrument_id"`
	Technician   string    `json:"technician"`
	WindowStart  time.Time `json:"window_start"`
	WindowEnd    time.Time `json:"window_end"`
	State        PlanState `json:"state"`
	Checklist    []string  `json:"checklist"`
	CompletedAt  time.Time `json:"completed_at"`
}

type Inspection struct {
	ID           string    `json:"id"`
	InstrumentID string    `json:"instrument_id"`
	Inspector    string    `json:"inspector"`
	Result       string    `json:"result"`
	Severity     Severity  `json:"severity"`
	Detail       string    `json:"detail"`
	RecordedAt   time.Time `json:"recorded_at"`
}

type Incident struct {
	ID             string        `json:"id"`
	InstrumentID   string        `json:"instrument_id"`
	Title          string        `json:"title"`
	Severity       Severity      `json:"severity"`
	State          IncidentState `json:"state"`
	OpenedAt       time.Time     `json:"opened_at"`
	AcknowledgedBy string        `json:"acknowledged_by"`
	ResolvedBy     string        `json:"resolved_by"`
	Resolution     string        `json:"resolution"`
}

type Summary struct {
	Instruments    int `json:"instruments"`
	Ready          int `json:"ready"`
	Restricted     int `json:"restricted"`
	Maintenance    int `json:"maintenance"`
	Planned        int `json:"planned"`
	ActivePlans    int `json:"active_plans"`
	OpenIncidents  int `json:"open_incidents"`
	DueCalibration int `json:"due_calibration"`
}
