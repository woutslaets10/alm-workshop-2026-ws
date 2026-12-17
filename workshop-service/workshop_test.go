package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPostWorkshopSweaterScore(t *testing.T) {
	cases := []struct {
		name string
		body string
		want int
	}{
		{"lowest valid score", `{"name":"x","sweaterScore":1}`, http.StatusOK},
		{"highest valid score", `{"name":"x","sweaterScore":10}`, http.StatusOK},
		{"score too low", `{"name":"x","sweaterScore":0}`, http.StatusBadRequest},
		{"score too high", `{"name":"x","sweaterScore":11}`, http.StatusBadRequest},
		{"invalid JSON", `{"name":`, http.StatusBadRequest},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/workshop", strings.NewReader(c.body))
			rec := httptest.NewRecorder()

			WorkshopHandler(rec, req)

			if rec.Code != c.want {
				t.Errorf("got status %d, want %d (body: %s)", rec.Code, c.want, rec.Body.String())
			}
		})
	}
}

func TestGetWorkshop(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/workshop", nil)
	rec := httptest.NewRecorder()

	WorkshopHandler(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("got status %d, want %d", rec.Code, http.StatusOK)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("got Content-Type %q, want application/json", got)
	}
}

func TestUnsupportedMethod(t *testing.T) {
	req := httptest.NewRequest(http.MethodDelete, "/workshop", nil)
	rec := httptest.NewRecorder()

	WorkshopHandler(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("got status %d, want %d", rec.Code, http.StatusMethodNotAllowed)
	}
}
