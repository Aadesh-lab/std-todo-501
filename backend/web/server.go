package web

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"project/config"
	"project/db"
	"project/handlers"
	"project/middleware"
)

func StartServer() {
	config.Load()
	db.InitDB()
	defer db.CloseDB()

	server := createServer()
	runServer(server)
}

func createServer() *http.Server {
	mux := http.NewServeMux()

	// API routes
	mux.HandleFunc("/api/health", handlers.HealthCheck)

	// SSR handler
	mux.HandleFunc("/", spaHandler)

	return &http.Server{
		Addr:         ":" + config.Cfg.Port,
		Handler:      middleware.Chain(mux),
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}
}

func spaHandler(w http.ResponseWriter, r *http.Request) {
	if strings.HasPrefix(r.URL.Path, "/api/") {
		http.NotFound(w, r)
		return
	}

	path := strings.TrimPrefix(r.URL.Path, "/")
	if path == "" {
		path = "index.html"
	}

	// Try to serve static file from dist directory
	fullPath := "./dist/" + path
	if _, err := os.Stat(fullPath); os.IsNotExist(err) {
		// Fallback to index.html for SPA routing
		fullPath = "./dist/index.html"
	}

	http.ServeFile(w, r, fullPath)
}

func runServer(server *http.Server) {
	go func() {
		log.Printf("Server starting on port %s", config.Cfg.Port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("Server failed to start:", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}

	log.Println("Server exited")
}
