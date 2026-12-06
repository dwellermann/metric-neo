# Metric Neo — Roadmap

This document tracks the full development history and future plans of Metric Neo.

---

## ✅ Phase 1: Conception
- [x] Requirements Analysis (High Assurance / Offline)
- [x] Technology Selection (Go / Wails / Vue.js)
- [x] Domain Modeling

## ✅ Phase 2: Architecture
- [x] System Context & Container Diagrams
- [x] Architecture Decision Records (ADRs) — see [`/docs/adr`](./adr)
- [x] Security Strategy (Air-Gap / Linux First)

## ✅ Phase 3: Backend Foundation
- [x] Domain Layer (Framework-Agnostic)
  - [x] Core Entities & Value Objects (Shot, Session, Projectile)
  - [x] Ballistic Calculations (Velocity / Energy)
  - [x] Unit Tests for Domain Logic
- [x] Persistence Layer
  - [x] JSON Repository Implementation
  - [x] Snapshot Pattern (Deep Copy for Audit Trail)
- [x] Framework Integration
  - [x] Initialize Wails Project Structure
  - [x] Application Service Layer (Domain ↔ UI Bridge)

## ✅ Phase 4: UI & Hardware Integration
- [x] Frontend Foundation (Vue.js + Naive-UI)
  - [x] Session Management UI
  - [x] Shot Data Visualization
- [x] Hardware Integration
  - [x] RS232 Serial Driver (LMBR Protocol)
  - [x] Auto-Discovery & Error Handling
- [x] First Alpha Release (v0.1.0-alpha)

## 🔄 Phase 5: CI/CD & Automation
- [x] GitHub Actions: Windows, Ubuntu 24.04+, Fedora, Arch Linux
- [x] Automated Release Pipeline (versioned artifacts on GitHub Releases)
- [x] Quality Gates (go vet + go test + frontend build als CI-Job, Release braucht Gates)

> **Stack-Entscheidung (04.12.2026):** Wails **v3** bleibt (Port von v2.11 auf v3.1.0). Rust (egui/iced) und Go/GIO wurden verworfen: Domain ist klein, JSON-Support bleibt, CI steht. UI: Naive-UI → **Vuetify0 (@vuetify/v0) + Wellermann Design System** (Tokens, Light/Dark). Siehe TODO.md / Commit-History.

## ✅ Phase 5b: Wails v3 + Vuetify0/Wellermann (Dez 2026)
- [x] Port auf Wails v3.1.0 (Services, v3-Lifecycle, Taskfile-Build)
- [x] UI-Migration auf @vuetify/v0 + Wellermann Design System (naive-ui entfernt)
- [x] Velocity 0 m/s = gültige Fehlmessung (Tests grün)

## 🔄 Phase 6: Ballistik-Rechner + Optik/Reticle (v0.2.0, ADR 004/005)
- [ ] Physik via `go_ballisticcalc` (LGPL-3.0, GPL-kompatibel) in Application-Service + Bindings
- [ ] ADR 005: OpticProfile (Klickwert, FFP/SFP, Zoom, Verstellbereich, Bauhöhe) + Reticle (Vektor-JSON→SVG), 2 JSON-Objekte, Migration
- [ ] `BallisticsView.vue`: Formular + Trajektorie-Tabelle + SVG-Reticle mit Trajektorie-Overlay (MRAD/MOA, SFP-Skalierung)
- [ ] Kaliber als Pflichtfeld im Projectile + Datenmigration
- [ ] Chargennummer-Pflicht bei Session-Create (dirty-notes)

## ⏳ Phase 7: Web Presence & Ecosystem
- [ ] VitePress Documentation & Landing Page
- [ ] GitHub Actions for automatic SFTP deployment
- [ ] Automated Download Page with platform detection
