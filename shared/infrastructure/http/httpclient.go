package httpclient

import (
	"boilerplate-go/shared/config"
	"boilerplate-go/shared/infrastructure/logger"
	"context"
	"time"

	"github.com/go-resty/resty/v2"
)

type RestyClient struct {
	client *resty.Client
	log    logger.Logger
}

// NewRestyClient -> inisialisasi resty client tanpa baseURL
func NewRestyClient(cfg *config.Config, log logger.Logger) *RestyClient {

	timeout := time.Duration(cfg.HttpClient.Timeout) * time.Second
	debug := true
	if cfg.AppMode == "dev" {
		debug = true
	} else {
		debug = false
	}

	c := resty.New().
		SetTimeout(timeout).
		SetRetryCount(0).
		SetRetryWaitTime(2 * time.Second).
		SetRetryMaxWaitTime(10 * time.Second)
	c.SetDebug(debug)

	return &RestyClient{client: c, log: log}
}

// GET request dengan context
func (r *RestyClient) Get(ctx context.Context, url string, result interface{}, headers map[string]string) (*resty.Response, error) {
	req := r.client.R().SetContext(ctx).SetResult(result)
	if headers != nil {
		req.SetHeaders(headers)
	}
	resp, err := req.Get(url)
	if err != nil {
		return nil, err
	}
	r.log.Debug(ctx, "HTTP GET", r.log.Any("url", url), r.log.Any("headers", headers), r.log.Any("result", result), r.log.Any("response", resp))
	return resp, err
}

// POST request dengan context
func (r *RestyClient) Post(ctx context.Context, url string, body interface{}, result interface{}, headers map[string]string) (*resty.Response, error) {
	req := r.client.R().SetContext(ctx).SetBody(body).SetResult(result)
	if headers != nil {
		req.SetHeaders(headers)
	}
	resp, err := req.Post(url)
	if err != nil {
		return nil, err
	}
	r.log.Debug(ctx, "HTTP POST", r.log.Any("url", url), r.log.Any("body", body), r.log.Any("headers", headers), r.log.Any("result", result), r.log.Any("response", resp))
	return resp, err
}

func (r *RestyClient) PostWithMultiPart(ctx context.Context, url string, body interface{}, result interface{}, headers map[string]string) (*resty.Response, error) {
	req := r.client.R().SetContext(ctx).SetBody(body).SetResult(result)
	if headers != nil {
		req.SetHeaders(headers)
	}
	resp, err := req.Post(url)
	if err != nil {
		return nil, err
	}
	r.log.Debug(ctx, "HTTP POST", r.log.Any("url", url), r.log.Any("body", body), r.log.Any("headers", headers), r.log.Any("result", result), r.log.Any("response", resp))
	return resp, err
}

// PUT request dengan context
func (r *RestyClient) Put(ctx context.Context, url string, body interface{}, result interface{}, headers map[string]string) (*resty.Response, error) {
	req := r.client.R().SetContext(ctx).SetBody(body).SetResult(result)
	if headers != nil {
		req.SetHeaders(headers)
	}
	resp, err := req.Put(url)
	if err != nil {
		return nil, err
	}
	r.log.Debug(ctx, "HTTP PUT", r.log.Any("url", url), r.log.Any("body", body), r.log.Any("headers", headers), r.log.Any("result", result), r.log.Any("response", resp))
	return resp, err
}

// DELETE request dengan context
func (r *RestyClient) Delete(ctx context.Context, url string, result interface{}, headers map[string]string) (*resty.Response, error) {
	req := r.client.R().SetContext(ctx).SetResult(result)
	if headers != nil {
		req.SetHeaders(headers)
	}
	resp, err := req.Delete(url)
	if err != nil {
		return nil, err
	}
	r.log.Debug(ctx, "HTTP DELETE", r.log.Any("url", url), r.log.Any("headers", headers), r.log.Any("result", result), r.log.Any("response", resp))
	return resp, err
}
