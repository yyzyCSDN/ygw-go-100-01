package record

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"runwaylights/internal/model"
)

type Recorder struct {
	mu       sync.Mutex
	dir      string
	path     string
	maxBytes int64
	seq      int64
	count    int
	handles  []*os.File
}

func NewRecorder(dir string, maxBytes int64) (*Recorder, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	return &Recorder{
		dir:      dir,
		path:     filepath.Join(dir, "run.log"),
		maxBytes: maxBytes,
	}, nil
}

func (r *Recorder) Append(circuitID, action, detail string) (model.Record, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.seq++
	rec := model.Record{
		Seq:         r.seq,
		At:          time.Now().Unix(),
		CircuitID:   circuitID,
		Action:      action,
		Detail:      detail,
		Fingerprint: Fingerprint(circuitID, action, detail),
	}
	file, err := os.OpenFile(r.path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return model.Record{}, err
	}
	if _, err := file.WriteString(FormatRecord(rec) + "\n"); err != nil {
		return model.Record{}, err
	}
	r.handles = append(r.handles, file)
	r.count++
	return rec, nil
}

func (r *Recorder) Count() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.count
}

func (r *Recorder) OpenHandles() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.handles)
}

func (r *Recorder) Path() string {
	return r.path
}

func (r *Recorder) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, handle := range r.handles {
		_ = handle.Close()
	}
	r.handles = nil
	return nil
}

func (r *Recorder) Rotate() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	info, err := os.Stat(r.path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	if info.Size() < r.maxBytes {
		return nil
	}
	return r.roll()
}

func (r *Recorder) String() string {
	return fmt.Sprintf("record(%s, seq=%d, count=%d)", r.path, r.seq, r.count)
}
