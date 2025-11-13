package database

import (
	"database/sql"
	"os"

	_ "github.com/tursodatabase/turso-go"
)

func InitTursoDB() (*sql.DB, error) {
	db, err := sql.Open("turso", os.Getenv(":memory:"))
	if err != nil {
		return nil, err
	}
	return db, nil
}
