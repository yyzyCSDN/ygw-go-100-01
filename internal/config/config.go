package config

import (
	"flag"
	"strings"
	"time"

	"runwaylights/internal/model"
)

type Config struct {
	Addr           string
	DataDir        string
	ScanInterval   time.Duration
	ConfirmTimeout time.Duration
	FlashTimeout   time.Duration
	RecordMaxBytes int64
	CircuitIDs     []string
	Grade          model.Grade
}

func Default() Config {
	return Config{
		Addr:           "127.0.0.1:8090",
		DataDir:        "./data",
		ScanInterval:   2 * time.Second,
		ConfirmTimeout: 5 * time.Second,
		FlashTimeout:   5 * time.Second,
		RecordMaxBytes: 256 * 1024,
		CircuitIDs: []string{
			"RWY-01", "RWY-02", "RWY-03", "RWY-04", "RWY-05", "RWY-06",
			"RWY-07", "RWY-08", "RWY-09", "RWY-10", "RWY-11", "RWY-12",
			"TAXI-01", "TAXI-02", "TAXI-03", "TAXI-04", "TAXI-05", "TAXI-06",
		},
		Grade: model.GradeOff,
	}
}

func Parse(args []string) (Config, error) {
	cfg := Default()
	flags := flag.NewFlagSet("runwaylights", flag.ContinueOnError)
	flags.StringVar(&cfg.Addr, "addr", cfg.Addr, "listen address")
	flags.StringVar(&cfg.DataDir, "dir", cfg.DataDir, "record data directory")
	flags.DurationVar(&cfg.ScanInterval, "scan-interval", cfg.ScanInterval, "probe scan interval")
	flags.DurationVar(&cfg.ConfirmTimeout, "confirm-timeout", cfg.ConfirmTimeout, "circuit confirm timeout")
	flags.DurationVar(&cfg.FlashTimeout, "flash-timeout", cfg.FlashTimeout, "flash arming timeout")
	flags.Int64Var(&cfg.RecordMaxBytes, "record-max-bytes", cfg.RecordMaxBytes, "record rotation threshold")
	gradeText := flags.String("grade", "0", "initial light grade 0-5")
	circuitText := flags.String("circuits", "", "comma separated circuit ids")
	if err := flags.Parse(args); err != nil {
		return cfg, err
	}
	grade, err := model.ParseGrade(*gradeText)
	if err != nil {
		return cfg, err
	}
	cfg.Grade = grade
	if strings.TrimSpace(*circuitText) != "" {
		parts := strings.Split(*circuitText, ",")
		ids := make([]string, 0, len(parts))
		for _, part := range parts {
			if trimmed := strings.TrimSpace(part); trimmed != "" {
				ids = append(ids, trimmed)
			}
		}
		cfg.CircuitIDs = ids
	}
	return cfg, nil
}
