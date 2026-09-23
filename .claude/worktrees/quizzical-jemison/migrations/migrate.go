package migrate

import (
	"database/sql"
	"embed"
	"fmt"
	"io/fs"
	"log/slog"
	"sort"
	"strings"
	"time"
)

//go:embed files/*.sql
var migrationFS embed.FS

type Migration struct {
	Version int
	Name    string
	Up      string
	Down    string
}

func Run(db *sql.DB) error {
	if err := ensureMigrationsTable(db); err != nil {
		return fmt.Errorf("creating migrations table: %w", err)
	}

	applied, err := getAppliedMigrations(db)
	if err != nil {
		return fmt.Errorf("getting applied migrations: %w", err)
	}

	migrations, err := loadMigrations()
	if err != nil {
		return fmt.Errorf("loading migrations: %w", err)
	}

	for _, m := range migrations {
		if applied[m.Version] {
			continue
		}

		slog.Info("applying migration", "version", m.Version, "name", m.Name)

		if err := applyMigration(db, m); err != nil {
			return fmt.Errorf("applying migration %d (%s): %w", m.Version, m.Name, err)
		}
	}

	return nil
}

func Rollback(db *sql.DB) error {
	if err := ensureMigrationsTable(db); err != nil {
		return fmt.Errorf("creating migrations table: %w", err)
	}

	var version int
	var name string
	err := db.QueryRow("SELECT version, name FROM schema_migrations ORDER BY version DESC LIMIT 1").Scan(&version, &name)
	if err != nil {
		if err == sql.ErrNoRows {
			slog.Info("no migrations to rollback")
			return nil
		}
		return fmt.Errorf("getting last migration: %w", err)
	}

	migrations, err := loadMigrations()
	if err != nil {
		return fmt.Errorf("loading migrations: %w", err)
	}

	for _, m := range migrations {
		if m.Version == version {
			slog.Info("rolling back migration", "version", m.Version, "name", m.Name)
			return rollbackMigration(db, m)
		}
	}

	return fmt.Errorf("migration %d not found in files", version)
}

func ensureMigrationsTable(db *sql.DB) error {
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version INTEGER PRIMARY KEY,
			name TEXT NOT NULL,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)
	`)
	return err
}

func getAppliedMigrations(db *sql.DB) (map[int]bool, error) {
	rows, err := db.Query("SELECT version FROM schema_migrations ORDER BY version")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	applied := make(map[int]bool)
	for rows.Next() {
		var v int
		if err := rows.Scan(&v); err != nil {
			return nil, err
		}
		applied[v] = true
	}
	return applied, rows.Err()
}

func loadMigrations() ([]Migration, error) {
	entries, err := fs.ReadDir(migrationFS, "files")
	if err != nil {
		return nil, fmt.Errorf("reading migrations dir: %w", err)
	}

	upFiles := make(map[int]string)
	downFiles := make(map[int]string)
	names := make(map[int]string)

	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		var version int
		var migName, direction string

		if strings.HasSuffix(name, ".up.sql") {
			parts := strings.SplitN(strings.TrimSuffix(name, ".up.sql"), "_", 2)
			if len(parts) != 2 {
				continue
			}
			fmt.Sscanf(parts[0], "%d", &version)
			migName = parts[1]
			direction = "up"
		} else if strings.HasSuffix(name, ".down.sql") {
			parts := strings.SplitN(strings.TrimSuffix(name, ".down.sql"), "_", 2)
			if len(parts) != 2 {
				continue
			}
			fmt.Sscanf(parts[0], "%d", &version)
			migName = parts[1]
			direction = "down"
		} else {
			continue
		}

		content, err := fs.ReadFile(migrationFS, "files/"+name)
		if err != nil {
			return nil, fmt.Errorf("reading %s: %w", name, err)
		}

		switch direction {
		case "up":
			upFiles[version] = string(content)
			names[version] = migName
		case "down":
			downFiles[version] = string(content)
			if names[version] == "" {
				names[version] = migName
			}
		}
	}

	var migrations []Migration
	for version, up := range upFiles {
		migrations = append(migrations, Migration{
			Version: version,
			Name:    names[version],
			Up:      up,
			Down:    downFiles[version],
		})
	}

	sort.Slice(migrations, func(i, j int) bool {
		return migrations[i].Version < migrations[j].Version
	})

	return migrations, nil
}

func applyMigration(db *sql.DB, m Migration) error {
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("beginning transaction: %w", err)
	}
	defer tx.Rollback()

	if _, err := tx.Exec(m.Up); err != nil {
		return fmt.Errorf("executing up: %w", err)
	}

	if _, err := tx.Exec(
		"INSERT INTO schema_migrations (version, name, applied_at) VALUES ($1, $2, $3)",
		m.Version, m.Name, time.Now().UTC(),
	); err != nil {
		return fmt.Errorf("recording migration: %w", err)
	}

	return tx.Commit()
}

func rollbackMigration(db *sql.DB, m Migration) error {
	if m.Down == "" {
		return fmt.Errorf("no down migration for version %d", m.Version)
	}

	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("beginning transaction: %w", err)
	}
	defer tx.Rollback()

	if _, err := tx.Exec(m.Down); err != nil {
		return fmt.Errorf("executing down: %w", err)
	}

	if _, err := tx.Exec("DELETE FROM schema_migrations WHERE version = $1", m.Version); err != nil {
		return fmt.Errorf("removing migration record: %w", err)
	}

	return tx.Commit()
}
