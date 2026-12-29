package query

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestShowsColumnsThatFitTheFilters(t *testing.T) {
	// 🎬 Given filters on the time, level and message, which are always shown, on a usual
	//    column, and on two fields that are not normally columns
	log := logOf(t,
		`{"time":"2026-12-27T14:00:00Z","level":"info","msg":"order placed","service":"checkout","status":201,"user_id":7,"order_id":31}`,
		`{"time":"2026-12-27T14:00:01Z","level":"warn","msg":"login failed","service":"auth","status":401,"user_id":8,"order_id":32}`,
	)
	assert.Equal(t, []string{"service", "status"}, log.Summary.Columns)
	filters := typed(t, log, "time last 4h", "level>=info", "message~order", "status=201", "user_id=7", "order_id=31", "placed")

	// ⚡ When the columns next to the time, level and message are chosen
	columns := Columns(log.Summary, filters)

	// 🎯 Then the two fields come first, the latest filter before the earlier one, and then
	//    the usual columns in their normal order, and none of them twice
	assert.Equal(t, []string{"order_id", "user_id", "service", "status"}, columns)
}
