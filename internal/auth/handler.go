package auth

import (
	"encoding/json"
	"io"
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

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type loginResponse struct {
	Token  string `json:"token"`
	UserId int64  `json:"user_id"`
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var request loginRequest

	byteData, err := io.ReadAll(r.Body)
	if err != nil || len(byteData) < 1 {
		http.Error(w, `{"error":"invalid request"}`, http.StatusBadRequest)
		return
	}

	err = json.Unmarshal(byteData, &request)
	if err != nil {
		http.Error(w, `{"error":"invalid request"}`, http.StatusBadRequest)
		return
	}

	if request.Username == "" || request.Password == "" {
		http.Error(w, `{"error":"missing credentials"}`, http.StatusBadRequest)
		return
	}

	token, userId, err := h.service.Login(
		r.Context(),
		request.Username,
		request.Password,
	)
	if err != nil {
		http.Error(w, `{"error":"invalid credentials"}`, http.StatusUnauthorized)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	_ = json.NewEncoder(w).Encode(loginResponse{
		Token:  token,
		UserId: userId,
	})
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	user, ok := identity.GetUser(r.Context())
	if !ok {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}

	err := h.service.Logout(r.Context(), user)
	if err != nil {
		slog.Error("Error logging user out", "err", err)
		http.Error(w, `{"error":"internal server error"}`, http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
