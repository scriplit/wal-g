package internal

import "github.com/wal-g/wal-g/v3/pkg/storages/fs"

func init() {
	registerStorageAdapter(StorageAdapter{storageType: "FILE", configure: fs.ConfigureStorage})
}
