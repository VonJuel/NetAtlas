package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"testing/fstest"
	"time"

	"netatlas/internal/storage"
)

func TestScanPersistsWithoutDuplicates(t *testing.T) {
	path := filepath.Join(t.TempDir(), "netatlas.db")
	store, err := storage.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	manager, err := NewScanManager(store, nil)
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(New(fstest.MapFS{"index.html": &fstest.MapFile{Data: []byte("ready")}}, store, manager))
	defer server.Close()
	client := server.Client()
	request, _ := json.Marshal(ScanRequest{Target: "127.0.0.1", Ports: []int{listener.Addr().(*net.TCPAddr).Port}, TimeoutMS: 300})
	var firstID string
	for i := 0; i < 2; i++ {
		response, err := client.Post(server.URL+"/api/v1/scans", "application/json", bytes.NewReader(request))
		if err != nil {
			t.Fatal(err)
		}
		if response.StatusCode != http.StatusAccepted {
			t.Fatalf("scan status: %d", response.StatusCode)
		}
		var job storage.Job
		if err := json.NewDecoder(response.Body).Decode(&job); err != nil {
			t.Fatal(err)
		}
		response.Body.Close()
		deadline := time.Now().Add(5 * time.Second)
		for {
			response, err = client.Get(server.URL + "/api/v1/scans/" + job.ID)
			if err != nil {
				t.Fatal(err)
			}
			if err := json.NewDecoder(response.Body).Decode(&job); err != nil {
				t.Fatal(err)
			}
			response.Body.Close()
			if job.Status == "completed" {
				break
			}
			if job.Status == "failed" || time.Now().After(deadline) {
				t.Fatalf("scan did not complete: %+v", job)
			}
			time.Sleep(50 * time.Millisecond)
		}
		if job.Checked != 1 || job.Found != 1 {
			t.Fatalf("unexpected scan counts: %+v", job)
		}
		response, err = client.Get(server.URL + "/api/v1/devices")
		if err != nil {
			t.Fatal(err)
		}
		var devices []storage.Device
		if err := json.NewDecoder(response.Body).Decode(&devices); err != nil {
			t.Fatal(err)
		}
		response.Body.Close()
		if len(devices) != 1 {
			t.Fatalf("device count = %d", len(devices))
		}
		if i == 0 {
			firstID = devices[0].ID
		} else if devices[0].ID != firstID {
			t.Fatalf("device ID changed on rescan")
		}
	}
	server.Close()
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := storage.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	devices, err := reopened.ListDevices(context.Background())
	if err != nil || len(devices) != 1 || devices[0].ID != firstID {
		t.Fatalf("device not persisted: %v, %v", devices, err)
	}
}
