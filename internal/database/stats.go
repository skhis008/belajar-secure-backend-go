package database

import (
	"database/sql"
	"log"
)

func LogDatabaseStats(db *sql.DB) {
	stats := db.Stats()

	log.Printf(
		"DB Open=%d InUse=%d Idle=%d WaitCount=%d", stats.OpenConnections, stats.InUse, stats.Idle, stats.WaitCount,
	)
}
