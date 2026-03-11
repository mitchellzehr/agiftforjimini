package main

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"

	"jiminihealth/internal"
	"jiminihealth/internal/store"
	"jiminihealth/internal/logger"
)

func main() {
	addr := ":8080"
	log.Printf("server listening on %s", addr)
	server := newServer()
	if err := http.ListenAndServe(addr, authMiddleware(server)); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

func newServer() http.Handler {
	logger := logger.NewLogger(nil)
	s := store.NewStore()
	auditService := internal.NewAuditService(s)
	encounterService := internal.NewEncounterService(s, auditService, logger)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /encounters", createEncounterHandler(encounterService))
	mux.HandleFunc("GET /encounters/{id}", getEncounterHandler(encounterService))
	mux.HandleFunc("GET /audit/encounters", listAuditEventsHandler(auditService))
	return mux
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
		ctx := internal.WithActor(r.Context(), validAPIKeys[key])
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

type encounterResponse struct {
	EncounterID   string                 `json:"encounterId"`
	ProviderID    string                 `json:"providerId"`
	EncounterDate time.Time              `json:"encounterDate"`
	EncounterType internal.EncounterType `json:"encounterType"`
	ClinicalData  internal.ClinicalData  `json:"clinicalData"`
	Metadata      metadataResponse       `json:"metadata"`
}

type metadataResponse struct {
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
	CreatedBy string    `json:"createdBy"`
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

		encounter, err := svc.CreateEncounter(r.Context(), internal.CreateEncounterInput{
			PatientID:     req.PatientID,
			ProviderID:    req.ProviderID,
			EncounterDate: req.EncounterDate,
			EncounterType: req.EncounterType,
			ClinicalData:  req.ClinicalData,
		})
		if err != nil {
			writeError(w, http.StatusInternalServerError, "failed to create encounter")
			return
		}

		writeJSON(w, http.StatusCreated, toEncounterResponse(encounter))
	}
}

func getEncounterHandler(svc *internal.EncounterService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		encounterID := r.PathValue("id")

		encounter, err := svc.GetEncounter(r.Context(), encounterID)
		if err != nil {
			var notFound *store.EncounterNotFoundError
			if errors.As(err, &notFound) {
				writeError(w, http.StatusNotFound, "encounter not found")
				return
			}
			writeError(w, http.StatusInternalServerError, "failed to retrieve encounter")
			return
		}

		writeJSON(w, http.StatusOK, toEncounterResponse(encounter))
	}
}

type auditEventResponse struct {
	EventID     string               `json:"eventId"`
	Actor       string               `json:"actor"`
	Action      internal.AuditAction `json:"action"`
	EncounterID string               `json:"encounterId"`
	Timestamp   time.Time            `json:"timestamp"`
}

func listAuditEventsHandler(svc *internal.AuditService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := r.URL.Query().Get("start")
		end := r.URL.Query().Get("end")

		events := svc.ListEvents(r.Context(), start, end)
		response := make([]auditEventResponse, len(events))
		for i, e := range events {
			response[i] = toAuditEventResponse(e)
		}
		writeJSON(w, http.StatusOK, response)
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

func toEncounterResponse(e internal.Encounter) encounterResponse {
	return encounterResponse{
		EncounterID:   e.EncounterID,
		ProviderID:    e.ProviderID,
		EncounterDate: e.EncounterDate,
		EncounterType: e.EncounterType,
		ClinicalData:  e.ClinicalData,
		Metadata: metadataResponse{
			CreatedAt: e.Metadata.CreatedAt,
			UpdatedAt: e.Metadata.UpdatedAt,
			CreatedBy: e.Metadata.CreatedBy,
		},
	}
}

func toAuditEventResponse(e internal.AuditEvent) auditEventResponse {
	return auditEventResponse{
		EventID:     e.EventID,
		Actor:       e.Actor,
		Action:      e.Action,
		EncounterID: e.EncounterID,
		Timestamp:   e.Timestamp,
	}
}
