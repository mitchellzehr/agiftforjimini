package internal

import "time"

type AuditAction string

const (
	AuditActionCreate AuditAction = "create"
	AuditActionRead   AuditAction = "read"
)

type AuditEvent struct {
	EventID     string
	Actor       string
	Action      AuditAction
	EncounterID string
	Timestamp   time.Time
}
