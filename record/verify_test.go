package record

import (
	"testing"

	rcore "runwaylights/internal/record"
)

func TestRecordHandleReleasedAfterWrite(t *testing.T) {
	rec, err := rcore.NewRecorder(t.TempDir(), 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 6; i++ {
		if _, err := rec.Append("RWY-01", "switch", "grade3"); err != nil {
			t.Fatal(err)
		}
	}
	if open := rec.OpenHandles(); open != 0 {
		t.Fatalf("record file handles leaked after write: %d", open)
	}
	records, err := rec.Report(0)
	if err != nil || len(records) != 6 {
		t.Fatalf("records not readable after writes: %v %d", err, len(records))
	}
}
