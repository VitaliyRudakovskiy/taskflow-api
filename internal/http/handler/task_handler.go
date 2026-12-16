package handler

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"taskflow-api/internal/http/response"
	"taskflow-api/internal/task"
)

type TaskHandler struct {
	service *task.Service
}

func NewTaskHandler(service *task.Service) *TaskHandler {
	return &TaskHandler{service: service}
}

func (h *TaskHandler) Create(w http.ResponseWriter, r *http.Request) {
	var in task.CreateTaskInput

	if err := decodeJSON(w, r, &in); err != nil {
		response.WriteError(w, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}

	created, err := h.service.Create(r.Context(), in)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	response.WriteJSON(w, http.StatusCreated, map[string]any{"data": created})
}

func (h *TaskHandler) List(w http.ResponseWriter, r *http.Request) {
	tasks, err := h.service.List(r.Context())
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	response.WriteJSON(w, http.StatusOK, map[string]any{"data": tasks})
}

func (h *TaskHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		response.WriteError(w, http.StatusBadRequest, "invalid_id", err.Error())
		return
	}

	t, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	response.WriteJSON(w, http.StatusOK, map[string]any{"data": t})
}

func (h *TaskHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		response.WriteError(w, http.StatusBadRequest, "invalid_id", err.Error())
		return
	}

	var in task.UpdateTaskInput
	if err := decodeJSON(w, r, &in); err != nil {
		response.WriteError(w, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}

	updated, err := h.service.Update(r.Context(), id, in)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	response.WriteJSON(w, http.StatusOK, map[string]any{"data": updated})
}

func (h *TaskHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		response.WriteError(w, http.StatusBadRequest, "invalid_id", err.Error())
		return
	}

	if err := h.service.Delete(r.Context(), id); err != nil {
		h.writeServiceError(w, err)
		return
	}

	response.WriteNoContent(w)
}

func parseID(r *http.Request) (int64, error) {
	raw := r.PathValue("id")
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("id must be integer: %w", err)
	}
	return id, nil
}

func (h *TaskHandler) writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, task.ErrNotFound):
		response.WriteError(w, http.StatusNotFound, "not_found", "task not found")
	case errors.Is(err, task.ErrTitleRequired),
		errors.Is(err, task.ErrStatusInvalid),
		errors.Is(err, task.ErrInvalidID):
		response.WriteError(w, http.StatusBadRequest, "validation_error", err.Error())
	default:
		response.WriteError(w, http.StatusInternalServerError, "internal_error", "internal server error")
	}
}
