package greenplum

import (
	"fmt"
	"path"

	"github.com/spf13/viper"
	conf "github.com/wal-g/wal-g/v3/internal/config"
	"github.com/wal-g/wal-g/v3/utility"
)

const SegmentsFolderPath = "segments_" + utility.VersionStr + "/"

func FormatSegmentStoragePrefix(contentID int) string {
	segmentFolderName := fmt.Sprintf("seg%d", contentID)
	return path.Join(SegmentsFolderPath, segmentFolderName)
}

func formatSegmentLogPath(contentID int) string {
	logsDir := viper.GetString(conf.GPLogsDirectory)
	return fmt.Sprintf("%s/%s-seg%d.log", logsDir, SegBackupLogPrefix, contentID)
}

func FormatSegmentBackupPath(contentID int) string {
	return path.Join(FormatSegmentStoragePrefix(contentID), utility.BaseBackupPath)
}

func FormatSegmentWalPath(contentID int) string {
	return path.Join(FormatSegmentStoragePrefix(contentID), utility.WalPath)
}
