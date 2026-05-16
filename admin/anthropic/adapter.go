package anthropic

import (
	"context"
	"fmt"

	"github.com/maximhq/bifrost/admin/provider"
)

// AnthropicAdapter adapts the Anthropic admin API to the provider.Provider interface.
type AnthropicAdapter struct {
	client *Client
}

// NewAdapter creates a new Anthropic adapter.
func NewAdapter() *AnthropicAdapter {
	return &AnthropicAdapter{
		client: NewClient(""),
	}
}

// Name returns the provider name.
func (a *AnthropicAdapter) Name() string {
	return "anthropic"
}

// ValidateCredentials validates the API key by fetching organization info.
func (a *AnthropicAdapter) ValidateCredentials(ctx context.Context, apiKey string) (*provider.OrgInfo, error) {
	org, err := a.client.GetOrganization(ctx, apiKey)
	if err != nil {
		return nil, err
	}
	return &provider.OrgInfo{
		ID:   org.ID,
		Name: org.Name,
	}, nil
}

// ListUsers lists all users in the organization.
func (a *AnthropicAdapter) ListUsers(ctx context.Context, apiKey string) ([]*provider.ProviderUser, error) {
	users, err := a.client.ListUsers(ctx, apiKey)
	if err != nil {
		return nil, err
	}
	result := make([]*provider.ProviderUser, 0, len(users))
	for _, u := range users {
		result = append(result, mapUser(u))
	}
	return result, nil
}

// InviteUser invites a user to the organization.
func (a *AnthropicAdapter) InviteUser(ctx context.Context, apiKey string, email string, role string) (*provider.ProviderUser, error) {
	invite, err := a.client.CreateInvite(ctx, apiKey, email)
	if err != nil {
		return nil, err
	}
	return &provider.ProviderUser{
		ExternalID: invite.ID,
		Email:      invite.Email,
		Status:     provider.UserStatusInvited,
	}, nil
}

// RemoveUser removes a user from the organization.
func (a *AnthropicAdapter) RemoveUser(ctx context.Context, apiKey string, userID string) error {
	return a.client.RemoveUser(ctx, apiKey, userID)
}

// ListLicenses lists API keys and workspace memberships.
func (a *AnthropicAdapter) ListLicenses(ctx context.Context, apiKey string, userID string) ([]*provider.ProviderLicense, error) {
	var licenses []*provider.ProviderLicense

	apiKeys, err := a.client.ListAPIKeys(ctx, apiKey)
	if err != nil {
		return nil, err
	}
	for _, k := range apiKeys {
		if userID != "" && k.CreatedBy.ID != userID {
			continue
		}
		licenses = append(licenses, mapAPIKey(k))
	}

	workspaces, err := a.client.ListWorkspaces(ctx, apiKey)
	if err != nil {
		return nil, err
	}
	for _, ws := range workspaces {
		members, err := a.client.ListWorkspaceMembers(ctx, apiKey, ws.ID)
		if err != nil {
			return nil, err
		}
		for _, m := range members {
			licenses = append(licenses, &provider.ProviderLicense{
				ExternalID:  m.UserID + ":" + ws.ID,
				LicenseType: provider.LicenseTypeWorkspaceMembership,
				Name:        m.UserID,
				Status:      provider.LicenseStatusActive,
				Metadata: map[string]any{
					"workspace_id": ws.ID,
					"workspace_name": ws.Name,
					"role": m.WorkspaceRole,
				},
			})
		}
	}

	return licenses, nil
}

