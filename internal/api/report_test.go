package api

import (
	"archive/zip"
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"netatlas/internal/scanner"
	"netatlas/internal/storage"
)

func TestInventoryDownload(t *testing.T) {
	store, err := storage.Open(filepath.Join(t.TempDir(), "inventory.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if err := store.SaveResult(context.Background(), scanner.Result{IP: "192.168.1.10", Hostname: "Сервер & офис", Methods: []string{"tcp"}}); err != nil {
		t.Fatal(err)
	}
	manager, err := NewScanManager(store, nil)
	if err != nil {
		t.Fatal(err)
	}
	handler := New(fstest.MapFS{"index.html": &fstest.MapFile{Data: []byte("ready")}}, store, manager)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/v1/reports/inventory?organization=Office", nil))
	if response.Code != http.StatusOK {
		t.Fatalf("status %d: %s", response.Code, response.Body.String())
	}
	if !strings.Contains(response.Header().Get("Content-Type"), "wordprocessingml.document") {
		t.Fatal("incorrect MIME type")
	}
	if !strings.Contains(response.Header().Get("Content-Disposition"), ".docx") {
		t.Fatal("missing download filename")
	}
	archive, err := zip.NewReader(bytes.NewReader(response.Body.Bytes()), int64(response.Body.Len()))
	if err != nil {
		t.Fatal(err)
	}
	if len(archive.File) == 0 {
		t.Fatal("empty DOCX")
	}
	tooLong := strings.Repeat("я", 101)
	response = httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/v1/reports/inventory?organization="+tooLong, nil))
	if response.Code != http.StatusBadRequest {
		t.Fatalf("long organization: status %d", response.Code)
	}
}
