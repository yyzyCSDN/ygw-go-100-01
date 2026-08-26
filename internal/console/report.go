package console

import (
	"runwaylights/internal/level"
	"runwaylights/internal/model"
)

type Report struct {
	Status       model.Status       `json:"status"`
	Records      []model.Record     `json:"records"`
	Alarms       []model.Alarm      `json:"alarms"`
	BackupPlans  []level.BackupPlan `json:"backup_plans"`
	ActiveFaults []string           `json:"active_faults"`
}

func (c *Console) Report(limit int) Report {
	records, _ := c.rec.Report(limit)
	return Report{
		Status:       c.Summary(),
		Records:      records,
		Alarms:       c.alarm.List(),
		BackupPlans:  c.svc.BackupPlans(),
		ActiveFaults: c.alarm.ActiveFaults(),
	}
}
