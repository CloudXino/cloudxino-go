package cloudxino

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
)

// Database states (Database.Status).
const (
	DatabaseCreating  = "creating"
	DatabaseAvailable = "available"
	DatabaseUpdating  = "updating"
	DatabaseError     = "error"
	DatabaseDeleting  = "deleting"
)

// DatabasesService manages managed databases (/v1/mrds): MySQL, PostgreSQL or Valkey on the
// team's private network, reachable from the servers, clusters or hosting in TrustedSources.
// Billed per hour until deleted.
type DatabasesService struct{ c *Client }

// Database is a managed database. Written by hand: the API answers a free-form object.
type Database struct {
	Id             string          `json:"id"`
	Name           string          `json:"name"`
	Engine         string          `json:"engine"`
	Version        string          `json:"version"`
	Size           string          `json:"size"`
	Plan           string          `json:"plan"` // single or ha (3 nodes)
	Nodes          int             `json:"nodes"`
	ReadNodes      int             `json:"read_nodes"`
	ReadPort       *int            `json:"read_port"`
	StorageGb      int             `json:"storage_gb"`
	Region         string          `json:"region"`
	Status         string          `json:"status"`
	ErrorMessage   *string         `json:"error_message"`
	Endpoint       *string         `json:"endpoint"` // private address
	Port           *int            `json:"port"`
	DatabaseName   *string         `json:"database_name"`
	Username       *string         `json:"username"`
	TrustedSources []TrustedSource `json:"trusted_sources"`
	ProjectId      string          `json:"project_id"`
	Tags           []string        `json:"tags"`
	MaintenanceDay *int            `json:"maintenance_day"`
	MaintenanceHr  *int            `json:"maintenance_hour"`
	CreatedAt      *string         `json:"created_at"`
}

// Trusted source types (TrustedSource.Type).
const (
	TrustedServer  = "vps"
	TrustedCluster = "cluster"
	TrustedHosting = "hosting"
)

// DatabaseCredentials is how to connect as the main user.
type DatabaseCredentials struct {
	Host     string  `json:"host"`
	Port     int     `json:"port"`
	Username string  `json:"username"`
	Password string  `json:"password"`
	Database *string `json:"database"`
	SSLMode  *string `json:"ssl_mode"`
	URI      string  `json:"uri"`
}

// DatabaseUser is a user of a database; Password is only filled when one is made or reset.
type DatabaseUser struct {
	Username  string  `json:"username"`
	Host      string  `json:"host"`
	Access    *string `json:"access"` // readwrite or readonly
	Protected bool    `json:"protected"`
	Password  *string `json:"password,omitempty"`
}

// DatabaseSchema is a database (schema) inside a managed database.
type DatabaseSchema struct {
	Name      string `json:"name"`
	SizeBytes int64  `json:"size_bytes"`
	Tables    int    `json:"tables"`
}

// DatabaseBackup is a backup of a managed database, kept in object storage.
type DatabaseBackup struct {
	Id           string  `json:"id"`
	Name         string  `json:"name"`
	Kind         string  `json:"kind"` // manual or daily
	Status       string  `json:"status"`
	SizeBytes    int64   `json:"size_bytes"`
	ErrorMessage *string `json:"error_message"`
	CreatedAt    *string `json:"created_at"`
	ExpiresAt    *string `json:"expires_at"`
}

// ListDatabasesOptions narrows List to one project.
type ListDatabasesOptions struct {
	ProjectID string
}

func (s *DatabasesService) List(ctx context.Context, opts *ListDatabasesOptions) ([]Database, error) {
	q := url.Values{}
	if opts != nil && opts.ProjectID != "" {
		q.Set("project_id", opts.ProjectID)
	}
	return getList[Database](ctx, s.c, "/v1/mrds", q)
}

func (s *DatabasesService) Get(ctx context.Context, id string) (*Database, error) {
	return getOne[Database](ctx, s.c, "/v1/mrds"+p(id))
}

// Create starts building a database; wait with WaitAvailable.
func (s *DatabasesService) Create(ctx context.Context, req CreateRDSRequest, idempotencyKey ...string) (*Database, error) {
	return send[Database](ctx, s.c, http.MethodPost, "/v1/mrds", req, idempotencyKey)
}

// Update resizes the database, switches its plan, sets read nodes or replaces its trusted
// sources. It is "updating" until done; wait with WaitAvailable.
func (s *DatabasesService) Update(ctx context.Context, id string, req UpdateRDSRequest) (*Database, error) {
	return send[Database](ctx, s.c, http.MethodPatch, "/v1/mrds"+p(id), req, nil)
}

// UpdateSettings changes tags, project and the maintenance window (no restart).
func (s *DatabasesService) UpdateSettings(ctx context.Context, id string, req SettingsRequest) (*Database, error) {
	return send[Database](ctx, s.c, http.MethodPatch, "/v1/mrds"+p(id, "settings"), req, nil)
}

// Delete starts deleting the database and its data; wait with WaitDeleted.
func (s *DatabasesService) Delete(ctx context.Context, id string) error {
	return del(ctx, s.c, "/v1/mrds"+p(id))
}

