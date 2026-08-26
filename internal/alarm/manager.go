package alarm

import (
	"fmt"
	"sort"
	"sync"

	"runwaylights/internal/model"
)

type Switcher interface {
	SwitchToBackup(id, backupID string, seq int64) error
}

type BackupResolver interface {
	BackupOf(id string) (string, bool)
}

type Manager struct {
	mu       sync.Mutex
	switcher Switcher
	resolver BackupResolver
	policy   *Policy
	alarms   map[string]model.Alarm
	seq      int64
	switches []BackupRecord
}

func NewManager(switcher Switcher, resolver BackupResolver) *Manager {
	return &Manager{
		switcher: switcher,
		resolver: resolver,
		policy:   NewPolicy(),
		alarms:   make(map[string]model.Alarm),
	}
}

func (m *Manager) Evaluate(id string, st model.Circuit, seq int64) model.Alarm {
	m.mu.Lock()
	if m.policy.Active(id) {
		for _, alarm := range m.alarms {
			if alarm.CircuitID == id {
				m.mu.Unlock()
				return alarm
			}
		}
	}
	m.policy.Acquire(id)
	m.seq++
	alarmID := fmt.Sprintf("AL-%s-%d", id, m.seq)
	message := "circuit fault"
	if st.Phase == model.PhaseBackup {
		message = "circuit on backup"
	}
	alarm := model.Alarm{
		ID:        alarmID,
		CircuitID: id,
		Message:   message,
		Seq:       seq,
		Acked:     false,
	}
	m.alarms[alarmID] = alarm
	m.mu.Unlock()
	if backupID, ok := m.resolver.BackupOf(id); ok {
		err := m.switcher.SwitchToBackup(id, backupID, seq)
		m.mu.Lock()
		record := BackupRecord{
			MainID:   id,
			BackupID: backupID,
			At:       seq,
		}
		if err != nil {
			record.Err = err.Error()
		}
		m.switches = append(m.switches, record)
		m.mu.Unlock()
	}
	return alarm
}

func (m *Manager) Release(id string) {
	m.policy.Release(id)
}

func (m *Manager) ActiveFaults() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]string, 0, 8)
	for _, alarm := range m.alarms {
		if m.policy.Active(alarm.CircuitID) {
			out = append(out, alarm.CircuitID)
		}
	}
	return out
}

func (m *Manager) Ack(id string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	alarm, ok := m.alarms[id]
	if !ok {
		return false
	}
	alarm.Acked = true
	m.alarms[id] = alarm
	return true
}

func (m *Manager) List() []model.Alarm {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]model.Alarm, 0, len(m.alarms))
	for _, alarm := range m.alarms {
		out = append(out, alarm)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Seq > out[j].Seq
	})
	return out
}

func (m *Manager) Unacked() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	count := 0
	for _, alarm := range m.alarms {
		if !alarm.Acked {
			count++
		}
	}
	return count
}

func (m *Manager) Switches() []BackupRecord {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]BackupRecord, len(m.switches))
	copy(out, m.switches)
	return out
}
