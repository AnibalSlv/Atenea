package database

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

func NewSqliteDB() (*sql.DB, error) {
	db, err := sql.Open("sqlite", "atenea_db.db")
	if err != nil {
		return nil, fmt.Errorf("[Err_Open_Db]: %w", err)
	}

	// Verifica si se puede acceder a la DB
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("[Error_Acces_Db ]: %w", err)
	}

	pragmas := []string{
		"PRAGMA foreign_keys = ON;",
		"PRAGMA journal_mode = WAL;",
		"PRAGMA busy_timeout = 5000;",
	}

	for _, p := range pragmas {
		if _, err := db.Exec(p); err != nil {
			return nil, fmt.Errorf("[Error_Pargmas]: %w", err)
		}
	}

	fmt.Print("[DEBUG db.go]: Conexion exitosa ")
	return db, nil
}
