package contract

type Status struct {
	Number       string `json:"number"`
	SHA256       string `json:"sha256"`
	NextUpdate   int64  `json:"next_update"`
	RevokedCount uint32 `json:"revoked_count"`
}
