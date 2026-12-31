package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/yerassell/assignment2/internal/server"
	"github.com/yerassell/assignment2/internal/store"
	"github.com/yerassell/assignment2/internal/worker"
)

func main() {
	log.SetFlags(log.LstdFlags | log.Lmicroseconds)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	st := store.NewStore[string, string]()
	srv := server.New(st)
	httpSrv := &http.Server{Addr: ":8080", Handler: srv.Handler()}

	workerCtx, cancelWorker := context.WithCancel(context.Background())
	w := worker.New(srv, 5*time.Second)
	w.Start(workerCtx)

	serveErr := make(chan error, 1)
	go func() {
		log.Println("listening on :8080")
		serveErr <- httpSrv.ListenAndServe()
	}()

	select {
	case <-ctx.Done():
		log.Println("signal received, shutting down")
	case err := <-serveErr:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server error: %v", err)
		}
		log.Println("server exited cleanly")
		return
	}

	cancelWorker()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	httpSrv.Shutdown(shutdownCtx)

	<-w.Done()
	log.Println("server exited cleanly")
}
