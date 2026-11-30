package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"testing/fstest"

	"netatlas/internal/storage"
)

func TestTemplateEndpoints(t *testing.T) {
	store, err := storage.Open(filepath.Join(t.TempDir(), "test.db"))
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
		path string
		want int
	}{
		{"/api/v1/health", http.StatusOK},
		{"/api/v1/devices", http.StatusOK},
		{"/api/v1/topology", http.StatusOK},
		{"/api/v1/scans", http.StatusOK},
		{"/api/v1/unknown", http.StatusNotImplemented},
		{"/", http.StatusOK},
	} {
		r := httptest.NewRecorder()
		handler.ServeHTTP(r, httptest.NewRequest(http.MethodGet, tc.path, nil))
		if r.Code != tc.want {
			t.Errorf("GET %s: status %d, want %d", tc.path, r.Code, tc.want)
		}
		if tc.path != "/" && !json.Valid(r.Body.Bytes()) {
			t.Errorf("GET %s: invalid JSON", tc.path)
		}
	}
}
