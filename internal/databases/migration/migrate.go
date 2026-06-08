package db

import (
	"database/sql"
	"log"
)

func AutoMigrate(conn *sql.DB) {
	query := `
	CREATE TABLE IF NOT EXISTS schema_switch (
		id BIGINT AUTO_INCREMENT PRIMARY KEY,
		method VARCHAR(10),
		endpoint TEXT,
		request_body TEXT,
		response_body TEXT,
		status_code INT,
		latency_ms BIGINT,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);`

	_, err := conn.Exec(query)
	if err != nil {
		log.Fatal("Migration failed:", err)
	}

	log.Println("Migration completed")
}
