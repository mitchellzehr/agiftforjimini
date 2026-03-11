package store

import (
	"fmt"

	"jiminihealth/internal/domain"
)

// EncounterNotFoundError is returned when a lookup by ID yields no result.
type EncounterNotFoundError struct {
	ID string
}

func (e *EncounterNotFoundError) Error() string {
	return fmt.Sprintf("encounter not found: %s", e.ID)
}

// Store defines the data-access contract for encounters and audit events.
type Store interface {
	SaveEncounter(encounter domain.Encounter)
	GetEncounterByID(encounterID string) (domain.Encounter, error)
	ListEncounters() []domain.Encounter
	SaveAuditEvent(event domain.AuditEvent)
	ListAuditEvents() []domain.AuditEvent
}

// InMemoryStore is an in-memory implementation of Store.
type InMemoryStore struct {
	encounters map[string]domain.Encounter
	auditLog   []domain.AuditEvent
}

func NewStore() *InMemoryStore {
	return &InMemoryStore{
		encounters: make(map[string]domain.Encounter),
	}
}

func (s *InMemoryStore) SaveEncounter(encounter domain.Encounter) {
	s.encounters[encounter.EncounterID] = encounter
}

func (s *InMemoryStore) GetEncounterByID(encounterID string) (domain.Encounter, error) {
	enc, ok := s.encounters[encounterID]
	if !ok {
		return domain.Encounter{}, &EncounterNotFoundError{ID: encounterID}
	}
	return enc, nil
}

func (s *InMemoryStore) ListEncounters() []domain.Encounter {
	results := make([]domain.Encounter, 0, len(s.encounters))
	for _, enc := range s.encounters {
		results = append(results, enc)
	}
	return results
}

func (s *InMemoryStore) SaveAuditEvent(event domain.AuditEvent) {
	s.auditLog = append(s.auditLog, event)
}

func (s *InMemoryStore) ListAuditEvents() []domain.AuditEvent {
	return s.auditLog
}
