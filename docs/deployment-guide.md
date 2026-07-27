# Developer & Integration Guide: Runbook Orchestrator

This guide outlines installation, Golang compilation, CLI runbook execution, and testing.

## 1. Installation

```bash
git clone https://github.com/Devopstrio/runbook-orchestrator.git
cd runbook-orchestrator

# Build Go CLI binary
go build -o runbook-cli main.go
```

## 2. Triggering Automated Runbooks

```bash
./runbook-cli
```

## 3. Running Go Unit Test Suite

```bash
go test -v ./...
```
