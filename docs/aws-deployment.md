# AWS Deployment Notes

## Frontend

Build the React application and upload the generated static assets to S3.

```powershell
npm run build
aws s3 sync dist s3://YOUR_BUCKET_NAME --delete
```

CloudFront should point to the S3 bucket origin. Use ACM for HTTPS certificates and Route 53 for DNS.

## Backend

Initial target:

- Build a Docker image for the Go backend.
- Push it to ECR.
- Run it on ECS Fargate.
- Put an ALB in front of the service.

## AI Service

Initial target:

- Build a Docker image for the Python AI service.
- Push it to ECR.
- Run it as a separate ECS Fargate service.
- Keep model provider API keys in Secrets Manager.

## Database

Use RDS PostgreSQL for:

- Users
- Watchlists
- Alerts
- Reports
- Audit logs

