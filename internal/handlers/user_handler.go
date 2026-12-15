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

// Register godoc
// @Summary 		Register a new user
// @Description 	Creates a new user account
// @Tags			auth
// @Accept 			json
// @Produce 		json
// @Param 			request body RegisterRequest true "User data"
// @Success 		201 {object} models.User
// @Failure 		400 {string} string "invalid request"
// @Failure 		409 {string} string "email already exists"
// @Router 			/register [post]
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

// Login godoc
// @Summary 		Login user
// @Description 	Authenticates user and returns access + refresh tokens
// @Tags 			auth
// @Accept 			json
// @Produce 		json
// @Param 			request body LoginRequest true "Credentials"
// @Success 200 	{object} LoginResponse
// @Failure 401 	{string} string "invalid credentials"
// @Router /login 	[post]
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

// GetProfile godoc
// @Summary      Get user profile
// @Description  Returns current user data
// @Tags         user
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Success      200 {object} models.User
// @Failure      401 {string} string "unauthorized"
// @Failure      404 {string} string "user not found"
// @Router       /profile [get]
func (h *UserHandler) GetProfile(writer http.ResponseWriter, clientData *http.Request) {
	userID, ok := clientData.Context().Value(middleware.UserID).(int)
	if !ok {
		http.Error(writer, "unauthorized", http.StatusNotFound)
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

// Refresh godoc
// @Summary 		Refresh tokens
// @Description 	Rotates refresh token and returns new access + refresh tokens
// @Tags 			auth
// @Accept 			json
// @Produce 		json
// @Param 			request body RefreshRequest true "Refresh token"
// @Success 		200 {object} RefreshResponse
// @Failure 		401 {string} string "invalid refresh token"
// @Router 			/refresh [post]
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

// Logout godoc
// @Summary      Logout user
// @Description  Revokes refresh token
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        request body LogoutRequest true "Refresh token"
// @Success      204 {string} string "no content"
// @Failure      401 {string} string "invalid refresh token"
// @Router       /logout [post]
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
