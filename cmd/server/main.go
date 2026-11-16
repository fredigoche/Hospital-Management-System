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

		switch r.Method {
		case http.MethodGet:
			patientHandler.GetPatientByID(w, r, id)

		case http.MethodPut:
			patientHandler.UpdatePatient(w, r, id)

		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	http.HandleFunc("/patients", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			patientHandler.CreatePatient(w, r)

		case http.MethodGet:
			patientHandler.GetPatients(w, r)

		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	http.HandleFunc("/file-movements", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		fileHandler.CreateMovement(w, r)
	})

	http.HandleFunc("/file-movements/", func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimPrefix(r.URL.Path, "/file-movements/")

		var action string

		if strings.HasSuffix(path, "/receive") {
			action = "receive"
		} else if strings.HasSuffix(path, "/cancel") {
			action = "cancel"
		} else if strings.HasSuffix(path, "/location") {
			patientPath := strings.TrimSuffix(path, "/location")
			patientIDText := strings.TrimPrefix(patientPath, "patient/")

			if patientPath == path || !strings.HasPrefix(patientPath, "patient/") {
				http.Error(w, "Invalid patient location path", http.StatusBadRequest)
				return
			}

			patientID, err := strconv.Atoi(patientIDText)
			if err != nil || patientID <= 0 {
				http.Error(w, "Invalid patient ID", http.StatusBadRequest)
				return
			}

			if r.Method != http.MethodGet {
				http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
				return
			}

			fileHandler.GetCurrentLocation(w, r, patientID)
			return

		} else if strings.HasPrefix(path, "patient/") {
			patientIDText := strings.TrimPrefix(path, "patient/")

			patientID, err := strconv.Atoi(patientIDText)
			if err != nil || patientID <= 0 {
				http.Error(w, "Invalid patient ID", http.StatusBadRequest)
				return
			}

			if r.Method != http.MethodGet {
				http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
				return
			}

			fileHandler.GetMovementsByPatientID(w, r, patientID)
			return

		} else {
			http.Error(w, "Invalid file movement path", http.StatusBadRequest)
			return
		}

		idText := strings.TrimSuffix(path, "/"+action)

		id, err := strconv.Atoi(idText)
		if err != nil || id <= 0 {
			http.Error(w, "Invalid movement ID", http.StatusBadRequest)
			return
		}

		if r.Method != http.MethodPut {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		switch action {
		case "receive":
			fileHandler.ReceiveMovement(w, r, id)

		case "cancel":
			fileHandler.CancelMovement(w, r, id)
		}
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
