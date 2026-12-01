package api

import (
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"netatlas/internal/report"
	"netatlas/internal/storage"
)

type errorResponse struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func New(web fs.FS, store *storage.Store, scans *ScanManager) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "version": "0.1.0"})
	})
	mux.HandleFunc("GET /api/v1/devices", func(w http.ResponseWriter, r *http.Request) {
		devices, err := store.ListDevices(r.Context())
		if err != nil {
			internalError(w)
			return
		}
		writeJSON(w, http.StatusOK, devices)
	})
	mux.HandleFunc("GET /api/v1/devices/{id}", func(w http.ResponseWriter, r *http.Request) {
		device, err := store.GetDevice(r.Context(), r.PathValue("id"))
		if err == sql.ErrNoRows {
			writeError(w, http.StatusNotFound, "not_found", "Device not found")
			return
		}
		if err != nil {
			internalError(w)
			return
		}
		writeJSON(w, http.StatusOK, device)
	})
	mux.HandleFunc("GET /api/v1/scans", func(w http.ResponseWriter, r *http.Request) {
		jobs, err := store.ListJobs(r.Context())
		if err != nil {
			internalError(w)
			return
		}
		writeJSON(w, http.StatusOK, jobs)
	})
	mux.HandleFunc("POST /api/v1/scans", func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 32<<10)
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		var request ScanRequest
		if err := decoder.Decode(&request); err != nil {
			writeError(w, http.StatusBadRequest, "invalid_request", "Invalid scan request JSON")
			return
		}
		if decoder.Decode(new(any)) != io.EOF {
			writeError(w, http.StatusBadRequest, "invalid_request", "Only one JSON object is allowed")
			return
		}
		job, err := scans.Start(request)
		if errors.Is(err, ErrBusy) {
			writeError(w, http.StatusConflict, "scan_running", err.Error())
			return
		}
		if errors.Is(err, ErrInvalidScan) {
			writeError(w, http.StatusBadRequest, "invalid_target", err.Error())
			return
		}
		if err != nil {
			internalError(w)
			return
		}
		writeJSON(w, http.StatusAccepted, job)
	})
	mux.HandleFunc("GET /api/v1/scans/{id}", func(w http.ResponseWriter, r *http.Request) {
		job, err := store.GetJob(r.Context(), r.PathValue("id"))
		if err == sql.ErrNoRows {
			writeError(w, http.StatusNotFound, "not_found", "Scan not found")
			return
		}
		if err != nil {
			internalError(w)
			return
		}
		writeJSON(w, http.StatusOK, job)
	})
	mux.HandleFunc("POST /api/v1/scans/{id}/cancel", func(w http.ResponseWriter, r *http.Request) {
		if !scans.Cancel(r.PathValue("id")) {
			writeError(w, http.StatusConflict, "not_running", "Scan is not running")
			return
		}
		writeJSON(w, http.StatusAccepted, map[string]string{"status": "cancelling"})
	})
	for _, name := range []string{"subnets", "vlans", "events"} {
		mux.HandleFunc("GET /api/v1/"+name, func(w http.ResponseWriter, _ *http.Request) {
			writeJSON(w, http.StatusOK, []any{})
		})
	}
	mux.HandleFunc("GET /api/v1/topology", func(w http.ResponseWriter, r *http.Request) {
		devices, err := store.ListDevices(r.Context())
		if err != nil {
			internalError(w)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"devices": devices, "links": []any{}})
	})
	mux.HandleFunc("GET /api/v1/reports/inventory", func(w http.ResponseWriter, r *http.Request) {
		organization := strings.TrimSpace(r.URL.Query().Get("organization"))
		if utf8.RuneCountInString(organization) > 100 {
			writeError(w, http.StatusBadRequest, "invalid_organization", "Organization name must be 100 characters or fewer")
			return
		}
		devices, err := store.ListDevices(r.Context())
		if err != nil {
			internalError(w)
			return
		}
		now := time.Now()
		content, err := report.BuildDOCX(devices, organization, now)
		if err != nil {
			internalError(w)
			return
		}
		w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.wordprocessingml.document")
		w.Header().Set("Content-Disposition", `attachment; filename="netatlas-inventory-`+now.Format("20060102-150405")+`.docx"`)
		w.Header().Set("Content-Length", strconv.Itoa(len(content)))
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		_, _ = w.Write(content)
	})
	mux.HandleFunc("/api/v1/", func(w http.ResponseWriter, _ *http.Request) {
		writeError(w, http.StatusNotImplemented, "not_implemented", "This endpoint is reserved for a later milestone")
	})
	files := http.FileServer(http.FS(web))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Method not allowed")
			return
		}
		if strings.HasPrefix(r.URL.Path, "/api/") {
			writeError(w, http.StatusNotFound, "not_found", "Unknown API endpoint")
			return
		}
		path := strings.TrimPrefix(r.URL.Path, "/")
		if path == "" {
			path = "index.html"
		}
		if _, err := fs.Stat(web, path); err != nil {
			if strings.Contains(path, ".") {
				http.NotFound(w, r)
				return
			}
			r.URL.Path = "/"
		}
		files.ServeHTTP(w, r)
	})
	return mux
}

func internalError(w http.ResponseWriter) {
	writeError(w, http.StatusInternalServerError, "internal_error", "Internal server error")
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	var body errorResponse
	body.Error.Code = code
	body.Error.Message = message
	writeJSON(w, status, body)
}
