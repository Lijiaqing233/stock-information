# Finance AI Agent

An AWS-oriented full-stack practice project for financial insurance and stock market analysis.

## Architecture Overview

```mermaid
flowchart LR
  User["User / Analyst"] --> Frontend["React Frontend<br/>Vite + TypeScript"]
  Frontend --> CDN["AWS CloudFront"]
  CDN --> S3["AWS S3<br/>Static Website"]
  Frontend --> API["Go Backend API<br/>DDD Application Layer"]
  API --> Market["Market Domain<br/>Quotes / Candles / Indicators"]
  API --> Watchlist["Watchlist Domain"]
  API --> Reports["Report Domain"]
  API --> Alerts["Alert Domain"]
  API --> AIProxy["AI Application Service"]
  AIProxy --> PythonAI["Python AI Service<br/>LLM / Agent Orchestration"]
  PythonAI --> LLM["LLM Provider<br/>OpenAI / Bedrock"]
  API --> DB["PostgreSQL / RDS"]
  API --> Cache["Redis / ElastiCache"]
  API --> Queue["SQS / EventBridge"]
```

This project is intentionally split into three runtime surfaces:

- `frontend`: browser UI for market dashboards, stock details, watchlists, alerts, and AI reports.
- `backend`: primary Golang service for business logic, DDD use cases, API contracts, persistence, and AWS integration.
- `ai-service`: Python boundary for LLM calls, agent workflows, prompt orchestration, and future RAG/report generation.

The core rule is simple: Go owns business correctness; Python owns AI orchestration; the frontend owns interaction and visualization.

## Stack

- Frontend: React + TypeScript + Vite
- Backend: Golang API service
- AI service: Python FastAPI-style service boundary
- Cloud target: AWS S3 + CloudFront for frontend, ECS Fargate or Lambda/ECS for services, RDS PostgreSQL for persistence
- Architecture: TDD + DDD

## Local Services

```text
frontend:   http://localhost:5173
backend:    http://localhost:8080
ai-service: http://localhost:8000
```

## Project Layout

```text
finance-ai-agent/
  frontend/
  backend/
  ai-service/
  infra/
  docs/
```

Backend DDD layout:

```text
backend/
  cmd/api/
  internal/domain/
  internal/application/
  internal/interfaces/
```

## First MVP

- Market overview dashboard
- Watchlist
- Stock detail with mock candles
- AI-generated market summary
- Go backend as the main API layer
- Python service reserved for LLM and agent orchestration

## Run Backend

```powershell
cd backend
$env:GOCACHE="$(Resolve-Path ..)\.gocache"
go run ./cmd/api
```

If background execution of `go run` is unstable in the local shell, build and run the binary:

```powershell
cd backend
$env:GOCACHE="$(Resolve-Path ..)\.gocache"
go build -o ..\bin\backend-api.exe ./cmd/api
..\bin\backend-api.exe
```

## Run AI Service

```powershell
cd ai-service
python -m app.main
```

## Run Frontend

Install dependencies first:

```powershell
cd frontend
npm install
npm run dev
```

## MVP API Checks

```powershell
Invoke-RestMethod http://localhost:8080/health
Invoke-RestMethod http://localhost:8080/api/v1/markets/overview
Invoke-RestMethod http://localhost:8000/health
```

## Run Tests

```powershell
cd backend
$env:GOCACHE="$(Resolve-Path ..)\.gocache"
go test ./...
```

## Current Implementation Status

- Backend uses only the Go standard library for the first scaffold.
- AI service uses the Python standard library for the first scaffold, while `requirements.txt` reserves the future FastAPI direction.
- Frontend is a Vite React app and needs `npm install` before it can run.
