package internal

import "time"

type EncounterType string

const (
	EncounterTypeInitialAssessment EncounterType = "initial_assessment"
	EncounterTypeFollowUp          EncounterType = "follow_up"
	EncounterTypeTreatmentSession  EncounterType = "treatment_session"
)

type Encounter struct {
	EncounterID   string        `json:"encounterId"`
	PatientID     string        `json:"patientId"     phi:"true"`
	ProviderID    string        `json:"providerId"`
	EncounterDate time.Time     `json:"encounterDate"`
	EncounterType EncounterType `json:"encounterType"`
	ClinicalData  ClinicalData  `json:"clinicalData" phi:"true"`
	Metadata      Metadata      `json:"metadata"`
}

type ClinicalData map[string]any

type Metadata struct {
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
	CreatedBy string    `json:"createdBy"`
}
