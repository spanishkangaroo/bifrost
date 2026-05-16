package anthropic

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/maximhq/bifrost/admin/provider"
)

const defaultBaseURL = "https://api.anthropic.com/v1/"

// Client is an HTTP client for the Anthropic Admin API.
type Client struct {
	baseURL    string
	httpClient *http.Client
}

// NewClient creates a new Anthropic admin API client.
func NewClient(apiKey string) *Client {
	return &Client{
		baseURL:    defaultBaseURL,
		httpClient: &http.Client{},
	}
}

func (c *Client) do(ctx context.Context, method, path string, apiKey string, body io.Reader) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, body)
	if err != nil {
		return nil, fmt.Errorf("anthropic request error: %w", err)
	}
	req.Header.Set("x-api-key", apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("anthropic request error: %w", err)
	}
	return resp, nil
}

func (c *Client) handleResponse(resp *http.Response) ([]byte, error) {
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("anthropic read response error: %w", err)
	}
	if resp.StatusCode >= 400 {
		if resp.StatusCode == 401 {
			return nil, fmt.Errorf("%w: %s", provider.ErrInvalidCredentials, string(b))
		}
		if resp.StatusCode == 429 {
			return nil, fmt.Errorf("%w: %s", provider.ErrRateLimited, string(b))
		}
		return nil, fmt.Errorf("anthropic api error: %d %s", resp.StatusCode, string(b))
	}
	return b, nil
}

func (c *Client) get(ctx context.Context, path string, apiKey string) ([]byte, error) {
	resp, err := c.do(ctx, http.MethodGet, path, apiKey, nil)
	if err != nil {
		return nil, err
	}
	return c.handleResponse(resp)
}

func (c *Client) post(ctx context.Context, path string, apiKey string, payload any) ([]byte, error) {
	var body io.Reader
	if payload != nil {
		data, err := json.Marshal(payload)
		if err != nil {
			return nil, fmt.Errorf("anthropic marshal error: %w", err)
		}
		body = strings.NewReader(string(data))
	}
	resp, err := c.do(ctx, http.MethodPost, path, apiKey, body)
	if err != nil {
		return nil, err
	}
	return c.handleResponse(resp)
}

func (c *Client) delete(ctx context.Context, path string, apiKey string) error {
	resp, err := c.do(ctx, http.MethodDelete, path, apiKey, nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		if resp.StatusCode == 401 {
			return fmt.Errorf("%w: %s", provider.ErrInvalidCredentials, string(b))
		}
		if resp.StatusCode == 429 {
			return fmt.Errorf("%w: %s", provider.ErrRateLimited, string(b))
		}
		bodyStr := string(b)
		if resp.StatusCode == 404 && strings.Contains(bodyStr, "cannot remove org admin") {
			return fmt.Errorf("anthropic api error: %d %s", resp.StatusCode, bodyStr)
		}
		return fmt.Errorf("anthropic api error: %d %s", resp.StatusCode, bodyStr)
	}
	return nil
}

// GetOrganization retrieves the current organization.
func (c *Client) GetOrganization(ctx context.Context, apiKey string) (*AnthropicOrganization, error) {
	b, err := c.get(ctx, "organizations/me", apiKey)
	if err != nil {
		return nil, err
	}
	var org AnthropicOrganization
	if err := json.Unmarshal(b, &org); err != nil {
		return nil, fmt.Errorf("anthropic unmarshal organization error: %w", err)
	}
	return &org, nil
}

// ListUsers lists all users in the organization with cursor pagination.
func (c *Client) ListUsers(ctx context.Context, apiKey string) ([]AnthropicUser, error) {
	var allUsers []AnthropicUser
	cursor := ""
	for {
		path := "organizations/users"
		if cursor != "" {
			path += "?cursor=" + cursor
		}
		b, err := c.get(ctx, path, apiKey)
		if err != nil {
			return nil, err
		}
		var resp AnthropicUserListResponse
		if err := json.Unmarshal(b, &resp); err != nil {
			return nil, fmt.Errorf("anthropic unmarshal users error: %w", err)
		}
		allUsers = append(allUsers, resp.Data...)
		if !resp.HasMore || resp.NextCursor == nil {
			break
		}
		cursor = *resp.NextCursor
	}
	return allUsers, nil
}

// UpdateUserRole updates a user's role in the organization.
func (c *Client) UpdateUserRole(ctx context.Context, apiKey string, userID string, role string) error {
	req := AnthropicUpdateUserRoleRequest{Role: role}
	_, err := c.post(ctx, "organizations/users/"+userID, apiKey, req)
	return err
}

// RemoveUser removes a user from the organization.
func (c *Client) RemoveUser(ctx context.Context, apiKey string, userID string) error {
	return c.delete(ctx, "organizations/users/"+userID, apiKey)
}

