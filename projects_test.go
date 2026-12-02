package cloudxino

import (
	"context"
	"net/http"
	"testing"
)

func TestProjectSetDefault(t *testing.T) {
	c, f := newFake(t, func(w http.ResponseWriter, r *http.Request, n int) {
		writeJSON(w, 200, map[string]any{"id": "p1", "name": "Prod", "is_default": true})
	})
	pr, err := c.Projects.SetDefault(context.Background(), "p1")
	if err != nil || pr.IsDefault == nil || !*pr.IsDefault || f.calls[0].Method != http.MethodPost || f.calls[0].Path != "/api/v1/projects/p1/set-default" {
		t.Fatalf("set-default: %+v %v", pr, err)
	}
}
