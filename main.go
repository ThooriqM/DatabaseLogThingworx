package main

import (
	logs "dblogapi/getLogs"
	"log"
	"net/http"
)

func health(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

func main() {
	port := ":5555"

	http.HandleFunc("GET /logs/", logs.GetDBLogs)
	http.HandleFunc("GET /health", health)

	log.Printf("Starting server on port %s", port)
	log.Fatal(http.ListenAndServe(port, nil))
}
