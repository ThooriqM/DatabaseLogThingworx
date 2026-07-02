package main

// import (
// 	"context"
// 	// "database/sql"
// 	"dblogapi/db"
// 	logs "dblogapi/getLogs"
// 	handlers "dblogapi/goqueries"
// 	"log"
// 	"net/http"

// 	"github.com/jackc/pgx/v5/pgxpool"
// )

// func health(w http.ResponseWriter, r *http.Request) {
// 	w.WriteHeader(http.StatusOK)
// 	w.Write([]byte("OK"))
// }

// func main() {
// 	port := ":5555"

// 	// Initialize database connection
// 	// dbPool, err := sql.Open("postgres", "postgresql://user_bdb:9zpiL7lgvN@192.168.14.59:6444/business_db?sslmode=disable") // Change in here: your connection string
// 	// dbPool, err := sql.Open("pgx", "postgresql://user_bdb:9zpiL7lgvN@192.168.14.59:6432/business_db?sslmode=disable")
// 	dbPool, err := pgxpool.New(context.Background(), "postgresql://user_bdb:9zpiL7lgvN@192.168.14.59:6432/business_db?sslmode=disable")

// 	if err != nil {
// 		log.Fatal("Failed to connect to database: ", err)
// 	}
// 	defer dbPool.Close()

// 	// Create sqlc queries instance
// 	queries := db.New(dbPool)

// 	// Change in here: Updated to "/logs/" to capture path parameters like /logs/username
// 	http.HandleFunc("GET /logs/", logs.GetDBLogs)
// 	http.HandleFunc("GET /health", health)
// 	http.HandleFunc("/api/percent-ssn-v2-verbose", handlers.GetPercentSSNV2Verbose(queries))

// 	log.Printf("Starting server on port %s", port)
// 	log.Fatal(http.ListenAndServe(port, nil))
// }
