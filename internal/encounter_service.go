package internal

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type EncounterStorer interface {
	SaveEncounter(encounter Encounter)
	GetEncounterByID(encounterID string) (Encounter, error)
}

type AuditLogger interface {
	LogEvent(ctx context.Context, event AuditEvent)
}

type ApplicationLogger interface {
	InfoWithObject(msg string, obj any)
}

type EncounterService struct {
	encounterStorer EncounterStorer
	auditLogger     AuditLogger
	logger          ApplicationLogger
}

func NewEncounterService(e EncounterStorer, a AuditLogger, l ApplicationLogger) *EncounterService {
	return &EncounterService{encounterStorer: e, auditLogger: a, logger: l}
}

// CreateEncounterInput Input we are expecting from handler layer
type CreateEncounterInput struct {
	PatientID     string
	ProviderID    string
	EncounterDate time.Time
	EncounterType EncounterType
	ClinicalData  ClinicalData
}

// CreateEncounter persists a new encounter and records an audit event.
func (s *EncounterService) CreateEncounter(ctx context.Context, input CreateEncounterInput) (Encounter, error) {
	actor := ActorFromContext(ctx)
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
			CreatedBy: actor,
		},
	}

	s.encounterStorer.SaveEncounter(encounter)
	s.auditLogger.LogEvent(ctx, AuditEvent{
		EventID:     uuid.NewString(),
		Actor:       actor,
		Action:      AuditActionCreate,
		EncounterID: encounter.EncounterID,
		Timestamp:   now,
	})

	s.logger.InfoWithObject("Encounter created", encounter)
	return encounter, nil
}

// GetEncounter retrieves a single encounter by ID and records an audit event.
func (s *EncounterService) GetEncounter(ctx context.Context, encounterID string) (Encounter, error) {
	encounter, err := s.encounterStorer.GetEncounterByID(encounterID)
	if err != nil {
		return Encounter{}, err
	}

	s.auditLogger.LogEvent(ctx, AuditEvent{
		EventID:     uuid.NewString(),
		Actor:       ActorFromContext(ctx),
		Action:      AuditActionRead,
		EncounterID: encounterID,
		Timestamp:   time.Now().UTC(),
	})

	s.logger.InfoWithObject("Encounter retrieved", encounter)
	return encounter, nil
}
