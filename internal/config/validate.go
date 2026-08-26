package config

import (
	"errors"
	"strings"
)

func (c Config) Validate() error {
	if strings.TrimSpace(c.Addr) == "" {
		return errors.New("listen address is empty")
	}
	if strings.TrimSpace(c.DataDir) == "" {
		return errors.New("data directory is empty")
	}
	if c.ScanInterval <= 0 {
		return errors.New("scan interval must be positive")
	}
	if c.ConfirmTimeout <= 0 {
		return errors.New("confirm timeout must be positive")
	}
	if c.FlashTimeout <= 0 {
		return errors.New("flash timeout must be positive")
	}
	if c.RecordMaxBytes <= 0 {
		return errors.New("record max bytes must be positive")
	}
	if len(c.CircuitIDs) == 0 {
		return errors.New("circuit list is empty")
	}
	if !c.Grade.Valid() {
		return errors.New("initial grade is invalid")
	}
	return nil
}
