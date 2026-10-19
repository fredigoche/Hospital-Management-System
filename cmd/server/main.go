package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"

	"hospitai-system/internal/database"
	"hospitai-system/internal/filetracking"
	"hospitai-system/internal/patients"
	"hospitai-system/internal/staff"
)

func main() {
	databaseURL := os.Getenv("DATABASE_URL")

	if databaseURL == "" {
		log.Fatal("DATABASE_URL is not set")
	}

	db, err := database.Connect(databaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	fmt.Println("Connected to PostgreSQL successfully")

	patientRepository := patients.NewRepository(db)
	patientService := patients.NewService(patientRepository)
	patientHandler := patients.NewHandler(patientService)

	fileRepository := filetracking.NewRepository(db)
	fileService := filetracking.NewService(fileRepository)
	fileHandler := filetracking.NewHandler(fileService)

	staffRepository := staff.NewRepository(db)
	staffService := staff.NewService(staffRepository)
	staffHandler := staff.NewHandler(staffService)

	http.HandleFunc("/patients/search", func(w http.ResponseWriter, r *http.Request) {
		patientHandler.SearchPatients(w, r)
	})

	http.HandleFunc("/patients/", func(w http.ResponseWriter, r *http.Request) {
		idText := strings.TrimPrefix(r.URL.Path, "/patients/")

		id, err := strconv.Atoi(idText)
		if err != nil || id <= 0 {
			http.Error(w, "Invalid patient ID", http.StatusBadRequest)
			return
		}

		if r.Method == http.MethodGet {
			patientHandler.GetPatientByID(w, r, id)
			return
		}

		if r.Method == http.MethodPut {
			patientHandler.UpdatePatient(w, r, id)
			return
		}

		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	})

	http.HandleFunc("/patients", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			patientHandler.CreatePatient(w, r)
			return
		}

		if r.Method == http.MethodGet {
			patientHandler.GetPatients(w, r)
			return
		}

		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	})

	http.HandleFunc("/file-movements", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			fileHandler.CreateMovement(w, r)
			return
		}

		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	})

	http.HandleFunc("/file-movements/patient/", func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimPrefix(r.URL.Path, "/file-movements/patient/")

		if strings.HasSuffix(path, "/location") {
			idText := strings.TrimSuffix(path, "/location")

			patientID, err := strconv.Atoi(idText)
			if err != nil || patientID <= 0 {
				http.Error(w, "Invalid patient ID", http.StatusBadRequest)
				return
			}

			fileHandler.GetCurrentLocation(w, r, patientID)
			return
		}

		patientID, err := strconv.Atoi(path)
		if err != nil || patientID <= 0 {
			http.Error(w, "Invalid patient ID", http.StatusBadRequest)
			return
		}

		fileHandler.GetMovementsByPatientID(w, r, patientID)
	})

	http.HandleFunc("/file-movements/", func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimPrefix(r.URL.Path, "/file-movements/")

		if !strings.HasSuffix(path, "/receive") {
			http.Error(w, "Invalid file movement path", http.StatusBadRequest)
			return
		}

		idText := strings.TrimSuffix(path, "/receive")

		id, err := strconv.Atoi(idText)
		if err != nil || id <= 0 {
			http.Error(w, "Invalid movement ID", http.StatusBadRequest)
			return
		}

		if r.Method == http.MethodPut {
			fileHandler.ReceiveMovement(w, r, id)
			return
		}

		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	})

	http.HandleFunc("/staff", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			staffHandler.GetStaff(w, r)

		case http.MethodPost:
			staffHandler.CreateStaff(w, r)

		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	http.HandleFunc("/staff/search", staffHandler.SearchStaff)

	http.HandleFunc("/staff/{id}", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			staffHandler.GetStaffByID(w, r)

		case http.MethodPut:
			staffHandler.UpdateStaff(w, r)

		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	fmt.Println("Server running on http://localhost:8080")

	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}
