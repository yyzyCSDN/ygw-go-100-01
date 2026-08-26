package record

import (
	"os"
	"path/filepath"
	"strings"
)

func (r *Recorder) roll() error {
	old := r.path + ".1"
	_ = os.Remove(old)
	if err := os.Rename(r.path, old); err != nil {
		return err
	}
	return nil
}

func (r *Recorder) Archives() []string {
	entries, err := os.ReadDir(r.dir)
	if err != nil {
		return []string{}
	}
	out := make([]string, 0, len(entries))
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), "run.log.") {
			out = append(out, filepath.Join(r.dir, entry.Name()))
		}
	}
	return out
}
