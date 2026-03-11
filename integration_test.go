package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"jiminihealth/internal"
)

// testServer wraps newServer with authMiddleware applied, matching production setup.
func testServer() http.Handler {
	return authMiddleware(newServer())
}

func TestCreateEncounter_Success(t *testing.T) {
	body := `{
		"patientId": "patient-123",
		"providerId": "provider-456",
		"encounterType": "initial_assessment",
		"clinicalData": {"notes": "first visit"}
	}`

	//Create encounter request
	req := httptest.NewRequest(http.MethodPost, "/encounters", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-API-Key", "dev-secret")

	rr := httptest.NewRecorder()
	srv := testServer()
	srv.ServeHTTP(rr, req)

	// Validate status code
	if rr.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", rr.Code, rr.Body.String())
	}

	// Confirm response looks like expected
	var response encounterResponse
	if err := json.NewDecoder(rr.Body).Decode(&response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if response.EncounterID == "" {
		t.Error("expected encounterId to be set")
	}

	// This check here is brittle because our "auth" is just a static map and could change, but for the purpose of this integration test I am okay with it
	// in production we would mock this portion out then test the mock success
	if response.Metadata.CreatedBy != "test_user" {
		t.Errorf("expected createdBy to be test_user, got %s", response.Metadata.CreatedBy)
	}

	// Confirm the encounter actually is in the store
	getReq := httptest.NewRequest(http.MethodGet, "/encounters/"+response.EncounterID, nil)
	getReq.Header.Set("X-API-Key", "dev-secret")

	getRR := httptest.NewRecorder()
	srv.ServeHTTP(getRR, getReq)

	if getRR.Code != http.StatusOK {
		t.Fatalf("expected 200 retrieving encounter, got %d", getRR.Code)
	}
}

func TestCreateEncounter_InvalidPayload(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{"missing all fields", `{}`},
		{"missing providerId and encounterType", `{"patientId": "patient-123"}`},
		{"not valid json", `not-json`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/encounters", bytes.NewBufferString(tt.body))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("X-API-Key", "dev-secret")

			rr := httptest.NewRecorder()
			testServer().ServeHTTP(rr, req)

			if rr.Code != http.StatusBadRequest {
				t.Fatalf("expected 400, got %d: %s", rr.Code, rr.Body.String())
			}
		})
	}
}

func TestAuditLog_onEncounterAccess(t *testing.T) {
	srv := testServer()

	// Create an encounter
	createBody := `{
		"patientId": "patient-audit",
		"providerId": "provider-audit",
		"encounterType": "treatment_session"
	}`
	createReq := httptest.NewRequest(http.MethodPost, "/encounters", bytes.NewBufferString(createBody))
	createReq.Header.Set("Content-Type", "application/json")
	createReq.Header.Set("X-API-Key", "dev-secret")

	createRR := httptest.NewRecorder()
	srv.ServeHTTP(createRR, createReq)

	var created encounterResponse
	err := json.NewDecoder(createRR.Body).Decode(&created)
	if err != nil {
		t.Fatalf("failed to decode created encounter: %v", err)
	}

	// Read the encounter — should produce a read audit event
	getReq := httptest.NewRequest(http.MethodGet, "/encounters/"+created.EncounterID, nil)
	getReq.Header.Set("X-API-Key", "dev-secret")
	srv.ServeHTTP(httptest.NewRecorder(), getReq)

	// Check audit log
	auditReq := httptest.NewRequest(http.MethodGet, "/audit/encounters", nil)
	auditReq.Header.Set("X-API-Key", "dev-secret")

	auditRR := httptest.NewRecorder()
	srv.ServeHTTP(auditRR, auditReq)

	var events []auditEventResponse
	err = json.NewDecoder(auditRR.Body).Decode(&events)
	if err != nil {
		t.Fatalf("failed to decode audit events: %v", err)
	}

	if len(events) != 2 {
		t.Fatalf("expected 2 audit events (create + read), got %d", len(events))
	}

	createFound := false
	readFound := false

	for _, e := range events {
		if e.Action == internal.AuditActionCreate {
			createFound = true
		}
		if e.Action == internal.AuditActionRead {
			readFound = true
		}
	}

	if !createFound {
		t.Fatal("expected CREATE audit event")
	}
	if !readFound {
		t.Fatal("expected READ audit event")
	}
}
