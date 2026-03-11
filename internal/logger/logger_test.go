package logger_test

import (
	"bytes"
	"io"
	"strings"
	"testing"

	"jiminihealth/internal/logger"
)

type recordWithPHI struct {
	PatientID  string `phi:"true"`
	ProviderID string
}

type recordWithoutPHI struct {
	ProviderID string
	Specialty  string
}

func TestInfoWithObject_RedactsPHIFields(t *testing.T) {
	var buf bytes.Buffer
	var w io.Writer = &buf
	l := logger.NewLogger(&w)

	l.InfoWithObject("encounter created", recordWithPHI{
		PatientID:  "patient-123",
		ProviderID: "provider-456",
	})

	output := buf.String()
	if strings.Contains(output, "patient-123") {
		t.Error("log output must not contain raw patient ID")
	}
	if !strings.Contains(output, "[REDACTED]") {
		t.Error("expected [REDACTED] in log output")
	}
	if !strings.Contains(output, "provider-456") {
		t.Error("expected non-PHI field to appear in log output")
	}
}

func TestInfoWithObject_SkipsRedactionForNonPHIFields(t *testing.T) {
	var buf bytes.Buffer
	var w io.Writer = &buf
	l := logger.NewLogger(&w)

	l.InfoWithObject("provider loaded", recordWithoutPHI{
		ProviderID: "provider-456",
		Specialty:  "therapy",
	})

	output := buf.String()
	if strings.Contains(output, "[REDACTED]") {
		t.Error("expected no redaction for struct with no phi tags")
	}
	if !strings.Contains(output, "provider-456") || !strings.Contains(output, "therapy") {
		t.Error("expected all fields to appear in log output")
	}
}
