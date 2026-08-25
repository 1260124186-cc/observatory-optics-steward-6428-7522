package service

import (
	"fmt"
	"observatory-optics-steward/internal/domain"
	"observatory-optics-steward/internal/policy"
	"observatory-optics-steward/internal/store"
	"strings"
	"time"
)

type Catalog struct {
	store *store.Store
	now   func() time.Time
}

func NewCatalog(s *store.Store, now func() time.Time) *Catalog { return &Catalog{store: s, now: now} }
func (c *Catalog) Register(v domain.Instrument) (domain.Instrument, error) {
	v.ID = strings.TrimSpace(v.ID)
	v.Name = strings.TrimSpace(v.Name)
	v.Zone = strings.TrimSpace(v.Zone)
	v.Kind = strings.TrimSpace(v.Kind)
	if err := domain.ValidateInstrument(v); err != nil {
		return domain.Instrument{}, err
	}
	if v.Status == "" {
		v.Status = domain.InstrumentReady
	}
	if v.CalibrationDue.IsZero() {
		v.CalibrationDue = c.now().Add(90 * 24 * time.Hour)
	}
	v.Notes = policy.KeepNote(v.Notes, "registered", 12)
	if err := c.store.CreateInstrument(v); err != nil {
		return domain.Instrument{}, err
	}
	return v, nil
}
func (c *Catalog) Get(id string) (domain.Instrument, error) {
	v, ok := c.store.Instrument(id)
	if !ok {
		return domain.Instrument{}, fmt.Errorf("instrument %s not found", id)
	}
	return v, nil
}
func (c *Catalog) List(zone string) []domain.Instrument {
	return c.store.Instruments(strings.TrimSpace(zone))
}
func (c *Catalog) Retire(id, reason string) (domain.Instrument, error) {
	v, err := c.Get(id)
	if err != nil {
		return v, err
	}
	if c.store.HasOpenIncident(id) {
		return v, fmt.Errorf("instrument %s has unresolved incidents", id)
	}
	v.Status = domain.InstrumentRetired
	v.Notes = policy.KeepNote(v.Notes, "retired: "+strings.TrimSpace(reason), 12)
	if err := c.store.UpdateInstrument(v); err != nil {
		return v, err
	}
	return v, nil
}
func (c *Catalog) TouchInspection(id string, at time.Time) error {
	v, err := c.Get(id)
	if err != nil {
		return err
	}
	v.LastInspection = at
	v.CalibrationDue = at.Add(90 * 24 * time.Hour)
	v.Notes = policy.KeepNote(v.Notes, "inspection recorded", 12)
	return c.store.UpdateInstrument(v)
}
