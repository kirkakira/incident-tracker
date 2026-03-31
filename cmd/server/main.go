package main

import (
	"log"
	"net/http"
	"os"

	"github.com/gorilla/mux"
	"incident-tracker/internal/db"
	"incident-tracker/internal/handlers"
)

func main() {
	if err := db.InitDB(); err != nil {
		log.Fatal("DB init failed:", err)
	}
	defer db.DB.Close()

	r := mux.NewRouter()

	r.PathPrefix("/static/").Handler(http.StripPrefix("/static/", http.FileServer(http.Dir("./static"))))

	api := r.PathPrefix("/api").Subrouter()
	api.HandleFunc("/users", handlers.GetUsers).Methods("GET")
	api.HandleFunc("/incidents", handlers.GetIncidents).Methods("GET")
	api.HandleFunc("/incidents", handlers.CreateIncident).Methods("POST")
	api.HandleFunc("/incidents/{id}", handlers.GetIncident).Methods("GET")
	api.HandleFunc("/incidents/{id}", handlers.UpdateIncident).Methods("PUT")
	api.HandleFunc("/incidents/{id}", handlers.DeleteIncident).Methods("DELETE")
	api.HandleFunc("/incidents/{id}/assign", handlers.AssignIncident).Methods("POST")
	api.HandleFunc("/incidents/{id}/comments", handlers.AddComment).Methods("POST")
	api.HandleFunc("/incidents/{id}/comments", handlers.GetComments).Methods("GET")
	api.HandleFunc("/incident-comments/{id}", handlers.DeleteComment).Methods("DELETE")

	r.PathPrefix("/").Handler(http.FileServer(http.Dir("./static")))

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on :%s", port)
	if err := http.ListenAndServe(":"+port, r); err != nil {
		log.Fatal(err)
	}
}