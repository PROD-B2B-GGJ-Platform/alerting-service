package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/PROD-B2B-GGJ-Platform/alerting-service/internal/config"
	"github.com/PROD-B2B-GGJ-Platform/alerting-service/internal/handler"
	"github.com/PROD-B2B-GGJ-Platform/alerting-service/internal/service"
	"github.com/gorilla/mux"
	"github.com/rs/cors"
)

func main() {
	cfg := config.Load()
	alertService := service.NewAlertService(cfg)
	alertHandler := handler.NewAlertHandler(alertService)

	router := mux.NewRouter()

	router.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"healthy"}`))
	}).Methods("GET")

	api := router.PathPrefix("/api/v1").Subrouter()
	api.HandleFunc("/alerts", alertHandler.GetAlerts).Methods("GET")
	api.HandleFunc("/alerts", alertHandler.CreateAlert).Methods("POST")
	api.HandleFunc("/alerts/{id}/silence", alertHandler.SilenceAlert).Methods("POST")
	api.HandleFunc("/rules", alertHandler.GetRules).Methods("GET")
	api.HandleFunc("/rules", alertHandler.CreateRule).Methods("POST")

	c := cors.New(cors.Options{
		AllowedOrigins: []string{"*"},
		AllowedMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders: []string{"*"},
	})

	srv := &http.Server{
		Addr:         cfg.ServerAddress,
		Handler:      c.Handler(router),
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
	}

	go func() {
		log.Printf("Starting alerting service on %s", cfg.ServerAddress)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	srv.Shutdown(ctx)
}

