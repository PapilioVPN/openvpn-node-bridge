package contract

type LogRecord struct {
	Sequence uint64 `json:"sequence,string"`
	Time     int64  `json:"time"`
	Flags    string `json:"flags"`
	Message  string `json:"message"`
}

type LogStream interface {
	Recv() (LogRecord, error)
	Close() error
}
