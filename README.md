<div align="center">

<img src="https://raw.githubusercontent.com/Devopstrio/.github/main/assets/Browser_logo.png" height="90" alt="Devopstrio Logo" />

# runbook-orchestrator

### Automated SRE Incident Remediation & Runbook Orchestration Engine

[![Build Status](https://img.shields.io/badge/Build-Passing-brightgreen?style=flat-square)](https://devopstrio.co.uk)
[![Go Version](https://img.shields.io/badge/Go-1.22%2B-00ADD8.svg?style=flat-square)](https://go.dev)
[![SRE Orchestration](https://img.shields.io/badge/SRE-Auto_Remediation-FF5722?style=flat-square)](https://devopstrio.co.uk)

</div>

---

## ⚡ Technical Overview & Engine Scope

The **Runbook Orchestrator** is an automated SRE incident remediation engine written in **pure Golang (Go)**.

It ingests monitoring alerts (PagerDuty, Prometheus, Datadog), matches alert signatures to defined incident runbooks, and executes multi-step self-healing remediation tasks across Kubernetes clusters and cloud infrastructure.

![Runbook Orchestrator Architecture](docs/images/architecture_diagram.jpg)

---

## 🔄 Orchestration Sequence Flow

```mermaid
flowchart TD
    Alert[PagerDuty / Prometheus Alert] -->|1. Trigger Runbook| Orchestrator[Runbook Orchestrator Engine]
    Orchestrator -->|2. Dispatch Step| Runner[Step Runner Module]
    Runner --> IsStepSuccess{Is Execution Successful?}
    IsStepSuccess -- Step Failed --> Error[Halt Runbook & Alert SRE On-Call]
    IsStepSuccess -- Step Completed --> NextStep[Process Next Runbook Action Step]
    NextStep -->|3. All Actions Resolved| Closed[Incident Auto-Remediated & Closed]
```

---

## 📂 Repository Directory Layout

```
runbook-orchestrator/
├── .github/
│   └── workflows/
│       └── runbook-ci.yml       # Go CI test pipeline
├── docs/
│   ├── ARCHITECTURE.md          # Architectural specification document
│   ├── deployment-guide.md      # Integration & CLI manual
│   └── images/
│       └── architecture_diagram.jpg # Visual blueprint diagram
├── go.mod                       # Go module manifest
├── go.sum                       # Tracked checksum lockfile
├── main.go                      # Go CLI entrypoint (runbook-cli)
├── main_test.go                 # Integration test suite
├── runbooks/
│   ├── incident_remediation.go  # Runbook orchestrator logic
│   └── incident_remediation_test.go # Unit tests for runbooks
├── runner/
│   ├── step_runner.go           # Asynchronous step runner
│   └── step_runner_test.go      # Unit tests for step runner
├── .gitignore                   # Git ignore file
└── README.md                    # Engine documentation
```

---

## 🚀 Quick Start Guide

### 1. Installation & Binary Compilation

```bash
# Clone repository
git clone https://github.com/Devopstrio/runbook-orchestrator.git
cd runbook-orchestrator

# Build Go binary
go build -o runbook-cli main.go
```

### 2. Execute Runbook Orchestrator

```bash
./runbook-cli
```

### 3. Run Native Go Test Suite

```bash
go test -v ./...
```

<div align="center">

<sub>&copy; 2026 Devopstrio &mdash; Engineering Uninterrupted Global Workforce Productivity.</sub>

</div>
