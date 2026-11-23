package main

import (
	"log"
	"net"
	"net/http"
	"os"
	"time"

	"github.com/KaysenLai/deploy-demo/examples/go-framework/internal/shared"
)

var instanceID = shared.NewInstanceID()

func serveHTTP(w http.ResponseWriter, r *http.Request) {
	response := shared.NewResponse(r, "framework", instanceID)
	var method string
	switch r.URL.Path {
	case "/healthz", "/hello", "/stream":
		method = http.MethodGet
	case "/echo":
		method = http.MethodPost
	default:
		response.Error = "not found"
		shared.WriteJSON(w, r, http.StatusNotFound, response)
		return
	}
	if r.Method != method {
		w.Header().Set("Allow", method)
		response.Error = "method not allowed"
		shared.WriteJSON(w, r, http.StatusMethodNotAllowed, response)
		return
	}
	switch r.URL.Path {
	case "/healthz":
		response.Status = "ok"
	case "/echo":
		received, status, message := shared.ReadJSON(w, r)
		response.Received, response.Error = received, message
		shared.WriteJSON(w, r, status, response)
		return
	case "/stream":
		shared.Stream(w, r, response)
		return
	}
	shared.WriteJSON(w, r, http.StatusOK, response)
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}
	server := &http.Server{
		Addr: net.JoinHostPort("0.0.0.0", port), Handler: http.HandlerFunc(serveHTTP),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("starting %s listening on %s instance_id=%s", shared.Demo, server.Addr, instanceID)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server exited: %v", err)
	}
}
