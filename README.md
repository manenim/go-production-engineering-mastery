# Go Production Engineering Mastery

A project-based path from Go fundamentals to production backend, distributed-systems, platform, reliability, data-intensive, and financial-grade engineering.

This repository is both a learning workspace and a public engineering record. The curriculum is intentionally rigorous: concepts are implemented independently, tested, broken in controlled environments, measured, reviewed, and explained with evidence.

## Current Focus

The active checkpoint is the Module 1.2R Go re-entry bootcamp before returning to Module 1.3 and slice/backing-memory mechanics.

## Repository Structure

```text
go-curriculum.md   complete progressive curriculum
modules/           lectures, experiments, project briefs, reviews, and student projects
cheatsheets/       compact Go and library references
evidence/          public-engineering, observability, reliability, and project evidence
```

## Engineering Rules

- Project implementations are written independently and reviewed strictly.
- Operational logging uses `uber-go/zap` from the first project.
- Tests, error handling, tooling, security, observability, and reliability are introduced progressively and then enforced.
- Performance claims require measurements.
- Reliability claims require controlled failure and recovery evidence.
- Open-source work must respect maintainer policies and attention.
- Public artifacts distinguish implemented behavior from plans, and synthetic incidents from real production experience.

## Curriculum Direction

The long-term technical identity is senior backend/platform engineering with strong Go, PostgreSQL, Redis, Kafka, gRPC, Kubernetes, cloud infrastructure, observability, reliability, distributed systems, and data-intensive system design.

See [go-curriculum.md](go-curriculum.md) for the complete path and [the public engineering ledger](evidence/public/public-engineering-ledger.md) for evidence produced along the way.

## Status Of Examples

Early projects are learning exercises. Later systems, failure labs, financial workflows, and Web3 integrations use local infrastructure, synthetic data, sandboxes, or testnets unless explicitly documented otherwise. Nothing in this repository should be interpreted as a claim of operating a regulated or customer-production system.
