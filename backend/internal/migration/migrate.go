package migration

import (
	"database/sql"
	"embed"
	"fmt"
	"io/fs"
	"strings"
)

//go:embed *.sql
var migrationFiles embed.FS

// Apply menjalankan migration SQL yang belum tercatat di database.
func Apply(db *sql.DB) error {
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version VARCHAR(255) NOT NULL PRIMARY KEY,
			applied_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		return fmt.Errorf("buat tabel pencatat migration: %w", err)
	}

	files, err := fs.ReadDir(migrationFiles, ".")
	if err != nil {
		return fmt.Errorf("baca daftar migration: %w", err)
	}

	for _, file := range files {
		if file.IsDir() || !strings.HasSuffix(file.Name(), ".sql") {
			continue
		}

		var applied bool
		err := db.QueryRow(
			"SELECT EXISTS (SELECT 1 FROM schema_migrations WHERE version = ?)",
			file.Name(),
		).Scan(&applied)
		if err != nil {
			return fmt.Errorf("cek migration %q: %w", file.Name(), err)
		}
		if applied {
			continue
		}

		contents, err := migrationFiles.ReadFile(file.Name())
		if err != nil {
			return fmt.Errorf("baca migration %q: %w", file.Name(), err)
		}

		if _, err := db.Exec(string(contents)); err != nil {
			return fmt.Errorf("jalankan migration %q: %w", file.Name(), err)
		}
		if _, err := db.Exec(
			"INSERT INTO schema_migrations (version) VALUES (?)",
			file.Name(),
		); err != nil {
			return fmt.Errorf("catat migration %q: %w", file.Name(), err)
		}
	}

	return nil
}
