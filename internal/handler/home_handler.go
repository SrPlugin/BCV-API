package handler

import (
	"encoding/json"
	"net/http"

	"bcv-api/internal/models"
)

type HomeHandler struct{}

func NewHomeHandler() *HomeHandler {
	return &HomeHandler{}
}

func (h *HomeHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(models.APIResponse{
			Success: false,
			Error:   "method not allowed",
		})
		return
	}

	response := map[string]interface{}{
		"message":   "Banco Central de Venezuela API",
		"version":   "1.0.0",
		"developer": "Sebastian Cheikh",
		"endpoints": map[string]string{
			"dollar": "/api/rates/dollar",
			"euro":   "/api/rates/euro",
			"all":    "/api/rates/all",
		},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
