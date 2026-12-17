package main

import (
	"encoding/json"
	"net/http"
	"os"
	"strconv"
)

type Workshop struct {
	Name         string   `json:"name"`
	Date         string   `json:"date"`
	Presentator  string   `json:"presentator"`
	Participants []string `json:"participants"`
	SweaterScore int      `json:"sweaterScore"`
}

var workshop = Workshop{
	Name:         "ALM Workshop",
	Date:         "17/12/2026",
	Presentator:  "AE Consultants",
	Participants: []string{"John Doe", "Mary Little Lamb", "Chuck Norris", "Wout Slaets"},
	SweaterScore: 5,
}

func init() {
	workshop.SweaterScore = 5

	if v := os.Getenv("DEFAULT_SWEATERSCORE"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 1 && n <= 10 {
			workshop.SweaterScore = n
		}
	}
}

func getWorkshopHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	// Encode the struct to JSON and write it to the response
	json.NewEncoder(w).Encode(workshop)
}

func postWorkshopHandler(w http.ResponseWriter, r *http.Request) {
	// Decode the incoming JSON data into a new Workshop struct
	var newWorkshop Workshop
	err := json.NewDecoder(r.Body).Decode(&newWorkshop)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Invalid JSON data"))
		return
	}

	if newWorkshop.SweaterScore < 1 || newWorkshop.SweaterScore > 10 {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("sweaterScore must be between 1 and 10"))
		return
	}

	// Update the workshop details
	workshop = newWorkshop

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(workshop)
}

func WorkshopHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case "GET":
		getWorkshopHandler(w, r)
	case "POST":
		postWorkshopHandler(w, r)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
		w.Write([]byte("Method not allowed"))
	}
}
