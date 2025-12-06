package main

import (
	"net/http"

	"github.com/gorilla/mux"
)

func main() {
	r := mux.NewRouter()

	api := r.PathPrefix("/api/users").Subrouter()
	api.HandleFunc("", GetAllUsersHandler).Methods("GET")
	api.HandleFunc("/{id:[0-9]+}", GetUserByIDHandler).Methods("GET")
	api.HandleFunc("", CreateUserHandler).Methods("POST")
	api.HandleFunc("/{id:[0-9]+}", UpdateUserHandler).Methods("PUT")
	api.HandleFunc("/{id:[0-9]+}", DeleteUserHandler).Methods("DELETE")

	// Метрики Prometheus
	r.Handle("/metrics", MetricsHandler())

	// Middleware
	r.Use(RateLimitMiddleware)
	r.Use(MetricsMiddleware)

	http.ListenAndServe(":8080", r)

}
