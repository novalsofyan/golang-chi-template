package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/httplog/v3"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"github.com/novalsofyan/golang-chi-template/cmd/api"
	"github.com/novalsofyan/golang-chi-template/internal/repo"
	jsonresponder "github.com/novalsofyan/golang-chi-template/internal/utils"
)

func main() {
	if err := godotenv.Load(".env"); err != nil {
		slog.Error("gagal godotenv.Load", "error", err)
		os.Exit(1)
	}

	defer slog.Info("Server shutdown")
	gCtx, cancelGCtx := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancelGCtx()

	loggerSchema := httplog.SchemaECS.Concise(true) // Concise(true) for development, Concise(false) for production
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level:       slog.LevelInfo,
		ReplaceAttr: loggerSchema.ReplaceAttr,
	}))

	slog.SetDefault(logger)

	DBConfigs := &api.DBConfigs{
		DSN:      os.Getenv("GOOSE_DBSTRING"),
		MaxConns: 20,
		MinConns: 5,
	}

	Configs := &api.Configs{
		Addr:     ":" + os.Getenv("APP_PORT"),
		Logger:   logger,
		DBConfig: DBConfigs,
	}

	pgxConfCtx, cancelPgxConfCtx := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelPgxConfCtx()

	pgxConfig, err := pgxpool.ParseConfig(DBConfigs.DSN)
	if err != nil {
		Configs.Logger.Error("pgxpool.ParseConfig", "error", err)
		os.Exit(1)
	}

	pgxConfig.MaxConns = DBConfigs.MaxConns
	pgxConfig.MinConns = DBConfigs.MinConns

	pgxPool, err := pgxpool.NewWithConfig(pgxConfCtx, pgxConfig)
	if err != nil {
		Configs.Logger.Error("pgxpool.New", "error", err)
		os.Exit(1)
	}
	defer slog.Info("database closed")
	defer pgxPool.Close()

	pingCtx, cancelPingCtx := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelPingCtx()

	if err := pgxPool.Ping(pingCtx); err != nil {
		Configs.Logger.Error("pgxPool.Ping", "error", err)
		os.Exit(1)
	}

	Configs.Logger.Info("database connected")

	Repo := repo.New(pgxPool)
	Responder := jsonresponder.NewResponder(Configs.Logger)

	API := &api.API{
		Config:    Configs,
		Repo:      Repo,
		Responder: Responder,
	}

	server := API.Run(API.Mount())

	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			Configs.Logger.Error("server.ListenAndServe", "error", err)
			os.Exit(1)
		}
	}()

	Configs.Logger.Info("server is running on " + Configs.Addr)

	<-gCtx.Done()

	Configs.Logger.Info("closing server . . .")

	shutCtx, cancelShutCtx := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelShutCtx()
	if err := server.Shutdown(shutCtx); err != nil {
		Configs.Logger.Error("server.Shutdown", "error", err)
		return
	}
}
