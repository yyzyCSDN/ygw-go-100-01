package alarm

type BackupRecord struct {
	MainID   string `json:"main_circuit"`
	BackupID string `json:"backup_circuit"`
	At       int64  `json:"at"`
	Err      string `json:"error,omitempty"`
}

func (b BackupRecord) Failed() bool {
	return b.Err != ""
}
