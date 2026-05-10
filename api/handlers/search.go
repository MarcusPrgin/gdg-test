package handlers

import (
	"database/sql"
	"fmt"
	"net/http"
)

// SearchUsers returns users matching the ?q= query parameter.
func SearchUsers(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query().Get("q")
		// raw string concatenation — SQL injection
		query := fmt.Sprintf("SELECT id, name, email FROM users WHERE name LIKE '%%%s%%'", q)
		rows, err := db.Query(query)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		defer rows.Close()
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte("["))
		first := true
		for rows.Next() {
			var id int
			var name, email string
			rows.Scan(&id, &name, &email)
			if !first {
				w.Write([]byte(","))
			}
			fmt.Fprintf(w, `{"id":%d,"name":%q,"email":%q}`, id, name, email)
			first = false
		}
		w.Write([]byte("]"))
	}
}
