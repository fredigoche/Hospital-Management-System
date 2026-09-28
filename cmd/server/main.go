package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"

	"hospitai-system/internal/database"
	"hospitai-system/internal/patients"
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

	fmt.Println("connected to PostgreSQL successfully")

	patientRepository := patients.NewRepository(db)
	patientService := patients.NewService(patientRepository)
	patientHandler := patients.NewHandler(patientService)

	http.HandleFunc("/patients/search", func(w http.ResponseWriter, r *http.Request) {
		patientHandler.SearchPatients(w, r)
	})

	http.HandleFunc("/patients/", func(w http.ResponseWriter, r *http.Request) {
		idText := strings.TrimPrefix(r.URL.Path, "/patients/")

		id, err := strconv.Atoi(idText)
		if err != nil {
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

	fmt.Println("Server running on http://localhost:8080")

	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}
