package audit

import "time"

const (
	ActionConnectProvider    = "connect_provider"
	ActionDisconnectProvider = "disconnect_provider"
	ActionAssignLicense      = "assign_license"
	ActionRevokeLicense      = "revoke_license"
	ActionSyncProvider       = "sync_provider"
	ActionInviteUser         = "invite_user"
	ActionRemoveUser         = "remove_user"
)

type AuditEntry struct {
	ID           string
	ConnectionID string
	Actor        string
	Action       string
	TargetType   string
	TargetID     string
	Status       string
	Diff         map[string]any
	Error        string
	CreatedAt    time.Time
}
