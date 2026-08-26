package probe

import (
	"context"
	"time"
)

type Reporter interface {
	ReportFault(id string)
	ReportOnline(id string)
}

func RunLoop(ctx context.Context, probe Probe, reporter Reporter, ids []string, policy *Policy) {
	interval := policy.Interval()
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			now := time.Now()
			for _, id := range ids {
				if !policy.Due(id, now) {
					continue
				}
				if err := probe.Ping(ctx, id); err != nil {
					policy.Note(id, true, now)
					reporter.ReportFault(id)
				} else {
					policy.Note(id, false, now)
					reporter.ReportOnline(id)
				}
			}
		}
	}
}
