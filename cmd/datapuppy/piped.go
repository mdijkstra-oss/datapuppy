package main

import (
	"context"
	"net/url"
	"os"
	"os/exec"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	unknownPipe = "pipe"
	more        = " …" // something is left out
)

// nameOfPipe is the command that writes to the pipe, if this system can tell.
func nameOfPipe(ctx context.Context) string {
	ctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	processes, err := exec.CommandContext(ctx, "ps", "-axo", "pid=,ppid=,pgid=,stat=,args=").Output()
	if err != nil {
		return unknownPipe
	}
	return pipeName(string(processes), os.Getpid())
}

type process struct {
	parent, group int
	command       []string
}

// pipeName looks for the first command of the pipe. A terminal makes that the leader of
// its group. In a script the leader is the script, and then the command is not known.
func pipeName(processes string, self int) string {
	all := map[int]process{}
	for line := range strings.Lines(processes) {
		if parts := strings.Fields(line); len(parts) > 4 {
			all[number(parts[0])] = process{number(parts[1]), number(parts[2]), parts[4:]}
		}
	}
	first := all[self].group
	leader, ok := all[first]
	above := map[int]bool{} // datapuppy and what started it
	for id := self; id > 0 && !above[id]; id = all[id].parent {
		above[id] = true
	}
	if !ok || above[first] {
		return unknownPipe
	}
	name, isWhole := shortName(leader.command)
	for id, other := range all {
		isBetween := id != first && !above[id] && other.group == first && other.parent == leader.parent
		isWhole = isWhole && !isBetween
	}
	if name != unknownPipe && !isWhole {
		return name + more
	}
	return name
}

func number(text string) int {
	n, _ := strconv.Atoi(text)
	return n
}

// shortName is the program and what it works on. isWhole is false if something is left out.
func shortName(command []string) (name string, isWhole bool) {
	const longest = 40
	program := path.Base(strings.TrimPrefix(command[0], "-"))
	words, isWhole := safeWords(command[1:])
	if ended := strings.Trim(command[0], "()[]"); ended != command[0] {
		program, words, isWhole = ended, nil, false // ps only has the name then
	}
	if len(words) == 0 && slices.Contains([]string{"sh", "bash", "zsh", "fish", "dash", "ksh"}, program) {
		return unknownPipe, true
	}
	letters := []rune(strings.Join(append([]string{program}, words...), " "))
	if len(letters) > longest {
		return strings.TrimSpace(string(letters[:longest])), false
	}
	return string(letters), isWhole
}

// safeWords stops at the first option, because it can be followed by a password, and ps
// does not tell where that ends. Of an address it only takes the host.
func safeWords(words []string) (safe []string, isAll bool) {
	isAll = true
	for _, word := range words {
		if slices.Contains([]string{"-f", "-F", "--follow"}, word) {
			continue
		}
		if strings.Contains(word, "://") {
			address, err := url.Parse(word)
			if err != nil {
				return safe, false
			}
			word, isAll = address.Hostname(), false
		}
		if strings.HasPrefix(word, "-") || strings.Contains(word, "=") {
			return safe, false
		}
		safe = append(safe, word)
	}
	return safe, isAll
}
