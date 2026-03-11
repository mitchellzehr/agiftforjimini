package domain

import "time"

type AuditAction string

const (
	AuditActionCreate AuditAction = "create"
	AuditActionRead   AuditAction = "read"
)

type AuditEvent struct {
	Actor       string      `json:"actor"`
	Action      AuditAction `json:"action"`
	EncounterID string      `json:"encounterId"`
	Timestamp   time.Time   `json:"timestamp"`
}
