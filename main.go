package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"

	"git.4sh.io/ash/deployment-demo/internal/version"
)

//go:embed templates/*
var templateFS embed.FS

func main() {
	version.Print()

	
	// Create HTTP handlers
	http.HandleFunc("/healthz", healthHandler)
	http.HandleFunc("/version", versionJSONHandler)
	http.HandleFunc("/", versionHandler)

	// Start the server
	port := ":8080"
	fmt.Printf("Starting server on port %s\n", port)
	log.Fatal(http.ListenAndServe(port, nil))
}

// healthHandler returns a simple health check response
func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ok"))
}

// versionJSONHandler returns the version information as JSON
func versionJSONHandler(w http.ResponseWriter, r *http.Request) {
	// Get version information
	versionInfo := version.GetInfo()

	// Set content type to JSON
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	// Encode and send JSON response
	if err := json.NewEncoder(w).Encode(versionInfo); err != nil {
		http.Error(w, "JSON encoding error: "+err.Error(), http.StatusInternalServerError)
		return
	}
}

// versionHandler returns the version information using embedded HTML template
func versionHandler(w http.ResponseWriter, r *http.Request) {
	// Parse the embedded HTML template
	tmpl, err := template.ParseFS(templateFS, "templates/index.html")
	if err != nil {
		http.Error(w, "Template parsing error: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Get version information
	versionInfo := version.GetInfo()

	// Set content type and execute template
	w.Header().Set("Content-Type", "text/html")
	w.WriteHeader(http.StatusOK)
	
	if err := tmpl.Execute(w, versionInfo); err != nil {
		http.Error(w, "Template execution error: "+err.Error(), http.StatusInternalServerError)
		return
	}
}
