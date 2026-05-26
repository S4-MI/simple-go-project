package store

import (
	"database/sql"

	_ "modernc.org/sqlite"
)

func InitDb(path string) (*sql.DB, error) {
	return sql.Open("sqlite", path)
}
