package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDogIsAsWideAsItSays(t *testing.T) {
	widest := 0
	for _, row := range strings.Split(dog, "\n") {
		widest = max(widest, ansi.StringWidth(row))
	}
	assert.Equal(t, dogWidth, widest)
}

func TestHelpHasNoDogOutsideATerminal(t *testing.T) {
	// 🎬 Given an output that is not a terminal
	var out bytes.Buffer
	command := newCommand(true)
	command.SetOut(&out)

	// ⚡ When someone asks for help
	command.SetArgs([]string{"--help"})
	err := command.Execute()

	// 🎯 Then there is only text
	require.NoError(t, err)
	assert.Contains(t, out.String(), "Follow JSON logs")
	assert.NotContains(t, out.String(), "█")
}
