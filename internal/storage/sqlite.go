package storage

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	_ "modernc.org/sqlite"

	"netatlas/internal/scanner"
)

type Store struct{ db *sql.DB }

type Device struct {
	ID        string `json:"id"`
	IP        string `json:"ip"`
	Hostname  string `json:"hostname"`
	Type      string `json:"type"`
	Status    string `json:"status"`
	Methods   string `json:"methods"`
	FirstSeen string `json:"first_seen"`
	LastSeen  string `json:"last_seen"`
}

type Job struct {
	ID         string `json:"id"`
	Target     string `json:"target"`
	Status     string `json:"status"`
	Total      int    `json:"total"`
	Checked    int    `json:"checked"`
	Found      int    `json:"found"`
	CreatedAt  string `json:"created_at"`
	FinishedAt string `json:"finished_at,omitempty"`
	Error      string `json:"error,omitempty"`
}

func Open(path string) (*Store, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	for _, statement := range []string{
		`PRAGMA foreign_keys = ON`,
		`PRAGMA busy_timeout = 5000`,
		`CREATE TABLE IF NOT EXISTS schema_migrations (version INTEGER PRIMARY KEY)`,
		`CREATE TABLE IF NOT EXISTS devices (
			id TEXT PRIMARY KEY, hostname TEXT NOT NULL DEFAULT '', type TEXT NOT NULL DEFAULT 'Unknown Device',
			status TEXT NOT NULL DEFAULT 'online', methods TEXT NOT NULL DEFAULT '',
			first_seen TEXT NOT NULL, last_seen TEXT NOT NULL)`,
		`CREATE TABLE IF NOT EXISTS device_addresses (
			ip TEXT PRIMARY KEY, device_id TEXT NOT NULL REFERENCES devices(id) ON DELETE CASCADE)`,
		`CREATE INDEX IF NOT EXISTS idx_device_addresses_device ON device_addresses(device_id)`,
		`CREATE TABLE IF NOT EXISTS scan_jobs (
			id TEXT PRIMARY KEY, target TEXT NOT NULL, status TEXT NOT NULL, total INTEGER NOT NULL,
			checked INTEGER NOT NULL DEFAULT 0, found INTEGER NOT NULL DEFAULT 0,
			created_at TEXT NOT NULL, finished_at TEXT NOT NULL DEFAULT '', error TEXT NOT NULL DEFAULT '')`,
		`CREATE INDEX IF NOT EXISTS idx_scan_jobs_created ON scan_jobs(created_at DESC)`,
		`INSERT OR IGNORE INTO schema_migrations(version) VALUES (1)`,
		`UPDATE scan_jobs SET status = 'interrupted', finished_at = strftime('%Y-%m-%dT%H:%M:%fZ','now') WHERE status IN ('queued','running')`,
	} {
		if _, err := db.Exec(statement); err != nil {
			_ = db.Close()
			return nil, fmt.Errorf("initialize database: %w", err)
		}
	}
	return &Store{db: db}, nil
}

func (s *Store) Close() error { return s.db.Close() }

func (s *Store) AddJob(ctx context.Context, job Job) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO scan_jobs(id,target,status,total,created_at) VALUES(?,?,?,?,?)`, job.ID, job.Target, job.Status, job.Total, job.CreatedAt)
	return err
}

func (s *Store) UpdateJob(ctx context.Context, job Job) error {
	_, err := s.db.ExecContext(ctx, `UPDATE scan_jobs SET status=?,checked=?,found=?,finished_at=?,error=? WHERE id=?`, job.Status, job.Checked, job.Found, job.FinishedAt, job.Error, job.ID)
	return err
}

func (s *Store) GetJob(ctx context.Context, id string) (Job, error) {
	var job Job
	err := s.db.QueryRowContext(ctx, `SELECT id,target,status,total,checked,found,created_at,finished_at,error FROM scan_jobs WHERE id=?`, id).Scan(&job.ID, &job.Target, &job.Status, &job.Total, &job.Checked, &job.Found, &job.CreatedAt, &job.FinishedAt, &job.Error)
	return job, err
}

func (s *Store) ListJobs(ctx context.Context) ([]Job, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id,target,status,total,checked,found,created_at,finished_at,error FROM scan_jobs ORDER BY created_at DESC LIMIT 100`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]Job, 0)
	for rows.Next() {
		var job Job
		if err := rows.Scan(&job.ID, &job.Target, &job.Status, &job.Total, &job.Checked, &job.Found, &job.CreatedAt, &job.FinishedAt, &job.Error); err != nil {
			return nil, err
		}
		result = append(result, job)
	}
	return result, rows.Err()
}

func (s *Store) SaveResult(ctx context.Context, result scanner.Result) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var id string
	err = tx.QueryRowContext(ctx, `SELECT device_id FROM device_addresses WHERE ip=?`, result.IP).Scan(&id)
	if err != nil && err != sql.ErrNoRows {
		return err
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	if err == sql.ErrNoRows {
		id = uuid.NewString()
		if _, err = tx.ExecContext(ctx, `INSERT INTO devices(id,hostname,first_seen,last_seen,methods) VALUES(?,?,?,?,?)`, id, result.Hostname, now, now, strings.Join(result.Methods, ",")); err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, `INSERT INTO device_addresses(ip,device_id) VALUES(?,?)`, result.IP, id); err != nil {
			return err
		}
	} else {
		_, err = tx.ExecContext(ctx, `UPDATE devices SET hostname=CASE WHEN ?<>'' THEN ? ELSE hostname END,status='online',last_seen=?,methods=? WHERE id=?`, result.Hostname, result.Hostname, now, strings.Join(result.Methods, ","), id)
		if err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Store) ListDevices(ctx context.Context) ([]Device, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT d.id,a.ip,d.hostname,d.type,d.status,d.methods,d.first_seen,d.last_seen FROM devices d JOIN device_addresses a ON a.device_id=d.id ORDER BY d.last_seen DESC LIMIT 2000`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]Device, 0)
	for rows.Next() {
		var device Device
		if err := rows.Scan(&device.ID, &device.IP, &device.Hostname, &device.Type, &device.Status, &device.Methods, &device.FirstSeen, &device.LastSeen); err != nil {
			return nil, err
		}
		result = append(result, device)
	}
	return result, rows.Err()
}

func (s *Store) GetDevice(ctx context.Context, id string) (Device, error) {
	var device Device
	err := s.db.QueryRowContext(ctx, `SELECT d.id,a.ip,d.hostname,d.type,d.status,d.methods,d.first_seen,d.last_seen FROM devices d JOIN device_addresses a ON a.device_id=d.id WHERE d.id=?`, id).Scan(&device.ID, &device.IP, &device.Hostname, &device.Type, &device.Status, &device.Methods, &device.FirstSeen, &device.LastSeen)
	return device, err
}
