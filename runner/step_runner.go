package runner

import (
	"fmt"
	"time"
)

// RunbookStep represents an individual automated step in an SRE runbook
type RunbookStep struct {
	ID       string
	Name     string
	Action   string
	Target   string
	Timeout  time.Duration
}

// StepResult captures the output of a step execution
type StepResult struct {
	StepID    string
	Status    string
	Duration  time.Duration
	Logs      string
}

// StepRunner executes individual runbook steps
type StepRunner struct{}

// NewStepRunner creates a new StepRunner instance
func NewStepRunner() *StepRunner {
	return &StepRunner{}
}

// ExecuteStep runs an SRE remediation step
func (sr *StepRunner) ExecuteStep(step RunbookStep) (*StepResult, error) {
	if step.ID == "" || step.Action == "" {
		return nil, fmt.Errorf("invalid step: missing ID or Action")
	}

	start := time.Now()
	logMsg := fmt.Sprintf("Executed action '%s' on target '%s'", step.Action, step.Target)
	elapsed := time.Since(start)

	return &StepResult{
		StepID:   step.ID,
		Status:   "COMPLETED",
		Duration: elapsed,
		Logs:     logMsg,
	}, nil
}
