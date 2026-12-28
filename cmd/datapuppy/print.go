package main

import (
	"bufio"
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"github.com/mdijkstra-oss/datapuppy/internal/query"
	"github.com/mdijkstra-oss/datapuppy/internal/report"
	"github.com/mdijkstra-oss/datapuppy/internal/source"
)

const help = `Follow JSON logs in the terminal, or query them with the options below.

With any option, or when the output is not a terminal, it prints one JSON object
per line and stops at the end of the log. The newest line comes first.

A filter is a field, a comparison and a value, or text to search for in all
fields. The type of the field decides which comparisons work:

  text           =  !=  ~ (contains)  !~
  number, level  =  !=  >  >=  <  <=
  time           last 15m, after 14:30, before "2026-12-31 14:30"
  list           has  !has
  yes/no         = true, = false

A - in front excludes what the filter finds. Filters on different fields all have
to match, and of several values for one field, one is enough. "time", "level" and
"message" work for every log, whatever it calls them.`

const examples = `  datapuppy app.log                                      open the app
  datapuppy logs/ --fields                               see which fields there are
  datapuppy app.log -q 'level>=error' --limit 20         the last 20 errors
  datapuppy app.log -q 'level>=error' -q 'service=api'   errors of one service
  datapuppy app.log -q timeout --select time,message     only these fields
  datapuppy app.log -q 'level>=error' --count-by service errors per service
  datapuppy app.log --every 5m --count-by level          lines per 5 minutes and level
  datapuppy app.log --sort duration_ms --limit 10        the 10 slowest
  my-app | datapuppy -q 'status>=500'                    read from a pipe`

func addOptions(cmd *cobra.Command, ask *report.Question) {
	flags := cmd.Flags()
	flags.SortFlags = false
	flags.BoolVar(&ask.Fields, "fields", false, "describe the fields: type, number of lines and common values")
	flags.StringArrayVarP(&ask.Queries, "query", "q", nil, "only lines that match this `filter`, can be used more than once")
	flags.StringSliceVar(&ask.Select, "select", nil, "print only these `fields`, separated by commas")
	flags.StringVar(&ask.Sort, "sort", "", "sort by this `field`, the highest first")
	flags.BoolVar(&ask.Ascending, "ascending", false, "put the oldest or lowest first")
	flags.StringSliceVar(&ask.CountBy, "count-by", nil, "count lines for each value of these `fields`")
	flags.DurationVar(&ask.Every, "every", 0, "count lines for each `period`, such as 30s, 5m or 1h")
	flags.IntVar(&ask.Limit, "limit", 0, "print at most this many lines")
}

// printAnswer reads the whole log first, because later lines can still change the type
// of a field.
func printAnswer(cmd *cobra.Command, stream *source.Stream, ask report.Question) error {
	log := query.Log{Now: time.Now()}
	var texts, cantRead []string
	for update := range stream.Updates() {
		arrival := arrivalOf(update)
		log.Lines = append(log.Lines, arrival.Lines...)
		log.Summary = arrival.Summary
		texts = append(texts, arrival.Texts...)
		cantRead = arrival.CantRead
	}
	if err := stream.Err(); err != nil {
		return err
	}
	for _, file := range cantRead {
		cmd.PrintErrln("can't read " + file)
	}
	answer, err := report.Answer(log, texts, ask)
	if err != nil {
		return err
	}
	out := bufio.NewWriter(cmd.OutOrStdout())
	for _, line := range answer {
		if _, err := fmt.Fprintln(out, line); err != nil {
			return err
		}
	}
	return out.Flush()
}
