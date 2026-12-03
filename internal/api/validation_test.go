package api

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"netatlas/internal/storage"
)

func TestScanRequestValidation(t *testing.T) {
	store, err := storage.Open(filepath.Join(t.TempDir(), "validation.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	manager, err := NewScanManager(store, nil)
	if err != nil {
		t.Fatal(err)
	}
	handler := New(fstest.MapFS{"index.html": &fstest.MapFile{Data: []byte("ready")}}, store, manager)
	for _, tc := range []struct {
		name, body string
		status     int
	}{
		{"malformed JSON", `{`, http.StatusBadRequest},
		{"unknown field", `{"target":"127.0.0.1","unknown":true}`, http.StatusBadRequest},
		{"public target", `{"target":"8.8.8.8"}`, http.StatusBadRequest},
		{"too many addresses", `{"target":"192.168.0.0/16"}`, http.StatusBadRequest},
		{"bad concurrency", `{"target":"127.0.0.1","concurrency":65}`, http.StatusBadRequest},
		{"bad TCP port", `{"target":"127.0.0.1","ports":[0]}`, http.StatusBadRequest},
	} {
		t.Run(tc.name, func(t *testing.T) {
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/v1/scans", strings.NewReader(tc.body)))
			if response.Code != tc.status {
				t.Fatalf("status %d: %s", response.Code, response.Body.String())
			}
			if !strings.Contains(response.Body.String(), `"error"`) {
				t.Fatalf("missing error envelope: %s", response.Body.String())
			}
		})
	}
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/v1/devices/missing", nil))
	if response.Code != http.StatusNotFound {
		t.Fatalf("missing device status %d", response.Code)
	}
	response = httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/v1/scans/missing/cancel", nil))
	if response.Code != http.StatusConflict {
		t.Fatalf("missing scan cancellation status %d", response.Code)
	}
}
