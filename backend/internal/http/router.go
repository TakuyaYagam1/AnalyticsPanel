package httpapi

import (
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/ifbest/analytics-panel/backend/internal/openapi"
)

func NewRouter(handler *Handler) (http.Handler, error) {
	apiServer, err := openapi.NewServer(handler)
	if err != nil {
		return nil, fmt.Errorf("create openapi server: %w", err)
	}

	router := chi.NewRouter()
	router.Use(middleware.RequestID)
	router.Use(middleware.RealIP)
	router.Use(middleware.Recoverer)

	router.Get("/docs", handler.RedirectDocs)
	router.Get("/docs/", handler.SwaggerDocs)
	router.Get("/docs/openapi.yaml", handler.OpenAPISpec)

	router.Mount("/", apiServer)

	return router, nil
}
