package cloudxino

import (
	"context"
	"net/http"
	"testing"
)

func TestDatabasesRequests(t *testing.T) {
	c, f := newFake(t, func(w http.ResponseWriter, r *http.Request, n int) {
		switch r.URL.Path {
		case "/api/v1/mrds/d1/users":
			if r.Method == http.MethodGet {
				writeJSON(w, 200, map[string]any{"users": []any{map[string]any{"username": "app", "host": "%", "protected": true}}})
				return
			}
			writeJSON(w, 200, map[string]any{"username": "report", "password": "s3cret"})
		case "/api/v1/mrds/d1/databases":
			writeJSON(w, 200, map[string]any{"databases": []any{map[string]any{"name": "app", "size_bytes": 1024, "tables": 3}}})
		case "/api/v1/mrds/d1/backups":
			writeJSON(w, 200, map[string]any{"enabled": true, "backups": []any{map[string]any{"id": "b1", "name": "x", "kind": "manual", "status": "completed"}}})
		default:
			writeJSON(w, 200, map[string]any{"id": "d1", "name": "shop", "engine": "mysql", "status": "available", "trusted_sources": []any{}})
		}
	})
	ctx := context.Background()
	src := []TrustedSource{{Type: TrustedServer, Id: "s1"}}
	if _, err := c.Databases.Update(ctx, "d1", UpdateRDSRequest{TrustedSources: &src}); err != nil || f.calls[0].Body != `{"trusted_sources":[{"id":"s1","type":"vps"}]}` {
		t.Fatalf("update sent %s err=%v", f.calls[0].Body, err)
	}
	users, err := c.Databases.ListUsers(ctx, "d1")
	if err != nil || len(users) != 1 || !users[0].Protected {
		t.Fatalf("users=%v err=%v", users, err)
	}
	u, err := c.Databases.CreateUser(ctx, "d1", NewUser{Username: "report"})
	if err != nil || *u.Password != "s3cret" {
		t.Fatalf("user=%v err=%v", u, err)
	}
	dbs, err := c.Databases.ListSchemas(ctx, "d1")
	if err != nil || dbs[0].Tables != 3 {
		t.Fatalf("dbs=%v err=%v", dbs, err)
	}
	bs, err := c.Databases.ListBackups(ctx, "d1")
	if err != nil || bs[0].Kind != "manual" {
		t.Fatalf("backups=%v err=%v", bs, err)
	}
	if _, err := c.Databases.RestoreBackup(ctx, "b1", RestoreRDSRequest{Name: "shop-copy"}); err != nil || f.calls[5].Path != "/api/v1/mrds/backups/b1/restore" {
		t.Fatalf("restore %s err=%v", f.calls[5].Path, err)
	}
	if err := c.Databases.DeleteUser(ctx, "d1", "report"); err != nil || f.calls[6].Path != "/api/v1/mrds/d1/users/report" {
		t.Fatal(err)
	}
}

func TestBucketsAndRegistries(t *testing.T) {
	c, f := newFake(t, func(w http.ResponseWriter, r *http.Request, n int) {
		switch r.URL.Path {
		case "/api/v1/ms3/b1":
			writeJSON(w, 200, map[string]any{"id": "b1", "name": "assets", "public_access": true, "status": "active"})
		case "/api/v1/ms3/account/credentials/rotate":
			writeJSON(w, 200, map[string]any{"endpoint": "https://s3.example.com", "access_key": "AK", "secret_key": "SK"})
		default:
			writeJSON(w, 200, map[string]any{"message": "ok"})
		}
	})
	ctx := context.Background()
	b, err := c.Buckets.SetPublic(ctx, "b1", true)
	if err != nil || !b.PublicAccess || f.calls[0].Method != http.MethodPatch || f.calls[0].Body != `{"public_access":true}` {
		t.Fatalf("b=%v err=%v", b, err)
	}
	cr, err := c.Buckets.RotateCredentials(ctx)
	if err != nil || cr.AccessKey != "AK" {
		t.Fatalf("cr=%v err=%v", cr, err)
	}
	if err := c.Registries.DeleteArtifact(ctx, "r1", "web", "sha256:abc"); err != nil {
		t.Fatal(err)
	}
	got := f.calls[3]
	if got.Method != http.MethodDelete || got.Path != "/api/v1/registries/r1/artifacts" || got.Query != "digest=sha256%3Aabc&repository=web" {
		t.Fatalf("sent %s %s?%s", got.Method, got.Path, got.Query)
	}
}
