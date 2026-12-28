package lyngbak

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
)

type LogRoutingService struct {
	client *Client
}

const logRoutingPath = "/api/v1/log_routing"

func (s *LogRoutingService) Get(ctx context.Context, opts *LogRoutingOptions) (*LogRouting, error) {
	query := url.Values{}
	if opts != nil {
		if opts.ProjectUUID != "" {
			query.Set("project_uuid", opts.ProjectUUID)
		}
		if opts.ReceiverUUID != "" {
			query.Set("receiver_uuid", opts.ReceiverUUID)
		}
		if opts.Page > 0 {
			query.Set("page", strconv.Itoa(opts.Page))
		}
		if opts.Limit > 0 {
			query.Set("limit", strconv.Itoa(opts.Limit))
		}
	}
	out := new(LogRouting)
	if err := s.client.do(ctx, http.MethodGet, logRoutingPath, query, nil, out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *LogRoutingService) Update(ctx context.Context, req *UpdateLogRoutingRequest) (*LogRoutingChange, error) {
	out := new(LogRoutingChange)
	if err := s.client.do(ctx, http.MethodPut, logRoutingPath, nil, req, out); err != nil {
		return nil, err
	}
	return out, nil
}
