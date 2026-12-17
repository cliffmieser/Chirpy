package main

import (
	"fmt"
	"log"
	"net/http"
	"sync/atomic"
)

// apiConfig holdsl stateful, in-memory data to keep track of
// processed requests
// Does not count requests between server restarts
type apiConfig struct {
	// type which allows safe increments and readable int values
	// acress multiple goroutines (HTTP requests)
	fileserverHits atomic.Int32
}

// middle method that returns a handler
func (cfg *apiConfig) middlewareMetricsInt(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cfg.fileserverHits.Add(1)
		next.ServeHTTP(w, r)
	})
}

// Handler which checks file server requests count/hits
func (cfg *apiConfig) handleRequestCount(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(fmt.Sprintf("Hits: %d", cfg.fileserverHits.Load())))
}

// Handler which resets fileserverHits count to 0
func (cfg *apiConfig) reset(w http.ResponseWriter, r *http.Request) {
	cfg.fileserverHits.Store(0)
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("200 OK"))

}

func main() {
	apiCfg := &apiConfig{}

	handler := http.StripPrefix("/app", http.FileServer(http.Dir(".")))

	// creating new mux to route requests
	mux := http.NewServeMux()
	mux.Handle("/app/", apiCfg.middlewareMetricsInt(handler))
	mux.HandleFunc("/metrics", apiCfg.handleRequestCount)
	mux.HandleFunc("/reset", apiCfg.reset)
	mux.HandleFunc("/healthz", ReadinessChecker)

	// creating a client to make requests and reveive responses
	server := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	// start server
	log.Fatal(server.ListenAndServe())

}

// custom handler to check if server is ready for requests
func ReadinessChecker(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))

}
