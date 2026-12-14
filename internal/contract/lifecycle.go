package contract

type Info struct {
	NodeVersion    string `json:"node_version"`
	Started        bool   `json:"started"`
	ExecutionID    string `json:"execution_id,omitempty"`
	State          string `json:"state,omitempty"`
	OpenVPNVersion string `json:"openvpn_version,omitempty"`
	ConfigSHA256   string `json:"config_sha256,omitempty"`
}

type StartResult struct {
	Info   Info `json:"info"`
	Reused bool `json:"reused"`
}

type StopResult struct {
	Stopped bool `json:"stopped"`
}

type Error struct {
	Code string `json:"code"`
}

func (e *Error) Error() string { return "OpenVPN Node: " + e.Code }
