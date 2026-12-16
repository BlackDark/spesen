package app

import (
	"context"
	"testing"
)

func TestQueryReportsAReadThatStopsEarly(t *testing.T) {
	a := newTestApp(t)
	ids, err := queryIDs(context.Background(), a.DB, `SELECT json_extract(column1, '$') FROM (VALUES ('1'), ('broken'))`)
	if err == nil {
		t.Fatalf("got %v without an error", ids)
	}
}
