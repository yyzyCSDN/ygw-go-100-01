package circuit

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"runwaylights/internal/model"
)

var (
	ErrUnknown = errors.New("unknown circuit")
	ErrOffline = errors.New("circuit is not online")
	ErrLocal   = errors.New("circuit is under local control")
)

type Device interface {
	Apply(id string, grade model.Grade) error
	Confirm(ctx context.Context, id string) error
}

type Registry struct {
	mu      sync.Mutex
	states  map[string]*State
	backups map[string]string
	device  Device
}

func NewRegistry(device Device) *Registry {
	return &Registry{
		states:  make(map[string]*State),
		backups: make(map[string]string),
		device:  device,
	}
}

func (r *Registry) Register(id string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.states[id]; exists {
		return false
	}
	r.states[id] = NewState(id)
	return true
}

func (r *Registry) RegisterBackup(mainID, backupID string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.states[mainID]; !exists {
		return false
	}
	if _, exists := r.states[backupID]; !exists {
		return false
	}
	r.backups[mainID] = backupID
	return true
}

func (r *Registry) BackupOf(id string) (string, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	backupID, ok := r.backups[id]
	return backupID, ok
}

func (r *Registry) Get(id string) (model.Circuit, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	state, ok := r.states[id]
	if !ok {
		return model.Circuit{}, false
	}
	return state.View(), true
}

func (r *Registry) List() []model.Circuit {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]model.Circuit, 0, len(r.states))
	for _, state := range r.states {
		out = append(out, state.View())
	}
	return out
}

func (r *Registry) IsOnline(id string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	state, ok := r.states[id]
	return ok && !state.Fault && state.Phase == model.PhaseOnline
}

func (r *Registry) Count() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.states)
}

func (r *Registry) FaultCount() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	count := 0
	for _, state := range r.states {
		if state.Fault {
			count++
		}
	}
	return count
}

func (r *Registry) BackupCount() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	count := 0
	for _, state := range r.states {
		if state.Phase == model.PhaseBackup {
			count++
		}
	}
	return count
}

func (r *Registry) ApplyGrade(id string, grade model.Grade, seq int64) error {
	r.mu.Lock()
	state, ok := r.states[id]
	if !ok {
		r.mu.Unlock()
		return fmt.Errorf("%w: %s", ErrUnknown, id)
	}
	if state.Local {
		r.mu.Unlock()
		return fmt.Errorf("%w: %s", ErrLocal, id)
	}
	if state.Fault || state.Phase != model.PhaseOnline {
		r.mu.Unlock()
		return fmt.Errorf("%w: %s", ErrOffline, id)
	}
	device := r.device
	r.mu.Unlock()
	if err := device.Apply(id, grade); err != nil {
		return fmt.Errorf("apply grade %s: %w", id, err)
	}
	r.mu.Lock()
	if current, exists := r.states[id]; exists {
		current.ApplyGrade(grade, seq)
	}
	r.mu.Unlock()
	return nil
}

func (r *Registry) SetLocal(id string, on bool, seq int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	state, ok := r.states[id]
	if !ok {
		return fmt.Errorf("%w: %s", ErrUnknown, id)
	}
	state.SetLocal(on, seq)
	return nil
}

func (r *Registry) ReportStatus(id string, report model.Report) (model.Circuit, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	state, ok := r.states[id]
	if !ok {
		return model.Circuit{}, fmt.Errorf("%w: %s", ErrUnknown, id)
	}
	if report.Fault {
		state.MarkFault(report.Seq)
	} else {
		state.MarkOnline(report.Seq)
		state.ApplyGrade(report.Grade, report.Seq)
	}
	return state.View(), nil
}

func (r *Registry) ReportAll(report model.Report) (model.Circuit, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	state, ok := r.states[report.ID]
	if !ok {
		return model.Circuit{}, fmt.Errorf("%w: %s", ErrUnknown, report.ID)
	}
	// Each circuit's status is recorded against its own ID so that
	// concurrent reports from different circuits do not overwrite each
	// other. A fault from one circuit must not be masked by an online
	// report from another arriving shortly after.
	if report.Fault {
		state.MarkFault(report.Seq)
	} else {
		state.MarkOnline(report.Seq)
		if report.Grade != model.GradeOff {
			state.ApplyGrade(report.Grade, report.Seq)
		}
	}
	return state.View(), nil
}

func (r *Registry) SwitchToBackup(id, backupID string, grade model.Grade, seq int64) error {
	r.mu.Lock()
	main, mainOK := r.states[id]
	backup, backupOK := r.states[backupID]
	if !mainOK || !backupOK {
		r.mu.Unlock()
		return fmt.Errorf("%w: backup pair %s/%s", ErrUnknown, id, backupID)
	}
	main.MarkBackup(backupID, seq)
	backup.ApplyGrade(grade, seq)
	r.mu.Unlock()
	return nil
}

func (r *Registry) Confirm(ctx context.Context, id string) error {
	r.mu.Lock()
	_, ok := r.states[id]
	r.mu.Unlock()
	if !ok {
		return fmt.Errorf("%w: %s", ErrUnknown, id)
	}
	return r.device.Confirm(ctx, id)
}
