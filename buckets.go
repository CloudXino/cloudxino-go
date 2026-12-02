package cloudxino

import (
	"context"
	"net/http"
	"net/url"
)

// Bucket states (Bucket.Status).
const (
	BucketCreating = "creating"
	BucketActive   = "active"
	BucketError    = "error"
	BucketDeleting = "deleting"
)

// BucketsService manages object storage (CS3) buckets (/v1/ms3), S3-compatible. Put and get
// objects with any S3 client and the account's keys (Credentials).
type BucketsService struct{ c *Client }

// Bucket is an object storage bucket.
type Bucket struct {
	Id           string  `json:"id"`
	Name         string  `json:"name"`
	Region       string  `json:"region"`
	Status       string  `json:"status"`
	SizeBytes    *int64  `json:"size_bytes"`
	ObjectCount  *int64  `json:"object_count"`
	PublicAccess bool    `json:"public_access"`
	ProjectId    string  `json:"project_id"`
	Endpoint     *string `json:"endpoint"`
	CreatedAt    *string `json:"created_at"`
}

// S3Credentials are the team's S3 keys, good for every bucket.
type S3Credentials struct {
	Endpoint  string `json:"endpoint"`
	Region    string `json:"region"`
	AccessKey string `json:"access_key"`
	SecretKey string `json:"secret_key"`
}

// ListBucketsOptions narrows List to one project.
type ListBucketsOptions struct {
	ProjectID string
}

func (s *BucketsService) List(ctx context.Context, opts *ListBucketsOptions) ([]Bucket, error) {
	q := url.Values{}
	if opts != nil && opts.ProjectID != "" {
		q.Set("project_id", opts.ProjectID)
	}
	return getList[Bucket](ctx, s.c, "/v1/ms3", q)
}

func (s *BucketsService) Get(ctx context.Context, id string) (*Bucket, error) {
	return getOne[Bucket](ctx, s.c, "/v1/ms3"+p(id))
}

// Create makes a bucket; its name must be free across the platform.
func (s *BucketsService) Create(ctx context.Context, req CreateS3Request, idempotencyKey ...string) (*Bucket, error) {
	return send[Bucket](ctx, s.c, http.MethodPost, "/v1/ms3", req, idempotencyKey)
}

// SetPublic makes every object readable by anyone (true) or private again (false).
func (s *BucketsService) SetPublic(ctx context.Context, id string, public bool) (*Bucket, error) {
	if _, err := send[map[string]any](ctx, s.c, http.MethodPatch, "/v1/ms3"+p(id, "access"), UpdateAccessRequest{PublicAccess: public}, nil); err != nil {
		return nil, err
	}
	return s.Get(ctx, id)
}

// Delete deletes the bucket and every object in it.
func (s *BucketsService) Delete(ctx context.Context, id string) error {
	return del(ctx, s.c, "/v1/ms3"+p(id))
}

// Credentials answers the team's S3 access and secret keys.
func (s *BucketsService) Credentials(ctx context.Context) (*S3Credentials, error) {
	return getOne[S3Credentials](ctx, s.c, "/v1/ms3/account/credentials")
}

// RotateCredentials replaces the team's S3 keys; the old ones stop working.
func (s *BucketsService) RotateCredentials(ctx context.Context) (*S3Credentials, error) {
	return send[S3Credentials](ctx, s.c, http.MethodPost, "/v1/ms3/account/credentials/rotate", nil, nil)
}
