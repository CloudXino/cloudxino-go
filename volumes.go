package cloudxino

import (
	"context"
	"net/http"
	"net/url"
)

// Volume states (Volume.Status).
const (
	VolumePending   = "pending"
	VolumeAvailable = "available" // made, not attached
	VolumeBound     = "bound"     // attached
	VolumeAttaching = "attaching"
	VolumeDetaching = "detaching"
	VolumeDeleting  = "deleting"
	VolumeError     = "error"
)

// VolumesService manages block storage volumes (/v1/mpvc): disks attached to CC2 servers in the
// same region, billed per GB while they exist. A volume's data outlives the server.
type VolumesService struct{ c *Client }

// Volume is a block storage volume. Size is in bytes.
type Volume struct {
	Id            string  `json:"id"`
	Name          string  `json:"name"`
	Size          int64   `json:"size"`
	StorageClass  *string `json:"storage_class"`
	Status        string  `json:"status"`
	Region        *string `json:"region"`
	Mc2InstanceId *string `json:"mc2_instance_id"`
	ClusterId     *string `json:"cluster_id"`
	AttachedTo    *string `json:"attached_to"`
	Device        *string `json:"device"`
	Serial        *string `json:"serial"`
	ManagedBy     *string `json:"managed_by"`
	CreatedAt     *string `json:"created_at"`
}

// ListVolumesOptions narrows List to one project.
type ListVolumesOptions struct {
	ProjectID string
}

// GiB is a size in bytes for CreatePVCRequest.Size.
const GiB = 1 << 30

func (s *VolumesService) List(ctx context.Context, opts *ListVolumesOptions) ([]Volume, error) {
	q := url.Values{}
	if opts != nil && opts.ProjectID != "" {
		q.Set("project_id", opts.ProjectID)
	}
	return getList[Volume](ctx, s.c, "/v1/mpvc", q)
}

func (s *VolumesService) Get(ctx context.Context, id string) (*Volume, error) {
	return getOne[Volume](ctx, s.c, "/v1/mpvc"+p(id))
}

// Create makes a volume (Size in bytes, e.g. 20*GiB). With Mc2InstanceId it is made in that
// server's region and attached to it. Wait with WaitReady.
func (s *VolumesService) Create(ctx context.Context, req CreatePVCRequest, idempotencyKey ...string) (*Volume, error) {
	return send[Volume](ctx, s.c, http.MethodPost, "/v1/mpvc", req, idempotencyKey)
}

// Attach attaches the volume to a CC2 server in its region. Wait with WaitReady.
func (s *VolumesService) Attach(ctx context.Context, id, serverID string) error {
	_, err := send[map[string]any](ctx, s.c, http.MethodPost, "/v1/mpvc"+p(id, "attach"),
		AttachPVCRequest{ResourceId: serverID, ResourceType: "mc2"}, nil)
	return err
}

// Detach takes the volume off its server; the data stays. Wait with WaitReady.
func (s *VolumesService) Detach(ctx context.Context, id string) error {
	_, err := send[map[string]any](ctx, s.c, http.MethodPost, "/v1/mpvc"+p(id, "detach"), nil, nil)
	return err
}

// Delete deletes the volume and its data. Wait with WaitDeleted.
func (s *VolumesService) Delete(ctx context.Context, id string) error {
	return del(ctx, s.c, "/v1/mpvc"+p(id))
}

// WaitReady waits until the volume is no longer pending, attaching or detaching.
func (s *VolumesService) WaitReady(ctx context.Context, id string, opts *WaitOptions) (*Volume, error) {
	var last *Volume
	err := waitFor(ctx, opts, func(ctx context.Context) (bool, error) {
		v, err := s.Get(ctx, id)
		if err != nil {
			return false, err
		}
		last = v
		switch v.Status {
		case VolumeAvailable, VolumeBound:
			return true, nil
		case VolumeError, VolumeDeleting:
			return false, &ErrStuck{Kind: "volume", ID: id, Status: v.Status}
		}
		return false, nil
	})
	return last, err
}

// WaitDeleted waits until the volume is gone (GET answers 404).
func (s *VolumesService) WaitDeleted(ctx context.Context, id string, opts *WaitOptions) error {
	return waitFor(ctx, opts, func(ctx context.Context) (bool, error) {
		_, err := s.Get(ctx, id)
		if IsNotFound(err) {
			return true, nil
		}
		return false, err
	})
}
