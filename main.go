package main

import (
	"log"
	"net/http"
)

func main() {

	handler := http.FileServer(http.Dir("."))

	// creating new mux to route requests
	mux := http.NewServeMux()
	mux.Handle("/", handler)

	// creating a client to make requests and reveive responses
	server := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	// start server
	log.Fatal(server.ListenAndServe())

}
