package filetracking

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/jackc/pgx/v5/pgconn"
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

	if err := json.NewDecoder(r.Body).Decode(&movement); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	createdMovement, err := h.service.CreateMovement(r.Context(), movement)
	if err != nil {
		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) && pgErr.Code == "P0001" {
			http.Error(
				w,
				"This patient already has an active file movement",
				http.StatusConflict,
			)
			return
		}

		log.Printf("Failed to create file movement: %v", err)
		http.Error(w, "Failed to create file movement", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	if err := json.NewEncoder(w).Encode(createdMovement); err != nil {
		log.Printf("Failed to encode created movement: %v", err)
	}
}

func (h *Handler) ReceiveMovement(w http.ResponseWriter, r *http.Request, id int) {
	if r.Method != http.MethodPut {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	receivedBy := r.URL.Query().Get("received_by")

	if receivedBy == "" {
		http.Error(w, "received_by is required", http.StatusBadRequest)
		return
	}

	receivedMovement, err := h.service.ReceiveMovement(
		r.Context(),
		id,
		receivedBy,
	)
	if err != nil {
		if errors.Is(err, ErrMovementNotFound) {
			http.Error(w, "File movement not found", http.StatusNotFound)
			return
		}

		if errors.Is(err, ErrMovementAlreadyReceived) {
			http.Error(w, "File movement has already been received", http.StatusConflict)
			return
		}

		log.Printf("Failed to receive file movement: %v", err)
		http.Error(w, "Failed to receive file movement", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(receivedMovement); err != nil {
		log.Printf("Failed to encode received movement: %v", err)
	}
}

func (h *Handler) GetMovementsByPatientID(w http.ResponseWriter, r *http.Request, patientID int) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	movements, err := h.service.GetMovementsByPatientID(r.Context(), patientID)
	if err != nil {
		log.Printf("Failed to get file movements: %v", err)
		http.Error(w, "Failed to get file movements", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(movements); err != nil {
		log.Printf("Failed to encode file movements: %v", err)
	}
}

func (h *Handler) GetCurrentLocation(w http.ResponseWriter, r *http.Request, patientID int) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	location, err := h.service.GetCurrentLocation(r.Context(), patientID)
	if err != nil {
		log.Printf("Failed to get current location: %v", err)
		http.Error(w, "Failed to get current location", http.StatusInternalServerError)
		return
	}

	response := map[string]interface{}{
		"patient_id":       patientID,
		"current_location": location,
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("Failed to encode current location: %v", err)
	}
}
func (h *Handler) CancelMovement(w http.ResponseWriter, r *http.Request, id int) {
	if r.Method != http.MethodPut {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var request struct {
		CancelledBy string `json:"cancelled_by"`
		Reason      string `json:"reason"`
	}

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if request.CancelledBy == "" || request.Reason == "" {
		http.Error(w, "cancelled_by and reason are required", http.StatusBadRequest)
		return
	}

	movement, err := h.service.CancelMovement(
		r.Context(),
		id,
		request.CancelledBy,
		request.Reason,
	)

	if err != nil {
		if errors.Is(err, ErrMovementNotFound) {
			http.Error(w, "File movement not found", http.StatusNotFound)
			return
		}

		if errors.Is(err, ErrMovementCannotBeCancelled) {
			http.Error(w, "File movement cannot be cancelled", http.StatusConflict)
			return
		}

		log.Printf("Failed to cancel file movement: %v", err)
		http.Error(w, "Failed to cancel file movement", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(movement); err != nil {
		log.Printf("Failed to encode cancelled movement: %v", err)
	}
}
