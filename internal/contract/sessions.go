package contract

type Validation struct {
	Valid bool   `json:"valid"`
	Issue string `json:"issue,omitempty"`
}

type Session struct {
	ID            uint64 `json:"id,string"`
	CommonName    string `json:"common_name"`
	Username      string `json:"username,omitempty"`
	RemoteAddress string `json:"remote_address"`
	TunnelIPv4    string `json:"tunnel_ipv4,omitempty"`
	TunnelIPv6    string `json:"tunnel_ipv6,omitempty"`
	ReceivedBytes uint64 `json:"received_bytes,string"`
	SentBytes     uint64 `json:"sent_bytes,string"`
	ConnectedAt   int64  `json:"connected_at"`
	Cipher        string `json:"cipher"`
}

type Sessions struct {
	ExecutionID string    `json:"execution_id"`
	ObservedAt  int64     `json:"observed_at"`
	Sessions    []Session `json:"sessions"`
}

type DisconnectResult struct {
	Disconnected bool `json:"disconnected"`
}
