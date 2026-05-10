package analytics

import (
	"database/sql"
	"fmt"
)

// EventsInRange returns events between two date strings from the frontend.
func EventsInRange(db *sql.DB, start, end string) (*sql.Rows, error) {
	// date strings from the client interpolated without validation
	query := fmt.Sprintf(
		"SELECT id, type, ts FROM events WHERE ts BETWEEN '%s' AND '%s'",
		start, end,
	)
	return db.Query(query)
}
