package report

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
	"time"

	"netatlas/internal/storage"
)

func TestDOCXStructureAndEscaping(t *testing.T) {
	devices := make([]storage.Device, 32)
	for i := range devices {
		devices[i] = storage.Device{
			ID: fmt.Sprintf("device-%d", i), IP: fmt.Sprintf("192.168.1.%d", i+1),
			Hostname: fmt.Sprintf("Узел & <%d>", i), Type: "Unknown Device", Methods: "icmp,tcp",
			FirstSeen: "2026-11-30T08:00:00Z", LastSeen: "2026-11-30T09:00:00Z",
		}
	}
	data, err := BuildDOCX(devices, `ООО "Сеть & связь"`, time.Date(2026, 11, 30, 15, 0, 0, 0, time.FixedZone("UZT", 5*3600)))
	if err != nil {
		t.Fatal(err)
	}
	archive, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	required := map[string]bool{"[Content_Types].xml": false, "_rels/.rels": false, "word/document.xml": false, "word/styles.xml": false}
	for _, part := range archive.File {
		if _, ok := required[part.Name]; ok {
			required[part.Name] = true
		}
		reader, err := part.Open()
		if err != nil {
			t.Fatal(err)
		}
		decoder := xml.NewDecoder(reader)
		for {
			_, err := decoder.Token()
			if err == io.EOF {
				break
			}
			if err != nil {
				t.Fatalf("%s: invalid XML: %v", part.Name, err)
			}
		}
		reader.Close()
	}
	for name, found := range required {
		if !found {
			t.Errorf("missing %s", name)
		}
	}
	if !bytes.Contains(data, []byte("word/document.xml")) {
		t.Fatal("missing main document")
	}
	if preview := os.Getenv("NETATLAS_DOCX_PREVIEW"); preview != "" {
		if !strings.HasSuffix(strings.ToLower(preview), ".docx") {
			t.Fatal("preview path must end in .docx")
		}
		if err := os.WriteFile(preview, data, 0600); err != nil {
			t.Fatal(err)
		}
	}
}

func TestEmptyInventoryDOCX(t *testing.T) {
	data, err := BuildDOCX(nil, "", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := zip.NewReader(bytes.NewReader(data), int64(len(data))); err != nil {
		t.Fatal(err)
	}
}
