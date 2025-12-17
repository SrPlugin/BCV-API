package main

import (
	"log"
	"net/http"

	"bcv-api/internal/config"
	"bcv-api/internal/handler"
	"bcv-api/internal/middleware"
	"bcv-api/internal/service"

	"github.com/gorilla/mux"
)

func main() {
	cfg := config.Load()

	bcvService := service.NewBCVService(cfg)
	rateHandler := handler.NewRateHandler(bcvService)
	homeHandler := handler.NewHomeHandler()

	middleware.InitRateLimiter(cfg)
	router := setupRoutes(rateHandler, homeHandler, cfg)

	addr := ":" + cfg.Port
	log.Printf("Server started on http://localhost%s", addr)
	log.Printf("Configuration:")
	log.Printf("  Cache TTL: %v", cfg.CacheTTL)
	log.Printf("  HTTP Timeout: %v", cfg.HTTPTimeout)
	log.Printf("  Rate Limit: %d requests/minute", cfg.RateLimitPerMin)
	log.Printf("Available endpoints:")
	log.Printf("  GET http://localhost%s/api/rates/dollar", addr)
	log.Printf("  GET http://localhost%s/api/rates/euro", addr)
	log.Printf("  GET http://localhost%s/api/rates/all", addr)
	log.Printf("BCV API developed by Sebastian Cheikh")
	log.Printf("Thanks for using my API :)")

	if err := http.ListenAndServe(addr, router); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func setupRoutes(rateHandler *handler.RateHandler, homeHandler *handler.HomeHandler, cfg *config.Config) *mux.Router {
	router := mux.NewRouter()

	router.Handle("/", homeHandler).Methods(http.MethodGet)

	apiRouter := router.PathPrefix("/api/rates").Subrouter()
	apiRouter.Use(middleware.RateLimitMiddleware)
	apiRouter.HandleFunc("/dollar", rateHandler.GetDollarRate).Methods(http.MethodGet)
	apiRouter.HandleFunc("/euro", rateHandler.GetEuroRate).Methods(http.MethodGet)
	apiRouter.HandleFunc("/all", rateHandler.GetAllRates).Methods(http.MethodGet)

	return router
}
