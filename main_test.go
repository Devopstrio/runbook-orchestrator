package main

import (
	"testing"
	"github.com/Devopstrio/runbook-orchestrator/runbooks"
	"github.com/Devopstrio/runbook-orchestrator/runner"
)

func TestMainOrchestrationPipeline(t *testing.T) {
	orch := runbooks.NewOrchestrator()
	rb := &runbooks.IncidentRunbook{
		ID:   "rb-integration-test",
		Name: "Test Runbook Pipeline",
		Steps: []runner.RunbookStep{
			{ID: "step-test", Name: "Test Action", Action: "test.action", Target: "test-target"},
		},
	}

	status, err := orch.ExecuteRunbook(rb)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if status != "SUCCESS" {
		t.Errorf("expected status SUCCESS, got %s", status)
	}
}
