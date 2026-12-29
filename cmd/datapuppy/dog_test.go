package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mdijkstra-oss/datapuppy/internal/ui/components"
)

func TestDogIsAsLongAsTheTerminalIsWide(t *testing.T) {
	// 🎬 Given terminals of different widths
	for _, width := range []int{20, 25, 80, 200} {
		// ⚡ When the dog is drawn
		dog := components.Dog{Width: width}.View()

		// 🎯 Then it reaches from one side to the other
		assert.Equal(t, width, ansi.StringWidth(strings.Split(dog, "\n")[1]))
	}
}

func TestDogStaysAwayIfItDoesNotFit(t *testing.T) {
	assert.Empty(t, components.Dog{Width: 19}.View())
}

func TestHelpHasNoDogOutsideATerminal(t *testing.T) {
	// 🎬 Given an output that is not a terminal
	var out bytes.Buffer
	command := newCommand(true)
	command.SetOut(&out)

	// ⚡ When someone asks for help
	command.SetArgs([]string{"--help"})
	err := command.Execute()

	// 🎯 Then it starts with the text
	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(out.String(), "Follow JSON logs"))
}
