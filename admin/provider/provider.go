package provider

import "context"

// Provider defines the interface that all admin provider implementations must satisfy.
type Provider interface {
	Name() string
	ValidateCredentials(ctx context.Context, apiKey string) (*OrgInfo, error)
	ListUsers(ctx context.Context, apiKey string) ([]*ProviderUser, error)
	InviteUser(ctx context.Context, apiKey string, email string, role string) (*ProviderUser, error)
	RemoveUser(ctx context.Context, apiKey string, userID string) error
	ListLicenses(ctx context.Context, apiKey string, userID string) ([]*ProviderLicense, error)
	AssignLicense(ctx context.Context, apiKey string, userID string, licenseType string, metadata map[string]any) (*ProviderLicense, error)
	RevokeLicense(ctx context.Context, apiKey string, licenseID string) error
	ListWorkspaces(ctx context.Context, apiKey string) ([]*Workspace, error)
	ListWorkspaceMembers(ctx context.Context, apiKey string, workspaceID string) ([]*WorkspaceMember, error)
	AddWorkspaceMember(ctx context.Context, apiKey string, workspaceID string, userID string, role string) error
	RemoveWorkspaceMember(ctx context.Context, apiKey string, workspaceID string, userID string) error
}
