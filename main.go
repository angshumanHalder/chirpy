package main

import (
	"database/sql"
	"net/http"
	"os"
	"sync/atomic"

	"github.com/angshumanHalder/chirpy/internal/database"
	"github.com/joho/godotenv"
)
import _ "github.com/lib/pq"

type apiConfig struct {
	fileServerHits atomic.Int32
	queries        *database.Queries
	platform       string
	jwtSecret      string
	polkaKey       string
}

func (a *apiConfig) middlewareMetricsInc(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		a.fileServerHits.Add(1)
		next.ServeHTTP(w, r)
	})
}

var cfg apiConfig

func main() {
	godotenv.Load(".env")
	dbURL := os.Getenv("DB_URL")
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		panic(err)
	}

	defer db.Close()

	cfg.queries = database.New(db)
	cfg.platform = os.Getenv("PLATFORM")
	cfg.jwtSecret = os.Getenv("JWT_SECRET")
	cfg.polkaKey = os.Getenv("POLKA_KEY")

	mux := http.NewServeMux()
	server := &http.Server{}
	server.Handler = mux
	server.Addr = ":8080"

	mux.Handle("/app/", http.StripPrefix("/app/", cfg.middlewareMetricsInc(http.FileServer(http.Dir(".")))))
	mux.Handle("/assets/", http.StripPrefix("/assets/", http.FileServer(http.Dir("./assets/logo.png"))))

	mux.HandleFunc("POST /api/users", createUser)
	mux.HandleFunc("PUT /api/users", updateUser)

	mux.HandleFunc("POST /api/chirps", createChirp)
	mux.HandleFunc("DELETE /api/chirps/{chirpID}", deleteChirpById)
	mux.HandleFunc("GET /api/chirps/{chirpID}", getChirpById)
	mux.HandleFunc("GET /api/chirps", getAllChirps)

	mux.HandleFunc("POST /api/login", login)
	mux.HandleFunc("POST /api/refresh", getNewToken)
	mux.HandleFunc("POST /api/revoke", revokeRefreshToken)

	mux.HandleFunc("GET /admin/metrics", handleMetrics)
	mux.HandleFunc("POST /admin/reset", handleReset)
	mux.HandleFunc("GET /api/healthz", handleHealth)

	mux.HandleFunc("POST /api/polka/webhooks", handleUserUpgrade)

	if err := server.ListenAndServe(); err != nil {
		panic(err)
	}
}
