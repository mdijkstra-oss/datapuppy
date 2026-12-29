package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNamesAPipeAfterItsCommand(t *testing.T) {
	cases := map[string]string{
		// 🎯 Then the name is short, and dots show that options are left out
		"/usr/bin/log stream --style ndjson":           "log stream …",
		"kubectl logs -f deploy/checkout":              "kubectl logs deploy/checkout",
		"docker logs --follow checkout --tail 10":      "docker logs checkout …",
		"ssh server tail -f /var/log/app.log":          "ssh server tail /var/log/app.log",
		"npm run dev":                                  "npm run dev",
		"my-app logs of a very long name that goes on": "my-app logs of a very long name that goe …",

		// 🎯 Then nothing that can be secret is in it
		"curl -H Authorization: Bearer abc https://example.com": "curl …",
		"curl https://me:secret@example.com/logs?token=abc":     "curl example.com …",
		"env TOKEN=abc my-app":                                  "env …",

		// 🎯 Then it does not have the name of a shell that runs something else
		"-zsh":             "pipe",
		"bash -c a; b":     "pipe",
		"bash show-log.sh": "bash show-log.sh",
	}
	for command, want := range cases {
		t.Run(command, func(t *testing.T) {
			// 🎬 Given a command in the same pipe as datapuppy
			processes := "  1  0  1 Ss /sbin/launchd\n" +
				" 10  1 10 Ss -zsh\n" +
				" 20 10 20 S+ " + command + "\n" +
				" 21 10 20 S+ datapuppy\n"

			// ⚡ When datapuppy looks for a name
			// 🎯 Then it is that of the command
			assert.Equal(t, want, pipeName(processes, 21))
		})
	}
}

func TestNamesAPipeThatWasStartedInAnotherWay(t *testing.T) {
	const shell = " 10  1 10 Ss -zsh\n"
	cases := []struct{ name, processes, want string }{
		// 🎬 Given datapuppy as process 23, and a command that is already done
		{"command is gone", shell + " 23 10 20 S+ datapuppy\n", "pipe"},
		{"command has just ended", shell + " 20 10 20 Z+ (cat)\n 23 10 20 S+ datapuppy\n", "cat …"},
		{"the same on Linux", shell + " 20 10 20 Z+ [cat] <defunct>\n 23 10 20 S+ datapuppy\n", "cat …"},

		// 🎬 Given a file as the input, without another command
		{"no command", shell + " 23 10 23 S+ datapuppy\n", "pipe"},

		// 🎬 Given a script, which could also run other things at the same time
		{"in a script", shell + " 20 10 20 S+ make logs\n 21 20 20 S+ sh -c a\n 22 21 20 S+ my-app\n 23 21 20 S+ datapuppy\n", "pipe"},

		// 🎬 Given a system that does not tell
		{"nothing known", "", "pipe"},

		// 🎬 Given another command in between
		{"three commands", shell + " 20 10 20 S+ my-app\n 21 10 20 S+ jq .\n 23 10 20 S+ datapuppy\n", "my-app …"},

		// 🎬 Given another program that starts datapuppy
		{"go run", shell + " 20 10 20 S+ log stream\n 21 10 20 S+ go run .\n 23 21 20 S+ datapuppy\n", "log stream"},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			// ⚡ When datapuppy looks for a name
			// 🎯 Then it only gives a command that it is sure of
			assert.Equal(t, tt.want, pipeName(tt.processes, 23))
		})
	}
}
