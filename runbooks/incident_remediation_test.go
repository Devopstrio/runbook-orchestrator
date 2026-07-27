package runbooks

import (
	"testing"
	"github.com/Devopstrio/runbook-orchestrator/runner"
)

func TestExecuteRunbookSuccess(t *testing.T) {
	orch := NewOrchestrator()
	rb := &IncidentRunbook{
		ID:   "rb-high-cpu",
		Name: "Remediate High CPU Usage",
		Steps: []runner.RunbookStep{
			{ID: "step-1", Name: "Drain Nodes", Action: "k8s.node.drain", Target: "node-01"},
			{ID: "step-2", Name: "Restart Pods", Action: "k8s.pod.restart", Target: "deployment/api"},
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

func TestExecuteRunbookEmpty(t *testing.T) {
	orch := NewOrchestrator()
	_, err := orch.ExecuteRunbook(nil)
	if err == nil {
		t.Error("expected error for nil runbook, got nil")
	}
}
