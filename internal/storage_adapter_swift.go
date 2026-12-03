//go:build storage_swift || !(storage_azure || storage_fs || storage_gcs || storage_oss || storage_s3 || storage_sh || storage_swift)

package internal

import "github.com/wal-g/wal-g/v3/pkg/storages/swift"

func init() {
	registerStorageAdapter(StorageAdapter{storageType: "SWIFT", settingNames: swift.SettingList, configure: swift.ConfigureStorage})
}
