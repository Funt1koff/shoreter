package app

import (
	"context"
	"database/sql"
	"github.com/gorilla/mux"
	"log"
	"net/http"
	"os"
	"os/signal"
	"shoreter/internal/handlers"
	"shoreter/internal/provider"
	"shoreter/internal/provider/sqlite"
	"shoreter/internal/service"
	"shoreter/internal/service/shorter"
	"syscall"
)

type App struct {
	storage provider.StorageProvider
	service service.ShorterService
	router  *mux.Router
}

func NewApp() *App {
	db, err := sql.Open("sqlite3", "shorter.db1")
	if err != nil {
		log.Fatal(err)
	}

	var storage provider.StorageProvider = sqlite.NewProvider(db)
	var service service.ShorterService = shorter.NewService(storage)

	router := mux.NewRouter()

	if err == handlers.Register(router, service) || err != nil {
		log.Fatal(err)
	}

	return &App{storage: storage, service: service, router: router}
}

func (a *App) Run() {
	ctx, cancel := context.WithCancel(context.Background())
	err := a.service.Start(ctx)
	if err != nil {
		log.Fatal(err)
	}

	go func() {
		log.Fatal(http.ListenAndServe(":8181", a.router))
	}()

	log.Print("Service started")
	a.waitGracefulShutdown(cancel)
}

func (a *App) waitGracefulShutdown(cancel context.CancelFunc) {
	quit := make(chan os.Signal, 1)

	signal.Notify(
		quit,
		syscall.SIGABRT, syscall.SIGQUIT, syscall.SIGHUP, os.Interrupt,
	)

	log.Printf("Caught signal %s, Shutting down...", <-quit)
	cancel()

	a.service.Stop()
	a.storage.Close()
}
