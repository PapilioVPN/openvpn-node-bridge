package grpcapi

import (
	"context"
	"errors"

	"github.com/PapilioVPN/openvpn-node-bridge/internal/contract"
	"github.com/PapilioVPN/openvpn-node-bridge/internal/grpcapi/nodev1"
	"google.golang.org/grpc"
)

type logStream struct {
	cancel context.CancelFunc
	stream grpc.ServerStreamingClient[nodev1.LogRecord]
}

func (c *Client) OpenLogs(ctx context.Context, id string, after uint64) (contract.LogStream, error) {
	streamCtx, cancel := context.WithCancel(ctx)
	stream, err := c.rpc.Logs(streamCtx, &nodev1.LogsRequest{ExecutionId: id, AfterSequence: after})
	if err != nil {
		cancel()
		return nil, operationError(err)
	}
	headers, err := stream.Header()
	if err == nil && len(headers.Get("openvpn-execution-id")) == 0 {
		_, err = stream.Recv()
		if err == nil {
			err = errors.New("OpenVPN Node omitted log subscription acknowledgement")
		}
	}
	if err != nil {
		cancel()
		return nil, operationError(err)
	}
	return &logStream{cancel: cancel, stream: stream}, nil
}

func (s *logStream) Recv() (contract.LogRecord, error) {
	out, err := s.stream.Recv()
	if err != nil {
		return contract.LogRecord{}, operationError(err)
	}
	return contract.LogRecord{Sequence: out.GetSequence(), Time: out.GetTime(), Flags: out.GetFlags(), Message: out.GetMessage()}, nil
}

func (s *logStream) Close() error {
	s.cancel()
	return nil
}
