package cloudxino

import (
	"context"
	"net/http"
	"testing"
)

func TestAPIKeysAndDefaultProject(t *testing.T) {
	key := map[string]any{"id": "k1", "name": "ci", "key_prefix": "cx_ab", "role": "developer", "role_label": "Developer", "mine": true, "expired": false}
	c, f := newFake(t, func(w http.ResponseWriter, r *http.Request, n int) {
		switch {
		case r.URL.Path == "/api/v1/projects/p1/set-default":
			writeJSON(w, 200, map[string]any{"id": "p1", "name": "Prod", "is_default": true})
		case r.Method == http.MethodGet:
			writeJSON(w, 200, []any{key})
		case r.Method == http.MethodDelete:
			writeJSON(w, 200, map[string]any{"message": "API key deleted"})
		default:
			writeJSON(w, 201, map[string]any{"id": "k1", "name": "ci", "role": "developer", "key": "cx_secret"})
		}
	})
	ctx := context.Background()
	nk, err := c.APIKeys.Create(ctx, CreateAPIKeyRequest{Name: "ci", Role: "developer", ExpiresInDays: 90})
	if err != nil || nk.Key != "cx_secret" || nk.Id != "k1" || f.calls[0].Body != `{"name":"ci","role":"developer","expires_in_days":90}` {
		t.Fatalf("create: %+v %v %s", nk, err, f.calls[0].Body)
	}
	k, err := c.APIKeys.Get(ctx, "k1")
	if err != nil || k.KeyPrefix != "cx_ab" {
		t.Fatalf("get: %+v %v", k, err)
	}
	if _, err := c.APIKeys.Get(ctx, "nope"); !IsNotFound(err) {
		t.Fatalf("missing key: %v", err)
	}
	if _, err := c.APIKeys.Regenerate(ctx, "k1"); err != nil || f.calls[3].Path != "/api/v1/api/keys/k1/regenerate" {
		t.Fatalf("regenerate: %v %s", err, f.calls[3].Path)
	}
	if err := c.APIKeys.Delete(ctx, "k1"); err != nil {
		t.Fatal(err)
	}
	pr, err := c.Projects.SetDefault(ctx, "p1")
	if err != nil || pr.IsDefault == nil || !*pr.IsDefault || f.calls[5].Method != http.MethodPost {
		t.Fatalf("set-default: %+v %v", pr, err)
	}
}
