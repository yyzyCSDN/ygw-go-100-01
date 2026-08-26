package model

type Grade int

const (
	GradeOff Grade = 0
	Grade1   Grade = 1
	Grade2   Grade = 2
	Grade3   Grade = 3
	Grade4   Grade = 4
	Grade5   Grade = 5
)

func (g Grade) Valid() bool {
	return g >= GradeOff && g <= Grade5
}

type CircuitPhase string

const (
	PhaseOnline CircuitPhase = "online"
	PhaseFault  CircuitPhase = "fault"
	PhaseBackup CircuitPhase = "backup"
	PhaseLocal  CircuitPhase = "local"
)

type FlashPhase string

const (
	FlashIdle     FlashPhase = "idle"
	FlashArming   FlashPhase = "arming"
	FlashFlashing FlashPhase = "flashing"
)

type Circuit struct {
	ID         string
	Phase      CircuitPhase
	Grade      Grade
	Fault      bool
	Local      bool
	BackupID   string
	UpdatedSeq int64
}

type Event struct {
	ID        string
	CircuitID string
	Seq       int64
	Grade     Grade
	Kind      string
	At        int64
}

type Alarm struct {
	ID        string
	CircuitID string
	Message   string
	Seq       int64
	Acked     bool
}

type Record struct {
	Seq         int64
	At          int64
	CircuitID   string
	Action      string
	Detail      string
	Fingerprint uint64
}

type Status struct {
	Grade         Grade
	Circuits      int
	Online        int
	Faults        int
	Backups       int
	FailedBackups int
	Flash         FlashPhase
	LastEventSeq  int64
	RecordCount   int
	OpenHandles   int
}

type Report struct {
	ID    string
	Fault bool
	Grade Grade
	Seq   int64
}
