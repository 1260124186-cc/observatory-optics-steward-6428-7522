package api

import (
	"fmt"
	"observatory-optics-steward/internal/domain"
	"time"
)

type instrumentRequest struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	Zone           string `json:"zone"`
	Kind           string `json:"kind"`
	CalibrationDue string `json:"calibration_due"`
}

func (r instrumentRequest) instrument() (domain.Instrument, error) {
	v := domain.Instrument{ID: r.ID, Name: r.Name, Zone: r.Zone, Kind: r.Kind}
	if r.CalibrationDue != "" {
		d, err := time.Parse(time.RFC3339, r.CalibrationDue)
		if err != nil {
			return v, fmt.Errorf("calibration_due must be RFC3339: %w", err)
		}
		v.CalibrationDue = d
	}
	return v, nil
}

type incidentActorRequest struct {
	Operator   string `json:"operator"`
	Resolution string `json:"resolution"`
}

func (r incidentActorRequest) valid() error {
	if r.Operator == "" {
		return fmt.Errorf("operator is required")
	}
	return nil
}
