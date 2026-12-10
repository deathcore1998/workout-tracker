package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/deathcore1998/workout-tracker/internal/middleware"
	"github.com/deathcore1998/workout-tracker/internal/services"
)

type UserHandler struct {
	service *services.UserService
}

func NewUserHandler(service *services.UserService) *UserHandler {
	return &UserHandler{service: service}
}

type RegisterRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8"`
	Name     string `json:"name" validate:"required,min=2"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

type RefreshRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

type RefreshResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

type LogoutRequest struct {
	RefreshToken string `json:"refresh_token"`
}

func (h *UserHandler) Register(writer http.ResponseWriter, clientData *http.Request) {
	var req RegisterRequest
	if err := json.NewDecoder(clientData.Body).Decode(&req); err != nil {
		http.Error(writer, "invalid request body", http.StatusBadRequest)
		return
	}

	if !validateRequest(writer, req) {
		return
	}

	user, err := h.service.Register(clientData.Context(), req.Email, req.Password, req.Name)
	if err != nil {
		if err.Error() == "email already exists" {
			http.Error(writer, "email already exists", http.StatusConflict)
			return
		}

		http.Error(writer, err.Error(), http.StatusInternalServerError)
		return
	}

	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(http.StatusCreated)
	json.NewEncoder(writer).Encode(user)
}

func (h *UserHandler) Login(writer http.ResponseWriter, clientData *http.Request) {
	var req LoginRequest
	if err := json.NewDecoder(clientData.Body).Decode(&req); err != nil {
		http.Error(writer, "invalid request body", http.StatusBadRequest)
		return
	}

	accessToken, refreshToken, err := h.service.Login(clientData.Context(), req.Email, req.Password)
	if err != nil {
		http.Error(writer, "invalid credentials", http.StatusUnauthorized)
		return
	}

	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(http.StatusOK)
	json.NewEncoder(writer).Encode(LoginResponse{AccessToken: accessToken, RefreshToken: refreshToken})
}

func (h *UserHandler) GetProfile(writer http.ResponseWriter, clientData *http.Request) {
	userID, ok := clientData.Context().Value(middleware.UserID).(int)
	if !ok {
		http.Error(writer, "unauthorized", http.StatusUnauthorized)
		return
	}

	user, err := h.service.GetByID(clientData.Context(), userID)
	if err != nil {
		http.Error(writer, "user not found", http.StatusUnauthorized)
		return
	}

	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(http.StatusOK)
	json.NewEncoder(writer).Encode(user)
}

func (h *UserHandler) Refresh(writer http.ResponseWriter, clientData *http.Request) {
	var req RefreshRequest
	err := json.NewDecoder(clientData.Body).Decode(&req)
	if err != nil {
		http.Error(writer, "invalid request body", http.StatusBadRequest)
		return
	}

	if !validateRequest(writer, req) {
		return
	}

	userID, newRefreshToken, err := h.service.RotateRefreshToken(clientData.Context(), req.RefreshToken)
	if err != nil {
		http.Error(writer, "invalid refresh token", http.StatusUnauthorized)
		return
	}

	accessToken, err := h.service.GenerateAccessToken(userID)
	if err != nil {
		http.Error(writer, "failed to generate access token", http.StatusInternalServerError)
		return
	}

	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(http.StatusOK)
	json.NewEncoder(writer).Encode(RefreshResponse{
		AccessToken:  accessToken,
		RefreshToken: newRefreshToken,
	})
}

func (h *UserHandler) Logout(writer http.ResponseWriter, clientData *http.Request) {
	var req LogoutRequest
	err := json.NewDecoder(clientData.Body).Decode(&req)
	if err != nil {
		http.Error(writer, "invalid request body", http.StatusBadRequest)
		return
	}

	if !validateRequest(writer, req) {
		return
	}

	err = h.service.RevokeRefreshToken(clientData.Context(), req.RefreshToken)
	if err != nil {
		http.Error(writer, "invalid refresh token", http.StatusUnauthorized)
		return
	}

	writer.WriteHeader(http.StatusNoContent)
}
