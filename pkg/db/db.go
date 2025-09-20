package db

import (
	"Final/env"
	"database/sql"
	"fmt"
	"os"

	_ "modernc.org/sqlite"
)

const envDbFile = "TODO_DBFILE"
const schema = `
    CREATE TABLE scheduler (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    date CHAR(8) NOT NULL DEFAULT "",
    title VARCHAR(256) NOT NULL DEFAULT "",
    comment TEXT NOT NULL DEFAULT "",
    repeat VARCHAR(128) NULL DEFAULT ""
)`
const createIndex = `
CREATE INDEX idx_scheduler_date ON scheduler (date)`

var db *sql.DB

func Init(dbFile string) error {
	actualDbFile := env.CheckEnv(envDbFile, dbFile)
	_, err := os.Stat(actualDbFile)

	var install bool
	if os.IsNotExist(err) {
		install = true
	} else if err != nil {
		return fmt.Errorf("failed to check database file: %v", err)
	}

	database, err := sql.Open("sqlite", actualDbFile)
	if err != nil {
		return fmt.Errorf("failed to open database: %v", err)
	}
	if install {
		if _, err := database.Exec(schema); err != nil {
			database.Close()
			return fmt.Errorf("failed to create table: %v", err)
		}

		if _, err := database.Exec(createIndex); err != nil {
			database.Close()
			return fmt.Errorf("failed to create index: %v", err)
		}
	}
	db = database
	return nil
}
func Close() error {
	return db.Close()
}
