package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/kauefraga/mizu/internal/server"
)

func main() {
	c := server.NewConfig().LoadFromEnv()
	mux := server.CreateMux()
	s := server.CreateServer(mux, c)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		fmt.Println("|> Server is listening on", fmt.Sprintf("http://%s:%d", c.Host, c.Port))

		if err := s.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("HTTP server error: %v", err)
		}
	}()

	<-ctx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := s.Shutdown(shutdownCtx); err != nil {
		log.Printf("Graceful shutdown failed: %v", err)

		if err := s.Close(); err != nil {
			log.Printf("Forced close failed: %v", err)
		}
	}

	log.Println("Server stopped.")
}
