package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/sanjudhritlahre/students-api/internal/config"
	"github.com/sanjudhritlahre/students-api/internal/http/handlers/student"
	"github.com/sanjudhritlahre/students-api/internal/storage/sqlite"
)

func main() {

	// Loading all Configuration Files
	cfg := config.MustLoad()

	// Database Setup
	storage, err := sqlite.New(cfg)

	if err != nil {
		log.Fatal(err)
	}

	slog.Info("Storage Initialized!", slog.String("env", cfg.Env), slog.String("version", "1.0.0"))

	// Setting Up Routers
	router := http.NewServeMux()

	router.HandleFunc("POST /api/students", student.New(storage))
	router.HandleFunc("GET /api/students/{id}", student.GetById(storage))
	router.HandleFunc("GET /api/students", student.GetList(storage))

	// Let's Setup our Server & then Run it.
	server := http.Server{
		Addr:    cfg.Addr,
		Handler: router,
	}

	slog.Info(
		"Server running at port",
		slog.String("url", fmt.Sprintf("http://%s", cfg.Addr)),
	)

	done := make(chan os.Signal, 1)
	signal.Notify(done, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		err := server.ListenAndServe()

		if err != nil {
			log.Fatal("Failed to Start Server!")
		}
	}()

	<-done

	// Gracefully Shutdown the Server
	slog.Info("Shutting down the server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		slog.Error("Failed to Shutdown Server!", slog.String("Error: ", err.Error()))
	}

	slog.Info("Server Shutdown Successfully.")
}
