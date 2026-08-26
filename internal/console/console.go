package console

import (
	"fmt"
	"strings"
	"time"

	"runwaylights/internal/alarm"
	"runwaylights/internal/circuit"
	"runwaylights/internal/event"
	"runwaylights/internal/flash"
	"runwaylights/internal/level"
	"runwaylights/internal/model"
	"runwaylights/internal/probe"
	"runwaylights/internal/record"
)

type Console struct {
	svc       *level.Service
	reg       *circuit.Registry
	alarm     *alarm.Manager
	flash     *flash.Sequencer
	rec       *record.Recorder
	bus       *event.Bus
	sim       *probe.Sim
	startedAt time.Time
}

func NewConsole(svc *level.Service, reg *circuit.Registry, alarm *alarm.Manager, fs *flash.Sequencer, rec *record.Recorder, bus *event.Bus, sim *probe.Sim) *Console {
	return &Console{
		svc:       svc,
		reg:       reg,
		alarm:     alarm,
		flash:     fs,
		rec:       rec,
		bus:       bus,
		sim:       sim,
		startedAt: time.Now(),
	}
}

func (c *Console) Summary() model.Status {
	items := c.reg.List()
	failedBackups := 0
	for _, sw := range c.alarm.Switches() {
		if sw.Failed() {
			failedBackups++
		}
	}
	status := model.Status{}
	model.FillStatus(&status, items, c.svc.CurrentGrade(), c.svc.FlashPhase(), c.bus.LastSeq(), c.rec.Count(), c.rec.OpenHandles())
	status.FailedBackups = failedBackups
	return status
}

func (c *Console) Diag() map[string]any {
	return map[string]any{
		"recorder":        c.rec.String(),
		"flash_steps":     c.svc.FlashSteps(),
		"flash_pattern":   c.svc.FlashPattern(),
		"probe":           c.sim.Diag(),
		"backup_circuits": c.reg.BackupIDs(),
		"circuit_count":   c.reg.Count(),
		"fault_count":     c.reg.FaultCount(),
		"backup_count":    c.reg.BackupCount(),
		"uptime_seconds":  int(time.Since(c.startedAt).Seconds()),
	}
}

func (c *Console) Command(name, arg string) (string, error) {
	switch strings.ToLower(name) {
	case "grade":
		grade, err := model.ParseGrade(strings.TrimSpace(arg))
		if err != nil {
			return "", err
		}
		applied, err := c.svc.SetGradeAll(grade)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("applied grade %d to %d circuits", grade, applied), nil
	case "local":
		id := strings.TrimSpace(arg)
		if id == "" {
			return "", fmt.Errorf("circuit id required")
		}
		if err := c.svc.SetLocal(id, true); err != nil {
			return "", err
		}
		return "local control engaged for " + id, nil
	case "auto":
		id := strings.TrimSpace(arg)
		if id == "" {
			return "", fmt.Errorf("circuit id required")
		}
		if err := c.svc.SetLocal(id, false); err != nil {
			return "", err
		}
		return "auto control restored for " + id, nil
	case "recover":
		if err := c.svc.ApplyRecovery(); err != nil {
			return "", err
		}
		return "recovery completed", nil
	case "flash-next":
		id, ok := c.svc.FlashNext()
		if !ok {
			return "", fmt.Errorf("flash not active")
		}
		return "next flash circuit " + id, nil
	case "flash-steps":
		return fmt.Sprintf("flash steps %d", c.svc.FlashSteps()), nil
	case "diag":
		return fmt.Sprintf("%v", c.Diag()), nil
	default:
		return "", fmt.Errorf("unknown command %q", name)
	}
}
