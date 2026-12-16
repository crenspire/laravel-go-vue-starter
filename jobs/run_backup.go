package jobs

import (
	"context"

	"github.com/crenspire/laravel-go-backup"
)

// RunBackup makes a backup of the databases and files, as `backup:run` does. The admin
// backups page queues it.
type RunBackup struct{}

func (RunBackup) Handle(ctx context.Context) error {
	_, err := backup.From(ctx).Run(ctx, backup.RunOptions{})

	return err
}
