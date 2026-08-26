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

func TestLevelSwitchFailureNotShownAsSuccess(t *testing.T) {
	svc, reg, sim := newTestService(t, time.Second)
	sim.SetFailure("RWY-01", true)
	if err := svc.SetGrade("RWY-01", model.Grade3); err == nil {
		t.Fatal("switch failure was reported as success")
	}
	st, ok := reg.Get("RWY-01")
	if !ok || st.Grade != model.GradeOff {
		t.Fatal("grade changed although the switch action failed")
	}
	sim.SetFailure("RWY-01", false)
	if err := svc.SetGrade("RWY-01", model.Grade3); err != nil {
		t.Fatalf("retry after failure should be allowed: %v", err)
	}
	st, ok = reg.Get("RWY-01")
	if !ok || st.Grade != model.Grade3 {
		t.Fatal("retry did not apply the requested grade")
	}
}
