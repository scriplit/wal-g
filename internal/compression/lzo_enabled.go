//go:build lzo && !windows
// +build lzo,!windows

package compression

import "github.com/wal-g/wal-g/v3/internal/compression/lzo"

func init() {
	Decompressors = append(Decompressors, lzo.Decompressor{})
}
