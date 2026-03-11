package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"

	"jiminihealth/internal"
	"jiminihealth/internal/store"
)

type contextKey string

const actorKey contextKey = "actor"

func main() {
	s := store.NewStore()
	auditService := internal.NewAuditService(s)
	encounterService := internal.NewEncounterService(s, auditService)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /encounters", createEncounterHandler(encounterService))
	mux.HandleFunc("GET /encounters/{id}", getEncounterHandler(encounterService))
	mux.HandleFunc("GET /audit/encounters", listAuditEventsHandler(auditService))

	addr := ":8080"
	log.Printf("server listening on %s", addr)
	if err := http.ListenAndServe(addr, authMiddleware(mux)); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

// --- Auth Middleware ---
var validAPIKeys = map[string]string{
	"dev-secret":   "test_user",
	"prod-secret":  "mitch_user",
	"admin-secret": "admin_user",
}

// For the purpose of this exersize we are using a static "api keys" validated by middleware
func authMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := r.Header.Get("X-API-Key")
		if _, exists := validAPIKeys[key]; !exists {
			writeError(w, http.StatusUnauthorized, "unauthorized")
			return
		}
		ctx := context.WithValue(r.Context(), actorKey, validAPIKeys[key])
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// --- Handlers ---

type createEncounterRequest struct {
	PatientID     string                 `json:"patientId"`
	ProviderID    string                 `json:"providerId"`
	EncounterDate time.Time              `json:"encounterDate"`
	EncounterType internal.EncounterType `json:"encounterType"`
	ClinicalData  internal.ClinicalData  `json:"clinicalData"`
}

func createEncounterHandler(svc *internal.EncounterService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req createEncounterRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid request body")
			return
		}

		if req.PatientID == "" || req.ProviderID == "" || req.EncounterType == "" {
			writeError(w, http.StatusBadRequest, "patientId, providerId, and encounterType are required")
			return
		}

		actor := r.Context().Value(actorKey).(string)
		encounter, err := svc.CreateEncounter(internal.CreateEncounterInput{
			PatientID:     req.PatientID,
			ProviderID:    req.ProviderID,
			EncounterDate: req.EncounterDate,
			EncounterType: req.EncounterType,
			ClinicalData:  req.ClinicalData,
			CreatedBy:     actor,
		})
		if err != nil {
			writeError(w, http.StatusInternalServerError, "failed to create encounter")
			return
		}

		writeJSON(w, http.StatusCreated, encounter)
	}
}

func getEncounterHandler(svc *internal.EncounterService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		encounterID := r.PathValue("id")
		actor := r.Context().Value(actorKey).(string)

		encounter, err := svc.GetEncounter(encounterID, actor)
		if err != nil {
			var notFound *store.EncounterNotFoundError
			if errors.As(err, &notFound) {
				writeError(w, http.StatusNotFound, "encounter not found")
				return
			}
			writeError(w, http.StatusInternalServerError, "failed to retrieve encounter")
			return
		}

		writeJSON(w, http.StatusOK, encounter)
	}
}

func listAuditEventsHandler(svc *internal.AuditService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, svc.ListAuditEvents())
	}
}

// --- Helpers ---

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
