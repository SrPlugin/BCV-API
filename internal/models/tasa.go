package models

import "time"

// ExchangeRate represents an exchange rate from Banco Central de Venezuela
type ExchangeRate struct {
	Currency string    `json:"currency"`
	Rate     string    `json:"rate"`
	Date     time.Time `json:"date"`
}

// RatesResponse represents the response containing all exchange rates
type RatesResponse struct {
	Dollar ExchangeRate `json:"dollar"`
	Euro   ExchangeRate `json:"euro"`
}

// APIResponse represents the standard API response structure
type APIResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}
