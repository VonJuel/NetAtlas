package storage

import (
	"context"
	"path/filepath"
	"testing"
	"time"
)

func TestOpenMarksInterruptedScan(t *testing.T) {
	path := filepath.Join(t.TempDir(), "netatlas.db")
	store, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	job := Job{ID: "job-1", Target: "192.168.1.0/24", Status: "running", Total: 254, CreatedAt: time.Now().UTC().Format(time.RFC3339Nano)}
	if err := store.AddJob(context.Background(), job); err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	got, err := reopened.GetJob(context.Background(), job.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != "interrupted" || got.FinishedAt == "" {
		t.Fatalf("job after restart: %+v", got)
	}
}
