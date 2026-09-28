package filetracking

import (
	"encoding/json"
	"log"
	"net/http"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

func (h *Handler) CreateMovement(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var movement FileMovement

	err := json.NewDecoder(r.Body).Decode(&movement)
	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	createdMovement, err := h.service.CreateMovement(r.Context(), movement)
	if err != nil {
		log.Printf("Failed to create file movement: %v", err)
		http.Error(w, "Failed to create file movement", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(createdMovement)
}

func (h *Handler) ReceiveMovement(w http.ResponseWriter, r *http.Request, id int) {
	if r.Method != http.MethodPut {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	receivedMovement, err := h.service.ReceiveMovement(r.Context(), id)
	if err != nil {
		log.Printf("Failed to receive file movement: %v", err)
		http.Error(w, "Failed to receive file movement", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(receivedMovement)
}
