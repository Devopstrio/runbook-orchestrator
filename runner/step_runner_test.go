package runner

import (
	"testing"
	"time"
)

func TestExecuteStepSuccess(t *testing.T) {
	sr := NewStepRunner()
	step := RunbookStep{
		ID:      "step-restart-service",
		Name:    "Restart Web Service",
		Action:  "service.restart",
		Target:  "web-api-cluster",
		Timeout: 5 * time.Second,
	}

	res, err := sr.ExecuteStep(step)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if res.Status != "COMPLETED" {
		t.Errorf("expected status COMPLETED, got %s", res.Status)
	}

	if res.StepID != "step-restart-service" {
		t.Errorf("expected step ID 'step-restart-service', got %s", res.StepID)
	}
}

func TestExecuteStepInvalid(t *testing.T) {
	sr := NewStepRunner()
	step := RunbookStep{ID: ""}

	_, err := sr.ExecuteStep(step)
	if err == nil {
		t.Error("expected error for invalid step, got nil")
	}
}