// Credentials answers how to connect as the main user.
func (s *DatabasesService) Credentials(ctx context.Context, id string) (*DatabaseCredentials, error) {
	return getOne[DatabaseCredentials](ctx, s.c, "/v1/mrds"+p(id, "credentials"))
}

// ResetPassword sets a new password for the main user; Credentials shows it within a minute.
func (s *DatabasesService) ResetPassword(ctx context.Context, id string) error {
	_, err := send[map[string]any](ctx, s.c, http.MethodPost, "/v1/mrds"+p(id, "reset-password"), nil, nil)
	return err
}

func (s *DatabasesService) ListUsers(ctx context.Context, id string) ([]DatabaseUser, error) {
	var out struct {
		Users []DatabaseUser `json:"users"`
	}
	err := s.c.do(ctx, request{method: http.MethodGet, path: "/v1/mrds" + p(id, "users")}, &out)
	return out.Users, err
}

// CreateUser adds a user; the answer carries its password.
func (s *DatabasesService) CreateUser(ctx context.Context, id string, req NewUser) (*DatabaseUser, error) {
	return send[DatabaseUser](ctx, s.c, http.MethodPost, "/v1/mrds"+p(id, "users"), req, nil)
}

// ResetUserPassword gives a user a new password and answers it (nil for engines that set it later).
func (s *DatabasesService) ResetUserPassword(ctx context.Context, id, username string) (*DatabaseUser, error) {
	return send[DatabaseUser](ctx, s.c, http.MethodPost, "/v1/mrds"+p(id, "users", username, "reset-password"), nil, nil)
}

func (s *DatabasesService) DeleteUser(ctx context.Context, id, username string) error {
	return del(ctx, s.c, "/v1/mrds"+p(id, "users", username))
}

func (s *DatabasesService) ListSchemas(ctx context.Context, id string) ([]DatabaseSchema, error) {
	var out struct {
		Databases []DatabaseSchema `json:"databases"`
	}
	err := s.c.do(ctx, request{method: http.MethodGet, path: "/v1/mrds" + p(id, "databases")}, &out)
	return out.Databases, err
}

func (s *DatabasesService) CreateSchema(ctx context.Context, id, name string) error {
	_, err := send[map[string]any](ctx, s.c, http.MethodPost, "/v1/mrds"+p(id, "databases"), NewDatabase{Name: name}, nil)
	return err
}

func (s *DatabasesService) DeleteSchema(ctx context.Context, id, name string) error {
	return del(ctx, s.c, "/v1/mrds"+p(id, "databases", name))
}

func (s *DatabasesService) ListBackups(ctx context.Context, id string) ([]DatabaseBackup, error) {
	var out struct {
		Backups []DatabaseBackup `json:"backups"`
	}
	err := s.c.do(ctx, request{method: http.MethodGet, path: "/v1/mrds" + p(id, "backups")}, &out)
	return out.Backups, err
}

// Backup starts an on-demand backup (kept until deleted, billed by stored GB).
func (s *DatabasesService) Backup(ctx context.Context, id, name string) (*DatabaseBackup, error) {
	req := BackupRDSRequest{}
	if name != "" {
		req.Name = &name
	}
	return send[DatabaseBackup](ctx, s.c, http.MethodPost, "/v1/mrds"+p(id, "backups"), req, nil)
}

func (s *DatabasesService) DeleteBackup(ctx context.Context, id, backupID string) error {
	return del(ctx, s.c, "/v1/mrds"+p(id, "backups", backupID))
}

// RestoreBackup creates a new database from a backup; wait for it with WaitAvailable.
func (s *DatabasesService) RestoreBackup(ctx context.Context, backupID string, req RestoreRDSRequest) (*Database, error) {
	return send[Database](ctx, s.c, http.MethodPost, "/v1/mrds/backups"+p(backupID, "restore"), req, nil)
}

// Sizes answers the sizes with hourly prices per plan.
func (s *DatabasesService) Sizes(ctx context.Context) (json.RawMessage, error) {
	var out json.RawMessage
	err := s.c.do(ctx, request{method: http.MethodGet, path: "/v1/mrds/options/sizes"}, &out)
	return out, err
}

// WaitAvailable waits until the database is available (built or done changing).
func (s *DatabasesService) WaitAvailable(ctx context.Context, id string, opts *WaitOptions) (*Database, error) {
	var last *Database
	err := waitFor(ctx, opts, func(ctx context.Context) (bool, error) {
		d, err := s.Get(ctx, id)
		if err != nil {
			return false, err
		}
		last = d
		switch d.Status {
		case DatabaseAvailable, "running":
			return true, nil
		case DatabaseError, DatabaseDeleting:
			return false, &ErrStuck{Kind: "database", ID: id, Status: d.Status, Detail: strv(d.ErrorMessage)}
		}
		return false, nil
	})
	return last, err
}

// WaitDeleted waits until the database is gone (GET answers 404).
func (s *DatabasesService) WaitDeleted(ctx context.Context, id string, opts *WaitOptions) error {
	return waitFor(ctx, opts, func(ctx context.Context) (bool, error) {
		_, err := s.Get(ctx, id)
		if IsNotFound(err) {
			return true, nil
		}
		return false, err
	})
}
