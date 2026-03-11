package internal

import "time"

type EncounterType string

const (
	EncounterTypeInitialAssessment EncounterType = "initial_assessment"
	EncounterTypeFollowUp          EncounterType = "follow_up"
	EncounterTypeTreatmentSession  EncounterType = "treatment_session"
)

type Encounter struct {
	EncounterID   string
	PatientID     string `phi:"true"`
	ProviderID    string
	EncounterDate time.Time
	EncounterType EncounterType
	ClinicalData  ClinicalData `phi:"true"`
	Metadata      Metadata
}

type ClinicalData map[string]any

type Metadata struct {
	CreatedAt time.Time
	UpdatedAt time.Time
	CreatedBy string
}