// CreateInvite creates an invite for a user.
func (c *Client) CreateInvite(ctx context.Context, apiKey string, email string) (*AnthropicInvite, error) {
	req := AnthropicInviteRequest{Email: email}
	b, err := c.post(ctx, "organizations/invites", apiKey, req)
	if err != nil {
		return nil, err
	}
	var resp AnthropicInvite
	if err := json.Unmarshal(b, &resp); err != nil {
		return nil, fmt.Errorf("anthropic unmarshal invite error: %w", err)
	}
	return &resp, nil
}

// ListInvites lists all pending invites.
func (c *Client) ListInvites(ctx context.Context, apiKey string) ([]AnthropicInvite, error) {
	b, err := c.get(ctx, "organizations/invites", apiKey)
	if err != nil {
		return nil, err
	}
	var resp struct {
		Data []AnthropicInvite `json:"data"`
	}
	if err := json.Unmarshal(b, &resp); err != nil {
		return nil, fmt.Errorf("anthropic unmarshal invites error: %w", err)
	}
	return resp.Data, nil
}

// DeleteInvite deletes an invite.
func (c *Client) DeleteInvite(ctx context.Context, apiKey string, inviteID string) error {
	return c.delete(ctx, "organizations/invites/"+inviteID, apiKey)
}

// ListWorkspaces lists all workspaces with cursor pagination.
func (c *Client) ListWorkspaces(ctx context.Context, apiKey string) ([]AnthropicWorkspace, error) {
	var allWorkspaces []AnthropicWorkspace
	cursor := ""
	for {
		path := "organizations/workspaces"
		if cursor != "" {
			path += "?cursor=" + cursor
		}
		b, err := c.get(ctx, path, apiKey)
		if err != nil {
			return nil, err
		}
		var resp AnthropicWorkspaceListResponse
		if err := json.Unmarshal(b, &resp); err != nil {
			return nil, fmt.Errorf("anthropic unmarshal workspaces error: %w", err)
		}
		allWorkspaces = append(allWorkspaces, resp.Data...)
		if !resp.HasMore || resp.NextCursor == nil {
			break
		}
		cursor = *resp.NextCursor
	}
	return allWorkspaces, nil
}

// ListWorkspaceMembers lists all members of a workspace.
func (c *Client) ListWorkspaceMembers(ctx context.Context, apiKey string, workspaceID string) ([]AnthropicWorkspaceMember, error) {
	b, err := c.get(ctx, "organizations/workspaces/"+workspaceID+"/members", apiKey)
	if err != nil {
		return nil, err
	}
	var resp struct {
		Data []AnthropicWorkspaceMember `json:"data"`
	}
	if err := json.Unmarshal(b, &resp); err != nil {
		return nil, fmt.Errorf("anthropic unmarshal workspace members error: %w", err)
	}
	return resp.Data, nil
}

// AddWorkspaceMember adds a user to a workspace.
func (c *Client) AddWorkspaceMember(ctx context.Context, apiKey string, workspaceID string, userID string, role string) error {
	req := AnthropicWorkspaceMemberRequest{UserID: userID, Role: role}
	_, err := c.post(ctx, "organizations/workspaces/"+workspaceID+"/members", apiKey, req)
	return err
}

// UpdateWorkspaceMember updates a workspace member's role.
func (c *Client) UpdateWorkspaceMember(ctx context.Context, apiKey string, workspaceID string, userID string, role string) error {
	req := AnthropicWorkspaceMemberRequest{UserID: userID, Role: role}
	_, err := c.post(ctx, "organizations/workspaces/"+workspaceID+"/members/"+userID, apiKey, req)
	return err
}

// RemoveWorkspaceMember removes a user from a workspace.
func (c *Client) RemoveWorkspaceMember(ctx context.Context, apiKey string, workspaceID string, userID string) error {
	return c.delete(ctx, "organizations/workspaces/"+workspaceID+"/members/"+userID, apiKey)
}

// ListAPIKeys lists all API keys with cursor pagination.
func (c *Client) ListAPIKeys(ctx context.Context, apiKey string) ([]AnthropicAPIKey, error) {
	var allKeys []AnthropicAPIKey
	cursor := ""
	for {
		path := "organizations/api_keys"
		if cursor != "" {
			path += "?cursor=" + cursor
		}
		b, err := c.get(ctx, path, apiKey)
		if err != nil {
			return nil, err
		}
		var resp AnthropicAPIKeyListResponse
		if err := json.Unmarshal(b, &resp); err != nil {
			return nil, fmt.Errorf("anthropic unmarshal api keys error: %w", err)
		}
		allKeys = append(allKeys, resp.Data...)
		if !resp.HasMore || resp.NextCursor == nil {
			break
		}
		cursor = *resp.NextCursor
	}
	return allKeys, nil
}

// UpdateAPIKey updates an API key's status.
func (c *Client) UpdateAPIKey(ctx context.Context, apiKey string, keyID string, status string) error {
	req := AnthropicAPIKeyUpdateRequest{Status: status}
	_, err := c.post(ctx, "organizations/api_keys/"+keyID, apiKey, req)
	return err
}
