package main

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSaysItsVersionWithoutALog(t *testing.T) {
	// 🎬 Given someone who gives no log
	// ⚡ When they ask for the version
	// 🎯 Then it prints the version instead of asking for a log
	var out bytes.Buffer
	command := newCommand(true)
	command.SetArgs([]string{"--version"})
	command.SetOut(&out)

	err := command.Execute()

	require.NoError(t, err)
	assert.Equal(t, "datapuppy version "+version()+"\n", out.String())
}
