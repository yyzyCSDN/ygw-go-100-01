package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"runwaylights/internal/alarm"
	"runwaylights/internal/circuit"
	"runwaylights/internal/config"
	"runwaylights/internal/console"
	"runwaylights/internal/event"
	"runwaylights/internal/flash"
	"runwaylights/internal/level"
	"runwaylights/internal/probe"
	"runwaylights/internal/record"
)

func main() {
	cfg, err := config.Parse(os.Args[1:])
	if err != nil {
		log.Fatalf("config: %v", err)
	}
	if err := cfg.Validate(); err != nil {
		log.Fatalf("config invalid: %v", err)
	}
	sim := probe.NewSim()
	reg := circuit.NewRegistry(sim)
	for _, id := range cfg.CircuitIDs {
		reg.Register(id)
	}
	for index := 0; index+1 < len(cfg.CircuitIDs); index += 2 {
		reg.RegisterBackup(cfg.CircuitIDs[index], cfg.CircuitIDs[index+1])
	}
	rec, err := record.NewRecorder(cfg.DataDir, cfg.RecordMaxBytes)
	if err != nil {
		log.Fatalf("recorder: %v", err)
	}
	bus := event.NewBus()
	fs := flash.NewSequencer()
	svc := level.NewService(reg, sim, fs, rec, bus, cfg.ConfirmTimeout)
	alarmMgr := svc.AlarmManager()
	ui := console.NewConsole(svc, reg, alarmMgr, fs, rec, bus, sim)
	mux := http.NewServeMux()
	console.RegisterRoutes(mux, ui)
	level.RegisterRoutes(mux, svc)
	circuit.RegisterRoutes(mux, reg, svc, svc)
	flash.RegisterRoutes(mux, svc)
	alarm.RegisterRoutes(mux, alarmMgr)
	record.RegisterRoutes(mux, rec)
	probe.RegisterRoutes(mux, sim)
	event.RegisterRoutes(mux, bus)
	if cfg.Grade != 0 {
		if _, err := svc.SetGradeAll(cfg.Grade); err != nil {
			log.Printf("initial grade: %v", err)
		}
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	policy := probe.NewPolicy(cfg.ScanInterval)
	for _, warning := range cfg.Sanity() {
		log.Printf("config warning: %s", warning)
	}
	go probe.RunLoop(ctx, sim, svc, cfg.CircuitIDs, policy)
	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				_ = rec.Rotate()
			}
		}
	}()
	server := &http.Server{Addr: cfg.Addr, Handler: mux}
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = server.Shutdown(shutdownCtx)
	}()
	log.Printf("runway lighting control listening on %s", cfg.Addr)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("server: %v", err)
	}
	_ = rec.Close()
}
