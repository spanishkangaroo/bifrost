package openai

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/maximhq/bifrost/admin/provider"
)

const defaultBaseURL = "https://api.openai.com/v1/"

// Client is an HTTP client for the OpenAI Admin API.
type Client struct {
	baseURL    string
	httpClient *http.Client
}

// NewClient creates a new OpenAI admin API client.
func NewClient(apiKey string) *Client {
	return &Client{
		baseURL:    defaultBaseURL,
		httpClient: &http.Client{},
	}
}

func (c *Client) do(ctx context.Context, method, path string, apiKey string, body io.Reader) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, body)
	if err != nil {
		return nil, fmt.Errorf("openai request error: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("openai request error: %w", err)
	}
	return resp, nil
}

func (c *Client) handleResponse(resp *http.Response) ([]byte, error) {
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("openai read response error: %w", err)
	}
	if resp.StatusCode >= 400 {
		if resp.StatusCode == 401 {
			return nil, fmt.Errorf("%w: %s", provider.ErrInvalidCredentials, string(b))
		}
		if resp.StatusCode == 429 {
			return nil, fmt.Errorf("%w: %s", provider.ErrRateLimited, string(b))
		}
		return nil, fmt.Errorf("openai api error: %d %s", resp.StatusCode, string(b))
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
			return nil, fmt.Errorf("openai marshal error: %w", err)
		}
		body = newReader(data)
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
		return fmt.Errorf("openai api error: %d %s", resp.StatusCode, string(b))
	}
	return nil
}

// GetOrganization retrieves the current organization.
func (c *Client) GetOrganization(ctx context.Context, apiKey string) (*OpenAIOrganization, error) {
	b, err := c.get(ctx, "organization", apiKey)
	if err != nil {
		return nil, err
	}
	var org OpenAIOrganization
	if err := json.Unmarshal(b, &org); err != nil {
		return nil, fmt.Errorf("openai unmarshal organization error: %w", err)
	}
	return &org, nil
}

// ListUsers lists all users in the organization with pagination.
func (c *Client) ListUsers(ctx context.Context, apiKey string) ([]OpenAIUser, error) {
	var allUsers []OpenAIUser
	after := ""
	for {
		path := "organization/users"
		if after != "" {
			path += "?after=" + after
		}
		b, err := c.get(ctx, path, apiKey)
		if err != nil {
			return nil, err
		}
		var resp OpenAIUserListResponse
		if err := json.Unmarshal(b, &resp); err != nil {
			return nil, fmt.Errorf("openai unmarshal users error: %w", err)
		}
		allUsers = append(allUsers, resp.Data...)
		if !resp.HasMore || resp.LastID == nil {
			break
		}
		after = *resp.LastID
	}
	return allUsers, nil
}

// InviteUser invites a user to the organization.
func (c *Client) InviteUser(ctx context.Context, apiKey string, email string, role string) (*OpenAIInviteResponse, error) {
	req := OpenAIInviteRequest{Email: email, Role: role}
	b, err := c.post(ctx, "organization/invites", apiKey, req)
	if err != nil {
		return nil, err
	}
	var resp OpenAIInviteResponse
	if err := json.Unmarshal(b, &resp); err != nil {
		return nil, fmt.Errorf("openai unmarshal invite error: %w", err)
	}
	return &resp, nil
}

// RemoveUser removes a user from the organization.
func (c *Client) RemoveUser(ctx context.Context, apiKey string, userID string) error {
	return c.delete(ctx, "organization/users/"+userID, apiKey)
}

// ListAPIKeys lists all API keys in the organization.
func (c *Client) ListAPIKeys(ctx context.Context, apiKey string) ([]OpenAIAPIKey, error) {
	b, err := c.get(ctx, "organization/api_keys", apiKey)
	if err != nil {
		return nil, err
	}
	var resp OpenAIAPIKeyListResponse
	if err := json.Unmarshal(b, &resp); err != nil {
		return nil, fmt.Errorf("openai unmarshal api keys error: %w", err)
	}
	return resp.Data, nil
}

