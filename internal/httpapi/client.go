package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"path/filepath"

	"github.com/PapilioVPN/openvpn-node-bridge/internal/contract"
)

type Client struct{ http *http.Client }

func New(socket string) (*Client, error) {
	if !filepath.IsAbs(socket) || filepath.Clean(socket) != socket {
		return nil, errors.New("HTTP socket path must be absolute and clean")
	}
	dialer := &net.Dialer{}
	transport := &http.Transport{
		DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			return dialer.DialContext(ctx, "unix", socket)
		},
	}
	return &Client{http: &http.Client{Transport: transport, CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}}, nil
}

func (c *Client) CloseIdleConnections() { c.http.CloseIdleConnections() }

func (c *Client) Start(ctx context.Context) (contract.StartResult, error) {
	var result contract.StartResult
	err := c.request(ctx, http.MethodPost, "/v1/start", nil, &result)
	return result, err
}

func (c *Client) Info(ctx context.Context) (contract.Info, error) {
	var result contract.Info
	err := c.request(ctx, http.MethodGet, "/v1/info", nil, &result)
	return result, err
}

func (c *Client) Stop(ctx context.Context, id string) (contract.StopResult, error) {
	var result contract.StopResult
	err := c.request(ctx, http.MethodPost, "/v1/stop", map[string]string{"execution_id": id}, &result)
	return result, err
}

func (c *Client) request(ctx context.Context, method, route string, input, output any) error {
	var body io.Reader
	if input != nil {
		payload, err := json.Marshal(input)
		if err != nil {
			return err
		}
		body = bytes.NewReader(payload)
	}
	return c.send(ctx, method, route, "application/json", body, output)
}

func (c *Client) send(ctx context.Context, method, route, contentType string, body io.Reader, output any) error {
	req, err := http.NewRequestWithContext(ctx, method, "http://localhost"+route, body)
	if err != nil {
		return err
	}
	if body != nil {
		req.Header.Set("Content-Type", contentType)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	decoder := json.NewDecoder(io.LimitReader(resp.Body, 8<<20))
	if resp.StatusCode != http.StatusOK {
		var failure contract.Error
		if err := decoder.Decode(&failure); err == nil && failure.Code != "" {
			return &failure
		}
		return fmt.Errorf("OpenVPN Node HTTP status %d", resp.StatusCode)
	}
	if err := decoder.Decode(output); err != nil {
		return err
	}
	if decoder.Decode(new(json.RawMessage)) != io.EOF {
		return errors.New("OpenVPN Node returned an invalid response")
	}
	return nil
}
