package main

import (
	"io"
	"io/fs"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSaysWhichFileDoesNotExist(t *testing.T) {
	// 🎬 Given someone who mistypes the name of a log file
	// ⚡ When they run the command
	err := runInTerminal("ap.log")

	// 🎯 Then it stops, and says which file does not exist
	assert.ErrorIs(t, err, fs.ErrNotExist)
	assert.ErrorContains(t, err, "ap.log")
}

func TestSaysWhatToDoWhenThereIsNoLog(t *testing.T) {
	// 🎬 Given someone who gives no file and pipes nothing in
	// ⚡ When they run the command
	err := runInTerminal()

	// 🎯 Then it stops, and shows how to give it a file, a folder or a pipe
	assert.EqualError(t, err, `no log given, name a file or a folder, or pipe one in:

  datapuppy app.log
  datapuppy logs/
  my-app | datapuppy`)
}

func runInTerminal(args ...string) error {
	command := newCommand(true)
	command.SetArgs(append([]string{}, args...)) // nil would mean the arguments of the test itself
	command.SetErr(io.Discard)
	return command.Execute()
}
