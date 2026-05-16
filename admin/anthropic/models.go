package anthropic

// AnthropicOrganization represents an Anthropic organization.
type AnthropicOrganization struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// AnthropicUser represents a user in an Anthropic organization.
type AnthropicUser struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Email   string `json:"email"`
	Role    string `json:"role"`
	AddedAt string `json:"added_at"`
	Type    string `json:"type"`
}

// AnthropicUserListResponse is the response from listing organization users.
type AnthropicUserListResponse struct {
	Data       []AnthropicUser `json:"data"`
	HasMore    bool            `json:"has_more"`
	NextCursor *string         `json:"next_cursor"`
}

// AnthropicInviteRequest is the request body for inviting a user.
type AnthropicInviteRequest struct {
	Email string `json:"email"`
}

// AnthropicInvite represents an invite in Anthropic.
type AnthropicInvite struct {
	ID    string `json:"id"`
	Email string `json:"email"`
}

// AnthropicWorkspace represents a workspace in Anthropic.
type AnthropicWorkspace struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// AnthropicWorkspaceListResponse is the response from listing workspaces.
type AnthropicWorkspaceListResponse struct {
	Data       []AnthropicWorkspace `json:"data"`
	HasMore    bool                 `json:"has_more"`
	NextCursor *string              `json:"next_cursor"`
}

// AnthropicWorkspaceMember represents a member of a workspace.
type AnthropicWorkspaceMember struct {
	UserID        string `json:"user_id"`
	WorkspaceRole string `json:"workspace_role"`
}

// AnthropicAPIKey represents an API key in Anthropic.
type AnthropicAPIKey struct {
	ID             string  `json:"id"`
	Name           string  `json:"name"`
	PartialKeyHint string  `json:"partial_key_hint"`
	CreatedAt      string  `json:"created_at"`
	ExpiresAt      *string `json:"expires_at"`
	Status         string  `json:"status"`
	CreatedBy      struct {
		ID string `json:"id"`
	} `json:"created_by"`
	WorkspaceID *string `json:"workspace_id"`
}

// AnthropicAPIKeyListResponse is the response from listing API keys.
type AnthropicAPIKeyListResponse struct {
	Data       []AnthropicAPIKey `json:"data"`
	HasMore    bool              `json:"has_more"`
	NextCursor *string           `json:"next_cursor"`
}

// AnthropicAPIKeyUpdateRequest is the request body for updating an API key.
type AnthropicAPIKeyUpdateRequest struct {
	Status string `json:"status"`
}

// AnthropicUpdateUserRoleRequest is the request body for updating a user's role.
type AnthropicUpdateUserRoleRequest struct {
	Role string `json:"role"`
}

// AnthropicWorkspaceMemberRequest is the request body for adding/updating a workspace member.
type AnthropicWorkspaceMemberRequest struct {
	UserID string `json:"user_id"`
	Role   string `json:"role"`
}
