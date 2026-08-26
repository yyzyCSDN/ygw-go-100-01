package level

import (
	"testing"
	"time"

	"runwaylights/internal/circuit"
	"runwaylights/internal/event"
	"runwaylights/internal/flash"
	core "runwaylights/internal/level"
	"runwaylights/internal/model"
	"runwaylights/internal/probe"
	"runwaylights/internal/record"
)

func newTestService(t *testing.T, confirmTimeout time.Duration) (*core.Service, *circuit.Registry, *probe.Sim) {
	t.Helper()
	sim := probe.NewSim()
	reg := circuit.NewRegistry(sim)
	for _, id := range []string{"RWY-01", "RWY-02", "RWY-03", "RWY-04"} {
		reg.Register(id)
	}
	reg.RegisterBackup("RWY-01", "RWY-02")
	rec, err := record.NewRecorder(t.TempDir(), 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	bus := event.NewBus()
	fs := flash.NewSequencer()
	svc := core.NewService(reg, sim, fs, rec, bus, confirmTimeout)
	return svc, reg, sim
}

func TestBackupUsesFreshLevel(t *testing.T) {
	svc, reg, _ := newTestService(t, time.Second)
	if err := svc.SetGrade("RWY-02", model.Grade5); err != nil {
		t.Fatal(err)
	}
	svc.ReportFault("RWY-01")
	st, _ := reg.Get("RWY-02")
	if st.Grade != model.Grade5 {
		t.Fatalf("backup circuit lit with stale grade %d", st.Grade)
	}
}