// AssignLicense assigns a license to a user.
func (a *AnthropicAdapter) AssignLicense(ctx context.Context, apiKey string, userID string, licenseType string, metadata map[string]any) (*provider.ProviderLicense, error) {
	switch licenseType {
	case provider.LicenseTypeWorkspaceMembership:
		workspaceID, _ := metadata["workspace_id"].(string)
		role, _ := metadata["role"].(string)
		if role == "" {
			role = "member"
		}
		if err := a.client.AddWorkspaceMember(ctx, apiKey, workspaceID, userID, role); err != nil {
			return nil, err
		}
		return &provider.ProviderLicense{
			ExternalID:  userID + ":" + workspaceID,
			LicenseType: provider.LicenseTypeWorkspaceMembership,
			Name:        userID,
			Status:      provider.LicenseStatusActive,
			Metadata: map[string]any{
				"workspace_id": workspaceID,
				"role": role,
			},
		}, nil
	case provider.LicenseTypeAPIKey:
		return nil, fmt.Errorf("anthropic: API key creation is not supported via admin API")
	default:
		return nil, fmt.Errorf("anthropic: unsupported license type: %s", licenseType)
	}
}

// RevokeLicense revokes a license.
func (a *AnthropicAdapter) RevokeLicense(ctx context.Context, apiKey string, licenseID string) error {
	return a.client.UpdateAPIKey(ctx, apiKey, licenseID, "inactive")
}

// ListWorkspaces lists all workspaces.
func (a *AnthropicAdapter) ListWorkspaces(ctx context.Context, apiKey string) ([]*provider.Workspace, error) {
	workspaces, err := a.client.ListWorkspaces(ctx, apiKey)
	if err != nil {
		return nil, err
	}
	result := make([]*provider.Workspace, 0, len(workspaces))
	for _, ws := range workspaces {
		result = append(result, &provider.Workspace{
			ID:   ws.ID,
			Name: ws.Name,
		})
	}
	return result, nil
}

// ListWorkspaceMembers lists all members of a workspace.
func (a *AnthropicAdapter) ListWorkspaceMembers(ctx context.Context, apiKey string, workspaceID string) ([]*provider.WorkspaceMember, error) {
	members, err := a.client.ListWorkspaceMembers(ctx, apiKey, workspaceID)
	if err != nil {
		return nil, err
	}
	result := make([]*provider.WorkspaceMember, 0, len(members))
	for _, m := range members {
		result = append(result, &provider.WorkspaceMember{
			UserID:        m.UserID,
			WorkspaceRole: m.WorkspaceRole,
		})
	}
	return result, nil
}

// AddWorkspaceMember adds a user to a workspace.
func (a *AnthropicAdapter) AddWorkspaceMember(ctx context.Context, apiKey string, workspaceID string, userID string, role string) error {
	return a.client.AddWorkspaceMember(ctx, apiKey, workspaceID, userID, role)
}

// RemoveWorkspaceMember removes a user from a workspace.
func (a *AnthropicAdapter) RemoveWorkspaceMember(ctx context.Context, apiKey string, workspaceID string, userID string) error {
	return a.client.RemoveWorkspaceMember(ctx, apiKey, workspaceID, userID)
}

func mapUser(u AnthropicUser) *provider.ProviderUser {
	return &provider.ProviderUser{
		ExternalID: u.ID,
		Email:      u.Email,
		Name:       u.Name,
		Role:       u.Role,
		Status:     provider.UserStatusActive,
		RawData: map[string]any{
			"added_at": u.AddedAt,
			"type":     u.Type,
		},
	}
}

func mapAPIKey(k AnthropicAPIKey) *provider.ProviderLicense {
	return &provider.ProviderLicense{
		ExternalID:  k.ID,
		LicenseType: provider.LicenseTypeAPIKey,
		Name:        k.Name,
		Status:      mapAPIKeyStatus(k.Status),
		Metadata: map[string]any{
			"partial_key_hint": k.PartialKeyHint,
			"created_at":       k.CreatedAt,
			"created_by":       k.CreatedBy.ID,
		},
	}
}

func mapAPIKeyStatus(status string) string {
	switch status {
	case "active":
		return provider.LicenseStatusActive
	case "inactive":
		return provider.LicenseStatusInactive
	case "revoked":
		return provider.LicenseStatusRevoked
	default:
		return status
	}
}
