package level

import (
	"testing"
	"time"

	"runwaylights/internal/circuit"
	"runwaylights/internal/event"
	"runwaylights/internal/flash"
	"runwaylights/internal/model"
	"runwaylights/internal/probe"
	"runwaylights/internal/record"
)

func newTestService(t *testing.T) (*Service, *circuit.Registry, *probe.Sim) {
	t.Helper()
	sim := probe.NewSim()
	reg := circuit.NewRegistry(sim)
	reg.Register("main")
	reg.Register("backup")
	reg.RegisterBackup("main", "backup")

	rec, err := record.NewRecorder(t.TempDir(), 1<<20)
	if err != nil {
		t.Fatalf("new recorder: %v", err)
	}
	bus := event.NewBus()
	svc := NewService(reg, sim, flash.NewSequencer(), rec, bus, time.Second)
	return svc, reg, sim
}

// TestBackupGradeReflectsLatestGrade guards against the regression where the
// backup path computed the brightness from a stale grade snapshot. After the
// grade is updated, both the backup plan and an actual switchover must use the
// latest grade rather than the construction-time default (GradeOff).
func TestBackupGradeReflectsLatestGrade(t *testing.T) {
	svc, reg, _ := newTestService(t)

	// Raise the runway to grade 3 and confirm the store tracks it.
	if _, err := svc.SetGradeAll(model.Grade3); err != nil {
		t.Fatalf("SetGradeAll: %v", err)
	}
	if got := svc.CurrentGrade(); got != model.Grade3 {
		t.Fatalf("CurrentGrade = %d, want %d", got, model.Grade3)
	}

	// The backup plan must reflect the grade just set, not GradeOff.
	plan, err := svc.BackupPlan("main")
	if err != nil {
		t.Fatalf("BackupPlan: %v", err)
	}
	if plan.Grade != model.Grade3 {
		t.Fatalf("BackupPlan grade = %d, want %d", plan.Grade, model.Grade3)
	}

	// Simulate a main-circuit fault and the subsequent switchover. The backup
	// circuit must come up at grade 3.
	svc.ReportFault("main")
	if err := svc.SwitchToBackup("main", "backup", svc.nextSeq()); err != nil {
		t.Fatalf("SwitchToBackup: %v", err)
	}
	backup, ok := reg.Get("backup")
	if !ok {
		t.Fatal("backup circuit missing")
	}
	if backup.Grade != model.Grade3 {
		t.Fatalf("backup grade = %d, want %d", backup.Grade, model.Grade3)
	}
}

// TestBackupGradeUpdatesAfterGradeChange confirms the stale-snapshot failure
// mode described in the bug report: grade is set, then changed, and the backup
// path must observe the second (latest) value.
func TestBackupGradeUpdatesAfterGradeChange(t *testing.T) {
	svc, reg, _ := newTestService(t)

	if _, err := svc.SetGradeAll(model.Grade2); err != nil {
		t.Fatalf("SetGradeAll grade2: %v", err)
	}
	if _, err := svc.SetGradeAll(model.Grade4); err != nil {
		t.Fatalf("SetGradeAll grade4: %v", err)
	}

	plan, err := svc.BackupPlan("main")
	if err != nil {
		t.Fatalf("BackupPlan: %v", err)
	}
	if plan.Grade != model.Grade4 {
		t.Fatalf("BackupPlan grade = %d, want %d", plan.Grade, model.Grade4)
	}

	svc.ReportFault("main")
	if err := svc.SwitchToBackup("main", "backup", svc.nextSeq()); err != nil {
		t.Fatalf("SwitchToBackup: %v", err)
	}
	backup, ok := reg.Get("backup")
	if !ok {
		t.Fatal("backup circuit missing")
	}
	if backup.Grade != model.Grade4 {
		t.Fatalf("backup grade = %d, want %d", backup.Grade, model.Grade4)
	}
}
