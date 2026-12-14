package contract

type UsageEntry struct {
	Sequence      uint64 `json:"sequence,string"`
	SessionID     uint64 `json:"session_id,string"`
	CommonName    string `json:"common_name"`
	Username      string `json:"username,omitempty"`
	ReceivedBytes uint64 `json:"received_bytes,string"`
	SentBytes     uint64 `json:"sent_bytes,string"`
	ObservedAt    int64  `json:"observed_at"`
}

type UsagePage struct {
	ExecutionID  string       `json:"execution_id"`
	Entries      []UsageEntry `json:"entries"`
	NextSequence uint64       `json:"next_sequence,string"`
	HasMore      bool         `json:"has_more"`
}
