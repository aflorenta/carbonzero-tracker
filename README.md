# CarbonZero Tracker

Application de suivi d'empreinte carbone personnelle.

## Architecture

Le projet suit une structure monorepo organisée comme suit :

- **backend/** : Application Go utilisant Gin Framework et une architecture hexagonale (Clean Architecture).
- **frontend-web/** : Application Vue.js 3 + TypeScript.
- **mobile-app/** : Application Flutter (Cross-platform).
- **infrastructure/** : Scripts Terraform et Docker pour le déploiement sur GCP.
- **docs/** : Documentation projet.

## Prérequis

- **Go** >= 1.21
- **Node.js** >= 18
- **Flutter** >= 3.0
- **Docker** & **Docker Compose**
- **Terraform**

## Installation

### Backend
\`\`\`bash
cd backend
go mod download
go run cmd/api/main.go
\`\`\`

### Frontend
\`\`\`bash
cd frontend-web
npm install
npm run dev
\`\`\`

### Mobile
\`\`\`bash
cd mobile-app
flutter pub get
flutter run
\`\`\`

## Qualité et CI/CD

Le projet utilise SonarQube pour l'analyse statique et GitHub Actions (ou équivalent) pour le CI/CD.
Les règles de linting sont strictes pour assurer la sécurité et la maintenabilité.
