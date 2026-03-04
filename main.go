package main

import (
	"fmt"
	"log"
	"net/http"
)

func RootHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Server Running")
	log.Printf("%s\t\t%s\t\t%d\n", r.Method, r.URL.Path, http.StatusOK)
}

func HealthHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Health OK")
	log.Printf("%s\t\t%s\t\t%d\n", r.Method, r.URL.Path, http.StatusOK)
}

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /", RootHandler)
	mux.HandleFunc("POST /health", HealthHandler)

	log.Println("Server running on localhost:8000")
	http.ListenAndServe(":8000", mux)
}
