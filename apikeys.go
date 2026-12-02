package cloudxino

import (
	"context"
	"net/http"
)

// APIKeysService manages API keys (/v1/api/keys). A key signs in as the member who made it, in the
// team it was made in, limited by its role. Everyone manages their own keys; the owner and admins
// also see and revoke the team's other keys.
type APIKeysService struct{ c *Client }

// APIKey is a key without its secret. The secret is only in the answer to Create and Regenerate.
type APIKey struct {
	Id         string  `json:"id"`
	Name       string  `json:"name"`
	KeyPrefix  string  `json:"key_prefix"`
	Role       string  `json:"role"`
	RoleLabel  string  `json:"role_label"`
	CreatedBy  *string `json:"created_by"`
	Mine       bool    `json:"mine"`
	CreatedAt  *string `json:"created_at"`
	ExpiresAt  *string `json:"expires_at"`
	Expired    bool    `json:"expired"`
	LastUsedAt *string `json:"last_used_at"`
	LastUsedIp *string `json:"last_used_ip"`
}

// NewAPIKey is a key with its secret, shown once.
type NewAPIKey struct {
	APIKey
	Key string `json:"key"`
}

type CreateAPIKeyRequest struct {
	Name string `json:"name"`
	// Role: admin, developer, billing or viewer (read-only); never more than your own role.
	Role string `json:"role,omitempty"`
	// ExpiresInDays: 0 (never), 30, 90 or 365.
	ExpiresInDays int `json:"expires_in_days,omitempty"`
}

// APIKeyOptions is what Create accepts for the calling member.
type APIKeyOptions struct {
	Roles []struct {
		Id    string `json:"id"`
		Label string `json:"label"`
	} `json:"roles"`
	ExpiryDays []int  `json:"expiry_days"`
	BaseUrl    string `json:"base_url"`
	DocsUrl    string `json:"docs_url"`
	MaxKeys    int    `json:"max_keys"`
}

func (s *APIKeysService) List(ctx context.Context) ([]APIKey, error) {
	return getList[APIKey](ctx, s.c, "/v1/api/keys", nil)
}

// Get finds a key in List; the API has no single-key read.
func (s *APIKeysService) Get(ctx context.Context, id string) (*APIKey, error) {
	keys, err := s.List(ctx)
	if err != nil {
		return nil, err
	}
	for i := range keys {
		if keys[i].Id == id {
			return &keys[i], nil
		}
	}
	return nil, &APIError{StatusCode: http.StatusNotFound, Code: CodeNotFound, Message: "API key not found", Method: http.MethodGet, Path: "/v1/api/keys/" + id}
}

func (s *APIKeysService) Create(ctx context.Context, req CreateAPIKeyRequest) (*NewAPIKey, error) {
	return send[NewAPIKey](ctx, s.c, http.MethodPost, "/v1/api/keys", req, nil)
}

// Regenerate gives one of your own keys a new secret; the old one stops working at once.
func (s *APIKeysService) Regenerate(ctx context.Context, id string) (*NewAPIKey, error) {
	return send[NewAPIKey](ctx, s.c, http.MethodPost, "/v1/api/keys"+p(id, "regenerate"), nil, nil)
}

// Delete revokes a key at once.
func (s *APIKeysService) Delete(ctx context.Context, id string) error {
	return del(ctx, s.c, "/v1/api/keys"+p(id))
}

func (s *APIKeysService) Options(ctx context.Context) (*APIKeyOptions, error) {
	return getOne[APIKeyOptions](ctx, s.c, "/v1/api/keys/options")
}
