package lyngbak

import (
	"context"
	"net/http"
	"net/url"
)

type LogReceiversService struct {
	client *Client
}

func logReceiverPath(uuid string, rest ...string) string {
	p := "/api/v1/log_receivers"
	if uuid != "" {
		p += "/" + url.PathEscape(uuid)
	}
	for _, r := range rest {
		p += "/" + r
	}
	return p
}

func (s *LogReceiversService) List(ctx context.Context) ([]LogReceiver, error) {
	var out []LogReceiver
	if err := s.client.do(ctx, http.MethodGet, logReceiverPath(""), nil, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *LogReceiversService) Create(ctx context.Context, req *CreateLogReceiverRequest) (*LogReceiver, error) {
	out := new(LogReceiver)
	if err := s.client.do(ctx, http.MethodPost, logReceiverPath(""), nil, req, out); err != nil {
		if req != nil {
			err = req.Credentials.redact(err)
		}
		return nil, err
	}
	return out, nil
}

func (s *LogReceiversService) Get(ctx context.Context, uuid string) (*LogReceiver, error) {
	out := new(LogReceiver)
	if err := s.client.do(ctx, http.MethodGet, logReceiverPath(uuid), nil, nil, out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *LogReceiversService) Update(ctx context.Context, uuid string, req *UpdateLogReceiverRequest) (*LogReceiver, error) {
	out := new(LogReceiver)
	if err := s.client.do(ctx, http.MethodPatch, logReceiverPath(uuid), nil, req, out); err != nil {
		if req != nil {
			err = req.Credentials.redact(err)
		}
		return nil, err
	}
	return out, nil
}

func (s *LogReceiversService) Delete(ctx context.Context, uuid string) error {
	return s.client.do(ctx, http.MethodDelete, logReceiverPath(uuid), nil, nil, nil)
}

func (s *LogReceiversService) Test(ctx context.Context, uuid string) (*LogReceiverTest, error) {
	out := new(LogReceiverTest)
	if err := s.client.do(ctx, http.MethodPost, logReceiverPath(uuid, "test"), nil, nil, out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *LogReceiversService) Retry(ctx context.Context, uuid string) (*LogReceiver, error) {
	out := new(LogReceiver)
	if err := s.client.do(ctx, http.MethodPost, logReceiverPath(uuid, "retry"), nil, nil, out); err != nil {
		return nil, err
	}
	return out, nil
}
