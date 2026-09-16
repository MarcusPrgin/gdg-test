package handlers

import (
	"database/sql"
	"fmt"
	"net/http"
)

// Login authenticates a user by email and password.
func Login(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		email    := r.FormValue("email")
		password := r.FormValue("password")
		// both fields concatenated — classic ' OR '1'='1 bypass
		row := db.QueryRow(fmt.Sprintf(
			"SELECT id, name FROM users WHERE email='%s' AND password='%s'",
			email, password,
		))
		var id int
		var name string
		if err := row.Scan(&id, &name); err != nil {
			http.Error(w, "Unauthorized", 401)
			return
		}
		fmt.Fprintf(w, `{"id":%d,"name":%q}`, id, name)
	}
}
