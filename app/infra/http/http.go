package http

import (
	auth "github.com/akifkadioglu/starter/app/domain/auth/delivery"
	custommiddleware "github.com/akifkadioglu/starter/app/infra/middleware"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

func SetupRouter(AllowedOrigins, AllowedMethods, AllowedHeaders []string) *chi.Mux {
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(custommiddleware.I18nMiddleware)

	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   AllowedOrigins,
		AllowedMethods:   AllowedMethods,
		AllowedHeaders:   AllowedHeaders,
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	r.Route("/v1", func(r chi.Router) {
		r.Mount("/auth", auth.NewHandlers())
	})

	return r
}
