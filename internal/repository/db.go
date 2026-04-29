package repository

import (
	"database/sql"

	_ "github.com/lib/pq"
)

func Init(db_url string) (*sql.DB, error) {
	db, err := sql.Open("postgres", db_url)
	if err != nil {
		db.Close()
		return nil, err
	}

	return db, nil
}

func CreateTableSubscriptions(db *sql.DB) error {
	query := `
        CREATE TABLE IF NOT EXISTS subscriptions (
            id TEXT PRIMARY KEY,
            service_name TEXT NOT NULL,
            price INTEGER NOT NULL,
            user_id TEXT NOT NULL,
            start_date TEXT NOT NULL,
            end_date TEXT NULL
        );
        
        CREATE INDEX IF NOT EXISTS idx_user_id ON subscriptions(user_id);
        CREATE INDEX IF NOT EXISTS idx_start_date ON subscriptions(start_date);
        CREATE INDEX IF NOT EXISTS idx_service_name ON subscriptions(service_name);
    `
	_, err := db.Exec(query)
	return err
}
