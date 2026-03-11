package internal

// AuditStorer is the store interface the AuditService needs.
type AuditStorer interface {
	SaveAuditEvent(event AuditEvent)
	ListAuditEvents() []AuditEvent
}

type AuditService struct {
	storer AuditStorer
}

func NewAuditService(storer AuditStorer) *AuditService {
	return &AuditService{storer: storer}
}

// LogEvent satisfies the AuditLogger interface used by EncounterService.
func (s *AuditService) LogEvent(event AuditEvent) {
	s.storer.SaveAuditEvent(event)
}

func (s *AuditService) ListAuditEvents() []AuditEvent {
	return s.storer.ListAuditEvents()
}
