package lyngbak

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

type LogEntry struct {
	At      time.Time `json:"at"`
	Level   string    `json:"level"`
	Message string    `json:"message"`
}

type RuntimeLogs struct {
	LogStorage string     `json:"log_storage"`
	Entries    []LogEntry `json:"logs"`
}

func (l *RuntimeLogs) UnmarshalJSON(data []byte) error {
	if bytes.HasPrefix(bytes.TrimSpace(data), []byte("[")) {
		l.LogStorage = "on"
		return json.Unmarshal(data, &l.Entries)
	}
	type object RuntimeLogs
	return json.Unmarshal(data, (*object)(l))
}

type RuntimeLogsOptions struct {
	Limit  int
	Before time.Time
}

func (c *Client) runtimeLogs(ctx context.Context, path string, opts *RuntimeLogsOptions) (*RuntimeLogs, error) {
	query := url.Values{}
	if opts != nil {
		if opts.Limit > 0 {
			query.Set("limit", strconv.Itoa(opts.Limit))
		}
		if !opts.Before.IsZero() {
			query.Set("before", opts.Before.Format(time.RFC3339Nano))
		}
	}
	out := new(RuntimeLogs)
	if err := c.do(ctx, http.MethodGet, path, query, nil, out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *AppsService) Logs(ctx context.Context, uuid string, opts *RuntimeLogsOptions) (*RuntimeLogs, error) {
	return s.client.runtimeLogs(ctx, fmt.Sprintf("/api/v1/apps/%s/logs", url.PathEscape(uuid)), opts)
}

func (s *AddonsService) Logs(ctx context.Context, appUUID, addonID string, opts *RuntimeLogsOptions) (*RuntimeLogs, error) {
	return s.client.runtimeLogs(ctx, fmt.Sprintf("/api/v1/apps/%s/addons/%s/logs", url.PathEscape(appUUID), url.PathEscape(addonID)), opts)
}

func (s *ServicesService) Logs(ctx context.Context, serviceID string, opts *RuntimeLogsOptions) (*RuntimeLogs, error) {
	return s.client.runtimeLogs(ctx, fmt.Sprintf("/api/v1/services/%s/logs", url.PathEscape(serviceID)), opts)
}
