package level

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"
	"time"

	"runwaylights/internal/alarm"
	"runwaylights/internal/circuit"
	"runwaylights/internal/event"
	"runwaylights/internal/flash"
	"runwaylights/internal/model"
	"runwaylights/internal/probe"
	"runwaylights/internal/record"
)

type Service struct {
	reg            *circuit.Registry
	probe          probe.Probe
	flash          *flash.Sequencer
	rec            *record.Recorder
	bus            *event.Bus
	store          *Store
	alarm          *alarm.Manager
	confirmTimeout time.Duration
	seq            int64
	auditHandles   []*os.File
	mu             sync.Mutex
}

func NewService(reg *circuit.Registry, pr probe.Probe, fs *flash.Sequencer, rec *record.Recorder, bus *event.Bus, confirmTimeout time.Duration) *Service {
	svc := &Service{
		reg:            reg,
		probe:          pr,
		flash:          fs,
		rec:            rec,
		bus:            bus,
		store:          NewStore(model.GradeOff),
		confirmTimeout: confirmTimeout,
	}
	svc.alarm = alarm.NewManager(svc, reg)
	bus.Subscribe("switch", svc.OnSwitchEvent)
	return svc
}

func (s *Service) OnSwitchEvent(e model.Event) {
	s.store.SetLastEventSeq(e.Seq)
}

func (s *Service) AlarmManager() *alarm.Manager {
	return s.alarm
}

func (s *Service) CurrentGrade() model.Grade {
	return s.store.Current()
}

func (s *Service) nextSeq() int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.seq++
	return s.seq
}

func (s *Service) SetGrade(id string, grade model.Grade) error {
	seq := s.nextSeq()
	if err := s.performSwitch(id, grade, seq); err != nil {
		return err
	}
	return nil
}

func (s *Service) SetGradeAll(grade model.Grade) (int, error) {
	seq := s.nextSeq()
	applied := 0
	for _, item := range s.reg.List() {
		if err := s.performSwitch(item.ID, grade, seq); err != nil {
			continue
		}
		applied++
	}
	if applied == 0 {
		return 0, errors.New("no circuit accepted the grade")
	}
	return applied, nil
}

func (s *Service) performSwitch(id string, grade model.Grade, seq int64) error {
	if err := s.reg.ApplyGrade(id, grade, seq); err != nil {
		return fmt.Errorf("switch %s: %w", id, err)
	}
	s.store.SetGrade(grade)
	s.logRecord(id, "switch", fmt.Sprintf("grade %d", grade))
	s.bus.Publish(model.NewEvent(model.EventSwitch, id, grade, seq, time.Now().Unix()))
	return nil
}

func (s *Service) SetLocal(id string, local bool) error {
	seq := s.nextSeq()
	if err := s.reg.SetLocal(id, local, seq); err != nil {
		return err
	}
	action := "auto"
	if local {
		action = "local"
	}
	s.logRecord(id, "local", action)
	s.bus.Publish(model.NewEvent(model.EventLocal, id, model.GradeOff, seq, time.Now().Unix()))
	return nil
}

func (s *Service) StartFlash(ids []string) error {
	if s.flash.Phase() != model.FlashIdle {
		return errors.New("flash sequencer is busy")
	}
	grade := s.store.Current()
	s.flash.Arm(flash.BuildPattern(ids, grade))
	ctx, cancel := context.WithTimeout(context.Background(), s.confirmTimeout)
	defer cancel()
	for _, id := range ids {
		if err := s.reg.Confirm(ctx, id); err != nil {
			s.flash.Reset()
			return fmt.Errorf("confirm %s: %w", id, err)
		}
	}
	s.flash.Activate()
	s.logRecord(ids[0], "flash", fmt.Sprintf("armed grade %d", grade))
	s.bus.Publish(model.NewEvent(model.EventFlash, ids[0], grade, s.nextSeq(), time.Now().Unix()))
	return nil
}

func (s *Service) FlashPhase() model.FlashPhase {
	return s.flash.Phase()
}

