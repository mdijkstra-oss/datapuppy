//go:build unix

package source

import (
	"os"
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

func TestSaysWhichFileCantBeRead(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root can read every file")
	}
	// 🎬 Given an open folder with a log that we may not read, and one that we may
	folder := t.TempDir()
	secret := write(t, folder, "a.log", says("secret"))
	require.NoError(t, os.Chmod(secret, 0))
	path := write(t, folder, "b.log", says("one"))
	stream, err := Follow(t.Context(), folder)
	require.NoError(t, err)

	// ⚡ When it is read, and the other log grows
	receive(t, stream, 1)
	add(t, path, says("two"))
	lines, last := receiveLines(t, stream, 1)

	// 🎯 Then the new line arrives, and we are told which file can't be read and why
	assert.Equal(t, from("b.log", "two"), lines)
	assert.Equal(t, []string{"a.log: permission denied"}, last.CantRead)

	// ⚡ When we may read it after all
	require.NoError(t, os.Chmod(secret, 0o600))

	// 🎯 Then its lines arrive, and nothing is reported any more
	lines, last = receiveLines(t, stream, 1)
	assert.Equal(t, from("a.log", "secret"), lines)
	for len(last.CantRead) > 0 {
		last = next(t, stream)
	}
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
