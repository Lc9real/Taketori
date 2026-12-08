package session

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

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

func (h *Handler) StartSession(w http.ResponseWriter, r *http.Request) {
	user, ok := identity.GetUser(r.Context())
	if !ok {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}

	resp, err := h.service.startSession(r.Context(), user)
	if err != nil {
		slog.Error("error starting session", "err", err)
		http.Error(w, `{"error":"internal server error"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	_ = json.NewEncoder(w).Encode(resp)
}

func (h *Handler) FinishTrialCreateNext(w http.ResponseWriter, r *http.Request) {
	user, ok := identity.GetUser(r.Context())
	if !ok {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}
	var request FinishTrialRequest

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, `{"error":"invalid request"}`, http.StatusBadRequest)
		return
	}

	resp, err := h.service.finishTrialCreateNext(r.Context(), request, user)
	if err != nil {
		if errors.Is(err, ErrNoAccess) {
			http.Error(w, `{"error":"access denied"}`, http.StatusForbidden)
			return
		}
		if errors.Is(err, ErrSessionNotFound) {
			http.Error(w, `{"error":"session not found"}`, http.StatusNotFound)
			return
		}
		if errors.Is(err, ErrSessionInactive) {
			http.Error(w, `{"error":"session not in progress"}`, http.StatusBadRequest)
			return
		}
		if errors.Is(err, ErrAlreadyProcessed) {
			http.Error(w, `{"error":"trial already processed or out of order"}`, http.StatusConflict)
			return
		}
		if errors.Is(err, ErrInvalidInput) {
			http.Error(w, `{"error":"invalid trial input"}`, http.StatusBadRequest)
			return
		}

		slog.Error("failed to finish trial", "err", err)
		http.Error(w, `{"error":"internal server error"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	_ = json.NewEncoder(w).Encode(resp)
}

func (h *Handler) FinishSession(w http.ResponseWriter, r *http.Request) {
	user, ok := identity.GetUser(r.Context())
	if !ok {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}
	var request FinishSessionRequest

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, `{"error":"invalid request"}`, http.StatusBadRequest)
		return
	}

	resp, err := h.service.finishSession(r.Context(), request, user)
	if err != nil {
		if errors.Is(err, ErrNoAccess) {
			http.Error(w, `{"error":"access denied"}`, http.StatusForbidden)
			return
		}
		if errors.Is(err, ErrSessionNotFound) {
			http.Error(w, `{"error":"session not found"}`, http.StatusNotFound)
			return
		}
		if errors.Is(err, ErrSessionInactive) {
			http.Error(w, `{"error":"session not in progress"}`, http.StatusBadRequest)
			return
		}
		if errors.Is(err, ErrAlreadyProcessed) {
			http.Error(w, `{"error":"trial already processed or out of order"}`, http.StatusConflict)
			return
		}
		if errors.Is(err, ErrInvalidInput) {
			http.Error(w, `{"error":"invalid trial input"}`, http.StatusBadRequest)
			return
		}

		slog.Error("failed to finish session", "err", err)
		http.Error(w, `{"error":"internal server error"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	_ = json.NewEncoder(w).Encode(resp)
}

func (h *Handler) GetSessions(w http.ResponseWriter, r *http.Request) {
	user, ok := identity.GetUser(r.Context())
	if !ok {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}

	userId := r.PathValue("userId")
	userIdInt, err := strconv.ParseInt(userId, 10, 64)
	if err != nil {
		http.Error(w, `{"error":"User Id has to be a number"}`, http.StatusBadRequest)
		return
	}
	resp, err := h.service.getSessions(r.Context(), userIdInt, user)
	if err != nil {
		if errors.Is(err, ErrNoAccess) {
			http.Error(w, `{"error":"access denied"}`, http.StatusForbidden)
			return
		}
		slog.Error("failed getting session", "err", err)
		http.Error(w, `{"error":"internal server error"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	_ = json.NewEncoder(w).Encode(resp)
}

func (h *Handler) GetSession(w http.ResponseWriter, r *http.Request) {
	user, ok := identity.GetUser(r.Context())
	if !ok {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}

	sessionId := r.PathValue("sessionId")
	sessionIdInt, err := strconv.ParseInt(sessionId, 10, 64)
	if err != nil {
		http.Error(w, `{"error":"User Id has to be a number"}`, http.StatusBadRequest)
		return
	}

	resp, err := h.service.getSession(r.Context(), sessionIdInt, user)
	if err != nil {
		if errors.Is(err, ErrNoAccess) {
			http.Error(w, `{"error":"access denied"}`, http.StatusForbidden)
			return
		}
		slog.Error("failed getting session", "err", err)
		http.Error(w, `{"error":"internal server error"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	_ = json.NewEncoder(w).Encode(resp)
}
