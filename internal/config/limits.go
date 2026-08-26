package config

import (
	"fmt"
	"time"
)

func (c Config) Sanity() []string {
	var warnings []string
	if c.ConfirmTimeout > c.ScanInterval {
		warnings = append(warnings, fmt.Sprintf("confirm timeout %s exceeds scan interval %s", c.ConfirmTimeout, c.ScanInterval))
	}
	if c.FlashTimeout < 2*time.Second {
		warnings = append(warnings, "flash timeout is shorter than two seconds")
	}
	if c.RecordMaxBytes < 1024 {
		warnings = append(warnings, "record max bytes is smaller than one kilobyte")
	}
	if len(c.CircuitIDs)%2 != 0 {
		warnings = append(warnings, "odd circuit count leaves one circuit without a backup pair")
	}
	return warnings
}
