---
name: Domain Rules
description: Architektur-Regeln für das Go-Backend von metric-neo: DDD-Layering (domain/application/infrastructure), Result[T]-Pattern, Snapshot-Pattern, Value Objects, Tests — gilt auch für neue Features wie den Balistik-Rechner
---

# Domain-Regeln (metric-neo Go-Backend)

## Layering (strikt, unter `software/internal/`)
1. **`domain/`** — framework-agnostisch, keine Imports von application/infrastructure/wails
   - `domain/entities/` — Aggregates/Entities (Pointer-Receiver, UUID via google/uuid)
   - `domain/valueobjects/` — Value Objects (Velocity, Mass, Energy, Length, Temperature …) mit `NewX()`-Validierung, Value-Receiver, `MarshalJSON`/`UnmarshalJSON`
   - **Neu:** `domain/ballistics/` für den Balistik-Rechner (reine Physik, keine I/O)
2. **`application/`** — Services + DTOs, `Result[T]{Success, Data, Error}` (`result.go`), nie rohe Errors über die Wails-Grenze
3. **`infrastructure/`** — Persistence (JSON-Repos), Chrono (RS232), externe Treiber

## Patterns
- **Snapshot-Pattern (ADR 003):** Sessions speichern Deep Copies (`CopyProfile`, `CopyProjectile`) — historische Daten dürfen sich nicht ändern
- **Result[T]:** `OK(data)` / `Fail(err)` / `FailWithMessage(msg)` — siehe `application/result.go`
- **Wails-Bindings** nur in `app.go` (package main) als schlanke Delegation an Services; jede Methode prüft `service == nil` → `FailWithMessage("Services not initialized - setup not completed")`
- **Validierung in Value Objects**, nicht in Services

## Tests
- Jeder Domain-/Service-Code hat `_test.go` nebenan (`go test ./...` muss grün sein — Quality Gate)
- Semantik-Entscheidung (aktuell): **Velocity 0 m/s ist gültig** = Fehlmessung/kein Schuss; nur < 0 oder > MaxVelocityMPS ist invalid

## Neuerungen (z. B. Balistik-Rechner)
- Domain-Code zuerst + Tests, dann Application-Service + DTO, dann Wails-Binding in `app.go`, dann `wails3 generate module`, dann Frontend-View
- ADR in `docs/adr/` anlegen, wenn Architektur entschieden wird (siehe ADR 004 Balistik)
