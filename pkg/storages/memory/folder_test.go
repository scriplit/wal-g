package memory

import (
	"testing"

	"github.com/wal-g/wal-g/v3/pkg/storages/storage"
)

func TestMemoryFolder(t *testing.T) {
	storage.RunFolderTest(NewFolder("in_memory/", NewKVS()), t)
}
