package app

import (
	grpcapp "SSO/internal/app/grpc"
	"log/slog"
	"time"

	"google.golang.org/grpc"
)

type App struct {
	GRPCSrv *grpcapp.App
}

func New(
	log *slog.Logger,
	grpcPort int,
	storagePath string,
	tokenTTl time.Duration,
) *App {
	// TODO: init storage
	// TODO: init  auth
	grpcApp := grpcapp.New(log, grpcPort)
}
