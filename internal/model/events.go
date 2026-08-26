package model

const (
	EventSwitch  = "switch"
	EventFault   = "fault"
	EventRecover = "recover"
	EventLocal   = "local"
	EventBackup  = "backup"
	EventFlash   = "flash"
	EventReport  = "report"
)

func NewEvent(kind, circuitID string, grade Grade, seq, at int64) Event {
	return Event{
		ID:        circuitID + "-" + kind,
		CircuitID: circuitID,
		Seq:       seq,
		Grade:     grade,
		Kind:      kind,
		At:        at,
	}
}

func NewReport(id string, fault bool, grade Grade, seq int64) Report {
	return Report{
		ID:    id,
		Fault: fault,
		Grade: grade,
		Seq:   seq,
	}
}
