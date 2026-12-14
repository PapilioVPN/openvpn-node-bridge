// Package bridge connects to a PapilioVPN OpenVPN Node.
package bridge

import (
	"context"

	"github.com/PapilioVPN/openvpn-node-bridge/internal/contract"
	"github.com/PapilioVPN/openvpn-node-bridge/internal/grpcapi"
	"github.com/PapilioVPN/openvpn-node-bridge/internal/httpapi"
	"google.golang.org/grpc"
)

type Info = contract.Info
type StartResult = contract.StartResult
type StopResult = contract.StopResult
type APIError = contract.Error

type operations interface {
	Start(context.Context) (StartResult, error)
	Info(context.Context) (Info, error)
	Stop(context.Context, string) (StopResult, error)
	Validate(context.Context) (Validation, error)
	ListSessions(context.Context, string) (Sessions, error)
	DisconnectSession(context.Context, string, uint64) (DisconnectResult, error)
	OpenLogs(context.Context, string, uint64) (LogStream, error)
	Revocation(context.Context) (RevocationStatus, error)
	ReplaceRevocation(context.Context, []byte) (RevocationStatus, error)
	FinalUsage(context.Context, string, uint64, uint32) (UsagePage, error)
}

// Client may be reused by multiple goroutines.
type Client struct {
	api       operations
	closeIdle func()
}

// New connects over the private HTTP Unix socket.
func New(socket string) (*Client, error) {
	client, err := httpapi.New(socket)
	if err != nil {
		return nil, err
	}
	return &Client{api: client, closeIdle: client.CloseIdleConnections}, nil
}

// NewGRPC borrows the caller's connection to the private gRPC socket.
func NewGRPC(conn *grpc.ClientConn) (*Client, error) {
	client, err := grpcapi.New(conn)
	if err != nil {
		return nil, err
	}
	return &Client{api: client}, nil
}

func (c *Client) CloseIdleConnections() {
	if c.closeIdle != nil {
		c.closeIdle()
	}
}

// Start applies the configured server profile or reuses its healthy execution.
func (c *Client) Start(ctx context.Context) (StartResult, error) {
	return c.api.Start(ctx)
}

// Info returns the last observed execution state.
func (c *Client) Info(ctx context.Context) (Info, error) {
	return c.api.Info(ctx)
}

// Stop waits for the execution identified by executionID to exit.
func (c *Client) Stop(ctx context.Context, executionID string) (StopResult, error) {
	return c.api.Stop(ctx, executionID)
}
