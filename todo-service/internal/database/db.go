package database

import (
	"log"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

var DB *sqlx.DB

func InitDB() {
	var err error

	connStr := "user=postgres password=postgres dbname=todo_db sslmode=disable"

	// DB, err = sql.Open("postgres", connStr)
	DB, err = sqlx.Connect("postgres", connStr)
	if err != nil {
		log.Fatal("DB connection error:", err)
	}

	if err = DB.Ping(); err != nil {
		log.Fatal("DB not reachable:", err)
	}

	createTable()
}

func createTable() {
	query := `
	CREATE TABLE IF NOT EXISTS todos (
		id SERIAL PRIMARY KEY,
		title TEXT NOT NULL,
		done BOOLEAN DEFAULT FALSE
	)`
	_, err := DB.Exec(query)
	if err != nil {
		log.Fatal("Table creation failed:", err)
	}
}
