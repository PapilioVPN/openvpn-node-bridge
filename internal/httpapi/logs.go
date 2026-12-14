package httpapi

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"

	"github.com/PapilioVPN/openvpn-node-bridge/internal/contract"
)

type logStream struct {
	response *http.Response
	reader   *bufio.Scanner
}

func (c *Client) OpenLogs(ctx context.Context, id string, after uint64) (contract.LogStream, error) {
	params := url.Values{"execution_id": {id}, "after_sequence": {strconv.FormatUint(after, 10)}}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://localhost/v1/logs?"+params.Encode(), nil)
	if err != nil {
		return nil, err
	}
	response, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	if response.StatusCode != http.StatusOK {
		defer response.Body.Close()
		var failure contract.Error
		decoder := json.NewDecoder(io.LimitReader(response.Body, 4096))
		if err := decoder.Decode(&failure); err == nil && failure.Code != "" {
			return nil, &failure
		}
		return nil, fmt.Errorf("OpenVPN Node HTTP status %d", response.StatusCode)
	}
	reader := bufio.NewScanner(response.Body)
	reader.Buffer(make([]byte, 4096), 512<<10)
	return &logStream{response: response, reader: reader}, nil
}

func (s *logStream) Recv() (contract.LogRecord, error) {
	var record contract.LogRecord
	if s.reader.Scan() {
		err := json.Unmarshal(s.reader.Bytes(), &record)
		return record, err
	}
	if err := s.reader.Err(); err != nil {
		return record, err
	}
	if code := s.response.Trailer.Get("Openvpn-Log-Error"); code != "" {
		return record, &contract.Error{Code: code}
	}
	return record, io.EOF
}

func (s *logStream) Close() error { return s.response.Body.Close() }
