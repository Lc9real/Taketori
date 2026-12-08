package user

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/Lc9real/Taketori/internal/identity"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

func (h *Handler) CreateUser(w http.ResponseWriter, r *http.Request) {
	user, ok := identity.GetUser(r.Context())
	if !ok {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}
	var request UserCreationRequest

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, `{"error":"invalid request"}`, http.StatusBadRequest)
		return
	}

	resp, err := h.service.CreateUser(r.Context(), request, user)
	if err != nil {
		if errors.Is(err, ErrNoAccess) {
			http.Error(w, `{"error":"access denied"}`, http.StatusForbidden)
			return
		}
		if errors.Is(err, ErrEmptyValues) {
			http.Error(w, `{"error":"empty values"}`, http.StatusBadRequest)
			return
		}

		slog.Error("failed to create user", "err", err)
		http.Error(w, `{"error":"internal server error"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	_ = json.NewEncoder(w).Encode(resp)
}

func (h *Handler) AssignRoleToUser(w http.ResponseWriter, r *http.Request) {
	user, ok := identity.GetUser(r.Context())
	if !ok {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}
	var request RoleAssignRequest

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, `{"error":"invalid request"}`, http.StatusBadRequest)
		return
	}

	err := h.service.AssignRoleToUser(r.Context(), request, user)
	if err != nil {
		if errors.Is(err, ErrNoAccess) {
			http.Error(w, `{"error":"access denied"}`, http.StatusForbidden)
			return
		}
		if errors.Is(err, ErrUserNotFound) {
			http.Error(w, `{"error":"user not found"}`, http.StatusNotFound)
			return
		}
		if errors.Is(err, ErrRoleNotFound) {
			http.Error(w, `{"error":"role dosnt exist"}`, http.StatusNotFound)
			return
		}

		if !errors.Is(err, ErrRoleAlreadyExists) {
			slog.Error("failed to assign role to user", "err", err)
			http.Error(w, `{"error":"internal server error"}`, http.StatusInternalServerError)
			return
		}

	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) GetUsers(w http.ResponseWriter, r *http.Request) {
	user, ok := identity.GetUser(r.Context())
	if !ok {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}

	resp, err := h.service.GetUsers(r.Context(), user)
	if err != nil {
		if errors.Is(err, ErrNoAccess) {
			http.Error(w, `{"error":"access denied"}`, http.StatusForbidden)
			return
		}

		slog.Error("failed to create user", "err", err)
		http.Error(w, `{"error":"internal server error"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	_ = json.NewEncoder(w).Encode(resp)
}

func (h *Handler) ChangePassword(w http.ResponseWriter, r *http.Request) {
	user, ok := identity.GetUser(r.Context())
	if !ok {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}

	var request PasswordCangeRequest

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, `{"error":"invalid request"}`, http.StatusBadRequest)
		return
	}

	err := h.service.ChangePassword(r.Context(), request, user)
	if err != nil {
		if errors.Is(err, ErrNoAccess) {
			http.Error(w, `{"error":"access denied"}`, http.StatusForbidden)
			return
		}
		if errors.Is(err, ErrEmptyValues) {
			http.Error(w, `{"error":"empty values"}`, http.StatusBadRequest)
			return
		}

		slog.Error("password change failed", "err", err)
		http.Error(w, `{"error":"internal server error"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) RemoveRole(w http.ResponseWriter, r *http.Request) {
	user, ok := identity.GetUser(r.Context())
	if !ok {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}

	var request RoleRemovalRequest

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, `{"error":"invalid request"}`, http.StatusBadRequest)
		return
	}

	err := h.service.RemoveRoleFromUser(r.Context(), request, user)
	if err != nil {
		if errors.Is(err, ErrNoAccess) {
			http.Error(w, `{"error":"access denied"}`, http.StatusForbidden)
			return
		}

		slog.Error("password change failed", "err", err)
		http.Error(w, `{"error":"internal server error"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) GetCurrentUser(w http.ResponseWriter, r *http.Request) {
	user, ok := identity.GetUser(r.Context())
	if !ok {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}

	resp, err := h.service.GetCurrentUser(r.Context(), user)
	if err != nil {

		slog.Error("failed to create user", "err", err)
		http.Error(w, `{"error":"internal server error"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	_ = json.NewEncoder(w).Encode(resp)
}
