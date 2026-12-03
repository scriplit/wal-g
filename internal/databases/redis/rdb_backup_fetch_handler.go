package redis

import (
	"context"
	"os/exec"
	"path/filepath"

	"github.com/wal-g/wal-g/v3/internal"
	conf "github.com/wal-g/wal-g/v3/internal/config"
	"github.com/wal-g/wal-g/v3/internal/databases/redis/archive"
	"github.com/wal-g/wal-g/v3/pkg/storages/storage"
)

func HandleBackupFetch(ctx context.Context, folder storage.Folder, backupName string, restoreCmd *exec.Cmd, skipClean bool) error {
	backup, err := archive.SentinelWithExistenceCheck(ctx, folder, backupName)
	if err != nil {
		return err
	}

	if !skipClean {
		dataFolder, _ := conf.GetSetting(conf.RedisDataPath)
		aofFolder, _ := conf.GetSetting(conf.RedisAppendonlyFolder)
		aofPath := filepath.Join(dataFolder, aofFolder)
		aofFolderInfo := archive.CreateAofFolderInfo(aofPath)

		err = aofFolderInfo.CleanPathAndParent()
		if err != nil {
			return err
		}
	}

	return internal.StreamBackupToCommandStdin(ctx, restoreCmd, backup.ToInternal(folder))
}
