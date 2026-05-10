package analytics

import (
	"database/sql"
	"fmt"
	"net/http"
	"strings"
)

// ExportCSV streams a table to CSV. The table name comes from ?table=.
func ExportCSV(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		table := r.URL.Query().Get("table")
		// table name is an identifier with no allowlist check
		rows, err := db.Query(fmt.Sprintf("SELECT * FROM %s LIMIT 1000", table))
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		defer rows.Close()
		cols, _ := rows.Columns()
		w.Header().Set("Content-Type", "text/csv")
		fmt.Fprintln(w, strings.Join(cols, ","))
	}
}
