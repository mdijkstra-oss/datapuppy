package viewer

import (
	"context"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/mdijkstra-oss/datapuppy/internal/tabs"
)

// Run shows a log until someone quits. next waits for what comes in, and returns
// false after the last one, with an error if reading failed.
func Run(ctx context.Context, name string, next func() (tabs.Arrival, bool, error)) error {
	program := tea.NewProgram(New(name, time.Now), tea.WithContext(ctx))
	go func() {
		for {
			arrival, more, err := next()
			if !more {
				program.Send(EndedMsg{Err: err})
				return
			}
			program.Send(ArrivedMsg{Arrival: arrival})
		}
	}()
	_, err := program.Run()
	return err
}
