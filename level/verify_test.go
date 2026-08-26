package level

import (
	"sync"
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

func TestCircuitStateConcurrentNoOverwrite(t *testing.T) {
	svc, reg, _ := newTestService(t, time.Second)
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		_ = svc.HandleStatusReport("RWY-03", model.NewReport("RWY-03", true, model.GradeOff, 1))
	}()
	go func() {
		defer wg.Done()
		_ = svc.HandleStatusReport("RWY-04", model.NewReport("RWY-04", false, model.Grade2, 2))
	}()
	wg.Wait()
	fault, _ := reg.Get("RWY-03")
	normal, _ := reg.Get("RWY-04")
	if !fault.Fault {
		t.Fatal("fault report was lost")
	}
	if normal.Grade != model.Grade2 || normal.Fault {
		t.Fatal("normal report was lost or overwritten")
	}
}
