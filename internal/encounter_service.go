package internal

import (
	"time"

	"github.com/google/uuid"
)

type EncounterStorer interface {
	SaveEncounter(encounter Encounter)
	GetEncounterByID(encounterID string) (Encounter, error)
}

type AuditLogger interface {
	LogEvent(AuditEvent)
}

// EncounterService handles business logic for encounters and audit events.
type EncounterService struct {
	encounterStorer EncounterStorer
	auditLogger     AuditLogger
}

func NewEncounterService(e EncounterStorer, a AuditLogger) *EncounterService {
	return &EncounterService{encounterStorer: e, auditLogger: a}
}

// CreateEncounterInput carries the caller-supplied fields for a new encounter.
// IDs and timestamps are assigned by the service, not the caller.
type CreateEncounterInput struct {
	PatientID     string
	ProviderID    string
	EncounterDate time.Time
	EncounterType EncounterType
	ClinicalData  ClinicalData
	CreatedBy     string
}

// CreateEncounter persists a new encounter and records an audit event.
func (s *EncounterService) CreateEncounter(input CreateEncounterInput) (Encounter, error) {
	now := time.Now().UTC()
	encounter := Encounter{
		EncounterID:   uuid.NewString(),
		PatientID:     input.PatientID,
		ProviderID:    input.ProviderID,
		EncounterDate: input.EncounterDate,
		EncounterType: input.EncounterType,
		ClinicalData:  input.ClinicalData,
		Metadata: Metadata{
			CreatedAt: now,
			UpdatedAt: now,
			CreatedBy: input.CreatedBy,
		},
	}

	s.encounterStorer.SaveEncounter(encounter)
	s.auditLogger.LogEvent(AuditEvent{
		EventID:     uuid.NewString(),
		Actor:       input.CreatedBy,
		Action:      AuditActionCreate,
		EncounterID: encounter.EncounterID,
		Timestamp:   now,
	})

	return encounter, nil
}

// GetEncounter retrieves a single encounter by ID and records an audit event.
func (s *EncounterService) GetEncounter(encounterID string, actor string) (Encounter, error) {
	encounter, err := s.encounterStorer.GetEncounterByID(encounterID)
	if err != nil {
		return Encounter{}, err
	}

	s.auditLogger.LogEvent(AuditEvent{
		EventID:     uuid.NewString(),
		Actor:       actor,
		Action:      AuditActionRead,
		EncounterID: encounterID,
		Timestamp:   time.Now().UTC(),
	})

	return encounter, nil
}
