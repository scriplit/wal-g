package etcd

import (
	"context"
	"os/exec"

	"github.com/wal-g/wal-g/v3/internal"
	"github.com/wal-g/wal-g/v3/pkg/storages/storage"
)

func HandleBackupFetch(ctx context.Context,
	folder storage.Folder,
	targetBackupSelector internal.BackupSelector,
	restoreCmd *exec.Cmd) {
	internal.HandleBackupFetch(ctx, folder, targetBackupSelector, internal.GetBackupToCommandFetcher(restoreCmd))
}
