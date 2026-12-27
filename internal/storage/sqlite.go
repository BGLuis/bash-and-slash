package storage

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

type Save struct {
	Slot       int
	Name       string
	Profession string
	Level      int
	Gold       int
	DataJSON   string
	UpdatedAt  time.Time
}

type Store struct {
	db *sql.DB
}

func DefaultDBPath() (string, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("resolve user config dir: %w", err)
	}
	dir := filepath.Join(configDir, "bash-and-slash")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("create config dir: %w", err)
	}
	return filepath.Join(dir, "game.db"), nil
}

func Open(path string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, fmt.Errorf("create db dir: %w", err)
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping sqlite: %w", err)
	}
	if _, err := db.Exec(`PRAGMA journal_mode=WAL; PRAGMA foreign_keys=ON;`); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("configure sqlite pragmas: %w", err)
	}
	if err := migrate(db); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("migrate sqlite schema: %w", err)
	}
	return &Store{db: db}, nil
}

func migrate(db *sql.DB) error {
	const schema = `
CREATE TABLE IF NOT EXISTS saves (
	slot INTEGER PRIMARY KEY,
	name TEXT NOT NULL,
	profession TEXT NOT NULL,
	level INTEGER NOT NULL,
	gold INTEGER NOT NULL,
	data_json TEXT NOT NULL,
	updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS settings (
	key TEXT PRIMARY KEY,
	value TEXT NOT NULL
);
`
	_, err := db.Exec(schema)
	return err
}

func (s *Store) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.Close()
}

func (s *Store) HasSave() (bool, error) {
	var exists bool
	if err := s.db.QueryRow(`SELECT EXISTS(SELECT 1 FROM saves)`).Scan(&exists); err != nil {
		return false, fmt.Errorf("check saves: %w", err)
	}
	return exists, nil
}

func (s *Store) SaveGame(slot int, name, profession string, level, gold int, dataJSON string) error {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	_, err := s.db.Exec(
		`INSERT INTO saves (slot, name, profession, level, gold, data_json, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)
		 ON CONFLICT(slot) DO UPDATE SET
			name = excluded.name,
			profession = excluded.profession,
			level = excluded.level,
			gold = excluded.gold,
			data_json = excluded.data_json,
			updated_at = excluded.updated_at`,
		slot, name, profession, level, gold, dataJSON, now,
	)
	if err != nil {
		return fmt.Errorf("save game slot %d: %w", slot, err)
	}
	return nil
}

func (s *Store) LoadGame(slot int) (*Save, error) {
	var save Save
	var updatedAt string
	err := s.db.QueryRow(
		`SELECT slot, name, profession, level, gold, data_json, updated_at
		 FROM saves WHERE slot = ?`,
		slot,
	).Scan(&save.Slot, &save.Name, &save.Profession, &save.Level, &save.Gold, &save.DataJSON, &updatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("load game slot %d: %w", slot, err)
	}
	parsed, err := time.Parse(time.RFC3339Nano, updatedAt)
	if err != nil {
		return nil, fmt.Errorf("parse updated_at for slot %d: %w", slot, err)
	}
	save.UpdatedAt = parsed
	return &save, nil
}

func (s *Store) ListSaves() ([]Save, error) {
	rows, err := s.db.Query(
		`SELECT slot, name, profession, level, gold, data_json, updated_at
		 FROM saves ORDER BY slot ASC`,
	)
	if err != nil {
		return nil, fmt.Errorf("list saves: %w", err)
	}
	defer rows.Close()

	var saves []Save
	for rows.Next() {
		var save Save
		var updatedAt string
		if err := rows.Scan(&save.Slot, &save.Name, &save.Profession, &save.Level, &save.Gold, &save.DataJSON, &updatedAt); err != nil {
			return nil, fmt.Errorf("scan save: %w", err)
		}
		if parsed, err := time.Parse(time.RFC3339Nano, updatedAt); err == nil {
			save.UpdatedAt = parsed
		}
		saves = append(saves, save)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate saves: %w", err)
	}
	return saves, nil
}

func (s *Store) DeleteSave(slot int) error {
	if _, err := s.db.Exec(`DELETE FROM saves WHERE slot = ?`, slot); err != nil {
		return fmt.Errorf("delete save slot %d: %w", slot, err)
	}
	return nil
}

func (s *Store) RenameSave(slot int, name string) error {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	if _, err := s.db.Exec(`UPDATE saves SET name = ?, updated_at = ? WHERE slot = ?`, name, now, slot); err != nil {
		return fmt.Errorf("rename save slot %d: %w", slot, err)
	}
	return nil
}

func (s *Store) DuplicateSave(slot int) (int, error) {
	save, err := s.LoadGame(slot)
	if err != nil {
		return 0, err
	}
	if save == nil {
		return 0, fmt.Errorf("save slot %d not found", slot)
	}
	var maxSlot int
	if err := s.db.QueryRow(`SELECT COALESCE(MAX(slot), 0) FROM saves`).Scan(&maxSlot); err != nil {
		return 0, fmt.Errorf("find next save slot: %w", err)
	}
	newSlot := maxSlot + 1
	newName := save.Name + " (cópia)"
	if err := s.SaveGame(newSlot, newName, save.Profession, save.Level, save.Gold, save.DataJSON); err != nil {
		return 0, err
	}
	return newSlot, nil
}

func (s *Store) GetSetting(key string) (string, bool, error) {
	var value string
	err := s.db.QueryRow(`SELECT value FROM settings WHERE key = ?`, key).Scan(&value)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("get setting %q: %w", key, err)
	}
	return value, true, nil
}

func (s *Store) SetSetting(key, value string) error {
	_, err := s.db.Exec(
		`INSERT INTO settings (key, value)
		 VALUES (?, ?)
		 ON CONFLICT(key) DO UPDATE SET value = excluded.value`,
		key, value,
	)
	if err != nil {
		return fmt.Errorf("set setting %q: %w", key, err)
	}
	return nil
}
