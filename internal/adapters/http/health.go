package http

import (
	"encoding/json"
	"net/http"
)

// HealthResponse representa a resposta do health check
type HealthResponse struct {
	Status string `json:"status"`
}

// HealthCheck verifica se a API está funcionando
func HealthCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(HealthResponse{Status: "ok"})
}
