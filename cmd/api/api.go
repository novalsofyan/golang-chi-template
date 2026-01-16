// Package api for api handler
package api

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/httplog/v3"
	jsonresponder "github.com/novalsofyan/golang-chi-template/internal/utils"
)

func (api *API) Mount() http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(httplog.RequestLogger(api.Config.Logger, &httplog.Options{
		Schema: httplog.SchemaECS,
		Level:  slog.LevelInfo,
	}))
	r.Use(middleware.Recoverer)

	r.Use(middleware.Timeout(10 * time.Second))

	responder := jsonresponder.NewResponder(api.Config.Logger)

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		responder.Respond(w, http.StatusOK, map[string]any{
			"message": "Server is running",
		})
	})

	return r
}

func (api *API) Run(h http.Handler) *http.Server {
	server := &http.Server{
		Addr:    api.Config.Addr,
		Handler: h,

		WriteTimeout: 10 * time.Second,
		ReadTimeout:  10 * time.Second,
		IdleTimeout:  10 * time.Second,
	}

	return server
}
