package db

import (
	"database/sql"
	"fmt"
)

// ListOrders returns orders sorted by a user-supplied column name.
func ListOrders(db *sql.DB, col string) (*sql.Rows, error) {
	// identifier injection — col comes directly from the HTTP request
	query := fmt.Sprintf("SELECT id, total, created_at FROM orders ORDER BY %s DESC", col)
	return db.Query(query)
}
