package openai

import (
	"context"
	"fmt"

	"github.com/maximhq/bifrost/admin/provider"
)

// OpenAIAdapter adapts the OpenAI admin API to the provider.Provider interface.
type OpenAIAdapter struct {
	client *Client
}

// NewAdapter creates a new OpenAI adapter.
func NewAdapter() *OpenAIAdapter {
	return &OpenAIAdapter{
		client: NewClient(""),
	}
}

// Name returns the provider name.
func (a *OpenAIAdapter) Name() string {
	return "openai"
}

// ValidateCredentials validates the API key by fetching organization info.
func (a *OpenAIAdapter) ValidateCredentials(ctx context.Context, apiKey string) (*provider.OrgInfo, error) {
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
func (a *OpenAIAdapter) ListUsers(ctx context.Context, apiKey string) ([]*provider.ProviderUser, error) {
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
func (a *OpenAIAdapter) InviteUser(ctx context.Context, apiKey string, email string, role string) (*provider.ProviderUser, error) {
	resp, err := a.client.InviteUser(ctx, apiKey, email, role)
	if err != nil {
		return nil, err
	}
	return &provider.ProviderUser{
		ExternalID: resp.ID,
		Email:      resp.Email,
		Role:       resp.Role,
		Status:     provider.UserStatusInvited,
	}, nil
}

// RemoveUser removes a user from the organization.
func (a *OpenAIAdapter) RemoveUser(ctx context.Context, apiKey string, userID string) error {
	return a.client.RemoveUser(ctx, apiKey, userID)
}

// ListLicenses lists API keys and project API keys for a user.
func (a *OpenAIAdapter) ListLicenses(ctx context.Context, apiKey string, userID string) ([]*provider.ProviderLicense, error) {
	var licenses []*provider.ProviderLicense

	apiKeys, err := a.client.ListAPIKeys(ctx, apiKey)
	if err != nil {
		return nil, err
	}
	for _, k := range apiKeys {
		if userID != "" && k.Owner.ID != userID {
			continue
		}
		licenses = append(licenses, mapAPIKey(k))
	}

	projects, err := a.client.ListProjects(ctx, apiKey)
	if err != nil {
		return nil, err
	}
	for _, proj := range projects {
		projectKeys, err := a.client.ListProjectAPIKeys(ctx, apiKey, proj.ID)
		if err != nil {
			return nil, err
		}
		for _, pk := range projectKeys {
			licenses = append(licenses, mapProjectAPIKey(pk, proj.ID))
		}
	}

	return licenses, nil
}

// AssignLicense assigns a license to a user.
func (a *OpenAIAdapter) AssignLicense(ctx context.Context, apiKey string, userID string, licenseType string, metadata map[string]any) (*provider.ProviderLicense, error) {
	switch licenseType {
	case provider.LicenseTypeAPIKey:
		name, _ := metadata["name"].(string)
		if name == "" {
			name = "Assigned key"
		}
		key, _, err := a.client.CreateAPIKey(ctx, apiKey, name)
		if err != nil {
			return nil, err
		}
		return mapAPIKey(*key), nil
	case provider.LicenseTypeProjectRole:
		projectID, _ := metadata["project_id"].(string)
		role, _ := metadata["role"].(string)
		if role == "" {
			role = "member"
		}
		if err := a.client.AddProjectUser(ctx, apiKey, projectID, userID, role); err != nil {
			return nil, err
		}
		return &provider.ProviderLicense{
			ExternalID:  userID + ":" + projectID,
			LicenseType: provider.LicenseTypeProjectRole,
			Name:        userID,
			Status:      provider.LicenseStatusActive,
			Metadata: map[string]any{
				"project_id": projectID,
				"role":       role,
			},
		}, nil
	default:
		return nil, fmt.Errorf("openai: unsupported license type: %s", licenseType)
	}
}

// RevokeLicense revokes a license.
func (a *OpenAIAdapter) RevokeLicense(ctx context.Context, apiKey string, licenseID string) error {
	return a.client.DeleteAPIKey(ctx, apiKey, licenseID)
}

// ListWorkspaces returns empty (OpenAI doesn't have workspaces).
func (a *OpenAIAdapter) ListWorkspaces(ctx context.Context, apiKey string) ([]*provider.Workspace, error) {
	return nil, nil
}

// ListWorkspaceMembers returns empty (OpenAI doesn't have workspaces).
func (a *OpenAIAdapter) ListWorkspaceMembers(ctx context.Context, apiKey string, workspaceID string) ([]*provider.WorkspaceMember, error) {
	return nil, nil
}

// AddWorkspaceMember returns nil (not supported).
func (a *OpenAIAdapter) AddWorkspaceMember(ctx context.Context, apiKey string, workspaceID string, userID string, role string) error {
	return nil
}

// RemoveWorkspaceMember returns nil (not supported).
func (a *OpenAIAdapter) RemoveWorkspaceMember(ctx context.Context, apiKey string, workspaceID string, userID string) error {
	return nil
}

func mapUser(u OpenAIUser) *provider.ProviderUser {
	email := ""
	if u.Email != nil {
		email = *u.Email
	}
	name := ""
	if u.Name != nil {
		name = *u.Name
	}
	role := ""
	if u.Role != nil {
		role = *u.Role
	}
	return &provider.ProviderUser{
		ExternalID: u.ID,
		Email:      email,
		Name:       name,
		Role:       role,
		Status:     provider.UserStatusActive,
		RawData:    mapRawUser(u),
	}
}

func mapAPIKey(k OpenAIAPIKey) *provider.ProviderLicense {
	return &provider.ProviderLicense{
		ExternalID:  k.ID,
		LicenseType: provider.LicenseTypeAPIKey,
		Name:        derefString(k.Name),
		Status:      provider.LicenseStatusActive,
		Metadata:    mapAPIKeyMetadata(k),
	}
}

func mapProjectAPIKey(k OpenAIProjectAPIKey, projectID string) *provider.ProviderLicense {
	return &provider.ProviderLicense{
		ExternalID:  k.ID,
		LicenseType: provider.LicenseTypeProjectRole,
		Name:        k.Name,
		Status:      provider.LicenseStatusActive,
		Metadata: map[string]any{
			"project_id": projectID,
			"owner_type": k.Owner.Type,
			"redacted":   k.RedactedValue,
		},
	}
}

func mapRawUser(u OpenAIUser) map[string]any {
	raw := make(map[string]any)
	if u.AddedAt != nil {
		raw["added_at"] = *u.AddedAt
	}
	if u.Created != nil {
		raw["created"] = *u.Created
	}
	if u.IsServiceAccount != nil {
		raw["is_service_account"] = *u.IsServiceAccount
	}
	if u.IsScimManaged != nil {
		raw["is_scim_managed"] = *u.IsScimManaged
	}
	if u.IsDefault != nil {
		raw["is_default"] = *u.IsDefault
	}
	return raw
}

func mapAPIKeyMetadata(k OpenAIAPIKey) map[string]any {
	return map[string]any{
		"owner_id":      k.Owner.ID,
		"owner_name":    k.Owner.Name,
		"redacted":      k.RedactedValue,
		"created_at":    k.CreatedAt,
	}
}

func derefString(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
