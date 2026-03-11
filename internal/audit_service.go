package internal

import "context"

// AuditStorer is the store interface the AuditService needs.
type AuditStorer interface {
	SaveAuditEvent(event AuditEvent)
	ListAuditEvents(start, end string) []AuditEvent
}

type AuditService struct {
	storer AuditStorer
}

func NewAuditService(storer AuditStorer) *AuditService {
	return &AuditService{storer: storer}
}

func (s *AuditService) LogEvent(ctx context.Context, event AuditEvent) {
	s.storer.SaveAuditEvent(event)
}

func (s *AuditService) ListEvents(ctx context.Context, start, end string) []AuditEvent {
	return s.storer.ListAuditEvents(start, end)
}
