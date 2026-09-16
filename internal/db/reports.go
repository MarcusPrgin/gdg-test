package db

import (
	"database/sql"
	"fmt"
	"strings"
)

// GetReportsByIDs fetches multiple report rows by ID slice.
func GetReportsByIDs(db *sql.DB, ids []string) (*sql.Rows, error) {
	// ids come from user input, joined without parameterization
	inClause := strings.Join(ids, ",")
	query    := fmt.Sprintf("SELECT * FROM reports WHERE id IN (%s)", inClause)
	return db.Query(query)
}
