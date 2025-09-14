# 🚀 CLI To-Do List App (Go → System Design → Infra)
**Author:** Wazed Khan

This roadmap takes the project from **beginner → master level** in four tiers:
- Tier 1: Go learning foundations
- Tier 2: System design basics
- Tier 3: Infra & scalability
- Tier 4: Distributed systems & cloud

Use this checklist to track progress ✅

---

## ✅ Tier 1: Beginner (Go Foundations)
Focus: Learn Go syntax, structs, slices, maps, CLI basics

- [ ] Initialize project (`go mod init cli-todo`)
- [ ] Decide folder structure (`cmd/`, `internal/`, `pkg/`)
- [ ] Define `Task` struct (id, title, status, created_at)
- [ ] Add basic commands:
    - [ ] `add` (add task)
    - [ ] `list` (list tasks)
    - [ ] `done` (mark task as done)
    - [ ] `delete` (remove task)
- [ ] Store tasks in a **JSON file** (learn file I/O)
- [ ] Write **unit tests** (table-driven)

**Outcome:** Working CLI app, good Go practice

---

## ⚙️ Tier 2: Intermediate (System Design Basics)
Focus: Clean architecture, multiple layers, scalable design thinking

- [ ] Separate layers:
    - CLI (interface)
    - Service layer (business logic)
    - Storage layer (file/DB)
- [ ] Add **dependency injection** for storage
- [ ] Support **task editing** (update title)
- [ ] Add **filters** (pending, completed, all)
- [ ] Add **tags/categories** for tasks
- [ ] Support **multiple users** (simulate login system locally)
- [ ] Write a short **System Design doc (md)**:
    - How data flows
    - How layers interact
    - Scaling ideas

**Outcome:** Clean architecture + system design mindset

---

## 🛠️ Tier 3: Advanced (Infra & Scalability)
Focus: Infrastructure, real-world production practices

- [ ] Use `cobra` for CLI commands (subcommands, flags)
- [ ] Add **logging** (info, error)
- [ ] Dockerize the app
- [ ] Write a **Makefile** (`make build`, `make test`, `make run`)
- [ ] Setup **GitHub Actions** (CI: run tests, build binary)
- [ ] Move from JSON → **SQLite** (with Docker volume)
- [ ] Package binary releases (Linux/Mac/Win)
- [ ] Document infra setup (md file)

**Outcome:** You touch Docker, CI/CD, and infra basics

---

## 🌍 Tier 4: Master (Distributed Systems & Cloud)
Focus: Take it to FAANG-prep level

- [ ] Build a **backend API** for tasks:
    - [ ] REST (Echo/Gin)
    - [ ] GraphQL (optional, practice)
    - [ ] gRPC (advanced comms)
- [ ] Add **caching (Redis)** for frequent queries
- [ ] Add **rate limiting** + **auth (JWT)**
- [ ] Deploy API + DB to **AWS** (ECS/EKS or EC2 + RDS)
- [ ] Use **Terraform** (infra as code)
- [ ] Add **monitoring (Prometheus + Grafana)**
- [ ] Add **logging + tracing (OpenTelemetry/Jaeger)**
- [ ] Discuss: How would you scale to 1M+ tasks? (sharding, load balancers, etc.)

**Outcome:** End-to-end system, production-level infra, FAANG-ready design

---

💡 Tip:
- Tiers 1–2 = Go + system design foundation
- Tier 3 = infra basics you’ll use at work
- Tier 4 = master-level, interviews + cloud practice  
