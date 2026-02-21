# Deployment Guide

## Prerequisites
- Docker & Docker Compose
- Terraform (for Cloud Provisioning)
- GCP Account (if deploying to cloud)

## Local Deployment (Docker Compose)
1. Ensure Docker is running.
2. Build and run containers:
   ```bash
   docker-compose up --build -d
   ```
3. Application will be available at `http://localhost:8080`.
4. Database (Postgres) available at `localhost:5432`.

## Cloud Deployment (Terraform)
1. Navigate to `infrastructure/`.
2. Initialize Terraform:
   ```bash
   terraform init
   ```
3. Plan deployment:
   ```bash
   terraform plan
   ```
4. Apply:
   ```bash
   terraform apply
   ```

## Environment Variables
- `PORT`: Server port (default 8080)
- `DB_HOST`: Postgres Host
- `DB_USER`: Postgres User
- `DB_PASS`: Postgres Password
- `JWT_SECRET`: Secret key for token generation
