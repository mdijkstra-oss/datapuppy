package main

import (
	"io"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSaysWhatToDoWhenThereIsNoLog(t *testing.T) {
	cases := []struct {
		name    string
		args    []string
		message string
	}{
		{
			// 🎬 Given someone who mistypes the name of a log file
			// ⚡ When they run the command
			// 🎯 Then it stops, and says which file does not exist
			name:    "file does not exist",
			args:    []string{"ap.log"},
			message: "open ap.log: no such file or directory",
		},
		{
			// 🎬 Given someone who gives no file and pipes nothing in
			// ⚡ When they run the command
			// 🎯 Then it stops, and shows how to give it a file, a folder or a pipe
			name: "nothing given",
			args: []string{},
			message: `no log given, name a file or a folder, or pipe one in:

  datapuppy app.log
  datapuppy logs/
  my-app | datapuppy`,
		},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			command := newCommand(true)
			command.SetArgs(tt.args)
			command.SetErr(io.Discard)

			err := command.Execute()

			assert.EqualError(t, err, tt.message)
		})
	}
}
