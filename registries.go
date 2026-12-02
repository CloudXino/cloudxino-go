package cloudxino

import (
	"context"
	"net/http"
	"net/url"
)

// Container Hub registry states (ContainerRegistry.Status).
const (
	RegistryCreating = "creating"
	RegistryActive   = "active"
)

// ContainerRegistry is a Container Hub (CCH) registry: a private image registry at Endpoint
// (e.g. "registry.example.com/my-hub"). Written by hand like containerhosts.go. The API also
// answers with the robot login; the SDK leaves it out, since nothing here needs it.
type ContainerRegistry struct {
	Id        string  `json:"id"`
	Name      string  `json:"name"`
	Region    string  `json:"region"`
	Endpoint  string  `json:"endpoint"` // push and pull images as <Endpoint>/<image>:<tag>
	Status    string  `json:"status"`   // creating, active, ...
	ProjectId *string `json:"project_id,omitempty"`
	CreatedAt *string `json:"created_at,omitempty"`
}

// ListRegistriesOptions filters Registries.List by project.
type ListRegistriesOptions struct {
	ProjectID string
}

// RegistriesService manages Container Hub registries (/v1/registries).
type RegistriesService struct{ c *Client }

func (s *RegistriesService) List(ctx context.Context, opts *ListRegistriesOptions) ([]ContainerRegistry, error) {
	q := url.Values{}
	if opts != nil && opts.ProjectID != "" {
		q.Set("project_id", opts.ProjectID)
	}
	return getList[ContainerRegistry](ctx, s.c, "/v1/registries", q)
}

func (s *RegistriesService) Get(ctx context.Context, id string) (*ContainerRegistry, error) {
	return getOne[ContainerRegistry](ctx, s.c, "/v1/registries"+p(id))
}

// Create makes a registry; it is "creating" until its Endpoint is ready (WaitActive).
func (s *RegistriesService) Create(ctx context.Context, req CreateRegistryRequest, idempotencyKey ...string) (*ContainerRegistry, error) {
	return send[ContainerRegistry](ctx, s.c, http.MethodPost, "/v1/registries", req, idempotencyKey)
}

// Delete deletes the registry and every image in it.
func (s *RegistriesService) Delete(ctx context.Context, id string) error {
	return del(ctx, s.c, "/v1/registries"+p(id))
}

// Repository is an image repository in a registry.
type Repository struct {
	Name          string  `json:"name"`
	ArtifactCount int     `json:"artifact_count"`
	PullCount     int     `json:"pull_count"`
	UpdatedAt     *string `json:"updated_at"`
}

// Artifact is one pushed image (by digest) with its tags.
type Artifact struct {
	Digest    string   `json:"digest"`
	Tags      []string `json:"tags"`
	SizeBytes int64    `json:"size_bytes"`
	PushedAt  *string  `json:"pushed_at"`
	PulledAt  *string  `json:"pulled_at"`
}

func (s *RegistriesService) Repositories(ctx context.Context, id string) ([]Repository, error) {
	return getList[Repository](ctx, s.c, "/v1/registries"+p(id, "repositories"), nil)
}

func (s *RegistriesService) Artifacts(ctx context.Context, id, repository string) ([]Artifact, error) {
	return getList[Artifact](ctx, s.c, "/v1/registries"+p(id, "artifacts"), url.Values{"repository": {repository}})
}

// DeleteRepository deletes a repository and all its images.
func (s *RegistriesService) DeleteRepository(ctx context.Context, id, repository string) error {
	return s.c.do(ctx, request{method: http.MethodDelete, path: "/v1/registries" + p(id, "repositories"), query: url.Values{"repository": {repository}}}, nil)
}

// DeleteArtifact deletes one image (by digest) and its tags.
func (s *RegistriesService) DeleteArtifact(ctx context.Context, id, repository, digest string) error {
	return s.c.do(ctx, request{method: http.MethodDelete, path: "/v1/registries" + p(id, "artifacts"),
		query: url.Values{"repository": {repository}, "digest": {digest}}}, nil)
}

// WaitActive waits until the registry is active.
func (s *RegistriesService) WaitActive(ctx context.Context, id string, opts *WaitOptions) (*ContainerRegistry, error) {
	var last *ContainerRegistry
	err := waitFor(ctx, opts, func(ctx context.Context) (bool, error) {
		r, err := s.Get(ctx, id)
		if err != nil {
			return false, err
		}
		last = r
		switch r.Status {
		case RegistryActive:
			return true, nil
		case "error", "deleting":
			return false, &ErrStuck{Kind: "registry", ID: id, Status: r.Status}
		}
		return false, nil
	})
	return last, err
}
