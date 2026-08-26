package record

import (
	"os"
	"strconv"
	"strings"

	"github.com/cespare/xxhash/v2"

	"runwaylights/internal/model"
)

func Fingerprint(circuitID, action, detail string) uint64 {
	return xxhash.Sum64String(circuitID + "|" + action + "|" + detail)
}

func FormatRecord(rec model.Record) string {
	return strings.Join([]string{
		strconv.FormatInt(rec.Seq, 10),
		strconv.FormatInt(rec.At, 10),
		rec.CircuitID,
		rec.Action,
		rec.Detail,
		strconv.FormatUint(rec.Fingerprint, 16),
	}, "|")
}

func ParseRecord(line string) (model.Record, bool) {
	parts := strings.Split(line, "|")
	if len(parts) < 6 {
		return model.Record{}, false
	}
	seq, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		return model.Record{}, false
	}
	at, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil {
		return model.Record{}, false
	}
	fingerprint, err := strconv.ParseUint(parts[5], 16, 64)
	if err != nil {
		return model.Record{}, false
	}
	detail := strings.Join(parts[4:len(parts)-1], "|")
	return model.Record{
		Seq:         seq,
		At:          at,
		CircuitID:   parts[2],
		Action:      parts[3],
		Detail:      detail,
		Fingerprint: fingerprint,
	}, true
}

func (r *Recorder) Report(limit int) ([]model.Record, error) {
	content, err := os.ReadFile(r.path)
	if err != nil {
		if os.IsNotExist(err) {
			return []model.Record{}, nil
		}
		return nil, err
	}
	lines := strings.Split(strings.TrimSpace(string(content)), "\n")
	out := make([]model.Record, 0, len(lines))
	for _, line := range lines {
		if line == "" {
			continue
		}
		if rec, ok := ParseRecord(line); ok {
			out = append(out, rec)
		}
	}
	if limit > 0 && len(out) > limit {
		out = out[len(out)-limit:]
	}
	return out, nil
}

func (r *Recorder) Verify(rec model.Record) bool {
	return rec.Fingerprint == Fingerprint(rec.CircuitID, rec.Action, rec.Detail)
}
