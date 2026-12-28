package lyngbak

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"
)

func runtimeLogReaders(c *Client, opts *RuntimeLogsOptions) map[string]func() (*RuntimeLogs, error) {
	ctx := context.Background()
	return map[string]func() (*RuntimeLogs, error){
		"/api/v1/apps/a-1/logs":             func() (*RuntimeLogs, error) { return c.Apps.Logs(ctx, "a-1", opts) },
		"/api/v1/apps/a-1/addons/ad-1/logs": func() (*RuntimeLogs, error) { return c.Addons.Logs(ctx, "a-1", "ad-1", opts) },
		"/api/v1/services/s-1/logs":         func() (*RuntimeLogs, error) { return c.Services.Logs(ctx, "s-1", opts) },
	}
}

func TestRuntimeLogsShapes(t *testing.T) {
	for _, tc := range []struct {
		answer, storage string
		lines           int
	}{
		{`[{"at":"2026-01-02T03:04:05.123Z","level":"warn","message":"slow"}]`, "on", 1},
		{`[]`, "on", 0},
		{`{"log_storage":"off","logs":[]}`, "off", 0},
	} {
		var path string
		client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodGet || r.URL.Path != path || r.URL.RawQuery != "" {
				t.Errorf("got %s %s", r.Method, r.URL)
			}
			w.Write([]byte(tc.answer))
		})
		for p, read := range runtimeLogReaders(client, nil) {
			path = p
			logs, err := read()
			if err != nil {
				t.Fatal(err)
			}
			if logs.LogStorage != tc.storage || len(logs.Entries) != tc.lines {
				t.Errorf("%s %s: got %+v", p, tc.answer, logs)
			}
			if tc.lines == 1 && (logs.Entries[0].Level != "warn" || logs.Entries[0].Message != "slow" || logs.Entries[0].At.Nanosecond() != 123000000) {
				t.Errorf("unexpected entry: %+v", logs.Entries[0])
			}
		}
	}
}

func TestRuntimeLogsOptionsAndErrors(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.RawQuery != "before=2026-01-02T03%3A04%3A05.123456789Z&limit=50" {
			t.Errorf("query = %s", r.URL.RawQuery)
		}
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"error":"Resource not found"}`))
	})
	for p, read := range runtimeLogReaders(client, &RuntimeLogsOptions{Limit: 50, Before: time.Date(2026, 1, 2, 3, 4, 5, 123456789, time.UTC)}) {
		logs, err := read()
		var apiErr *APIError
		if logs != nil || !errors.As(err, &apiErr) || !IsNotFound(err) {
			t.Errorf("%s: logs = %+v, err = %v", p, logs, err)
		}
	}
}
