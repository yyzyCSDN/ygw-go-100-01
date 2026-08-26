package circuit

import "runwaylights/internal/model"

type State struct {
	ID       string
	Phase    model.CircuitPhase
	Grade    model.Grade
	Fault    bool
	Local    bool
	BackupID string
	Seq      int64
}

func NewState(id string) *State {
	return &State{
		ID:    id,
		Phase: model.PhaseOnline,
		Grade: model.GradeOff,
	}
}

func (s *State) View() model.Circuit {
	return model.Circuit{
		ID:         s.ID,
		Phase:      s.Phase,
		Grade:      s.Grade,
		Fault:      s.Fault,
		Local:      s.Local,
		BackupID:   s.BackupID,
		UpdatedSeq: s.Seq,
	}
}

func (s *State) MarkFault(seq int64) {
	s.Phase = model.PhaseFault
	s.Fault = true
	s.Seq = seq
}

func (s *State) MarkOnline(seq int64) {
	s.Phase = model.PhaseOnline
	s.Fault = false
	s.BackupID = ""
	s.Seq = seq
}

func (s *State) MarkBackup(backupID string, seq int64) {
	s.Phase = model.PhaseBackup
	s.BackupID = backupID
	s.Seq = seq
}

func (s *State) SetLocal(on bool, seq int64) {
	s.Local = on
	if on {
		s.Phase = model.PhaseLocal
	} else if s.Phase == model.PhaseLocal {
		s.Phase = model.PhaseOnline
	}
	s.Seq = seq
}

func (s *State) ApplyGrade(grade model.Grade, seq int64) {
	s.Grade = grade
	s.Seq = seq
}
