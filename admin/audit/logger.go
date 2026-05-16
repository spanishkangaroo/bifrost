package audit

import (
	"context"

	"github.com/maximhq/bifrost/framework/adminstore"
)

type Store interface {
	CreateAuditLogEntry(ctx context.Context, entry *adminstore.AdminAuditLogEntry) error
}

type Logger struct {
	store Store
}

func NewLogger(store Store) *Logger {
	return &Logger{store: store}
}

func (l *Logger) Log(ctx context.Context, entry AuditEntry) error {
	model := &adminstore.AdminAuditLogEntry{
		ID:           entry.ID,
		ConnectionID: entry.ConnectionID,
		Actor:        entry.Actor,
		Action:       entry.Action,
		TargetType:   entry.TargetType,
		TargetID:     entry.TargetID,
		Status:       entry.Status,
		Error:        entry.Error,
		CreatedAt:    entry.CreatedAt,
		ParsedDiff:   entry.Diff,
	}
	return l.store.CreateAuditLogEntry(ctx, model)
}
