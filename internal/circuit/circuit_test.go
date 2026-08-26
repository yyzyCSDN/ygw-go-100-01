package circuit

import (
	"context"
	"errors"
	"testing"

	"runwaylights/internal/model"
)

// recordingDevice 记录每次下发，用于断言故障回路是否被错误地送指令。
type recordingDevice struct {
	applies  []applyCall
	applyErr error
}

type applyCall struct {
	id    string
	grade model.Grade
}

func (d *recordingDevice) Apply(id string, grade model.Grade) error {
	if d.applyErr != nil {
		return d.applyErr
	}
	d.applies = append(d.applies, applyCall{id: id, grade: grade})
	return nil
}

func (d *recordingDevice) Confirm(ctx context.Context, id string) error { return nil }

// 故障回路不应被选中下发：现场灯不亮而塔台以为切换成功。
func TestApplyGrade_RejectsFaultedCircuit(t *testing.T) {
	dev := &recordingDevice{}
	reg := NewRegistry(dev)
	reg.Register("RWY-01")

	if _, ok := reg.Get("RWY-01"); !ok {
		t.Fatalf("precondition: circuit missing")
	}

	// 标记为故障，模拟上报故障后的状态。
	if _, err := reg.ReportStatus("RWY-01", model.NewReport("RWY-01", true, model.GradeOff, 1)); err != nil {
		t.Fatalf("report fault: %v", err)
	}

	err := reg.ApplyGrade("RWY-01", model.Grade3, 2)
	if !errors.Is(err, ErrOffline) {
		t.Fatalf("expected ErrOffline for faulted circuit, got %v", err)
	}
	if len(dev.applies) != 0 {
		t.Fatalf("device must not be called for faulted circuit, got %v", dev.applies)
	}
}

// 已转备用（主路灭灯）的主回路同样不得接受等级下发。
func TestApplyGrade_RejectsBackupCircuit(t *testing.T) {
	dev := &recordingDevice{}
	reg := NewRegistry(dev)
	reg.Register("RWY-01")
	reg.Register("RWY-02")
	reg.RegisterBackup("RWY-01", "RWY-02")

	if err := reg.SwitchToBackup("RWY-01", "RWY-02", model.Grade3, 1); err != nil {
		t.Fatalf("switch to backup: %v", err)
	}

	if err := reg.ApplyGrade("RWY-01", model.Grade3, 2); !errors.Is(err, ErrOffline) {
		t.Fatalf("expected ErrOffline for backup main circuit, got %v", err)
	}
	if len(dev.applies) != 0 {
		t.Fatalf("device must not be called for backup main circuit, got %v", dev.applies)
	}
}

// 在线回路应正常下发，验证校验没有误伤正常路径。
func TestApplyGrade_AllowsOnlineCircuit(t *testing.T) {
	dev := &recordingDevice{}
	reg := NewRegistry(dev)
	reg.Register("RWY-01")

	if err := reg.ApplyGrade("RWY-01", model.Grade3, 1); err != nil {
		t.Fatalf("apply grade on online circuit: %v", err)
	}
	if len(dev.applies) != 1 || dev.applies[0].id != "RWY-01" || dev.applies[0].grade != model.Grade3 {
		t.Fatalf("expected one apply to RWY-01 grade 3, got %v", dev.applies)
	}
}

// 就地控制回路优先以 ErrLocal 拒绝，在线校验在其后。
func TestApplyGrade_LocalPrecedence(t *testing.T) {
	dev := &recordingDevice{}
	reg := NewRegistry(dev)
	reg.Register("RWY-01")
	if err := reg.SetLocal("RWY-01", true, 1); err != nil {
		t.Fatalf("set local: %v", err)
	}
	if err := reg.ApplyGrade("RWY-01", model.Grade3, 2); !errors.Is(err, ErrLocal) {
		t.Fatalf("expected ErrLocal, got %v", err)
	}
}
