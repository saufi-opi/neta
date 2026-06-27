package db

import (
	"database/sql"
	"encoding/json"
	"neta/internal/model"
	"time"

	_ "modernc.org/sqlite"
)

type DB struct{ *sql.DB }

func Open(path string) *DB {
	d, err := sql.Open("sqlite", path)
	if err != nil {
		panic(err)
	}
	db := &DB{d}
	db.migrate()
	return db
}

func (db *DB) migrate() {
	db.MustExec(`CREATE TABLE IF NOT EXISTS hosts (
		id             INTEGER PRIMARY KEY AUTOINCREMENT,
		ip             TEXT NOT NULL UNIQUE,
		mac            TEXT DEFAULT '',
		hostname       TEXT DEFAULT '',
		os             TEXT DEFAULT '',
		ports          TEXT DEFAULT '[]',
		online         INTEGER DEFAULT 0,
		interface      TEXT DEFAULT '',
		network        TEXT DEFAULT '',
		scan_type      TEXT DEFAULT '',
		port_mappings   TEXT DEFAULT '[]',
		docker_host_ip  TEXT DEFAULT '',
		network_mode    TEXT DEFAULT '',
		port_bind_status TEXT DEFAULT '',
		compose_project  TEXT DEFAULT '',
		last_seen        DATETIME,
		created_at       DATETIME DEFAULT CURRENT_TIMESTAMP
	)`)
	db.MustExec(`CREATE TABLE IF NOT EXISTS logs (
		id         INTEGER PRIMARY KEY AUTOINCREMENT,
		level      TEXT NOT NULL,
		message    TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	)`)
	// add new columns to existing DBs — ignore error if already present
	db.Exec(`ALTER TABLE hosts ADD COLUMN port_mappings TEXT DEFAULT '[]'`)
	db.Exec(`ALTER TABLE hosts ADD COLUMN docker_host_ip TEXT DEFAULT ''`)
	db.Exec(`ALTER TABLE hosts ADD COLUMN network_mode TEXT DEFAULT ''`)
	db.Exec(`ALTER TABLE hosts ADD COLUMN port_bind_status TEXT DEFAULT ''`)
	db.Exec(`ALTER TABLE hosts ADD COLUMN compose_project TEXT DEFAULT ''`)
}

func (db *DB) MustExec(q string) {
	if _, err := db.Exec(q); err != nil {
		panic(err)
	}
}

func (db *DB) UpsertHost(h *model.Host) error {
	ports, _ := json.Marshal(h.Ports)
	portMappings, _ := json.Marshal(h.PortMappings)
	online := 0
	if h.Online {
		online = 1
	}
	_, err := db.Exec(`INSERT INTO hosts (ip,mac,hostname,os,ports,online,interface,network,scan_type,port_mappings,docker_host_ip,network_mode,port_bind_status,compose_project,last_seen)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)
		ON CONFLICT(ip) DO UPDATE SET
			mac=excluded.mac, hostname=excluded.hostname, os=excluded.os,
			ports=excluded.ports, online=excluded.online,
			interface=excluded.interface, network=excluded.network,
			scan_type=excluded.scan_type,
			port_mappings=excluded.port_mappings,
			docker_host_ip=excluded.docker_host_ip,
			network_mode=excluded.network_mode,
			port_bind_status=excluded.port_bind_status,
			compose_project=excluded.compose_project,
			last_seen=excluded.last_seen`,
		h.IP, h.MAC, h.Hostname, h.OS, string(ports), online,
		h.Interface, h.Network, h.ScanType, string(portMappings), h.DockerHostIP,
		h.NetworkMode, h.PortBindStatus, h.ComposeProject, h.LastSeen)
	return err
}

func (db *DB) GetHosts() ([]model.Host, error) {
	rows, err := db.Query(`SELECT id,ip,mac,hostname,os,ports,online,interface,network,scan_type,port_mappings,docker_host_ip,network_mode,port_bind_status,compose_project,last_seen,created_at FROM hosts ORDER BY ip`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var hosts []model.Host
	for rows.Next() {
		var h model.Host
		var ports, portMappings string
		var online int
		var lastSeen, createdAt sql.NullString
		if err := rows.Scan(&h.ID, &h.IP, &h.MAC, &h.Hostname, &h.OS, &ports, &online,
			&h.Interface, &h.Network, &h.ScanType, &portMappings, &h.DockerHostIP,
			&h.NetworkMode, &h.PortBindStatus, &h.ComposeProject, &lastSeen, &createdAt); err != nil {
			return nil, err
		}
		h.Online = online == 1
		_ = json.Unmarshal([]byte(ports), &h.Ports)
		_ = json.Unmarshal([]byte(portMappings), &h.PortMappings)
		if lastSeen.Valid {
			h.LastSeen, _ = time.Parse(time.RFC3339, lastSeen.String)
		}
		if createdAt.Valid {
			h.CreatedAt, _ = time.Parse(time.RFC3339, createdAt.String)
		}
		if h.Ports == nil {
			h.Ports = []int{}
		}
		if h.PortMappings == nil {
			h.PortMappings = []string{}
		}
		hosts = append(hosts, h)
	}
	if hosts == nil {
		hosts = []model.Host{}
	}
	return hosts, nil
}

func (db *DB) DeleteHost(id int64) error {
	_, err := db.Exec(`DELETE FROM hosts WHERE id=?`, id)
	return err
}

func (db *DB) ClearHosts() error {
	_, err := db.Exec(`DELETE FROM hosts`)
	return err
}

func (db *DB) AddLog(level, msg string) error {
	_, err := db.Exec(`INSERT INTO logs (level,message) VALUES (?,?)`, level, msg)
	return err
}

func (db *DB) GetLogs(limit int) ([]model.LogEntry, error) {
	rows, err := db.Query(`SELECT id,level,message,created_at FROM logs ORDER BY id DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var logs []model.LogEntry
	for rows.Next() {
		var l model.LogEntry
		var createdAt sql.NullString
		if err := rows.Scan(&l.ID, &l.Level, &l.Message, &createdAt); err != nil {
			return nil, err
		}
		if createdAt.Valid {
			l.CreatedAt, _ = time.Parse(time.RFC3339, createdAt.String)
		}
		logs = append(logs, l)
	}
	if logs == nil {
		logs = []model.LogEntry{}
	}
	return logs, nil
}
