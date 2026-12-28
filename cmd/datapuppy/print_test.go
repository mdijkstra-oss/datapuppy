package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPrintsInsteadOfOpeningTheApp(t *testing.T) {
	const log = `{"level":"info","msg":"paid"}` + "\n" + `{"level":"error","msg":"timeout"}` + "\n"
	path := filepath.Join(t.TempDir(), "app.log")
	require.NoError(t, os.WriteFile(path, []byte(log), 0o600))

	for name, args := range map[string][]string{"from a file": {path}, "from a folder": {filepath.Dir(path)}, "from a pipe": {}} {
		t.Run(name, func(t *testing.T) {
			// 🎬 Given a log
			var out bytes.Buffer
			command := newCommand(false)
			command.SetIn(strings.NewReader(log))
			command.SetOut(&out)

			// ⚡ When someone asks for something with an option
			command.SetArgs(append(args, "-q", "level>=error", "--select", "message"))
			err := command.ExecuteContext(t.Context())

			// 🎯 Then only the answer is printed, and it stops
			require.NoError(t, err)
			assert.Equal(t, `{"message":"timeout"}`+"\n", out.String())
		})
	}
}
