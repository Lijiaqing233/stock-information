# Architecture

## Goal

Build a cloud-native AI analyst application for financial insurance and stock market analysis.

The system separates core business logic from LLM orchestration:

- Go owns API routing, data validation, user state, market data, indicators, and report task lifecycle.
- Python owns LLM calls, prompt orchestration, and agent workflows.
- The frontend owns visualization and user workflows.

## Request Flow

```text
Frontend
  -> Go Backend
    -> Market data adapter
    -> Indicator service
    -> Python AI service
      -> LLM provider
```

## Backend DDD Layout

```text
backend/
  cmd/api
  internal/domain
  internal/application
  internal/interfaces
```

The first scaffold already follows this direction for `market` and `analysis`.

## AWS Deployment Direction

- Frontend: S3 static hosting + CloudFront + ACM + Route 53
- Backend: ECS Fargate behind ALB or API Gateway
- AI service: ECS Fargate initially; Lambda can be used for small async jobs
- Database: RDS PostgreSQL
- Cache: ElastiCache Redis
- Scheduling: EventBridge
- Async jobs: SQS
- Secrets: Secrets Manager
- Logs: CloudWatch

## Financial Safety Rules

- Separate market facts from AI interpretation.
- Avoid direct investment advice.
- Add visible risk disclosure near AI outputs.
- Log source data used for generated reports.
- Do not expose provider keys to the frontend.
