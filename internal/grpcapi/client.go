package grpcapi

import (
	"context"
	"errors"

	"github.com/PapilioVPN/openvpn-node-bridge/internal/contract"
	"github.com/PapilioVPN/openvpn-node-bridge/internal/grpcapi/nodev1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/status"
)

type Client struct{ rpc nodev1.OpenVPNNodeClient }

func New(conn *grpc.ClientConn) (*Client, error) {
	if conn == nil {
		return nil, errors.New("gRPC connection is required")
	}
	return &Client{rpc: nodev1.NewOpenVPNNodeClient(conn)}, nil
}

func (c *Client) Start(ctx context.Context) (contract.StartResult, error) {
	reply, err := c.rpc.Start(ctx, &nodev1.StartRequest{})
	if err != nil {
		return contract.StartResult{}, operationError(err)
	}
	if reply.GetInfo() == nil {
		return contract.StartResult{}, errors.New("OpenVPN Node omitted the execution status")
	}
	return contract.StartResult{Info: info(reply.GetInfo()), Reused: reply.GetReused()}, nil
}

func (c *Client) Info(ctx context.Context) (contract.Info, error) {
	reply, err := c.rpc.Info(ctx, &nodev1.InfoRequest{})
	if err != nil {
		return contract.Info{}, operationError(err)
	}
	return info(reply), nil
}

func (c *Client) Stop(ctx context.Context, id string) (contract.StopResult, error) {
	reply, err := c.rpc.Stop(ctx, &nodev1.StopRequest{ExecutionId: id})
	if err != nil {
		return contract.StopResult{}, operationError(err)
	}
	return contract.StopResult{Stopped: reply.GetStopped()}, nil
}

func info(reply *nodev1.InfoResponse) contract.Info {
	return contract.Info{NodeVersion: reply.GetNodeVersion(), Started: reply.GetStarted(),
		ExecutionID: reply.GetExecutionId(), State: reply.GetState(), OpenVPNVersion: reply.GetOpenvpnVersion(),
		ConfigSHA256: reply.GetConfigSha256()}
}

func operationError(err error) error {
	switch code := status.Convert(err).Message(); code {
	case "usage_disabled", "invalid_usage_cursor", "usage_lag", "revocation_disabled", "revocation_rejected", "revocation_unavailable", "log_lag", "invalid_log_cursor", "not_running", "session_not_found", "snapshot_too_large", "management_failed", "invalid_session_id", "invalid_profile", "invalid_execution_id", "stale_execution", "deadline_exceeded", "canceled", "closed", "start_failed", "stop_failed", "internal_error":
		return &contract.Error{Code: code}
	default:
		return err
	}
}
