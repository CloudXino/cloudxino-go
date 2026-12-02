package cloudxino

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"testing"
	"time"
)

func TestServerActionsSendTheRightRequests(t *testing.T) {
	c, f := newFake(t, func(w http.ResponseWriter, r *http.Request, n int) {
		switch r.URL.Path {
		case "/api/v1/mc2/s1/snapshot":
			writeJSON(w, 200, map[string]any{"id": "b1", "name": "before-upgrade", "status": "creating"})
		case "/api/v1/mc2/s1/backup-policy":
			writeJSON(w, 200, map[string]any{"daily": true, "keep_days": 14, "hour_utc": 20, "max_keep_days": 30})
		case "/api/v1/mc2/s1/volumes":
			if r.Method == http.MethodGet {
				writeJSON(w, 200, []any{map[string]any{"id": "v1", "name": "data", "size": 10 * GiB, "status": "bound"}})
				return
			}
			writeJSON(w, 202, map[string]any{"id": "v2", "name": "logs", "size": 20 * GiB, "status": "pending"})
		case "/api/v1/mc2/s1/volumes/v1":
			writeJSON(w, 202, map[string]any{"id": "v1", "name": "data", "size": 10 * GiB, "status": "detaching"})
		default:
			writeJSON(w, 200, map[string]any{"message": "ok", "status": "rebuilding"})
		}
	})
	ctx := context.Background()
	res, err := c.Servers.Rebuild(ctx, "s1", RebuildMC2Request{Image: "ubuntu-24.04"})
	if err != nil || res.Status != ServerRebuilding || f.calls[0].Path != "/api/v1/mc2/s1/rebuild" || f.calls[0].Body != `{"image":"ubuntu-24.04"}` {
		t.Fatalf("rebuild res=%v err=%v sent %s", res, err, f.calls[0].Body)
	}
	b, err := c.Servers.Snapshot(ctx, "s1", "before-upgrade")
	if err != nil || b.Id != "b1" || f.calls[1].Body != `{"name":"before-upgrade"}` {
		t.Fatalf("snapshot b=%v err=%v", b, err)
	}
	pol, err := c.Servers.SetBackupPolicy(ctx, "s1", true, 14)
	if err != nil || pol.KeepDays != 14 || f.calls[2].Method != http.MethodPut || f.calls[2].Body != `{"daily":true,"keep_days":14}` {
		t.Fatalf("policy=%v err=%v sent %s", pol, err, f.calls[2].Body)
	}
	if _, err := c.Servers.SetBackupPolicy(ctx, "s1", false, 0); err != nil || f.calls[3].Body != `{"daily":false}` {
		t.Fatalf("policy off sent %s err=%v", f.calls[3].Body, err)
	}
	vols, err := c.Servers.Volumes(ctx, "s1")
	if err != nil || len(vols) != 1 || vols[0].Size != 10*GiB {
		t.Fatalf("vols=%v err=%v", vols, err)
	}
	name, size := "logs", 20
	v, err := c.Servers.AttachVolume(ctx, "s1", AttachVolumeRequest{Name: &name, SizeGb: &size})
	if err != nil || v.Id != "v2" || f.calls[5].Body != `{"name":"logs","size_gb":20}` {
		t.Fatalf("attach v=%v err=%v sent %s", v, err, f.calls[5].Body)
	}
	if v, err := c.Servers.DetachVolume(ctx, "s1", "v1"); err != nil || v.Status != VolumeDetaching || f.calls[6].Method != http.MethodDelete {
		t.Fatalf("detach v=%v err=%v", v, err)
	}
}

func TestBackupsRestoreAndWait(t *testing.T) {
	c, f := newFake(t, func(w http.ResponseWriter, r *http.Request, n int) {
		switch {
		case r.URL.Path == "/api/v1/backups/b1/restore":
			writeJSON(w, 200, map[string]any{"message": "Restore started", "status": "restoring"})
		case n < 3:
			writeJSON(w, 200, map[string]any{"id": "b1", "name": "x", "status": "creating"})
		default:
			writeJSON(w, 200, map[string]any{"id": "b1", "name": "x", "status": "error", "error_message": "disk full"})
		}
	})
	ctx := context.Background()
	_, err := c.Backups.WaitCompleted(ctx, "b1", &WaitOptions{Interval: time.Millisecond})
	var stuck *ErrStuck
	if !errors.As(err, &stuck) || stuck.Detail != "disk full" {
		t.Fatalf("err=%v", err)
	}
	res, err := c.Backups.Restore(ctx, "b1")
	if err != nil || res.Status != ServerRestoring || f.calls[len(f.calls)-1].Body != `{}` {
		t.Fatalf("res=%v err=%v", res, err)
	}
}

func TestVolumesAttachDetach(t *testing.T) {
	c, f := newFake(t, func(w http.ResponseWriter, r *http.Request, n int) {
		writeJSON(w, 200, map[string]any{"message": "ok"})
	})
	ctx := context.Background()
	if err := c.Volumes.Attach(ctx, "v1", "s1"); err != nil {
		t.Fatal(err)
	}
	var body map[string]any
	_ = json.Unmarshal([]byte(f.calls[0].Body), &body)
	if f.calls[0].Path != "/api/v1/mpvc/v1/attach" || body["resource_id"] != "s1" || body["resource_type"] != "mc2" {
		t.Fatalf("attach sent %s %s", f.calls[0].Path, f.calls[0].Body)
	}
	if err := c.Volumes.Detach(ctx, "v1"); err != nil || f.calls[1].Path != "/api/v1/mpvc/v1/detach" {
		t.Fatal(err)
	}
	if _, err := c.Volumes.Create(ctx, CreatePVCRequest{Name: "data", Size: 10 * GiB}); err != nil || f.calls[2].Body != `{"name":"data","size":10737418240}` {
		t.Fatalf("create sent %s err=%v", f.calls[2].Body, err)
	}
}
