package circuit

import (
	"testing"

	"runwaylights/internal/model"
)

// newTestRegistry builds a registry with the given circuits paired as
// main/backup, matching the wiring used by cmd/server.
func newTestRegistry(ids ...string) *Registry {
	reg := NewRegistry(nil)
	for _, id := range ids {
		reg.Register(id)
	}
	for i := 0; i+1 < len(ids); i += 2 {
		reg.RegisterBackup(ids[i], ids[i+1])
	}
	return reg
}

func report(id string, fault bool, seq int64) model.Report {
	return model.NewReport(id, fault, model.GradeOff, seq)
}

// TestReportAllDoesNotClobberAcrossCircuits reproduces the field report:
// when status reports from two circuits arrive close together, an online
// report from one circuit must not erase the fault registered for the
// other. Each circuit's state is recorded under its own id.
func TestReportAllDoesNotClobberAcrossCircuits(t *testing.T) {
	reg := newTestRegistry("A", "B")

	// Circuit A reports a fault.
	if _, err := reg.ReportAll(report("A", true, 1)); err != nil {
		t.Fatalf("ReportAll A fault: %v", err)
	}
	gotA, ok := reg.Get("A")
	if !ok || !gotA.Fault || gotA.Phase != model.PhaseFault {
		t.Fatalf("A after fault = %+v, want Fault", gotA)
	}

	// Circuit B reports online shortly after.
	if _, err := reg.ReportAll(report("B", false, 2)); err != nil {
		t.Fatalf("ReportAll B online: %v", err)
	}
	gotB, ok := reg.Get("B")
	if !ok || gotB.Phase != model.PhaseOnline || gotB.Fault {
		t.Fatalf("B after online = %+v, want Online", gotB)
	}

	// A's fault must survive B's report: this is the regression.
	gotA, ok = reg.Get("A")
	if !ok || !gotA.Fault || gotA.Phase != model.PhaseFault {
		t.Fatalf("A after B online = %+v, want Fault preserved", gotA)
	}

	snap := reg.Snapshot()
	if snap.Faults != 1 {
		t.Fatalf("Snapshot.Faults = %d, want 1", snap.Faults)
	}
	if snap.Online != 1 {
		t.Fatalf("Snapshot.Online = %d, want 1", snap.Online)
	}
}

// TestReportAllRecoveryUpdatesInPlace ensures a recovered circuit lands
// back online without disturbing its still-faulted neighbour.
func TestReportAllRecoveryUpdatesInPlace(t *testing.T) {
	reg := newTestRegistry("A", "B")

	reg.ReportAll(report("A", true, 1)) // A fault
	reg.ReportAll(report("B", true, 2)) // B fault

	// A recovers.
	if _, err := reg.ReportAll(report("A", false, 3)); err != nil {
		t.Fatalf("ReportAll A recover: %v", err)
	}
	gotA, _ := reg.Get("A")
	if gotA.Phase != model.PhaseOnline || gotA.Fault {
		t.Fatalf("A after recover = %+v, want Online", gotA)
	}
	// B must still be faulted.
	gotB, _ := reg.Get("B")
	if !gotB.Fault || gotB.Phase != model.PhaseFault {
		t.Fatalf("B after A recover = %+v, want Fault preserved", gotB)
	}
}

// TestGetUnknownCircuit ensures Get no longer falls back to a shared
// "latest" slot and returns not-found for unregistered ids.
func TestGetUnknownCircuit(t *testing.T) {
	reg := newTestRegistry("A", "B")
	reg.ReportAll(report("A", false, 1))

	if _, ok := reg.Get("Z"); ok {
		t.Fatal("Get(Z) returned ok for unregistered circuit")
	}
}
