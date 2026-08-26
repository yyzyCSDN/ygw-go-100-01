package model

func CountPhases(items []Circuit) (online, faults, backups int) {
	for _, item := range items {
		if item.Fault {
			faults++
		}
		if item.Phase == PhaseOnline {
			online++
		}
		if item.Phase == PhaseBackup {
			backups++
		}
	}
	return online, faults, backups
}

func FillStatus(status *Status, items []Circuit, grade Grade, flash FlashPhase, lastSeq int64, recordCount, openHandles int) {
	online, faults, backups := CountPhases(items)
	status.Grade = grade
	status.Circuits = len(items)
	status.Online = online
	status.Faults = faults
	status.Backups = backups
	status.Flash = flash
	status.LastEventSeq = lastSeq
	status.RecordCount = recordCount
	status.OpenHandles = openHandles
}
