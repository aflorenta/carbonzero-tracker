# Contributing to CarbonZero Tracker

## Getting Started
1. Clone the repository.
2. Install dependencies:
   - Go: `go mod download` inside `backend/`
   - Vue: `npm install` inside `frontend-web/`
   - Flutter: `flutter pub get` inside `mobile-app/`

## Code Style
- **Go**: Standard `gofmt`. Run `golangci-lint` before pushing.
- **TypeScript**: ESLint + Prettier. Run `npm run lint`.
- **Flutter**: `flutter analyze`.

## Testing
- **Backend**: `go test ./...`
- **Frontend**: `npm run test:unit`

## Pull Request Process
1. Create a feature branch `feature/foo`.
2. Commit changes following conventional commits (e.g., `feat: add new activity type`).
3. Ensure CI passes.
4. Open PR for review.
