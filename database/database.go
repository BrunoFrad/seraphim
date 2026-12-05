// Package database provides database utils for seraphim
// specifically handling sqlite3 operations on seraphim.db file
package database

import (
	"database/sql"

	_ "modernc.org/sqlite"
)

func Open(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, err
	}

	return db, nil
}

func CreateTable(db *sql.DB) error {
	query := `
        CREATE TABLE IF NOT EXISTS logs (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            ip TEXT NOT NULL,
            app TEXT NOT NULL,
            content TEXT NOT NULL,
            created_at DATETIME DEFAULT CURRENT_TIMESTAMP
        );
    `

	_, err := db.Exec(query)
	return err
}

func InsertLog(db *sql.DB, log Log) error {
	query := `
        INSERT INTO logs (ip, app, content)
        VALUES (?, ?, ?);
    `

	_, err := db.Exec(query, log.IP, log.App, log.Content)
	return err
}

type Log struct {
	ID        int
	IP        string
	App       string
	Content   string
	CreatedAt string
}
