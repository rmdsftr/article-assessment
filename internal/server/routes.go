package server

import (
	"database/sql"
	"net/http"
)

func Routes(db *sql.DB) http.Handler {
	mux := http.NewServeMux()

	return mux
}