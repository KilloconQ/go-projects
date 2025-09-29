// Package router defines the HTTP routes for the application.
package router

import (
	"http/handlers"
	"http/middleware"
	"net/http"

	"github.com/gorilla/mux"
)

func SetupRouter() http.Handler {
	r := mux.NewRouter()

	// Público
	r.HandleFunc("/login", handlers.LoginHandler).Methods("POST")

	// Protegido
	s := r.PathPrefix("/users").Subrouter()
	s.Use(middleware.Auth)

	s.HandleFunc("", handlers.CreateUserHandler).Methods("POST")
	s.HandleFunc("", handlers.UsersHandler).Methods("GET")
	s.HandleFunc("/{id:[0-9]+}", handlers.GetUserHandler).Methods("GET")
	s.HandleFunc("/{id:[0-9]+}", handlers.UpdateUserHandler).Methods("PUT")
	s.HandleFunc("/{id:[0-9]+}", handlers.DeleteUserHandler).Methods("DELETE")

	// Archivos estáticos
	r.PathPrefix("/").Handler(http.FileServer(http.Dir("./static/")))

	return middleware.Logger(r)
}
