# Runbook Orchestrator Architecture

The **Runbook Orchestrator** is an automated SRE incident remediation engine written in **Golang (Go)**.

![Runbook Orchestrator Architecture](images/architecture_diagram.jpg)

## Component Sequence Diagram

```mermaid
flowchart TD
    Alert[PagerDuty / Prometheus Alert] -->|1. Trigger Runbook| Orchestrator[Runbook Orchestrator Engine]
    Orchestrator -->|2. Dispatch Step| Runner[Step Runner Module]
    Runner --> IsStepSuccess{Is Execution Successful?}
    IsStepSuccess -- Step Failed --> Error[Halt Runbook & Alert SRE On-Call]
    IsStepSuccess -- Step Completed --> NextStep[Process Next Runbook Action Step]
    NextStep -->|3. All Actions Resolved| Closed[Incident Auto-Remediated & Closed]
```

## Core Engine Modules

1. **Runbook Orchestrator (`runbooks/incident_remediation.go`)**
   - Coordinates end-to-end incident remediation workflows and step dependencies.

2. **Step Runner (`runner/step_runner.go`)**
   - Executes individual Kubernetes/Cloud remediation actions and logs output metrics.

3. **CLI Interface (`main.go`)**
   - Command-line entrypoint (`runbook-cli`) for triggering incident runbooks.
