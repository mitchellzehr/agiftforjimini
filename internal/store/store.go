package store

import (
	"fmt"
	"time"

	domain "jiminihealth/internal"
)

// InMemoryStore just gonna do it all in memory
type InMemoryStore struct {
	encounters map[string]domain.Encounter
	auditLog   []domain.AuditEvent
}

func NewStore() *InMemoryStore {
	return &InMemoryStore{
		encounters: make(map[string]domain.Encounter),
		auditLog:   []domain.AuditEvent{},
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

func (s *InMemoryStore) ListAuditEvents(start, end string) []domain.AuditEvent {
	var from, to *time.Time

	if start != "" {
		if t, err := time.Parse(time.RFC3339, start); err == nil {
			from = &t
		}
	}
	if end != "" {
		if t, err := time.Parse(time.RFC3339, end); err == nil {
			to = &t
		}
	}

	results := []domain.AuditEvent{}
	for _, evt := range s.auditLog {
		if from != nil && evt.Timestamp.Before(*from) {
			continue
		}
		if to != nil && evt.Timestamp.After(*to) {
			continue
		}
		results = append(results, evt)
	}
	return results
}

type EncounterNotFoundError struct {
	ID string
}

func (e *EncounterNotFoundError) Error() string {
	return fmt.Sprintf("encounter not found: %s", e.ID)
}
