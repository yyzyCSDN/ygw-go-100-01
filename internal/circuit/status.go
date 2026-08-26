package circuit

import "runwaylights/internal/model"

type Snapshot struct {
	Total   int
	Online  int
	Faults  int
	Backups int
	Items   []model.Circuit
}

func (r *Registry) Snapshot() Snapshot {
	items := r.List()
	snap := Snapshot{Total: len(items), Items: items}
	snap.Online, snap.Faults, snap.Backups = model.CountPhases(items)
	return snap
}

func (r *Registry) OnlineIDs() []string {
	items := r.List()
	out := make([]string, 0, len(items))
	for _, item := range items {
		if !item.Fault && item.Phase == model.PhaseOnline {
			out = append(out, item.ID)
		}
	}
	return out
}
