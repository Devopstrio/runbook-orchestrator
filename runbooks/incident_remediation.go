package runbooks

import (
	"fmt"
	"github.com/Devopstrio/runbook-orchestrator/runner"
)

// IncidentRunbook represents a workflow of automated remediation steps
type IncidentRunbook struct {
	ID    string
	Name  string
	Steps []runner.RunbookStep
}

// RunbookOrchestrator coordinates runbook execution workflows
type RunbookOrchestrator struct {
	stepRunner *runner.StepRunner
}

// NewOrchestrator creates a new RunbookOrchestrator instance
func NewOrchestrator() *RunbookOrchestrator {
	return &RunbookOrchestrator{
		stepRunner: runner.NewStepRunner(),
	}
}

// ExecuteRunbook runs an entire SRE incident runbook
func (ro *RunbookOrchestrator) ExecuteRunbook(rb *IncidentRunbook) (string, error) {
	if rb == nil || len(rb.Steps) == 0 {
		return "FAILED", fmt.Errorf("runbook cannot be empty")
	}

	for _, step := range rb.Steps {
		res, err := ro.stepRunner.ExecuteStep(step)
		if err != nil || res.Status != "COMPLETED" {
			return "FAILED", fmt.Errorf("step %s failed: %v", step.ID, err)
		}
	}

	return "SUCCESS", nil
}
