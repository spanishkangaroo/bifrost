package provider

// OrgInfo represents organization-level information returned by a provider.
type OrgInfo struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// ProviderUser represents a user entity from an external provider.
type ProviderUser struct {
	ExternalID string
	Email      string
	Name       string
	Role       string
	Status     string
	RawData    map[string]any
}

// ProviderLicense represents a license/permission entity from an external provider.
type ProviderLicense struct {
	ExternalID  string
	LicenseType string
	Name        string
	Status      string
	Metadata    map[string]any
}

// Workspace represents a workspace/container entity from an external provider.
type Workspace struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// WorkspaceMember represents a user's membership in a workspace.
type WorkspaceMember struct {
	UserID        string `json:"user_id"`
	WorkspaceRole string `json:"workspace_role"`
}

// LicenseType constants.
const (
	LicenseTypeAPIKey             = "api_key"
	LicenseTypeProjectRole        = "project_role"
	LicenseTypeWorkspaceMembership = "workspace_membership"
)

// User status constants.
const (
	UserStatusActive      = "active"
	UserStatusInvited     = "invited"
	UserStatusDeactivated = "deactivated"
)

// License status constants.
const (
	LicenseStatusActive   = "active"
	LicenseStatusInactive = "inactive"
	LicenseStatusRevoked  = "revoked"
)
