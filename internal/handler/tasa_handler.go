package handler

import (
	"encoding/json"
	"net/http"

	"bcv-api/internal/models"
	"bcv-api/internal/service"
)

type RateHandler struct {
	bcvService *service.BCVService
}

func NewRateHandler(bcvService *service.BCVService) *RateHandler {
	return &RateHandler{
		bcvService: bcvService,
	}
}

func (h *RateHandler) writeJSON(w http.ResponseWriter, statusCode int, response models.APIResponse) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(response)
}

func (h *RateHandler) writeError(w http.ResponseWriter, statusCode int, message string) {
	h.writeJSON(w, statusCode, models.APIResponse{
		Success: false,
		Error:   message,
	})
}

func (h *RateHandler) GetDollarRate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		h.writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	rate, err := h.bcvService.GetDollarRate()
	if err != nil {
		h.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.writeJSON(w, http.StatusOK, models.APIResponse{
		Success: true,
		Data:    rate,
	})
}

func (h *RateHandler) GetEuroRate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		h.writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	rate, err := h.bcvService.GetEuroRate()
	if err != nil {
		h.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.writeJSON(w, http.StatusOK, models.APIResponse{
		Success: true,
		Data:    rate,
	})
}

func (h *RateHandler) GetAllRates(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		h.writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	rates, err := h.bcvService.GetAllRates()
	if err != nil {
		h.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.writeJSON(w, http.StatusOK, models.APIResponse{
		Success: true,
		Data:    rates,
	})
}
