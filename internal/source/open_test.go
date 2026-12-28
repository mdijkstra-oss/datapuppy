//go:build unix

package source

import (
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDoesNotKeepFilesOpen(t *testing.T) {
	// 🎬 Given a folder with a log
	folder := t.TempDir()
	path := write(t, folder, "app.log", says("one"))

	// ⚡ When the folder is opened, and the log has been read
	stream, err := Follow(t.Context(), folder)
	require.NoError(t, err)
	receive(t, stream, 1)

	// 🎯 Then the log is no longer open, so an app can rename it on any system, and the
	//    disk space of a deleted log comes free
	assert.Eventually(t, func() bool { return !isOpen(t, path) }, patience, 20*time.Millisecond)
}

// isOpen tells whether this program has the file open.
func isOpen(t *testing.T, path string) bool {
	t.Helper()
	const mostFiles = 1024
	var file, open syscall.Stat_t
	require.NoError(t, syscall.Stat(path, &file))
	for number := range mostFiles {
		if syscall.Fstat(number, &open) == nil && open.Dev == file.Dev && open.Ino == file.Ino {
			return true
		}
	}
	return false
}
