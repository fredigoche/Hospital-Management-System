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
	log.Println("CREATE MOVEMENT HANDLER REACHED")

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

	log.Printf("DEBUG movement: %+v", movement)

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
		log.Printf("Failed to receive file movement: %v", err)
		http.Error(w, "Failed to receive file movement", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(receivedMovement)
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

	json.NewEncoder(w).Encode(movements)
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

	json.NewEncoder(w).Encode(response)
}
