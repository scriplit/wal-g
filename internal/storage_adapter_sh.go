//go:build storage_sh || !(storage_azure || storage_fs || storage_gcs || storage_oss || storage_s3 || storage_sh || storage_swift)

package internal

import "github.com/wal-g/wal-g/v3/pkg/storages/sh"

func init() {
	registerStorageAdapter(StorageAdapter{storageType: "SSH", settingNames: sh.SettingList, configure: sh.ConfigureStorage})
}
