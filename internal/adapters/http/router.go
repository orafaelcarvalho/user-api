package http

import (
	"github.com/gorilla/mux"
	"github.com/user-api/internal/adapters/http/handlers"
)

// SetupRoutes configura todas as rotas da API
func SetupRoutes(userHandler *handlers.UserHandler) *mux.Router {
	router := mux.NewRouter()

	// Rotas de usuários
	api := router.PathPrefix("/api/v1").Subrouter()
	
	api.HandleFunc("/users", userHandler.CreateUser).Methods("POST")
	api.HandleFunc("/users", userHandler.GetAllUsers).Methods("GET")
	api.HandleFunc("/users/{id}", userHandler.GetUser).Methods("GET")
	api.HandleFunc("/users/{id}", userHandler.UpdateUser).Methods("PUT")
	api.HandleFunc("/users/{id}", userHandler.DeleteUser).Methods("DELETE")

	// Health check
	router.HandleFunc("/health", HealthCheck).Methods("GET")

	return router
}
