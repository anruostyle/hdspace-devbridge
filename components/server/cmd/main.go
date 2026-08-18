// Package main is the entry point for the devbridged tunnel relay server.
//
// devbridged accepts WebSocket connections from the CLI client and relays
// traffic between local development services and remote devices.
package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	port := flag.Int("port", 13000, "port to listen on")
	flag.Parse()

	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", healthHandler)
	mux.HandleFunc("/tunnel", tunnelHandler)

	srv := &http.Server{
		Addr:    fmt.Sprintf(":%d", *port),
		Handler: mux,
	}

	// Graceful shutdown
	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		<-sigCh
		log.Println("shutting down...")
		if err := srv.Close(); err != nil {
			log.Printf("error closing server: %v", err)
		}
	}()

	log.Printf("devbridged listening on :%d", *port)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server error: %v", err)
	}
}

// healthHandler responds to health check requests.
func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write([]byte(`{"status":"ok"}`)); err != nil {
		log.Printf("error writing health response: %v", err)
	}
}

// tunnelHandler handles WebSocket upgrade requests for tunnel connections.
func tunnelHandler(w http.ResponseWriter, r *http.Request) {
	// TODO(#1): implement WebSocket upgrade and tunnel relay logic
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNotImplemented)
	if _, err := w.Write([]byte(`{"message":"tunnel not yet implemented"}`)); err != nil {
		log.Printf("error writing tunnel response: %v", err)
	}
}
