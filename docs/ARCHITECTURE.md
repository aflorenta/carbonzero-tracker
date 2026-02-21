# Architecture Documentation - CarbonZero Tracker

## Overview
CarbonZero Tracker is built using **Hexagonal Architecture (Ports & Adapters)** to decouple core business logic from external concerns like databases, UIs, and frameworks.

## Layers

### 1. Domain Layer (`internal/core/domain`)
- Contains Enterprise Business Rules.
- **Entities**: `CarbonActivity`
- **Invariants**: Validations for distance, co2 checks.
- Zero dependencies on outer layers.

### 2. Application Layer (`internal/core/services`)
- Contains Application Business Rules (Use Cases).
- **Services**: `RecordActivityUseCase`
- Orchestrates Domain Objects and Ports.
- **Dependencies**: Depends only on Domain and Ports interfaces.

### 3. Ports (`internal/core/ports`)
- Interfaces defining how the core interacts with the outside world.
- `ActivityRepository` (Output Port)
- `CarbonCalculator` (Output Port)
- `EventBus` (Output Port)

### 4. Adapters Layer (`internal/adapters`)
- Implementations of Ports.
- **Primary Adapters (Driving)**: `ActivityHandler` (REST API via Gin).
- **Secondary Adapters (Driven)**: `PostgresActivityRepository` (Database), `BasicCarbonCalculator` (Logic/External Service).

## Diagram
```mermaid
graph TD
    subgraph "Core Domain"
        D[Entities]
    end
    subgraph "Application"
        UC[Use Cases] --> D
        UC --> P[Ports Interface]
    end
    subgraph "Adapters"
        H[Gin Handler] --> UC
        R[Postgres Repo] -.-> P
        C[Calculator] -.-> P
    end
```
