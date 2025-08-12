package server

import (
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/render"
	mwLogger "go-dd-smallhouse-calc/internal/middleware/logger"
	"go-dd-smallhouse-calc/internal/storage/postgres"
	"log/slog"
	"net/http"
)

func NewRouter(log *slog.Logger, storage *postgres.Storage) chi.Router {
	router := chi.NewRouter()
	router.Use(middleware.Logger)
	router.Use(mwLogger.New(log))
	router.Get("/", func(w http.ResponseWriter, r *http.Request) {
		render.JSON(w, r, "Hello World!")
	})

	usersHandler := &users.Handler{
		Log:   log,
		Users: storage,
	}

	router.Mount("/users", users.UserRoutes(usersHandler))

	return router
}
