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
)

func main() {

	// Loading all Configuration Files
	cfg := config.MustLoad()

	// Setting Up Routers
	router := http.NewServeMux()

	router.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Welcome to Students Api!"))
	})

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

	slog.Info("Shutting down the server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		slog.Error("Failed to Shutdown Server!", slog.String("Error: ", err.Error()))
	}

	slog.Info("Server Shutdown Successfully.")
}
