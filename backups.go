package cloudxino

import (
	"context"
	"net/http"
)

// Backup states (Backup.Status).
const (
	BackupCreating  = "creating"
	BackupCompleted = "completed"
	BackupError     = "error"
	BackupDeleting  = "deleting"
)

// BackupsService manages server backups and snapshots (/v1/backups). Take one with
// Servers.Snapshot, or turn on daily backups with Servers.SetBackupPolicy.
type BackupsService struct{ c *Client }

// Backup is a snapshot (Kind "manual") or a daily backup of a CC2 server.
type Backup struct {
	Id           string  `json:"id"`
	Name         string  `json:"name"`
	Type         string  `json:"type"`
	Kind         *string `json:"kind"`
	ResourceId   string  `json:"resource_id"`
	ResourceName *string `json:"resource_name"`
	SizeBytes    *int64  `json:"size_bytes"`
	Status       string  `json:"status"`
	Restorable   bool    `json:"restorable"`
	ErrorMessage *string `json:"error_message"`
	CreatedAt    *string `json:"created_at"`
	ExpiresAt    *string `json:"expires_at"`
}

func (s *BackupsService) List(ctx context.Context) ([]Backup, error) {
	return getList[Backup](ctx, s.c, "/v1/backups", nil)
}

func (s *BackupsService) Get(ctx context.Context, id string) (*Backup, error) {
	return getOne[Backup](ctx, s.c, "/v1/backups"+p(id))
}

// Restore writes the backup back over its server's disk (everything since is lost). The server
// goes to "restoring"; wait with Servers.WaitReady.
func (s *BackupsService) Restore(ctx context.Context, id string) (*ActionResult, error) {
	return send[ActionResult](ctx, s.c, http.MethodPost, "/v1/backups"+p(id, "restore"), RestoreBackupRequest{}, nil)
}

func (s *BackupsService) Delete(ctx context.Context, id string) error {
	return del(ctx, s.c, "/v1/backups"+p(id))
}

// WaitCompleted waits until a backup being taken is done; a failed one is an *ErrStuck.
func (s *BackupsService) WaitCompleted(ctx context.Context, id string, opts *WaitOptions) (*Backup, error) {
	var last *Backup
	err := waitFor(ctx, opts, func(ctx context.Context) (bool, error) {
		b, err := s.Get(ctx, id)
		if err != nil {
			return false, err
		}
		last = b
		switch b.Status {
		case BackupCompleted:
			return true, nil
		case BackupError, BackupDeleting:
			return false, &ErrStuck{Kind: "backup", ID: id, Status: b.Status, Detail: strv(b.ErrorMessage)}
		}
		return false, nil
	})
	return last, err
}
