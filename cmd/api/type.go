package api

import (
	"log/slog"

	"github.com/novalsofyan/golang-chi-template/internal/repo"
	jsonresponder "github.com/novalsofyan/golang-chi-template/internal/utils"
)

type DBConfigs struct {
	DSN      string
	MaxConns int32
	MinConns int32
}

type Configs struct {
	Addr     string
	DBConfig *DBConfigs
	Logger   *slog.Logger
}

type API struct {
	Config    *Configs
	Repo      repo.Querier
	Responder jsonresponder.JSONResponder
}
