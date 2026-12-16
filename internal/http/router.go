package http

import (
	"net/http"
	"taskflow-api/internal/http/handler"
)

func NewRouter(taskHandler *handler.TaskHandler, healthHandler *handler.HealthHandler) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", healthHandler.Health)

	mux.HandleFunc("POST /api/v1/tasks", taskHandler.Create)
	mux.HandleFunc("GET /api/v1/tasks", taskHandler.List)
	mux.HandleFunc("GET /api/v1/tasks/{id}", taskHandler.Get)
	mux.HandleFunc("PUT /api/v1/tasks/{id}", taskHandler.Update)
	mux.HandleFunc("DELETE /api/v1/tasks/{id}", taskHandler.Delete)

	return mux
}
