package staff

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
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
		if errors.Is(err, ErrDuplicateEmail) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusConflict)

			_ = json.NewEncoder(w).Encode(map[string]string{
				"error": "A staff member with this email already exists",
			})
			return
		}

		log.Printf("Failed to create staff: %v", err)
		http.Error(w, "Failed to create staff", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	if err := json.NewEncoder(w).Encode(createdStaff); err != nil {
		log.Printf("Failed to encode created staff response: %v", err)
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

func (h *Handler) SearchStaff(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	query := strings.TrimSpace(r.URL.Query().Get("q"))

	if query == "" {
		http.Error(w, "Search query is required", http.StatusBadRequest)
		return
	}

	staffMembers, err := h.service.SearchStaff(r.Context(), query)
	if err != nil {
		log.Printf("Failed to search staff: %v", err)
		http.Error(w, "Failed to search staff", http.StatusInternalServerError)
		return
	}

	if staffMembers == nil {
		staffMembers = []Staff{}
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(staffMembers); err != nil {
		log.Printf("Failed to encode staff search response: %v", err)
	}
}
func (h *Handler) UpdateStaff(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id < 1 {
		http.Error(w, "Invalid staff ID", http.StatusBadRequest)
		return
	}

	var person Staff

	if err := json.NewDecoder(r.Body).Decode(&person); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	updatedStaff, err := h.service.UpdateStaff(r.Context(), id, person)
	if err != nil {
		if errors.Is(err, ErrDuplicateEmail) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusConflict)

			_ = json.NewEncoder(w).Encode(map[string]string{
				"error": "A staff member with this email already exists",
			})
			return
		}

		log.Printf("Failed to update staff member %d: %v", id, err)
		http.Error(w, "Failed to update staff", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(updatedStaff); err != nil {
		log.Printf("Failed to encode updated staff response: %v", err)
	}
}
