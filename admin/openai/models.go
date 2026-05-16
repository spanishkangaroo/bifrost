package openai

// OpenAIOrganization represents an OpenAI organization.
type OpenAIOrganization struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Name  string `json:"name"`
}

// OpenAIUser represents a user in an OpenAI organization.
type OpenAIUser struct {
	ID               string  `json:"id"`
	Name             *string `json:"name"`
	Email            *string `json:"email"`
	Role             *string `json:"role"`
	AddedAt          *int64  `json:"added_at"`
	Created          *int64  `json:"created"`
	IsServiceAccount *bool   `json:"is_service_account"`
	IsScimManaged    *bool   `json:"is_scim_managed"`
	IsDefault        *bool   `json:"is_default"`
}

// OpenAIUserListResponse is the response from listing organization users.
type OpenAIUserListResponse struct {
	Object string       `json:"object"`
	Data   []OpenAIUser `json:"data"`
	HasMore bool         `json:"has_more"`
	FirstID *string      `json:"first_id"`
	LastID  *string      `json:"last_id"`
}

// OpenAIInviteRequest is the request body for inviting a user.
type OpenAIInviteRequest struct {
	Email string `json:"email"`
	Role  string `json:"role"`
}

// OpenAIInviteResponse is the response from inviting a user.
type OpenAIInviteResponse struct {
	ID    string `json:"id"`
	Email string `json:"email"`
	Role  string `json:"role"`
}

// OpenAIAPIKey represents an API key in an OpenAI organization.
type OpenAIAPIKey struct {
	ID            string  `json:"id"`
	Name          *string `json:"name"`
	RedactedValue string  `json:"redacted_value"`
	CreatedAt     int64   `json:"created_at"`
	LastUsedAt    *int64  `json:"last_used_at"`
	Owner         struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	} `json:"owner"`
}

// OpenAIAPIKeyListResponse is the response from listing API keys.
type OpenAIAPIKeyListResponse struct {
	Object string         `json:"object"`
	Data   []OpenAIAPIKey `json:"data"`
}

// OpenAIAPIKeyCreateRequest is the request body for creating an API key.
type OpenAIAPIKeyCreateRequest struct {
	Name string `json:"name"`
}

// OpenAIAPIKeyCreateResponse is the response from creating an API key.
type OpenAIAPIKeyCreateResponse struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	Value         string `json:"value"`
	RedactedValue string `json:"redacted_value"`
	CreatedAt     int64  `json:"created_at"`
	Owner         struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	} `json:"owner"`
}

// OpenAIProject represents a project in an OpenAI organization.
type OpenAIProject struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Created int64  `json:"created"`
}

// OpenAIProjectListResponse is the response from listing projects.
type OpenAIProjectListResponse struct {
	Object  string          `json:"object"`
	Data    []OpenAIProject `json:"data"`
	HasMore bool            `json:"has_more"`
}

// OpenAIProjectUser represents a user in an OpenAI project.
type OpenAIProjectUser struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Role  string `json:"role"`
}

// OpenAIProjectUserAddRequest is the request body for adding a user to a project.
type OpenAIProjectUserAddRequest struct {
	UserID string `json:"user_id"`
	Role   string `json:"role"`
}

// OpenAIProjectAPIKey represents an API key scoped to an OpenAI project.
type OpenAIProjectAPIKey struct {
	ID            string  `json:"id"`
	Name          string  `json:"name"`
	RedactedValue string  `json:"redacted_value"`
	CreatedAt     int64   `json:"created_at"`
	LastUsedAt    *int64  `json:"last_used_at"`
	Owner         struct {
		Type string `json:"type"`
	} `json:"owner"`
}

// OpenAIProjectAPIKeyListResponse is the response from listing project API keys.
type OpenAIProjectAPIKeyListResponse struct {
	Object string               `json:"object"`
	Data   []OpenAIProjectAPIKey `json:"data"`
}
