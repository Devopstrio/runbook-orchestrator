package main

import (
	"fmt"
	"os"

	"github.com/Devopstrio/runbook-orchestrator/runbooks"
	"github.com/Devopstrio/runbook-orchestrator/runner"
)

func main() {
	fmt.Println("==================================================")
	fmt.Println("  Devopstrio SRE Runbook Orchestrator Engine")
	fmt.Println("==================================================")

	orch := runbooks.NewOrchestrator()
	rb := &runbooks.IncidentRunbook{
		ID:   "rb-k8s-remediation",
		Name: "Kubernetes Incident Remediation Workflow",
		Steps: []runner.RunbookStep{
			{ID: "step-1", Name: "Cordon Node", Action: "k8s.node.cordon", Target: "node-us-east-1a"},
			{ID: "step-2", Name: "Restart Deployment", Action: "k8s.deployment.restart", Target: "apps/payment-gateway"},
		},
	}

	fmt.Printf("[1/2] Triggering Runbook: %s (%s)\n", rb.Name, rb.ID)

	status, err := orch.ExecuteRunbook(rb)
	if err != nil {
		fmt.Printf("[2/2] Runbook Orchestration Failed: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("[2/2] Orchestration Status: %s\n", status)
	fmt.Println("--------------------------------------------------")
	fmt.Println("SUCCESS: Automated SRE Remediation Completed!")
}
