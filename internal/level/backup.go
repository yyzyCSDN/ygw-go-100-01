package level

import (
	"fmt"

	"runwaylights/internal/model"
)

type BackupPlan struct {
	MainID   string      `json:"main_circuit"`
	BackupID string      `json:"backup_circuit"`
	Grade    model.Grade `json:"grade"`
	Online   bool        `json:"backup_online"`
}

func (s *Service) BackupPlan(id string) (BackupPlan, error) {
	mainID, backupID, ok := s.reg.PairFor(id)
	if !ok {
		return BackupPlan{}, fmt.Errorf("no backup pair for %s", id)
	}
	backup, exists := s.reg.Get(backupID)
	if !exists {
		return BackupPlan{}, fmt.Errorf("backup circuit %s missing", backupID)
	}
	return BackupPlan{
		MainID:   mainID,
		BackupID: backupID,
		Grade:    s.evaluateBackup(),
		Online:   s.reg.IsOnline(backupID) && !backup.Fault,
	}, nil
}

func (s *Service) BackupPlans() []BackupPlan {
	out := make([]BackupPlan, 0, 8)
	for _, pair := range s.reg.Pairs() {
		if plan, err := s.BackupPlan(pair.MainID); err == nil {
			out = append(out, plan)
		}
	}
	return out
}
