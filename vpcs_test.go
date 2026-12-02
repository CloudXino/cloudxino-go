package cloudxino

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"testing"
	"time"
)

func vpc() map[string]any {
	return map[string]any{"id": "v1", "name": "private", "description": nil, "region": "dhaka-1",
		"ip_range": "10.10.0.0/20", "status": "active", "is_default": false, "firewall_allow": true,
		"project_id": "p1", "member_count": 1, "created_at": "2026-12-01T00:00:00",
		"members": []any{map[string]any{"id": "s1", "name": "web", "status": "running", "ip_address": "203.0.113.5", "private_ip": "10.10.0.2"}}}
}

func TestVPCsCRUD(t *testing.T) {
	c, f := newFake(t, func(w http.ResponseWriter, r *http.Request, n int) {
		switch r.Method {
		case http.MethodGet:
			if r.URL.Path == "/api/v1/vpcs" {
				writeJSON(w, 200, []any{vpc()})
				return
			}
			writeJSON(w, 200, vpc())
		case http.MethodDelete:
			writeJSON(w, 200, map[string]any{"message": "VPC deleted"})
		default:
			writeJSON(w, 201, vpc())
		}
	})
	ctx := context.Background()
	list, err := c.VPCs.List(ctx, &ListVPCsOptions{Region: "dhaka-1"})
	if err != nil || len(list) != 1 || list[0].IpRange != "10.10.0.0/20" || f.calls[0].Query != "region=dhaka-1" {
		t.Fatalf("list=%v err=%v q=%q", list, err, f.calls[0].Query)
	}
	v, err := c.VPCs.Get(ctx, "v1")
	if err != nil || len(v.Members) != 1 || *v.Members[0].PrivateIp != "10.10.0.2" || f.calls[1].Path != "/api/v1/vpcs/v1" {
		t.Fatalf("v=%v err=%v", v, err)
	}
	name := "private"
	if _, err := c.VPCs.Create(ctx, CreateVPCRequest{Name: name}, "k1"); err != nil {
		t.Fatal(err)
	}
	got := f.calls[2]
	if got.Method != http.MethodPost || got.Path != "/api/v1/vpcs" || got.Header.Get("Idempotency-Key") != "k1" || got.Body != `{"name":"private"}` {
		t.Fatalf("create sent %s %s %s", got.Method, got.Path, got.Body)
	}
	allow := false
	if _, err := c.VPCs.Update(ctx, "v1", UpdateVPCRequest{FirewallAllow: &allow}); err != nil {
		t.Fatal(err)
	}
	if got := f.calls[3]; got.Method != http.MethodPatch || got.Body != `{"firewall_allow":false}` {
		t.Fatalf("update sent %s %s", got.Method, got.Body)
	}
	if err := c.VPCs.Delete(ctx, "v1"); err != nil || f.calls[4].Method != http.MethodDelete {
		t.Fatal(err)
	}
}

func TestServersSetVPC(t *testing.T) {
	c, f := newFake(t, func(w http.ResponseWriter, r *http.Request, n int) {
		writeJSON(w, 202, map[string]any{"to": nil, "error": nil, "reboot_needed": false, "pending": true})
	})
	ch, err := c.Servers.SetVPC(context.Background(), "s1", "", true)
	if err != nil || !ch.Pending {
		t.Fatalf("ch=%v err=%v", ch, err)
	}
	var body map[string]any
	_ = json.Unmarshal([]byte(f.calls[0].Body), &body)
	if f.calls[0].Path != "/api/v1/mc2/s1/vpc" || body["vpc_id"] != nil || body["reboot"] != true {
		t.Fatalf("sent %s %s", f.calls[0].Path, f.calls[0].Body)
	}
	if _, ok := body["vpc_id"]; !ok {
		t.Fatal("leaving a VPC must send vpc_id: null")
	}
}

func TestServersWaitVPC(t *testing.T) {
	c, _ := newFake(t, func(w http.ResponseWriter, r *http.Request, n int) {
		srv := map[string]any{"id": "s1", "status": "running", "vpc_change": map[string]any{"pending": true}}
		if n == 2 {
			srv["vpc_change"] = map[string]any{"pending": false, "error": "no free address"}
		}
		writeJSON(w, 200, srv)
	})
	_, err := c.Servers.WaitVPC(context.Background(), "s1", &WaitOptions{Interval: time.Millisecond})
	var stuck *ErrStuck
	if !errors.As(err, &stuck) || stuck.Detail != "no free address" {
		t.Fatalf("err=%v", err)
	}
}
