package staff

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

func (h *Handler) CreateStaff(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var person Staff

	if err := json.NewDecoder(r.Body).Decode(&person); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	createdStaff, err := h.service.CreateStaff(r.Context(), person)
	if err != nil {
		log.Printf("Failed to create staff: %v", err)
		http.Error(w, "Failed to create staff", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	if err := json.NewEncoder(w).Encode(createdStaff); err != nil {
		log.Printf("Failed to encode staff response: %v", err)
	}
}

func (h *Handler) GetStaff(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	staffMembers, err := h.service.GetStaff(r.Context())
	if err != nil {
		log.Printf("Failed to get staff: %v", err)
		http.Error(w, "Failed to get staff", http.StatusInternalServerError)
		return
	}

	if staffMembers == nil {
		staffMembers = []Staff{}
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(staffMembers); err != nil {
		log.Printf("Failed to encode staff response: %v", err)
	}
}

func (h *Handler) GetStaffByID(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	idText := r.PathValue("id")
	id, err := strconv.Atoi(idText)
	if err != nil || id < 1 {
		http.Error(w, "Invalid staff ID", http.StatusBadRequest)
		return
	}

	person, err := h.service.GetStaffByID(r.Context(), id)
	if err != nil {
		log.Printf("Failed to get staff member %d: %v", id, err)
		http.Error(w, "Staff member not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(person); err != nil {
		log.Printf("Failed to encode staff response: %v", err)
	}
}