// CreateAPIKey creates a new API key. Returns the key metadata and the raw secret value.
func (c *Client) CreateAPIKey(ctx context.Context, apiKey string, name string) (*OpenAIAPIKey, string, error) {
	req := OpenAIAPIKeyCreateRequest{Name: name}
	b, err := c.post(ctx, "organization/api_keys", apiKey, req)
	if err != nil {
		return nil, "", err
	}
	var resp OpenAIAPIKeyCreateResponse
	if err := json.Unmarshal(b, &resp); err != nil {
		return nil, "", fmt.Errorf("openai unmarshal create api key error: %w", err)
	}
	key := &OpenAIAPIKey{
		ID:            resp.ID,
		Name:          &resp.Name,
		RedactedValue: resp.RedactedValue,
		CreatedAt:     resp.CreatedAt,
	}
	key.Owner.ID = resp.Owner.ID
	key.Owner.Name = resp.Owner.Name
	return key, resp.Value, nil
}

// DeleteAPIKey deletes an API key.
func (c *Client) DeleteAPIKey(ctx context.Context, apiKey string, keyID string) error {
	return c.delete(ctx, "organization/api_keys/"+keyID, apiKey)
}

// ListProjects lists all projects in the organization with pagination.
func (c *Client) ListProjects(ctx context.Context, apiKey string) ([]OpenAIProject, error) {
	var allProjects []OpenAIProject
	after := ""
	for {
		path := "organization/projects"
		if after != "" {
			path += "?after=" + after
		}
		b, err := c.get(ctx, path, apiKey)
		if err != nil {
			return nil, err
		}
		var resp OpenAIProjectListResponse
		if err := json.Unmarshal(b, &resp); err != nil {
			return nil, fmt.Errorf("openai unmarshal projects error: %w", err)
		}
		allProjects = append(allProjects, resp.Data...)
		if !resp.HasMore {
			break
		}
		// OpenAI project pagination uses last_id implicitly; we need to get the last project's ID
		if len(resp.Data) > 0 {
			after = resp.Data[len(resp.Data)-1].ID
		} else {
			break
		}
	}
	return allProjects, nil
}

// ListProjectUsers lists all users in a project.
func (c *Client) ListProjectUsers(ctx context.Context, apiKey string, projectID string) ([]OpenAIProjectUser, error) {
	b, err := c.get(ctx, "organization/projects/"+projectID+"/users", apiKey)
	if err != nil {
		return nil, err
	}
	var resp struct {
		Object string               `json:"object"`
		Data   []OpenAIProjectUser `json:"data"`
	}
	if err := json.Unmarshal(b, &resp); err != nil {
		return nil, fmt.Errorf("openai unmarshal project users error: %w", err)
	}
	return resp.Data, nil
}

// AddProjectUser adds a user to a project.
func (c *Client) AddProjectUser(ctx context.Context, apiKey string, projectID string, userID string, role string) error {
	req := OpenAIProjectUserAddRequest{UserID: userID, Role: role}
	_, err := c.post(ctx, "organization/projects/"+projectID+"/users", apiKey, req)
	return err
}

// RemoveProjectUser removes a user from a project.
func (c *Client) RemoveProjectUser(ctx context.Context, apiKey string, projectID string, userID string) error {
	return c.delete(ctx, "organization/projects/"+projectID+"/users/"+userID, apiKey)
}

// ListProjectAPIKeys lists all API keys scoped to a project.
func (c *Client) ListProjectAPIKeys(ctx context.Context, apiKey string, projectID string) ([]OpenAIProjectAPIKey, error) {
	b, err := c.get(ctx, "organization/projects/"+projectID+"/api_keys", apiKey)
	if err != nil {
		return nil, err
	}
	var resp OpenAIProjectAPIKeyListResponse
	if err := json.Unmarshal(b, &resp); err != nil {
		return nil, fmt.Errorf("openai unmarshal project api keys error: %w", err)
	}
	return resp.Data, nil
}

// newReader creates an io.Reader from bytes.
func newReader(data []byte) io.Reader {
	return &byteReader{data: data}
}

type byteReader struct {
	data []byte
	pos  int
}

func (r *byteReader) Read(p []byte) (n int, err error) {
	if r.pos >= len(r.data) {
		return 0, io.EOF
	}
	n = copy(p, r.data[r.pos:])
	r.pos += n
	return n, nil
}
