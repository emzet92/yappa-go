package app

import (
	"context"
	"net/http"
	"time"

	"yappa-go/internal/repository"
	"yappa-go/internal/service"
	"yappa-go/internal/transport"
)

type App struct {
	server *http.Server
}

func NewApp(addr string) *App {
	repo := repository.NewInMemoryRoomRepo()
	roomService := service.NewRoomService(repo)
	roomHandler := transport.NewRoomHandler(roomService)

	server := &http.Server{
		Addr:    addr,
		Handler: roomHandler.Routes(),
	}

	return &App{server: server}
}

func (a *App) Run(ctx context.Context) error {
	go func() {
		<-ctx.Done()

		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		_ = a.server.Shutdown(shutdownCtx)
	}()

	return a.server.ListenAndServe()
}
