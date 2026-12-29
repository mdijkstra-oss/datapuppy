//go:build js

// Command web is datapuppy in a web page. The page pipes in the log and has the terminal.
package main

import (
	"context"
	"io"
	"syscall/js"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/mdijkstra-oss/datapuppy/internal/query"
	"github.com/mdijkstra-oss/datapuppy/internal/source"
	"github.com/mdijkstra-oss/datapuppy/internal/tabs"
	"github.com/mdijkstra-oss/datapuppy/internal/ui/viewer"
)

func main() {
	page := js.Global().Get("datapuppy")
	log, logEnd := io.Pipe()
	keys, keysEnd := io.Pipe()
	program := tea.NewProgram(viewer.New(page.Get("name").String(), time.Now),
		tea.WithInput(keys), tea.WithOutput(terminal{page}),
		tea.WithWindowSize(page.Get("columns").Int(), page.Get("rows").Int()),
		tea.WithEnvironment([]string{"TERM=xterm-256color", "COLORTERM=truecolor", "TTY_FORCE=1"}),
		tea.WithFilter(func(_ tea.Model, msg tea.Msg) tea.Msg {
			if _, quits := msg.(tea.QuitMsg); quits {
				page.Call("quit")
				return nil // there is no shell to go back to
			}
			return msg
		}))
	page.Set("log", writeTo(logEnd))
	page.Set("press", writeTo(keysEnd))
	page.Set("resize", js.FuncOf(func(_ js.Value, size []js.Value) any {
		go program.Send(tea.WindowSizeMsg{Width: size[0].Int(), Height: size[1].Int()})
		return nil
	}))
	go follow(program, source.Read(context.Background(), log))
	page.Call("ready")
	if _, err := program.Run(); err != nil {
		page.Call("fail", err.Error())
	}
}

func follow(program *tea.Program, stream *source.Stream) {
	for update := range stream.Updates() {
		arrival := tabs.Arrival{Summary: update.Summary, Layout: update.Layout}
		for _, line := range update.Lines {
			arrival.Lines = append(arrival.Lines, query.Line{File: line.File, Record: line.Record})
		}
		program.Send(viewer.ArrivedMsg{Arrival: arrival})
	}
}

// terminal is the one on the page.
type terminal struct{ page js.Value }

func (t terminal) Write(text []byte) (int, error) {
	bytes := js.Global().Get("Uint8Array").New(len(text))
	js.CopyBytesToJS(bytes, text)
	t.page.Call("write", bytes)
	return len(text), nil
}

// writeTo is a function for the page. The page may not wait, so the text goes through a queue.
func writeTo(pipe io.Writer) js.Func {
	const longest = 1000
	queue := make(chan string, longest)
	go func() {
		for text := range queue {
			_, _ = io.WriteString(pipe, text)
		}
	}()
	return js.FuncOf(func(_ js.Value, text []js.Value) any {
		select {
		case queue <- text[0].String():
		default: // it is that far behind
		}
		return nil
	})
}