func (s *Service) FlashPattern() []string {
	return s.flash.Pattern()
}

func (s *Service) FlashSteps() int {
	return s.flash.Steps()
}

func (s *Service) FlashNext() (string, bool) {
	return s.flash.Next()
}

func (s *Service) HandleStatusReport(id string, report model.Report) error {
	st, err := s.reg.ReportStatus(id, report)
	if err != nil {
		return err
	}
	if report.Fault {
		s.store.RecordFault(id)
		s.alarm.Evaluate(id, st, report.Seq)
	} else {
		s.store.RecordRecover(id)
		s.alarm.Release(id)
	}
	s.bus.Publish(model.NewEvent(model.EventReport, id, st.Grade, report.Seq, time.Now().Unix()))
	return nil
}

func (s *Service) ReportFault(id string) {
	seq := s.nextSeq()
	_ = s.HandleStatusReport(id, model.NewReport(id, true, model.GradeOff, seq))
}

func (s *Service) ReportOnline(id string) {
	seq := s.nextSeq()
	_ = s.HandleStatusReport(id, model.NewReport(id, false, model.GradeOff, seq))
}

func (s *Service) SwitchToBackup(id, backupID string, seq int64) error {
	grade := s.evaluateBackup()
	ctx, cancel := context.WithTimeout(context.Background(), s.confirmTimeout)
	defer cancel()
	if err := s.reg.Confirm(ctx, backupID); err != nil {
		return fmt.Errorf("backup confirm %s: %w", backupID, err)
	}
	if err := s.reg.SwitchToBackup(id, backupID, grade, seq); err != nil {
		return err
	}
	s.store.SetGrade(grade)
	s.logRecord(id, "backup", "switched to "+backupID)
	s.bus.Publish(model.NewEvent(model.EventBackup, id, grade, seq, time.Now().Unix()))
	return nil
}

func (s *Service) evaluateBackup() model.Grade {
	return s.store.Current()
}

func (s *Service) ApplyRecovery() error {
	seq := s.nextSeq()
	snapshot := s.store.Snapshot()
	for _, item := range s.reg.List() {
		id := item.ID
		ctx, cancel := context.WithTimeout(context.Background(), s.confirmTimeout)
		err := s.probe.Ping(ctx, id)
		cancel()
		if err != nil {
			if _, rerr := s.reg.ReportStatus(id, model.NewReport(id, true, model.GradeOff, seq)); rerr != nil {
				return rerr
			}
			s.store.RecordFault(id)
			if !snapshot[id] {
				s.logRecord(id, "recover", "circuit faulted after restart")
			}
			continue
		}
		if _, rerr := s.reg.ReportStatus(id, model.NewReport(id, false, model.GradeOff, seq)); rerr != nil {
			return rerr
		}
		s.store.RecordRecover(id)
		if snapshot[id] {
			s.logRecord(id, "recover", "circuit restored after restart")
		}
		s.bus.Publish(model.NewEvent(model.EventRecover, id, s.store.Current(), seq, time.Now().Unix()))
	}
	return nil
}

func (s *Service) HandleEvent(e model.Event) error {
	if e.Seq <= s.store.LastEventSeq() {
		return nil
	}
	if err := s.reg.ApplyGrade(e.CircuitID, e.Grade, e.Seq); err != nil {
		return err
	}
	s.store.SetGrade(e.Grade)
	s.store.SetLastEventSeq(e.Seq)
	s.logRecord(e.CircuitID, "event", e.Kind)
	return nil
}

func (s *Service) logRecord(id, action, detail string) {
	rec, err := s.rec.Append(id, action, detail)
	if err != nil {
		s.bus.Publish(model.NewEvent("record-error", id, model.GradeOff, s.nextSeq(), time.Now().Unix()))
		return
	}
	handle, err := os.OpenFile(s.rec.Path(), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	_, _ = handle.WriteString("audit|" + fmt.Sprintf("%d|%s\n", rec.Seq, id))
	s.auditHandles = append(s.auditHandles, handle)
}
