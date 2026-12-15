package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/deathcore1998/workout-tracker/internal/middleware"
	"github.com/deathcore1998/workout-tracker/internal/models"
	"github.com/deathcore1998/workout-tracker/internal/services"
)

type WorkoutHandler struct {
	service *services.WorkoutService
}

func NewWorkoutHandler(service *services.WorkoutService) *WorkoutHandler {
	return &WorkoutHandler{service: service}
}

type CreateWorkoutRequest struct {
	Name  string    `json:"name"`
	Date  time.Time `json:"date"`
	Notes string    `json:"notes"`
}

type UpdateWorkoutRequest = CreateWorkoutRequest

// Create godoc
// @Summary      Create workout
// @Description  Creates a new workout for current user
// @Tags         workouts
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request body CreateWorkoutRequest true "Workout data"
// @Success      201 {object} models.Workout
// @Failure      400 {string} string "invalid request"
// @Failure      401 {string} string "unauthorized"
// @Router       /workouts [post]
func (handler *WorkoutHandler) Create(writer http.ResponseWriter, clientData *http.Request) {
	userID, ok := clientData.Context().Value(middleware.UserID).(int)
	if !ok {
		http.Error(writer, "unauthorized", http.StatusUnauthorized)
		return
	}

	var request CreateWorkoutRequest
	err := json.NewDecoder(clientData.Body).Decode(&request)
	if err != nil {
		http.Error(writer, "invalid request body", http.StatusBadRequest)
		return
	}

	workout := &models.Workout{
		UserID: userID,
		Name:   request.Name,
		Date:   request.Date,
		Notes:  request.Notes,
	}

	err = handler.service.Create(clientData.Context(), workout)
	if err != nil {
		http.Error(writer, err.Error(), http.StatusInternalServerError)
		return
	}

	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(http.StatusCreated)
	json.NewEncoder(writer).Encode(workout)
}

// List godoc
// @Summary      List workouts
// @Description  Returns all workouts of current user
// @Tags         workouts
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Success      200 {array} models.Workout
// @Failure      401 {string} string "unauthorized"
// @Router       /workouts [get]
func (handler *WorkoutHandler) List(writer http.ResponseWriter, clientData *http.Request) {
	userID, ok := clientData.Context().Value(middleware.UserID).(int)
	if !ok {
		http.Error(writer, "unauthorized", http.StatusUnauthorized)
		return
	}

	workouts, err := handler.service.GetByUserID(clientData.Context(), userID)
	if err != nil {
		http.Error(writer, err.Error(), http.StatusInternalServerError)
		return
	}

	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(http.StatusOK)
	json.NewEncoder(writer).Encode(workouts)
}

// Get godoc
// @Summary      Get workout
// @Description  Returns one workout by ID
// @Tags         workouts
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id path int true "Workout ID"
// @Success      200 {object} models.Workout
// @Failure      400 {string} string "invalid id"
// @Failure      401 {string} string "unauthorized"
// @Failure      404 {string} string "workout not found"
// @Router       /workouts/{id} [get]
func (handler *WorkoutHandler) Get(writer http.ResponseWriter, clientData *http.Request) {
	userID, ok := clientData.Context().Value(middleware.UserID).(int)
	if !ok {
		http.Error(writer, "unauthorized", http.StatusUnauthorized)
		return
	}

	idStr := clientData.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(writer, "Invalid id", http.StatusBadRequest)
		return
	}

	workout, err := handler.service.GetByID(clientData.Context(), id, userID)
	if err != nil {
		http.Error(writer, "workout not found", http.StatusNotFound)
		return
	}

	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(http.StatusOK)
	json.NewEncoder(writer).Encode(workout)
}

// Update godoc
// @Summary      Update workout
// @Description  Updates workout by ID
// @Tags         workouts
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id path int true "Workout ID"
// @Param        request body UpdateWorkoutRequest true "Workout data"
// @Success      200 {object} models.Workout
// @Failure      400 {string} string "invalid request"
// @Failure      401 {string} string "unauthorized"
// @Failure      404 {string} string "workout not found"
// @Router       /workouts/{id} [put]
func (handler *WorkoutHandler) Update(writer http.ResponseWriter, clientData *http.Request) {
	userID, ok := clientData.Context().Value(middleware.UserID).(int)
	if !ok {
		http.Error(writer, "unauthorized", http.StatusUnauthorized)
		return
	}

	idStr := clientData.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(writer, "Invalid id", http.StatusBadRequest)
		return
	}

	var request UpdateWorkoutRequest
	err = json.NewDecoder(clientData.Body).Decode(&request)
	if err != nil {
		http.Error(writer, "invalid request body", http.StatusBadRequest)
		return
	}

	workout := &models.Workout{
		ID:     id,
		UserID: userID,
		Name:   request.Name,
		Date:   request.Date,
		Notes:  request.Notes,
	}

	err = handler.service.Update(clientData.Context(), workout)
	if err != nil {
		http.Error(writer, err.Error(), http.StatusInternalServerError)
		return
	}

	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(http.StatusOK)
	json.NewEncoder(writer).Encode(workout)
}

// Delete godoc
// @Summary      Delete workout
// @Description  Deletes workout by ID
// @Tags         workouts
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id path int true "Workout ID"
// @Success      204 {string} string "no content"
// @Failure      401 {string} string "unauthorized"
// @Failure      404 {string} string "workout not found"
// @Router       /workouts/{id} [delete]
func (handler *WorkoutHandler) Delete(writer http.ResponseWriter, clientData *http.Request) {
	userID, ok := clientData.Context().Value(middleware.UserID).(int)
	if !ok {
		http.Error(writer, "unauthorized", http.StatusUnauthorized)
		return
	}

	idStr := clientData.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(writer, "Invalid id", http.StatusBadRequest)
		return
	}

	err = handler.service.Delete(clientData.Context(), id, userID)
	if err != nil {
		http.Error(writer, err.Error(), http.StatusInternalServerError)
		return
	}

	writer.WriteHeader(http.StatusNoContent)
}
