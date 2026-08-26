package circuit

type BackupPair struct {
	MainID   string `json:"main_circuit"`
	BackupID string `json:"backup_circuit"`
}

func (r *Registry) Pairs() []BackupPair {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]BackupPair, 0, len(r.backups))
	for mainID, backupID := range r.backups {
		out = append(out, BackupPair{MainID: mainID, BackupID: backupID})
	}
	return out
}

func (r *Registry) PairFor(id string) (string, string, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	backupID, ok := r.backups[id]
	if !ok {
		return "", "", false
	}
	return id, backupID, true
}

func (r *Registry) BackupIDs() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]string, 0, len(r.backups))
	for _, backupID := range r.backups {
		out = append(out, backupID)
	}
	return out
}
