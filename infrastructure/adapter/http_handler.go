package adapter

import (
	"encoding/json"
	"net/http"

	"github.com/eduardocontiero/test03/usecase"
	"github.com/go-chi/chi/v5"
)

type NotificationHandler struct {
	createNotificationUseCase *usecase.CreateNotificationUseCase
	sendNotificationUseCase   *usecase.SendNotificationUseCase
}

func NewNotificationHandler(createNotificationUseCase *usecase.CreateNotificationUseCase, sendNotificationUseCase *usecase.SendNotificationUseCase) *NotificationHandler {
	return &NotificationHandler{
		createNotificationUseCase: createNotificationUseCase,
		sendNotificationUseCase:   sendNotificationUseCase,
	}
}

type CreateNotificationRequest struct {
	Type    string `json:"type"`
	Title   string `json:"title"`
	Message string `json:"message"`
}

type SendNotificationRequest struct {
	NotificationID string `json:"notification_id"`
}

func (h *NotificationHandler) CreateNotification(w http.ResponseWriter, r *http.Request) {
	var req CreateNotificationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	input := usecase.CreateNotificationInput{
		Type:    req.Type,
		Title:   req.Title,
		Message: req.Message,
	}

	output, err := h.createNotificationUseCase.Execute(input)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(output)
}

func (h *NotificationHandler) SendNotification(w http.ResponseWriter, r *http.Request) {
	var req SendNotificationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	input := usecase.SendNotificationInput{
		NotificationID: req.NotificationID,
	}

	output, err := h.sendNotificationUseCase.Execute(input)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(output)
}

func (h *NotificationHandler) RegisterRoutes(r chi.Router) {
	r.Post("/", h.CreateNotification)
	r.Post("/send", h.SendNotification)
}
