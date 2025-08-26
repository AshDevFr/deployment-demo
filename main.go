package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"

	"git.4sh.io/ash/deployment-demo/internal/database"
	"git.4sh.io/ash/deployment-demo/internal/version"
)

//go:embed templates/*
var templateFS embed.FS

// Global database connection
var db *database.DB

func main() {
	version.Print()

	// Initialize database connection
	var err error
	db, err = database.NewFromEnv()
	if err != nil {
		log.Printf("Warning: Failed to connect to database: %v", err)
		log.Println("Health checks will indicate database unavailability")
	} else {
		log.Println("Successfully connected to database")
	}

	// Ensure database connection is closed on program exit
	if db != nil {
		defer db.Close()
	}

	// Create HTTP handlers
	http.HandleFunc("/healthz", healthHandler)
	http.HandleFunc("/version", versionJSONHandler)
	http.HandleFunc("/", versionHandler)

	// Start the server
	port := ":8080"
	fmt.Printf("Starting server on port %s\n", port)
	log.Fatal(http.ListenAndServe(port, nil))
}

// healthHandler returns a health check response including database connectivity
func healthHandler(w http.ResponseWriter, r *http.Request) {
	// Check if database connection exists
	if db == nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		w.Write([]byte("database connection not available"))
		return
	}

	// Perform database health check
	if err := db.HealthCheck(); err != nil {
		log.Printf("Database health check failed: %v", err)
		w.WriteHeader(http.StatusServiceUnavailable)
		w.Write([]byte("database health check failed"))
		return
	}

	// All checks passed
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ok"))
}

// versionJSONHandler returns the version information as JSON
func versionJSONHandler(w http.ResponseWriter, r *http.Request) {
	// Get version information
	versionInfo := version.GetInfo()

	// Add database information if available
	if db != nil {
		dbInfo, err := db.GetInfo()
		if err != nil {
			log.Printf("Failed to get database info for version endpoint: %v", err)
			// Don't fail the request, just omit database info
		} else {
			versionInfo.Database = dbInfo
		}
	}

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

	// Add database information if available
	if db != nil {
		dbInfo, err := db.GetInfo()
		if err != nil {
			log.Printf("Failed to get database info for version endpoint: %v", err)
			// Don't fail the request, just omit database info
		} else {
			versionInfo.Database = dbInfo
		}
	}

	// Set content type and execute template
	w.Header().Set("Content-Type", "text/html")
	w.WriteHeader(http.StatusOK)

	if err := tmpl.Execute(w, versionInfo); err != nil {
		http.Error(w, "Template execution error: "+err.Error(), http.StatusInternalServerError)
		return
	}
}
