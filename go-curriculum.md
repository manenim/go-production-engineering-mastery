# Go Mastery: 0-to-100 Project Curriculum

This curriculum assumes you are an experienced backend engineer, but completely new to Go. We will not assume knowledge of Go syntax, idioms, memory behavior, tooling, or standard library conventions. For Kubernetes, we will assume CKA-level familiarity and focus on deploying, operating, securing, and debugging Go services on Kubernetes rather than teaching Kubernetes from first principles.

The journey is project-based. Every module ends with an independent assignment. You write the code yourself. When you ask for review, the review will be strict: correctness, idiomatic Go, error handling, memory behavior, concurrency safety, and structured logging quality all matter.

## Non-Negotiable Project Rules

1. Use Go modules from the beginning.
2. Use `uber-go/zap` for all operational logging in every project.
3. Do not use the standard `log` package.
4. Do not use `fmt` for logging. User-facing output may be written intentionally, but diagnostics, lifecycle events, errors, timings, and debug information must go through zap.
5. Return errors instead of panicking, except for truly unrecoverable initialization failures in `main`.
6. Every project must include tests once the project has behavior worth testing. From the first real parser onward, untested happy paths and error paths are review failures.
7. Every project must include short notes explaining how to run it, what tradeoffs you made, and what failure modes remain.
8. Quality gates matter: formatting, tests, static checks, race detection, benchmarks, profiling, vulnerability checks, and CI will be introduced progressively and then enforced.
9. Security is part of the build, not a final checklist. Inputs, errors, logs, secrets, dependencies, auth, and data access must be handled deliberately as soon as they become relevant.
10. Observability is part of the build, not a late dashboard exercise. Logs, metrics, traces, profiles, health checks, SLOs, alerts, and incident notes will be introduced progressively and then enforced.
11. Keep project code your own. I can explain, review, guide, and suggest direction, but I will not write the assigned project code for you.
12. Treat maintainer attention as a scarce resource. No contribution spam, trivial typo campaigns, unreviewed AI-generated pull requests, mass issue claiming, or changes you cannot explain and support.
13. Reliability claims require evidence. Production-style projects must define what reliable behavior means, identify failure domains, provide actionable operational signals, and prove recovery paths instead of assuming that deployment success means service health.
14. Public claims must be technically defensible. Never present a synthetic lab as a production incident, an unmeasured change as an optimization, an unimplemented design as running software, or AI output as understanding you do not possess.

## How Each Module Works

Each module follows this shape:

1. Lecture: concept, syntax, idioms, and the "Go way".
2. Under the hood: memory, compiler behavior, runtime behavior, or standard library design.
3. Small experiments and examples: enough to understand and test the concept, not a full project solution.
4. Independent implementation or project: you build it alone.
5. Tests and quality gate: formatting, tests, docs, and module-specific checks.
6. Evidence generation: preserve the result, failure, measurement, diagram, or decision that proves what happened.
7. Public artifact decision: choose private evidence, post, video, article candidate, or talk candidate based on technical substance.
8. Teach-back: explain the design, evidence, failure modes, and tradeoffs without reading from the implementation.
9. Review: you submit code, evidence, publication decision, and teach-back for strict evaluation.

Tiny lessons do not require public posts. The public artifact decision is always required for substantial projects; publication is required only where a module explicitly marks it mandatory.

## Infrastructure And Environment Policy

Setup complexity should not limit learning outcomes. When a module benefits from realistic infrastructure, we will use it deliberately.

Default environment strategy:

- I will choose the recommended setup for each module based on learning value, realism, cost, and repeatability.
- Prefer local Docker or Docker Compose for repeatable Postgres, Redis, Kafka, NoSQL, observability, Kubernetes, and integration-test setups.
- Use managed cloud services when cloud behavior is part of the lesson: IAM, networking, managed Kubernetes, managed Kafka, managed NoSQL, managed Postgres, object storage, load balancers, or deployment tradeoffs.
- Avoid mocking infrastructure when the goal is to learn its real failure modes, operational signals, latency, limits, or client behavior.
- Still use interfaces and test doubles for fast unit tests; integration tests should be added when storage, brokers, networking, or runtime behavior matter.

Every non-trivial infrastructure setup must include:

- A repeatable setup path such as `docker compose`, documented cloud steps, or infrastructure-as-code when appropriate.
- A teardown path so resources do not keep running accidentally.
- Cost notes for cloud resources.
- Secret-handling notes that avoid committing credentials.
- Health checks or readiness checks where relevant.
- Logging and observability fields that prove the application is talking to the dependency intentionally.

## Incident Game Day Protocol

Some later modules will use controlled incident drills. The goal is to practice production diagnosis, not merely read about failure modes.

Default game day flow:

1. I choose or create a realistic failure in a disposable environment.
2. I do not reveal the root cause immediately.
3. You inspect symptoms through logs, metrics, traces, dashboards, health checks, profiles, and system commands.
4. You state your hypothesis before changing anything.
5. You apply a fix or mitigation.
6. You verify recovery with evidence.
7. You write an incident review with timeline, impact, detection, diagnosis, mitigation, and follow-up actions.

Allowed environments:

- Prefer Docker Compose, local Kubernetes, kind, or minikube for early game days.
- Use cloud only when managed-service behavior is the lesson.
- Cloud drills must use a disposable sandbox account or project, cost controls, least-privilege access, and teardown instructions.

Secret and credential rules:

- Do not paste AWS access keys, cloud secrets, database passwords, tokens, or private credentials into chat.
- Use local named profiles, temporary credentials, OIDC, role assumption, or environment variables configured on your machine.
- If cloud access is needed, the module will document the minimum permissions, expected resources, estimated cost, and teardown path.
- No drill should target a real production account, customer data, or shared environment.

Examples of controlled incidents:

- Kill or restart a container.
- Add latency or return errors from a fake provider.
- Saturate a Postgres connection pool.
- Break a Redis dependency.
- Create Kafka consumer lag.
- Misconfigure a readiness probe.
- Create a goroutine leak.
- Trigger excessive allocations or CPU usage.
- Deploy a bad config and roll it back.

## Security Thread

Security will be introduced progressively, then enforced. Early projects focus on input validation, safe errors, dependency hygiene, and not logging sensitive values. Networked projects add timeouts, request limits, auth hooks, TLS concepts, and secure defaults. Data projects add SQL injection avoidance, least-privilege database users, migration safety, tenant boundaries, and secret handling. Distributed projects add replay protection, idempotency, webhook signing, event trust boundaries, and safe operational logs. Deployment projects add container hardening, Kubernetes RBAC, network policies, secret management, image scanning, and rollout safety.

Security review will ask:

- Can hostile or malformed input break the program?
- Are errors useful without leaking sensitive internals?
- Are secrets, tokens, credentials, and payloads excluded from logs?
- Are dependencies, containers, and deployment artifacts checked for known risks?
- Are authn, authz, tenancy, and data boundaries explicit where relevant?
- Are operational endpoints such as health, metrics, and pprof exposed safely?

## Observability And Evidence Thread

Observability will be a course-long habit and a portfolio-building discipline. The goal is not merely to add a `/metrics` endpoint. The goal is to build proof that you can measure, diagnose, explain, and improve real systems.

Early CLI projects focus on structured logs, stable field names, counters, summaries, and run notes. HTTP projects add RED metrics, the four golden signals, Prometheus instrumentation, Grafana dashboards, request IDs, and basic SLO thinking. Data-system projects add query latency, pool saturation, slow queries, cache hit ratios, consumer lag, dead-letter counts, replay status, and storage hot spots. Distributed projects add trace propagation through HTTP, gRPC, Kafka, and provider calls. Production modules add log shipping, parsing, enrichment, indexing, retention, OpenTelemetry, Collector pipelines, profiling, dashboards, alerts, runbooks, and incident reviews.

Every portfolio-worthy project should leave behind evidence:

- `evidence/observability.md` with what was measured, why it mattered, and what changed.
- Example structured logs with sensitive fields removed.
- Metrics and PromQL snippets that answer real operational questions.
- Dashboard screenshots or exported dashboard JSON when Grafana is introduced.
- Trace screenshots or trace IDs when OpenTelemetry is introduced.
- pprof screenshots, flame graphs, or profile notes when profiling is introduced.
- Before/after measurements for at least one improvement.
- A short incident or war-story note when a failure mode is simulated.

Observability review will ask:

- What does success mean to the user?
- What is the SLI and what is the SLO?
- How do we measure rate, errors, duration, and saturation?
- Which metrics are counters, gauges, histograms, or summaries?
- Are labels low-cardinality and safe?
- Can one request be followed across logs, metrics, traces, and downstream effects?
- Can profiles explain CPU, heap, goroutine, mutex, or blocking behavior?
- Would a dashboard or alert help an operator make a decision?
- Is there reusable evidence for interviews, talks, writeups, or global talent documentation?

## Building In Public And Public Engineering Thread

Building in public is a course-long learning, communication, and reputation mechanism. It is not a second project track and it must never weaken implementation, testing, debugging, or technical depth. Public artifacts normally emerge from work the curriculum already requires.

The governing rule is:

```text
BUILD ONCE -> INVESTIGATE DEEPLY -> CREATE EVIDENCE -> EXPLAIN IT -> REPURPOSE THE STRONGEST WORK PUBLICLY
```

This thread must not become daily-streak pressure, generic "today I learned" posts, personal-brand theatre, engagement farming, motivational content, shallow API tutorials, or claims unsupported by evidence. A quiet week with no publishable insight is better than manufactured content.

The public body of work should demonstrate increasing depth in:

- technical reasoning, implementation, tests, and tradeoffs
- failures, debugging, benchmarks, profiles, and before/after evidence
- architecture, observability, reliability, security, and operational judgment
- distributed systems, data systems, financial correctness, and open-source collaboration
- clear communication that distinguishes facts, measurements, assumptions, and limitations

### Core Public Engineering Pipeline

For a substantial project, the ideal progression is:

```text
implementation
  -> tests
  -> failure experiment
  -> benchmark or measured result
  -> architecture or behavior diagram
  -> GitHub artifact
  -> technical post
  -> 2-5 minute explanation video
  -> deep article when warranted
  -> future meetup or conference talk when mature
```

This is a menu shaped by technical value, not a checklist imposed on every project.

### Artifact Tiers

**Tier A - Learning artifact**

Use for fundamentals and small modules:

```text
experiment -> implementation -> tests -> commit -> short engineering note
```

The note may remain private. Publish only when the experiment reveals a useful or surprising behavior.

**Tier B - Public engineering artifact**

Use for meaningful projects with one defensible technical story:

```text
problem -> implementation -> tests -> constraint or tradeoff -> evidence -> GitHub -> short post -> 2-5 minute video
```

**Tier C - Flagship engineering artifact**

Reserve for major systems and investigations:

```text
requirement -> initial design -> implementation -> tests -> failure injection
  -> observability -> benchmark/profile/load test -> improvement
  -> before/after evidence -> architecture diagram -> polished GitHub repository
  -> post -> video -> deep article -> talk outline
```

Tier C should be uncommon. One polished flagship every one or two months of active study is a healthy upper bound, not a quota.

### Specialized Evidence Pipelines

Use the pipeline that matches the engineering work.

**Performance investigation**

```text
baseline -> benchmark -> profile -> hypothesis -> change -> benchmark again
  -> profile again -> compare -> explain tradeoffs -> post/video
```

No optimization claim is accepted without documented methodology and before/after measurements.

**Failure and reliability**

```text
healthy system -> inject synthetic failure -> observe telemetry -> state hypothesis
  -> test -> mitigate -> verify -> root-cause analysis -> postmortem
  -> sanitized public failure analysis/video
```

Use local, disposable, test, or fictional environments. Never expose employer information or imply that a lab was a customer-production incident.

**Distributed systems**

```text
requirements -> naive design -> failure domains -> implementation -> partial failure
  -> observed behavior -> reliability improvement -> measurement -> diagram
  -> tradeoff explanation -> article/video/talk candidate
```

Use this for Kafka, queues, retries, idempotency, outbox/inbox, gRPC, caches, coordination, sagas, reconciliation, overload, and disaster recovery.

**Database investigation**

```text
workload -> schema/query -> measure -> EXPLAIN plan -> hypothesis
  -> index/schema/query change -> measure again -> concurrency/correctness test
  -> tradeoff explanation -> post/diagram/video
```

Database artifacts require actual plans and measurements, not generic statements that indexes make queries faster.

**Open-source contribution**

```text
repository archaeology -> reproduce -> investigate -> discuss when appropriate
  -> patch -> tests/benchmark/evidence -> maintainer review -> iteration
  -> outcome -> public trail -> retrospective -> post/video/talk candidate
```

A declined patch can still produce strong evidence. Never pressure maintainers, disclose active vulnerabilities, or imply ownership or impact that the public record does not support.

**Architecture evolution**

```text
V1 architecture -> assumptions -> new requirement or failure -> why V1 breaks
  -> V2 architecture -> tradeoffs -> implementation evidence -> diagram -> walkthrough
```

**Security engineering**

```text
trust boundary -> attack or misuse case -> existing behavior -> mitigation
  -> security tests -> residual risk -> disclosure-safe explanation
```

Do not publish active third-party vulnerabilities. Follow the repository's private disclosure process.

**Operational debugging**

```text
symptom -> observation -> hypothesis -> diagnostic test -> result -> decision
  -> mitigation -> verification -> engineering lesson -> walkthrough/video
```

### Public Artifact Types

**GitHub evidence** may include source code, meaningful commits, README files, ADRs, test strategy, benchmark results, profiles, reproducible environments, diagrams, failure labs, runbooks, postmortems, dashboards, and observability evidence.

**Short technical posts** are usually 150-500 words and must contain an original observation. Strong forms include:

- "I expected X, but measurement Y showed..."
- "This design failed when..."
- "Why I chose X over Y..."
- "What the profile, trace, query plan, or maintainer review changed..."

Avoid generic listicles and context-free code snippets.

**Technical videos** are intentionally used throughout the course:

- 60-120 seconds for one narrow behavior or surprising experiment
- 2-5 minutes as the default for diagrams, failures, benchmarks, traces, debugging, or contribution explanations
- 5-10 minutes only for deeper architecture, incidents, performance investigations, or system walkthroughs

A clear screen recording with a diagram, terminal, and voice is sufficient. Editing polish is secondary to engineering clarity.

**Deep articles** are reserved for substantial benchmark investigations, distributed-system tradeoffs, database investigations, architecture evolution, open-source subsystem analysis, incidents, performance work, and reliability design. Write one only after smaller artifacts reveal that the story has enough depth.

**Architecture diagrams** are standard when multiple services, non-trivial concurrency, queues, request flows, storage interactions, deployment boundaries, failure domains, or trace propagation matter. Diagrams explain behavior; they are not decoration.

**Talk candidates** require a surprising result, meaningful failure, architecture evolution, non-obvious tradeoff, open-source story, serious debugging investigation, operational lesson, or reusable engineering technique. Do not force every project into a talk.

### Evidence Structure And Ledger

Use this structure as the public index without duplicating artifacts already stored under `evidence/sre/`, `evidence/open-source/`, `evidence/security/`, or module-specific evidence paths:

```text
evidence/
  public/
    public-engineering-ledger.md
    posts/
    videos/
    diagrams/
    benchmarks/
    failure-labs/
    architecture/
    articles/
    talk-candidates/
    demos/
```

The ledger is lightweight. Add one entry per substantial project, not per study session:

```text
Module:
Project:
Technical concept:
Interesting finding:
Evidence available:
GitHub URL:
Diagram:
Post:
Video:
Article:
Talk candidate:
Community relevance:
Publication decision:
Status:
```

A talk-candidate note should contain:

```text
title:
one-sentence thesis:
audience:
problem:
surprising insight:
evidence:
demo possibility:
possible 5-minute version:
possible 20-30 minute version:
```

### Publication Decision

At the end of every substantial project, choose exactly one current disposition:

- private evidence only
- short post
- video
- post plus video
- deep-article candidate
- talk candidate

The decision is based on technical usefulness, not effort spent. Revisit private artifacts later when another project gives them a stronger story.

### Teach-Back Gate

Before a substantial module is complete, explain without reading from the code:

- What problem did I solve and why did it matter?
- Why did I choose this design?
- What did I initially misunderstand?
- What failed, and how did I investigate it?
- How did I test the behavior?
- What evidence supports each claim?
- What tradeoffs and limitations remain?
- What changes at ten times the load?
- What would make this unsafe in production?
- What would another engineer find useful?

This explanation is private by default and becomes the script foundation when a video is selected.

### Public Engineering Quality And Safety Rules

1. Never claim production scale without evidence.
2. Never describe synthetic failures as real production incidents or fictional scenarios as personal work history.
3. Never publish confidential employer, customer, or private maintainer information.
4. Never expose credentials, personal data, production data, signing material, or undisclosed vulnerabilities.
5. Document benchmark and load-test methodology.
6. Require before/after numbers for performance claims.
7. Require failure and recovery evidence for reliability claims.
8. Distinguish implemented behavior, prototype behavior, and future architecture.
9. State assumptions, environmental limits, uncertainty, and residual risk.
10. Disclose AI assistance when platform, employer, or repository policy requires it.
11. AI may help edit or critique an artifact, but it may not replace understanding.
12. Be able to defend every public statement and reproduce every important result.
13. Treat failed experiments and declined contributions as valid evidence when described honestly.
14. Prefer technical accuracy and usefulness over virality.

### Cadence And Repurposing

The curriculum generates the cadence. Approximate guidelines during active study are one or two short technical artifacts per week when warranted, one useful video in a week with a visual or experimental story, one substantial article every two to four weeks when the material supports it, and one Tier C flagship every one or two months. These are ceilings and guides, not quotas.

One project may produce several artifacts only when each answers the same engineering question at a different depth. For example:

```text
worker-pool repository
  -> benchmark table
  -> goroutine and queue diagram
  -> post: why more workers stopped improving throughput
  -> 3-minute scheduler and saturation video
  -> article: bounded concurrency and backpressure
  -> talk candidate: "More Goroutines, Less Throughput"
```

### Public Technical Identity

The public portfolio should converge toward one coherent identity: a senior backend/platform engineer specializing in production Go, distributed systems, Kubernetes, Kafka, PostgreSQL, Redis, gRPC, observability, reliability, and cloud/platform engineering.

Early exercises may remain in learning repositories. Later prominent artifacts should increasingly cluster around reliable distributed systems, data-intensive backends, event-driven architecture, performance, observability, operational reliability, and secure platform engineering. A clean portfolio is curated proof of judgment, not a chronological dump of every exercise.

### Progressive Public Engineering Milestones

**P0 - Explain small programs, Phases 0-1**

- Maintain clean learning repositories, tests, short notes, and simple behavior diagrams.
- Make publication decisions without forcing beginner exercises into the portfolio.
- Explain Go behavior accurately in an occasional short video when an experiment is genuinely useful.

**P1 - Evidence-based engineer, Phase 2**

- Support claims with tests, benchmarks, profiles, and reproducible experiments.
- Publish the first measured engineering post and 2-5 minute explanation.
- Begin a coherent public ledger and distinguish learning work from proof-of-work artifacts.

**P2 - Failure-aware engineer, Phases 3-4**

- Inject controlled failures, preserve debugging evidence, and compare before/after behavior.
- Explain concurrency, operating-system, network, transaction, and query-plan tradeoffs.
- Produce the first strong database or production-debugging case study.

**P3 - Distributed-systems storyteller, Phases 5-6**

- Use architecture diagrams, failure experiments, lag/replay evidence, traces, and performance measurements.
- Explain idempotency, backpressure, partial failure, consistency, and recovery without overstating guarantees.
- Produce a Tier C capstone package and at least one deep article or talk candidate.

**P4 - Recognized technical contributor, Phase 7**

- Build a public open-source trail, operational investigations, observability walkthroughs, and production-readiness evidence.
- Turn profiles, incidents, Kubernetes failures, log/trace pipelines, and maintainer feedback into technically serious explanations.
- Develop a recognizable theme within one backend/platform ecosystem.

**P5 - Public technical authority, Phase 8 and beyond**

- Maintain several polished flagship projects and a coherent body of advanced backend work.
- Publish financial-grade and distributed-workflow reasoning with careful security and sandbox disclosures.
- Mature the strongest evidence into meetup or conference proposals and sustained ecosystem participation.

### Publication Map

Mandatory publication is deliberately sparse. These modules contain enough evidence for public work to be part of completion:

- Module 2.8: measured performance investigation
- Module 2.10: verifiable open-source contribution trail; a separate post or video only when safe and useful
- Module 3A.1: synthetic production-diagnosis case study
- Module 4.5: combined query-plan and index investigation using evidence from Modules 4.4-4.5
- Module 4.11A: massive-scale NoSQL access-pattern and hot-key analysis
- Module 5.4: Kafka duplicate, backpressure, rebalance, or dead-letter failure story
- Module 5.11: high-throughput Go before/after performance investigation
- Module 6.8: Tier C metric-platform capstone package
- Module 7.6: production log-pipeline investigation
- Module 7.9: pprof-guided runtime diagnosis
- Module 7.10: clearly labeled synthetic incident analysis
- Module 7.13: Kubernetes or dependency failure-and-recovery walkthrough
- Module 7.16: public open-source ecosystem campaign and one substantial retrospective artifact
- Module 8.3: saga/outbox partial-failure explanation
- Module 8.8: sandbox-only stablecoin indexing and reconciliation case study

Strong optional publication candidates are Modules 1.3, 1.6, 2.3, 2.6A, 2.7, 3.3, 3.5, 4.2, 4.3, 4.7, 4.12, 5.2, 5.5, 5.6, 5.8, 6.3, 6.5, 6.7, 7.3, 7.4, 7.7, 7.8, 7.11A, 7.12, 7.15, 7.15A, 8.1, 8.4, 8.5, 8.6, and 8.7. Publish these only when the implementation or experiment produces an original, defensible finding.

### Public Engineering Checkpoint Protocol

At each phase boundary, update the ledger and answer:

- What did I build, prove, measure, and break?
- Which failure or mistaken assumption taught me the most?
- Which artifact best demonstrates growth, and which work should remain private?
- Does anything deserve a post, video, deep article, demo, or talk-candidate note?
- Can another engineer reproduce the evidence?
- What technical theme is emerging publicly?
- Does GitHub increasingly resemble the backend/platform engineer I intend to become?

Publication is never used to rescue technically incomplete work. Complete the engineering and evidence gates first.

## Site Reliability Engineering And Operations Thread

Observability is one input to site reliability engineering; it is not the whole discipline. SRE applies software-engineering methods to operating services under explicit reliability targets. It connects user experience, risk, automation, systems knowledge, incident response, capacity, change safety, and organizational judgment.

The mandatory backend curriculum targets one primary outcome, with one optional extension:

- You can build backend systems that an SRE team would consider operable.
- If you deliberately activate the later SRE/platform specialization, you can prepare for interviews covering coding, Linux, networking, troubleshooting, reliability principles, system design, and incident judgment.

It does not require abandoning backend engineering to become a ticket-driven operator. The target is a production engineer who can write systems, diagnose them under pressure, and improve the operating model afterward.

The skill pillars below are a reference map. Only the capabilities assigned to mandatory modules and projects are required for the main backend path; the optional specialization goes deeper where an SRE or platform role demands it.

### SRE Skill Pillars

**Reliability as a product decision**

- Define user journeys and critical service behavior.
- Distinguish SLIs, SLOs, SLAs, and error budgets.
- Quantify availability, latency, correctness, freshness, durability, and throughput where appropriate.
- Understand availability composition, dependency budgets, nines, downtime windows, and diminishing returns.
- Use error budgets to balance reliability work and change velocity.

**Systems foundations**

- Diagnose Linux processes, signals, CPU, memory, page cache, swap, OOM behavior, file descriptors, filesystems, inodes, disk I/O, permissions, and resource limits.
- Read practical information from `/proc`, cgroups, container limits, kernel logs, and service-manager logs.
- Understand namespaces and cgroups well enough to explain container resource behavior.
- Use shell and diagnostic tools safely without making an incident worse.

**Production networking**

- Trace a request through DNS, routing, firewalls, load balancers, proxies, TCP, TLS, HTTP, and the application.
- Diagnose resolution failure, connection refusal, timeout, reset, certificate failure, proxy failure, and application error as different failure classes.
- Understand retries, retransmission, connection pools, keep-alives, NAT, ephemeral ports, queues, and timeout hierarchies.
- Use `dig`, `getent`, `ip`, `ss`, `curl`, `openssl s_client`, `traceroute` or `mtr`, `tcpdump`, and related tools deliberately.

**Monitoring and alerting**

- Combine black-box and white-box monitoring.
- Use RED, USE, and the four golden signals where they answer real questions.
- Alert on user-visible symptoms and error-budget burn rather than every possible cause.
- Distinguish page, ticket, dashboard, and retained diagnostic data.
- Require pages to be urgent, actionable, and owned.

**Troubleshooting and incident response**

- Establish impact, scope, timing, and recent changes before guessing at root cause.
- Form explicit hypotheses and choose checks that discriminate between them.
- Separate mitigation from diagnosis; restore service safely before pursuing perfect understanding when necessary.
- Use incident roles, severity, escalation, communication, handoffs, timelines, and state documents.
- Write blameless reviews that distinguish trigger, root causes, contributing conditions, and systemic follow-up.

**Toil and automation**

- Recognize repetitive, manual, automatable, tactical work with little enduring value.
- Measure toil before automating it.
- Build idempotent, observable, reversible automation with dry-run and bounded-scope behavior.
- Avoid automating a poorly understood failure mode into a faster outage.

**Capacity, overload, and change safety**

- Relate demand, capacity, utilization, saturation, latency, queues, and useful throughput.
- Use load tests and forecasts rather than intuition alone.
- Design load shedding, graceful degradation, bounded queues, retry budgets, and recovery from cascading failure.
- Use canaries, feature flags, safe migrations, health gates, rollback, and error-budget policy for releases.

**Durability and disaster recovery**

- Distinguish high availability from disaster recovery.
- Define RTO and RPO from business impact.
- Understand backups, replication, point-in-time recovery, restore verification, regional failure, dependency recovery order, failover, failback, and data reconciliation.
- Treat an untested backup as an unproven recovery mechanism.

**Production readiness and ownership**

- Build service catalogs, dependency maps, ownership records, runbooks, escalation paths, dashboards, capacity plans, and launch checklists.
- Verify that operational endpoints, credentials, limits, alerts, and rollback paths are ready before launch.
- Keep reliability work connected to user impact and engineering priorities.

### Progressive SRE Milestones

**Milestone S0 - Operable programs, Phases 0-2.6**

- Explicit errors, structured logs, bounded work, context propagation, graceful shutdown, timeouts, and race-free behavior.
- Basic run statistics and failure notes.
- Ability to explain what the process does when input, dependencies, or shutdown fail.

**Milestone S1 - Reliability ownership, Module 2.6A**

- User journeys, SLIs, SLOs, error budgets, and availability math.
- Reliability targets connected to service behavior and product impact.
- A production-readiness mindset from the first HTTP service.

**Milestone S2 - Production diagnosis, Phase 3A**

- Linux and networking diagnostic fluency.
- Hypothesis-driven troubleshooting.
- Safe, bounded diagnosis of a failing service and its dependencies.

**Milestone S3 - Stateful service reliability, Phases 4-5**

- Database locks, pools, query plans, backups, cache consistency, broker lag, replay, dead letters, and data correctness.
- Recovery behavior for Postgres, NoSQL, Redis, Kafka, and pipeline failures.
- Clear source-of-truth and durability decisions.

**Milestone S4 - Distributed service reliability, Phase 6**

- Dependency budgets, timeout hierarchies, overload protection, coordination, consistency, and cascading-failure analysis.
- Reliability-aware large-system design with capacity and failure-domain reasoning.

**Milestone S5 - Production reliability practice, Phase 7**

- SLO-based alerting, on-call practice, incident command, toil reduction, profiling, production readiness, capacity, chaos, safe releases, and disaster recovery.
- Repeated game days with measured detection, mitigation, and recovery.

### SRE Evidence Standard

SRE-focused work should preserve artifacts under:

```text
evidence/sre/
```

Depending on the module, evidence should include:

- user journey, SLI specification, SLO, error budget, and burn calculation
- service and dependency map
- production-readiness review
- command transcript with sensitive values removed
- timestamped troubleshooting hypotheses and observations
- dashboard, alert, trace, profile, packet-capture, or query-plan evidence
- incident state document, communications, and postmortem
- toil inventory and automation before/after measurement
- capacity model and overload test
- backup, restore, failover, failback, RTO, and RPO measurements
- runbook changes made after the exercise

Every troubleshooting writeup must distinguish:

```text
observation -> hypothesis -> test -> result -> decision
```

### Core Reading Spine

The formal modules will assign selected chapters rather than requiring the books all at once:

- Google, *Site Reliability Engineering*: https://sre.google/sre-book/table-of-contents/
- Google, *The Site Reliability Workbook*: https://sre.google/workbook/table-of-contents/
- Google SRE, *Non-Abstract Large System Design*: https://sre.google/workbook/non-abstract-design/
- Linux kernel and man-pages documentation for `/proc`, signals, sockets, cgroups, and pressure signals.
- Kubernetes debugging and resource-management documentation for container and cluster failure labs.
- Cloud architecture guidance for disaster recovery, RTO, and RPO.

## Data-Intensive Backend Thread

This curriculum is not trying to turn you into a pure data engineer. The target is more valuable for your goals: a backend engineer who can build and operate data-intensive systems with strong Go, distributed-systems judgment, database depth, correctness habits, and evidence from real projects.

The staff-level data-intensive backend path emphasizes:

- High-throughput Go services.
- Relational database performance and correctness.
- Kafka and event-driven architecture.
- Data correctness: completeness, freshness, uniqueness, validity, reconciliation, and auditability.
- Storage tradeoffs: row vs column, B-trees vs LSM trees, object storage, Parquet, table formats, and query engines.
- Stream-processing concepts such as event time, windows, watermarks, state, checkpoints, and replay.
- Operational ownership: lag, freshness, failed records, duplicate rate, partition skew, p99 latency, storage growth, and cost per event or gigabyte.

This path treats tools like Flink, Spark, Airflow, dbt, Iceberg, Trino, BigQuery, Snowflake, and Redshift as systems to understand and integrate with, not identities to adopt. The goal is to know enough to design, debug, and collaborate intelligently, while remaining primarily a production Go backend engineer.

Data-intensive project evidence should answer:

- What data entered the system?
- Was it complete, fresh, unique, valid, and compatible?
- Could it be replayed?
- What happened when a consumer crashed, lagged, or duplicated work?
- What were the storage and query tradeoffs?
- What did the system cost per unit of useful work?
- What operational signal proved the system was healthy or unhealthy?

## Financial-Grade Backend Thread

Several later modules teach financial-grade backend patterns. This does not mean the curriculum becomes a fintech-only course. It means you will learn a class of systems where correctness, auditability, idempotency, reconciliation, security, and incident response are not optional.

Financial-grade projects will emphasize:

- Immutable double-entry ledgers.
- Balance computation under concurrency.
- Idempotency at every external boundary.
- State machines for financial workflows.
- Transactional outbox and inbox patterns.
- Sagas, compensating actions, and step isolation.
- Persistent webhook delivery with HMAC signatures, retry budgets, jitter, and DLQs.
- Internal vs external reconciliation.
- Stablecoin-style deposit monitoring and off-chain ledger crediting in safe sandbox environments.

These projects are especially useful for payment, banking, crypto infrastructure, marketplace, billing, subscription, usage-based pricing, and accounting-adjacent backend roles.

## Strategic Open-Source Contribution Thread

Open source is a course-long reputation and collaboration track, not a contribution-count exercise. The objective is to become known as a useful engineer inside one or two important technical ecosystems through repeated evidence of judgment, reliability, and respectful collaboration.

The progression is:

```text
repository reader
  -> useful contributor
  -> repeat contributor
  -> recognized subsystem participant
  -> reviewer, owner, or maintainer where trust develops naturally
```

Merge count, contribution graph activity, stars, and GitHub streaks are not primary success measures. A small number of well-investigated contributions with strong tests, design reasoning, review responses, and follow-through carry more value than many superficial pull requests.

### Contribution Milestones

**Milestone 0 - Repository Literacy, after Module 1.6**

- Study three candidate Go repositories without opening a pull request.
- Build and test each repository locally.
- Read `README`, `CONTRIBUTING`, `CODE_OF_CONDUCT`, `SECURITY`, issue templates, pull-request templates, release notes, and contribution automation.
- Use `git log`, `git blame`, issues, discussions, and prior pull requests to understand how maintainers make decisions.
- Produce a short repository-selection dossier comparing project health, technical fit, maintainer responsiveness, learning value, and realistic contribution paths.

**Milestone 1 - First Upstream Contribution, after Module 2.10**

- Reproduce a real bug, missing test, compatibility problem, operational gap, or clearly accepted documentation problem.
- Discuss scope with maintainers before investing heavily when the change is not obviously small.
- Submit one focused contribution with tests or other suitable verification.
- Respond to review carefully and support the change through its conclusion.
- Record the investigation, feedback, and outcome whether or not the change is merged.

**Milestone 2 - Repeat Contribution Campaign, during Phases 3-5**

- Choose one primary ecosystem rather than hopping randomly across repositories.
- Make two or three related, meaningful contributions over time.
- Participate in issue investigation, reproduction, design discussion, or review in addition to writing code.
- Use newly learned concurrency, database, caching, streaming, or data-correctness skills to take on more substantive work.
- Build a public record that shows increasing understanding of the same system.

**Milestone 3 - Subsystem Contribution, during Phases 6-7**

- Investigate a reliability, performance, observability, security, compatibility, or distributed-systems problem.
- Produce a design note or detailed issue analysis before a significant implementation.
- Include benchmarks, profiles, traces, failure reproduction, migration notes, or compatibility tests when relevant.
- Help with at least one review, issue triage, release task, or user-support investigation if the community permits it.
- Become able to explain one subsystem's architecture, invariants, failure modes, and maintainer concerns.

**Milestone 4 - Ecosystem Trust And Ownership, during Phases 7-8 and beyond**

- Complete the focused ecosystem leadership campaign in Module 7.16.
- Continue showing up reliably in one community.
- Own follow-up work, regressions, documentation, migration support, or operational guidance related to your changes.
- Pursue reviewer or maintainer responsibility only when invited by demonstrated trust; titles are not the objective.
- Turn contribution evidence into accurate talks, technical writing, interviews, and portfolio case studies without exaggerating impact.

### Project Selection Strategy

Project selection must be refreshed with current research when each milestone begins because maintainership, activity, funding, adoption, and contribution conditions change.

Prefer projects with several of these characteristics:

- Go is a primary implementation or integration language.
- Roughly 20-100 genuinely active contributors or another size where individual work remains visible.
- A small, responsive maintainer group with public technical discussion.
- Real users and credible production adoption.
- Healthy release activity and issue hygiene.
- Meaningful technical problems that match the current curriculum phase.
- Clear contribution, governance, security, and review policies.
- Tests and local development workflows that can be run realistically.
- A technical area likely to remain important over several years.

Avoid using contributor count as a rigid filter. A larger project can be valuable when a focused subproject or working group offers real ownership, and a small project can be unhealthy or dependent on one unresponsive maintainer.

Before selecting a project, score:

- mission and technical fit
- codebase and test quality
- maintainer response quality
- issue depth and reproducibility
- release cadence and real-world adoption
- governance and code-of-conduct health
- licensing, CLA, and DCO requirements
- security policy and vulnerability-reporting process
- local setup cost and time-to-feedback
- opportunity for repeated, increasingly deep work

### Ecosystem Lanes

The curriculum will expose several lanes, but reputation work should have one primary lane and at most one adjacent lane at a time:

- Go developer tooling and standard-library-adjacent tools.
- Cloud-native infrastructure, Kubernetes operators, gateways, schedulers, and controllers.
- Observability: OpenTelemetry, Prometheus, logging, profiling, and telemetry pipelines.
- Data infrastructure: Postgres tooling, Kafka, Redis, databases, CDC, stream processing, and storage systems.
- Distributed and AI infrastructure: runtimes, queues, gateways, orchestration, evaluation infrastructure, sandboxes, and model-serving support systems.
- Web3 infrastructure: Go clients, RPC systems, indexers, event ingestion, chain observability, SDKs, storage, test tooling, and protocol infrastructure.

Web3 contribution work begins with infrastructure, developer tooling, test harnesses, observability, indexing, and testnet-safe integrations. Consensus-critical, custody, signing, bridge, smart-contract, validator, or mainnet financial code requires the relevant security, distributed-systems, and financial-grade modules first.

### Responsible Contribution Rules

- Read and follow each repository's contribution and AI-use policy.
- Disclose AI assistance when project policy requires it.
- Never submit code you cannot explain, test, review, and maintain.
- Do not generate broad unsolicited rewrites or claim many issues at once.
- Search existing issues and pull requests before proposing work.
- Reproduce the problem and agree on scope before implementing a substantial change.
- Keep commits and pull requests focused and reviewable.
- Respect maintainer decisions, review latency, and project priorities.
- Never pressure maintainers to merge work for portfolio purposes.
- Follow licensing, DCO, CLA, generated-code, formatting, and commit-message requirements.
- Use the private process documented in `SECURITY.md` for suspected vulnerabilities; never disclose an unpatched vulnerability in a public issue or pull request.
- Never place credentials, seed phrases, private keys, signing material, customer data, or production data in issues, tests, logs, examples, or commits.
- Use local networks, emulators, sandboxes, and testnets for Web3 contributions unless the project provides another safe procedure.

### Public Evidence

Each contribution campaign should maintain evidence under:

```text
evidence/open-source/
```

For each meaningful contribution, record:

- repository and subsystem
- problem statement and user or operator impact
- reproduction and investigation process
- issue, discussion, proposal, and pull-request links
- design alternatives and tradeoffs
- tests, benchmarks, profiles, traces, or compatibility evidence
- review feedback and how the implementation changed
- final outcome, including an honest account if it was declined or superseded
- follow-up work and what you learned about the community

Do not copy private maintainer conversations or claim organizational impact you cannot prove. The strongest evidence is the public technical trail itself.

### Reputation Signals That Matter

Open-source review will value:

- maintainers recognizing and trusting your technical judgment
- strong issue reproduction and root-cause analysis
- careful compatibility, security, and operational reasoning
- useful tests and measurable performance or reliability evidence
- high-quality responses to review
- follow-through after merge
- repeated contribution to a coherent subsystem
- helpful reviews, triage, documentation, and user support
- talks and writing grounded in public artifacts

It will not reward raw commit volume, low-value typo changes, artificial activity, or contributions spread across unrelated projects solely for visibility.

## Module Workspace Convention

Each new module gets its own directory under `modules/`.

Inside that module directory, I will create numbered markdown files such as:

- `01-lecture.md`
- `02-experiments.md`
- `03-project-brief.md`
- `04-review-checklist.md`
- `05-evidence-and-publication.md` when a module has a meaningful evidence or public-engineering output

You will create your own project or exercise directories inside that same module directory. For example, Module 0.1 uses `modules/00-01-go-toolchain-modules-program-shape/`, and you can create `modules/00-01-go-toolchain-modules-program-shape/hello-go/` for Project 0.

The evidence/publication file records minimum evidence, publication tier and decision, teach-back prompts, safety checks, and links into the central public engineering ledger. It should link to project artifacts rather than duplicate them.

## Definition Of Done

For every project after the introductory setup project, the default definition of done is:

- `go fmt ./...` has been run.
- `go test ./...` passes.
- Errors are returned, wrapped, classified, or logged deliberately.
- Operational logs use zap with typed fields.
- A short README or design note explains usage, assumptions, and known limitations.
- Tests cover at least one success path and one important failure path.
- Relevant evidence has been collected before explanatory claims are written.
- The public artifact decision has been recorded for every substantial project.
- A teach-back has demonstrated that you can explain the design, failure behavior, evidence, and tradeoffs without reading from the code.
- The public engineering ledger has been updated, using links rather than duplicating existing evidence.

Additional gates appear as soon as they become relevant:

- Concurrent code must pass `go test -race ./...`.
- Performance-sensitive code must include benchmarks and allocation awareness.
- Networked services must include timeouts, graceful shutdown, health checks, and integration tests.
- Production-style services must include configuration strategy, observability hooks, security notes, dependency hygiene, and deployment notes.
- Observability-heavy projects must include an evidence note with metrics, logs, traces, profiles, dashboard links or screenshots, and a short interpretation of what the data proves.
- Open-source contribution work must follow the target repository's policies, run its relevant checks, include honest AI provenance, protect maintainer attention, avoid public vulnerability disclosure, and preserve a public evidence note with links and review outcomes.
- SRE labs must use bounded disposable environments, preserve observation/hypothesis/test/result evidence, distinguish mitigation from root cause, redact sensitive data, and document every consequential command and rollback path.
- Stateful production-style projects must identify the source of truth, define realistic RTO/RPO expectations, and prove at least one restore or reconstruction path before claiming disaster readiness.
- Modules marked for mandatory publication must complete the specified public artifact only after implementation, tests, technical evidence, safety review, and claim verification pass.

## Phase 0 - Setup And Orientation

### Module 0.1 - Go Toolchain, Modules, And Program Shape

**Goals**

- Install and understand the Go toolchain.
- Learn `go run`, `go build`, `go test`, `go fmt`, `go vet`, and `go mod`.
- Learn why `goimports`, `staticcheck`, and `govulncheck` become part of a production workflow.
- Learn the purpose of `go test -race`, `go test -bench`, and coverage reports before they are enforced later.
- Understand the basic shape of a Go program: package, imports, `main`, functions.
- Create a Go module and add a third-party dependency.
- Add `uber-go/zap` correctly.

**Under the hood**

- What `go.mod` and `go.sum` do.
- How Go resolves imports.
- Why binaries are usually statically compiled.
- What `package main` means.
- Why Go projects often rely on simple tool scripts instead of heavy build systems.

**Project 0**

Build a tiny CLI called `hello-go` that accepts a name argument and emits a structured zap log containing:

- app name
- app version
- provided name
- start time
- completion status

No `fmt` or `log` for logging.

Also add a tiny README showing how to run it and the exact quality commands you tried.

**Review focus**

- Module setup
- Dependency hygiene
- Zap initialization and `Sync`
- Basic CLI argument handling
- First contact with project documentation and repeatable commands

### Public Engineering Checkpoint - Phase 0

- Create the public evidence directory and ledger template, but keep `hello-go` as a learning artifact unless it contains a genuine setup or logging insight.
- Practice a private two-minute teach-back: program shape, zap lifecycle, commands run, and one mistake corrected.
- Record the publication decision instead of publishing for the sake of beginning a streak.

## Phase 1 - Fundamentals

### Module 1.1 - Syntax, Variables, Constants, And Basic Types

**Goals**

- Learn Go file structure and package declarations.
- Learn variable declarations: `var`, short declaration `:=`, zero values, constants.
- Learn primitive types: integers, floats, booleans, strings, bytes, runes.
- Understand explicit type conversion.
- Learn naming conventions and exported vs unexported identifiers.

**Under the hood**

- Static typing and type inference.
- Zero values as a design principle.
- Strings as immutable byte sequences.
- Runes vs bytes.

**Project 1**

Build `metric-normalizer`, a CLI that reads simple metric lines from a text file and normalizes them into a consistent JSON-lines output format.

Required behavior:

- Accept an input file path.
- Parse lines with fields like metric name, numeric value, and unit.
- Normalize unit names.
- Log parsing progress and skipped records using zap.
- Print or write the normalized records separately from logs.

**Review focus**

- Basic types
- Naming
- Explicit conversions
- Zap fields instead of string-concatenated logs
- Clean separation between logs and program output

### Module 1.2 - Control Flow, Functions, And Errors

**Goals**

- Learn `if`, `else`, `switch`, `for`, and `range`.
- Learn function declarations, anonymous functions, closures, and multiple return values.
- Learn Go's explicit error handling style.
- Learn sentinel errors, typed errors, `errors.Is`, `errors.As`, and error wrapping with `%w`.
- Learn `defer` for cleanup.
- Learn where `panic` and `recover` belong, especially at process and middleware boundaries.

**Under the hood**

- Why Go has no exceptions.
- How multiple returns shape API design.
- How `defer` is executed.
- Error values as ordinary values.
- How closures capture variables.
- Why panic is not Go's normal control-flow mechanism.

**Project 2**

Extend `metric-normalizer` into a more reliable parser.

Required behavior:

- Support comments and blank lines.
- Validate malformed lines.
- Return meaningful wrapped errors.
- Count accepted, rejected, and skipped records.
- Log each rejected record with zap at an appropriate level.

**Review focus**

- Simple, explicit control flow
- Error wrapping
- Error classification with `errors.Is` and `errors.As`
- Avoiding panic-driven logic
- Meaningful log levels
- Avoiding noisy logs

### Module 1.2R - Go Re-entry Bootcamp

This recovery module is used after an extended learning gap. It restores active recall of Modules 0.1 through 1.2 before continuing into slice and backing-memory mechanics.

**Goals**

- Rebuild syntax fluency through retrieval rather than passive rereading.
- Reconstruct program shape, declarations, control flow, functions, and scope.
- Reestablish deliberate error wrapping, classification, ownership, and cleanup.
- Practice flags, line-oriented files, JSON, and structured zap logging from a blank project.
- Rebuild table-driven tests and file-processing tests with `t.TempDir()`.
- Explain successful, rejected, skipped, and fatal execution paths clearly.

**Under the hood**

- Why recognition survives longer than code-production fluency.
- How scope and short declarations create or shadow variables.
- How `%w` constructs inspectable error chains.
- Why `scanner.Err()` is checked after iteration.
- Why CLI, processing, and process-exit responsibilities are separated.

**Re-entry Gate Project**

Build `deployment-auditor` from an empty directory. It reads deployment events as JSON Lines, validates and normalizes them, filters by environment, emits failed or slow deployments, and reports accepted/rejected/skipped/emitted statistics.

Required behavior:

- Use standard `flag` CLI parsing and explicit processing arguments.
- Distinguish fatal configuration or file failures from handled record rejections.
- Preserve error classification with sentinel errors, `%w`, and `errors.Is`.
- Use zap with stable structured fields while avoiding raw-record logging.
- Add pure unit tests and an end-to-end file test with `t.TempDir()`.
- Pass an oral and implementation review before resuming Module 1.3.

**Review focus**

- Active syntax recall
- Clear function and error ownership
- Correct record classification and statistics
- Testable file-processing boundaries
- Structured logging discipline
- Ability to explain execution without reading the implementation

### Module 1.3 - Arrays, Slices, And Backing Memory

**Goals**

- Learn arrays and slices.
- Understand `len`, `cap`, `append`, slicing expressions, and nil slices.
- Understand how slices reference backing arrays.
- Learn when appending mutates shared memory.
- Learn safe copy patterns.

**Under the hood**

- Slice header: pointer, length, capacity.
- Backing arrays and aliasing.
- Growth behavior of `append`.
- Allocation risks when building large slices.

**Project 3**

Build `batch-sampler`, a CLI that reads records and emits deterministic batches.

Required behavior:

- Read many normalized metric records.
- Group records into fixed-size batches.
- Support a sample size option.
- Avoid accidental mutation between original records and sampled batches.
- Log batch sizes, capacities where useful, and summary statistics with zap.

**Public engineering output - optional, Tier A**

- Minimum evidence: a tiny aliasing experiment and a diagram showing slice length, capacity, and shared backing memory.
- Publish only if the experiment exposes a subtle mutation bug; a 60-120 second explanation is sufficient.
- Talk potential: none yet unless this later becomes part of a measured memory-retention story.

**Review focus**

- Slice correctness
- Avoiding unintended aliasing
- Preallocation where appropriate
- No unnecessary copies
- Logging useful numeric fields

### Module 1.4 - Maps, Structs, And JSON

**Goals**

- Learn map creation, lookup, mutation, and deletion.
- Learn the comma-ok idiom.
- Learn structs, field tags, and JSON encoding/decoding.
- Learn value semantics vs reference-like map behavior.
- Learn basic table-driven tests.

**Under the hood**

- Maps as runtime-managed hash tables.
- Why map iteration order is randomized.
- Struct layout at a high level.
- Encoding behavior and exported fields.

**Project 4**

Build `metric-summary`, a CLI that reads JSON-lines metrics and produces grouped summaries.

Required behavior:

- Group by metric name and unit.
- Compute count, min, max, average.
- Detect and report invalid JSON records.
- Emit final summary as JSON.
- Log malformed records, summary counts, and elapsed time using zap.

**Review focus**

- Map lookup idioms
- Struct design
- JSON tags
- Table-driven tests
- Avoiding map iteration assumptions

### Module 1.5 - Pointers, Methods, And Memory Escape

**Goals**

- Learn pointers and address/dereference syntax.
- Learn methods with value receivers and pointer receivers.
- Understand mutation through pointers.
- Learn when returning pointers is appropriate.
- Introduce escape analysis.

**Under the hood**

- Stack vs heap at a practical level.
- How escape analysis decides where values live.
- Pointer receiver method sets.
- Copy costs for structs.

**Project 5**

Build `configurable-summary`, an improved summarizer with a configuration object.

Required behavior:

- Load config from a JSON file.
- Add methods on config and summary types.
- Validate config before processing.
- Use pointer receivers only where mutation or copy avoidance is justified.
- Log config load, validation failures, and final run statistics using zap.

**Review focus**

- Receiver choice
- Avoiding unnecessary pointer usage
- Clear ownership of mutable state
- Error returns from validation
- Awareness of heap allocation triggers

### Module 1.6 - Packages, Testing, Tooling, And Project Organization

**Goals**

- Split code into packages.
- Learn package boundaries and import rules.
- Learn `testing`, table-driven tests, subtests, and test helpers.
- Learn black-box vs white-box package tests.
- Learn basic benchmark structure.
- Learn `go test ./...`, `go test -cover`, `go test -bench`, and when each matters.
- Learn `go vet`, `goimports`, `staticcheck`, and `govulncheck` as early production habits.
- Learn how to write a minimal README and a simple repeatable command script such as `make test` or `task test`.
- Learn first-pass repository archaeology: contribution files, package layout, test commands, issue history, pull-request history, and releases.

**Under the hood**

- How `go test` builds packages.
- Test caching.
- Package initialization order.
- Why Go favors small APIs over deep package trees.
- How tooling catches different classes of mistakes than tests do.

**Project 6**

Refactor the metrics tools into a small library plus CLI.

Required behavior:

- Separate parsing, summarization, configuration, and CLI orchestration.
- Add tests for parsing and summarization.
- Add tests for invalid input and error paths.
- Add at least one benchmark for a hot parsing path.
- Add a minimal README with usage and quality-gate commands.
- Use zap in the CLI and pass logging dependencies deliberately.

**Public engineering output - optional, Tier A**

- Minimum evidence: package diagram, test strategy, benchmark command, and one result you can reproduce.
- A short post may explain why one package boundary or benchmark design changed during the refactor.
- Keep this as a learning repository unless it contains a non-obvious tooling or organization lesson.

**Review focus**

- Package cohesion
- Exported API minimalism
- Test quality
- Basic coverage awareness
- Static-check readiness
- Avoiding global loggers unless justified
- Benchmark realism

**Open-source readiness checkpoint**

- Inspect three candidate Go repositories without opening a pull request.
- Build and test them locally where practical.
- Compare their contribution rules, maintainer activity, issue quality, local setup, and fit with your learning goals.
- Save a repository-selection dossier for use in Module 2.10.

### Public Engineering Checkpoint - Phase 1

- Update the ledger with the strongest experiment, test, failure, and explanation from the fundamentals projects.
- Decide whether the slice/backing-array experiment deserves a short diagram or video; keep the other beginner tools in a learning repository unless they reveal something non-obvious.
- Confirm that every public explanation accurately distinguishes Go behavior you proved from behavior you merely expect.

## Phase 2 - Intermediate Go

### Module 2.1 - Interfaces And Polymorphism The Go Way

**Goals**

- Learn implicit interface satisfaction.
- Learn small interfaces.
- Understand accepting interfaces and returning concrete types.
- Learn interface nil traps.
- Learn dependency injection without frameworks.
- Learn constructors and functional options without turning simple code into framework code.

**Under the hood**

- Interface values: dynamic type and dynamic value.
- Why a typed nil inside an interface is not nil.
- Method sets and interface satisfaction.
- Allocation implications of interface values in hot paths.

**Project 7**

Build `metric-pipeline`, a pluggable metric processing pipeline.

Required behavior:

- Define small interfaces for reading, transforming, validating, and writing metrics.
- Provide at least two writer implementations.
- Inject zap logging into components that need it.
- Include tests using fake implementations.

**Review focus**

- Interface size
- Interface placement
- Nil interface safety
- Concrete return types
- Constructor and option design
- Testability without over-abstraction

### Module 2.2 - Composition Over Inheritance

**Goals**

- Learn struct embedding.
- Learn composition as Go's main reuse mechanism.
- Learn method promotion.
- Learn when embedding is useful and when it obscures design.

**Under the hood**

- How embedded fields affect method sets.
- Promotion vs inheritance.
- Name collisions and explicit selection.

**Project 8**

Add composable processors to `metric-pipeline`.

Required behavior:

- Compose validation, transformation, enrichment, and output stages.
- Add reusable components without inheritance-style hierarchies.
- Track per-stage statistics.
- Log per-stage outcomes with structured zap fields.

**Review focus**

- Clear composition
- Avoiding fake inheritance
- Explicit data flow
- Component boundaries
- Structured logging consistency

### Module 2.3 - Clean Architecture, Ports, And Adapters In Go

**Goals**

- Learn hexagonal architecture as a practical dependency-direction tool, not ceremony.
- Learn the dependency rule: domain code should not depend on HTTP, Postgres, queues, zap, or framework details.
- Learn ports and adapters: domain/service ports, HTTP adapters, database adapters, queue adapters, and test adapters.
- Learn when repository interfaces help and when direct database access is simpler.
- Learn domain models vs transport DTOs vs persistence records.
- Learn domain events vs direct function calls.
- Learn folder structure for small services without over-engineering.

**Under the hood**

- Why interfaces are usually owned by the consumer in Go.
- How package boundaries enforce architectural boundaries.
- How infrastructure details leak into domain logic.
- How too much architecture can slow down simple systems.

**Project 8A**

Refactor `metric-pipeline` into a small hexagonal service design.

Required behavior:

- Keep metric domain models free of HTTP, database, queue, and zap dependencies.
- Define small ports for storage, event publishing, and external delivery only where useful.
- Implement at least one in-memory adapter and one file or HTTP adapter.
- Add tests using fake adapters.
- Keep logging in application/service or adapter boundaries, not pure domain functions.
- Write a short architecture note explaining package boundaries.

**Public engineering output - optional, Tier B**

- Minimum evidence: ports-and-adapters diagram plus one dependency-direction decision and one abstraction deliberately rejected.
- A short post or 2-5 minute walkthrough may explain how the architecture stayed useful without becoming ceremony.
- Stronger architecture-evolution potential if a later database or queue adapter forces the boundaries to change.

**Review focus**

- Dependency direction
- Interface placement
- Domain purity without dogma
- Adapter simplicity
- Avoiding architecture theater

### Module 2.4 - The `io` Package And Streaming Design

**Goals**

- Learn `io.Reader`, `io.Writer`, `io.Closer`, and friends.
- Learn buffering with `bufio`.
- Learn streaming instead of loading everything into memory.
- Learn `io.Copy`, `io.MultiWriter`, and `bytes.Buffer`.

**Under the hood**

- Why `io.Reader` is central to Go.
- Streaming memory benefits.
- Buffering tradeoffs.
- EOF as a signal, not always an error.

**Project 9**

Build `stream-metrics`, a streaming JSON-lines processor.

Required behavior:

- Accept input from a file or stdin.
- Write output to a file or stdout.
- Process records without loading the whole input into memory.
- Use buffered IO intentionally.
- Log throughput, invalid records, and output destination using zap.

**Review focus**

- Correct `io` abstractions
- EOF handling
- Memory footprint
- Resource cleanup
- Useful operational logs

### Module 2.5 - Standard Library Utilities

**Goals**

- Learn commonly used standard packages: `time`, `strings`, `strconv`, `errors`, `flag`, `os`, `path/filepath`, `encoding/json`, `sort`, `slices`, and `maps`.
- Learn when to use standard library tools before adding dependencies.
- Learn practical CLI design with flags.

**Under the hood**

- Time values and monotonic clock readings.
- Sorting and allocation considerations.
- File path portability.
- Standard library stability philosophy.

**Project 10**

Build `metricctl`, a polished CLI for filtering, sorting, and summarizing metric streams.

Required behavior:

- Support flags for input, output, filter expression, sort order, and summary mode.
- Validate flag combinations.
- Use standard library utilities wherever appropriate.
- Produce structured run logs with zap.

**Review focus**

- Standard library fluency
- CLI ergonomics
- Flag validation
- Error messages
- Zap logger lifecycle and field design

### Module 2.6 - HTTP Servers, Middleware, And JSON APIs

**Goals**

- Learn `net/http`.
- Learn handlers, handler funcs, muxes, request and response lifecycles.
- Learn middleware composition.
- Learn JSON API request validation and response writing.
- Learn graceful shutdown basics.
- Learn REST vs gRPC decision-making.
- Learn cursor pagination for list endpoints.
- Learn idempotency keys for write endpoints.
- Learn webhook receiver and sender design.

**Under the hood**

- How `http.Server` accepts and dispatches requests.
- Request body streaming.
- Connection reuse.
- Handler concurrency model.
- Pagination consistency and stable sort keys.
- Retry-safe API behavior.

**Project 11**

Build `metric-api`, an HTTP API around your metric summarizer.

**Required behavior**

- Provide endpoints to submit metrics and query summaries.
- Add cursor pagination to one list endpoint.
- Make one write endpoint idempotent.
- Add either a webhook receiver or a webhook delivery stub.
- Add custom middleware for request ID, structured access logs, panic recovery, and timing.
- Use zap for all request and server logs.
- Return consistent JSON errors.
- Include basic integration tests.

**Review focus**

- Handler shape
- Middleware correctness
- Request body handling
- JSON error responses
- REST API design tradeoffs
- Pagination and idempotency
- Webhook failure behavior
- Zap fields for HTTP metadata

### Module 2.6A - Reliability Foundations For Service Owners

This mandatory module introduces reliability when you first own a real networked service. It is backend engineering doctrine, not an SRE specialization.

**Goals**

- Learn user journeys, critical paths, service boundaries, and ownership.
- Learn SLIs, SLOs, SLAs, error budgets, burn rate, and error-budget policy.
- Learn availability percentages, allowed downtime, request-based availability, and dependency composition.
- Learn latency percentiles and why averages can hide user pain.
- Learn correctness, freshness, durability, and throughput SLIs for different service types.
- Learn reliability target tradeoffs: user value, engineering cost, change velocity, and over-reliability.
- Learn basic production-readiness questions before launch.

**Under the hood**

- Why `99.9%` availability is a ratio over a defined window, not a universal property.
- Why request-based and time-based availability can tell different stories.
- Why serial dependencies multiply risk and naive multiplication has important assumptions.
- Why percentile aggregation and low-traffic services complicate SLO evaluation.
- Why an SLA adds consequences while an SLO provides a target.
- Why an error budget is a decision mechanism, not permission to cause avoidable outages.

**Project SRE-1**

Add a focused reliability review to `metric-api`.

Required behavior:

- Define at least two critical user journeys.
- Specify one availability SLI and one latency SLI using explicit good-event and valid-event definitions.
- Set justified SLO targets and measurement windows.
- Add a small tested Go package or command that calculates allowed bad events, consumed budget, remaining budget, and burn rate from supplied measurements.
- Reject impossible measurements and invalid percentage targets.
- Estimate the reliability of one serial dependency path and document the model's limitations.
- Write a basic error-budget policy explaining when risky releases continue, slow down, or pause.
- Produce `evidence/sre/reliability-review.md` with assumptions and sample calculations.

Prometheus implementation is not required yet. Later observability modules will connect these definitions to real measurements and alerts.

**Public engineering output - optional, Tier B**

- Minimum evidence: user-journey map, explicit SLI equations, sample error-budget calculations, and stated assumptions.
- A short post or video may explain why the chosen SLO differs from a vanity `99.99%` target.
- Do not imply that calculated targets are measured production reliability.

**Review focus**

- Correct reliability math
- User-centered SLI definitions
- Explicit windows and assumptions
- Boundary tests
- Error-budget decision quality
- Restraint: no premature monitoring platform

### Module 2.7 - Testing Strategy, Fuzzing, And Maintainable Test Suites

**Goals**

- Learn table-driven tests beyond the basics.
- Learn `testify/assert` and `testify/require`, and when plain standard-library tests are better.
- Learn test helpers, golden files, fixtures, fakes, mocks, and when each is appropriate.
- Learn interface-based dependency mocking without generating fake architecture just for tests.
- Learn integration tests with `httptest` and temporary files/directories.
- Learn fuzz testing for parsers and validators.
- Learn coverage as a signal, not a scoreboard.

**Under the hood**

- How Go names and discovers tests.
- Why test package boundaries affect API design.
- How fuzzing mutates inputs and preserves failures.
- Why deterministic tests matter in concurrent and networked code.
- How assertion libraries can improve readability or hide intent.

**Project 11A**

Build `metric-rules`, a validation engine for metric records and pipeline policies.

Required behavior:

- Support composable validation rules.
- Return structured validation errors.
- Include table tests for common cases.
- Use `testify/require` or `testify/assert` in at least one test file, then explain whether it helped.
- Include error-path tests.
- Include one fake or mock implementation behind a small interface.
- Include at least one fuzz test for malformed input.
- Include a benchmark for a common validation path.
- Use zap only in executable or integration boundaries, not deep pure validation functions.

**Public engineering output - optional, Tier B**

- Minimum evidence: one fuzz-discovered or deliberately seeded failure, the minimized input, regression test, and resulting fix.
- Publish a short debugging note or video only when the test strategy reveals more than ordinary assertion syntax.
- A useful angle is what fuzzing found that example-based tests did not.

**Review focus**

- Test readability
- Assertion discipline
- Useful fixtures
- Fakes instead of overbuilt mocks
- Interface-based mocks without over-abstraction
- Fuzz target safety
- Clear separation between pure logic and logging

### Module 2.8 - Performance, Profiling, And Allocation Discipline

**Goals**

- Learn benchmark design and allocation reporting.
- Learn Go benchmark functions with `testing.B`, `b.N`, `b.ReportAllocs`, and stable benchmark inputs.
- Learn `pprof` CPU and memory profiles.
- Learn escape analysis output.
- Learn buffer reuse, retained backing arrays, and `sync.Pool` tradeoffs.
- Learn when optimization is justified and how to document tradeoffs.

**Under the hood**

- Why benchmark loops use `b.N`.
- Heap allocation and garbage collection pressure.
- Accidental memory retention through slices.
- Cache locality and struct field layout at a practical level.
- Why `sync.Pool` is not a general-purpose object cache.

**Project 11B**

Build `metric-indexer`, a high-throughput local file indexer for metric data files.

Required behavior:

- Scan directories and collect file metadata.
- Filter by extension, size, modified time, and content signature.
- Include a naive implementation and one measured improvement.
- Provide benchmarks with allocation counts.
- Capture at least one CPU or memory profile and write a short note interpreting it.
- Log scan lifecycle, counts, elapsed time, and warnings with zap.

**Public engineering output - mandatory, Tier B**

- Minimum evidence: reproducible baseline, benchmark methodology, allocation counts, profile, hypothesis, change, and before/after table.
- Publish one short technical post and one 2-5 minute video explaining what measurement changed your understanding.
- Add an article or talk-candidate note only if the result exposes a reusable performance lesson.

**Review focus**

- Benchmark realism
- Allocation reduction without cleverness for its own sake
- Profile interpretation
- Avoiding retained large buffers
- Logging outside hot loops unless sampled or justified

### Module 2.9 - Generics, Reflection, And Code Generation Boundaries

**Goals**

- Learn type parameters and constraints.
- Learn when generics improve type safety and when interfaces are simpler.
- Learn the basics of reflection and why production code should use it carefully.
- Learn `go:generate` as a workflow for generated code.
- Connect generated Go code to protobuf, mocks, and other tooling later in the course.

**Under the hood**

- How generic functions are type-checked.
- Interface constraints vs ordinary interfaces.
- Reflection costs and loss of compile-time guarantees.
- Why generated code should be reproducible and reviewed differently than handwritten code.

**Project 11C**

Add a small generic utility package to the metrics toolkit.

Required behavior:

- Implement a few generic helpers only where they remove duplication clearly.
- Avoid using reflection unless you can justify it in writing.
- Add tests proving type behavior and edge cases.
- Add a `go generate` example that is harmless and reproducible.
- Keep zap out of generic utility code unless there is an operational boundary.

**Review focus**

- Restraint with generics
- Constraint design
- Avoiding reflection-driven architecture
- Reproducible generation
- Simpler alternatives considered

### Module 2.10 - Open-Source Repository Archaeology And First Upstream Contribution

**Goals**

- Learn how to enter an unfamiliar Go codebase without needing someone to explain it first.
- Learn repository archaeology through package graphs, tests, build commands, history, issues, pull requests, releases, and design documents.
- Learn how maintainers communicate scope, compatibility, quality, and governance expectations.
- Learn to reproduce and reduce a real bug before proposing a fix.
- Learn issue triage, contribution etiquette, focused pull-request design, and review-response discipline.
- Learn licensing, DCO, CLA, code-of-conduct, generated-code, and security-disclosure basics.
- Learn how to use AI without transferring review burden or submitting work you do not understand.
- Select a primary ecosystem for the repeat-contribution campaign that continues through later phases.

**Under the hood**

- How Go package boundaries, `internal/`, build tags, generated files, module versions, and test fixtures reveal repository architecture.
- How `git log`, `git show`, `git blame`, release notes, and prior design discussions explain why code has its current shape.
- Why a technically correct patch can still be wrong for compatibility, maintenance cost, project scope, or release policy.
- Why issue reproduction, test evidence, and reviewability reduce maintainer workload.
- Why pull-request acceptance is not fully controlled by the contributor.

**Project 11D**

Complete a first meaningful contribution to a real Go open-source project.

Required behavior:

- Research at least three candidate repositories using the project-selection rubric.
- Select one repository with active maintainers, a runnable test workflow, and a contribution path matched to your current skill.
- Read and follow all contribution, conduct, security, licensing, DCO/CLA, and AI-use policies.
- Build the project and run its relevant tests locally before proposing a change.
- Choose a real bug, missing regression test, operational problem, compatibility issue, or maintainers-approved documentation gap.
- Search prior issues and pull requests, reproduce the problem, and document the smallest credible scope.
- Communicate with maintainers before substantial implementation when scope is uncertain.
- Submit a focused patch with tests or another repository-appropriate verification method.
- Respond to review comments with technical reasoning and respectful iteration.
- Add `evidence/open-source/first-contribution.md` containing links, investigation notes, decisions, review feedback, outcome, and lessons.

The project is complete based on the quality of your investigation, communication, patch, and follow-through. Merge is desirable but not a requirement because maintainers control project scope and acceptance.

Trivial typo-only changes, generated contribution spam, mass issue claiming, unsolicited broad refactors, and AI-written code you cannot defend do not satisfy this project.

**Public engineering output - mandatory public trail**

- Minimum evidence: public issue, discussion, or pull-request links where appropriate, plus the honest retrospective already required under `evidence/open-source/`.
- The contribution trail itself is the mandatory public artifact; do not manufacture a social post when there is no safe technical lesson.
- A post or 2-5 minute video is optional and should focus on reproduction, subsystem behavior, review-driven change, or a rejected assumption rather than merge status.

**Review focus**

- Repository comprehension
- Problem reproduction and scope discipline
- Alignment with local Go style
- Test and compatibility evidence
- Maintainer empathy and communication quality
- Honest AI provenance
- Security and disclosure discipline
- Quality of the public engineering trail

### Public Engineering Checkpoint - Phase 2

- Complete P1 by publishing the measured Module 2.8 investigation and preserving the verifiable Module 2.10 contribution trail.
- Review optional architecture, reliability, fuzzing, and HTTP evidence; publish only the artifact with the clearest original observation.
- Check that GitHub now shows tests, reproducible benchmarks, thoughtful package boundaries, and respectful open-source work rather than only CLI exercises.

## Phase 3 - Concurrency

### Module 3.1 - Goroutines And The Scheduler

**Goals**

- Learn `go` statements and goroutine lifetimes.
- Understand when concurrency helps and when it does not.
- Learn basic coordination.
- Learn `errgroup`-style structured concurrency.
- Learn race detection.

**Under the hood**

- Goroutines vs OS threads.
- M:N scheduling at a high level.
- Stack growth.
- Preemption and blocking calls at a practical level.
- Data races and the memory model.

**Project 12**

Build `parallel-ingest`, a concurrent file processor.

Required behavior:

- Process multiple input files concurrently.
- Limit concurrency.
- Aggregate summaries safely.
- Cancel sibling work when one required task fails.
- Run with the race detector.
- Log worker lifecycle and per-file outcomes with zap.

**Review focus**

- Goroutine lifetime control
- Race-free aggregation
- Bounded concurrency
- Structured goroutine ownership
- Error collection
- Logging without interleaved text output

### Module 3.2 - Channels And Pipeline Patterns

**Goals**

- Learn unbuffered and buffered channels.
- Learn channel direction.
- Learn closing channels.
- Learn `select`, cancellation cases, timeout cases, and default cases.
- Learn fan-out, fan-in, and pipeline cancellation basics.

**Under the hood**

- Channel send and receive synchronization.
- Buffer capacity and blocking.
- Deadlocks.
- Ownership of channel closing.
- Fairness, starvation, and hidden unbounded queues.

**Project 13**

Build `channel-pipeline`, a concurrent metric processing pipeline.

Required behavior:

- Use stages connected by channels.
- Include reader, parser, validator, summarizer, and writer stages.
- Support bounded buffers.
- Shut down cleanly on errors.
- Use `select` to respect cancellation while sending and receiving.
- Log per-stage counts and shutdown reasons using zap.

**Review focus**

- Channel ownership
- Closing discipline
- Backpressure
- Load shedding where appropriate
- Avoiding goroutine leaks
- Clear error propagation

### Module 3.3 - WaitGroups, Mutexes, And Shared State

**Goals**

- Learn `sync.WaitGroup`.
- Learn `sync.Mutex` and `sync.RWMutex`.
- Learn `sync.Once`.
- Learn atomic counters and flags using `sync/atomic`.
- Learn when shared state is simpler than channels.
- Learn lock scope.

**Under the hood**

- Happens-before relationships.
- Mutex contention.
- False sharing at a high level.
- Atomic memory ordering at a practical level.
- Race detector strengths and limits.

**Project 14**

Build `live-summary`, an in-memory summary service with concurrent updates.

Required behavior:

- Accept concurrent metric updates.
- Maintain shared summary state safely.
- Expose snapshot reads.
- Use atomic counters only where they simplify the design.
- Benchmark update and read paths.
- Log lock-sensitive operational events carefully, without logging inside hot critical sections unless justified.

**Public engineering output - optional, Tier B**

- Minimum evidence: synchronization diagram, benchmark results under different reader/writer ratios, and race-detector output.
- A post or video may explain why a mutex, channel, or atomic design won for this workload.
- Performance claims must include contention conditions and hardware/runtime context.

**Review focus**

- Correct synchronization
- Lock scope
- Atomics vs locks
- Benchmark quality
- Race detector usage
- Avoiding expensive logging in hot paths

### Module 3.4 - Context, Cancellation, Timeouts, And Shutdown

**Goals**

- Learn `context.Context`.
- Learn cancellation, deadlines, and values.
- Learn request-scoped context in HTTP.
- Learn graceful service shutdown.
- Learn avoiding context misuse.

**Under the hood**

- Context tree cancellation.
- Deadline propagation.
- Why context values are not general dependency injection.
- Cancellation and goroutine leaks.

**Project 15**

Upgrade `metric-api` with cancellation-aware processing and graceful shutdown.

Required behavior:

- Respect request cancellation.
- Add server read, write, and idle timeouts.
- Implement graceful shutdown on signals.
- Propagate request IDs into logs safely.
- Add tests for cancellation behavior where practical.

**Review focus**

- Context propagation
- Timeout selection
- Shutdown correctness
- Avoiding context abuse
- Logs that explain cancellation without noise

### Module 3.5 - Production Concurrency Patterns

**Goals**

- Learn worker pools.
- Learn rate limiting.
- Learn retries with backoff.
- Learn retry budgets, jitter, circuit breakers, and bulkheads.
- Learn singleflight-style duplicate suppression.
- Learn when to use existing libraries.

**Under the hood**

- Queue pressure.
- Retry storms.
- Idempotency concerns.
- Circuit breaker failure modes.
- Tail latency and saturation.

**Project 16**

Build `resilient-forwarder`, a concurrent metric forwarder.

Required behavior:

- Read metrics from input.
- Forward them to an HTTP endpoint.
- Use bounded worker pools.
- Implement retry with backoff and context cancellation.
- Add retry limits and jitter.
- Add a simple circuit-breaker or load-shedding policy.
- Rate-limit outbound requests.
- Log attempts, failures, retries, and final outcomes with zap.

**Public engineering output - optional, Tier B**

- Minimum evidence: worker/queue diagram, saturation experiment, retry or breaker failure, and throughput/latency measurements.
- A strong post or video angle is where adding workers stopped helping or retries amplified load.
- Promote to a talk candidate only when the evidence supports a broader bounded-concurrency lesson.

**Review focus**

- Backpressure
- Retry safety
- Circuit-breaker correctness
- Context-aware waits
- Worker pool shutdown
- Structured logs suitable for debugging production incidents

### Public Engineering Checkpoint - Phase 3

- Compare the strongest race, cancellation, backpressure, contention, or saturation evidence across the concurrency projects.
- Keep routine worker-pool implementations private; publish only when a measurement or failure changes the design.
- Rehearse a teach-back that accounts for every goroutine's owner, stop condition, queue bound, and failure path.

## Phase 3A - Production Systems Diagnosis For Backend Engineers

This compact mandatory phase teaches the Linux, networking, and troubleshooting depth needed to own backend services in production. It follows concurrency so the diagnostic project can use contexts, bounded parallelism, and clean shutdown, and precedes data systems so later Postgres, Redis, Kafka, and Kubernetes failures can be reasoned about from the bottom up.

Infrastructure choice: Docker plus a disposable local Linux VM where host behavior matters. Cloud is unnecessary. Resource-exhaustion exercises must use explicit limits and must never target the workstation broadly.

### Module 3A.1 - Linux, Networking, And Hypothesis-Driven Troubleshooting

**Goals**

- Learn process lifecycle, signals, exit status, CPU, load, memory, page cache, swap, OOM behavior, file descriptors, filesystems, inodes, disk I/O, permissions, limits, cgroups, and container resource behavior.
- Learn the practical request path through DNS, routing, firewall, TCP, TLS, HTTP, proxy/load balancer, application, and dependency.
- Distinguish name-resolution failure, refusal, reset, timeout, certificate failure, proxy failure, application failure, and dependency failure.
- Learn safe diagnostic use of `/proc`, `ps`, `top`, `pidstat`, `vmstat`, `free`, `iostat`, `df`, `du`, `lsof`, `dmesg`, `journalctl`, `strace`, `ip`, `ss`, `dig`, `getent`, `curl`, `openssl s_client`, `mtr`, and bounded `tcpdump`.
- Learn to establish impact, scope, timing, affected dimensions, and recent changes before selecting a cause.
- Learn observation -> hypothesis -> discriminating test -> result -> decision.
- Learn to separate mitigation, recovery verification, root-cause analysis, and prevention.
- Learn evidence preservation, command safety, redaction, escalation, and honest uncertainty.

**Under the hood**

- Why high load does not necessarily mean high CPU, and free memory does not mean absence of memory pressure.
- Why free bytes, free inodes, open descriptors, and deleted-open files are separate filesystem concerns.
- Why cgroup limits can OOM-kill or throttle a process while the host still has capacity.
- Why DNS success does not prove TCP, TLS, HTTP, or application health.
- Why refusal, reset, and timeout represent different observations.
- Why retries, long timeouts, connection pools, NAT, and ephemeral ports can amplify intermittent failures.
- Why changing several variables at once destroys diagnostic evidence.
- Why a safe mitigation may be justified before the complete root cause is known.

**Project SRE-2**

Complete `service-doctor-lab`, a controlled production-diagnosis project around one Go HTTP service.

Required behavior:

- Create a Docker Compose lab containing the service, one dependency, explicit resource limits, health endpoints, and structured logs.
- Add one small Go diagnostic command that performs bounded DNS, TCP, TLS or HTTP, process/resource, and dependency checks relevant to the lab.
- Use an overall deadline, per-check deadlines, bounded concurrency, cancellation, output-size limits, and secret-safe output.
- Report unavailable or permission-restricted evidence without abandoning all diagnostics.
- Diagnose controlled failures covering CPU or memory pressure, disk/inode/file-descriptor trouble, bad DNS, closed or slow connection, TLS or HTTP failure, and dependency timeout.
- Use standard Linux/network tools as well as application telemetry; explain what question each selected command answers.
- For every scenario record impact, observations, hypotheses, selected tests, evidence, mitigation, recovery verification, and follow-up.
- Create one practical runbook and improve it after a fresh-session attempt to use it.
- Add `evidence/sre/production-diagnostics.md`.

Optional SRE/platform extensions:

- Expand the diagnostic command into a reusable read-only `host-doctor`.
- Build a detailed phased `network-doctor` with IPv4/IPv6 and certificate-chain reporting.
- Build a redacted multi-source `triage-bundle` collector.
- Perform deeper packet-capture, system-call, pressure-stall, or systemd analysis.
- Measure recurring diagnostic toil and automate it with dry-run, audit, and rollback controls.

**Public engineering output - mandatory, Tier B**

- Minimum evidence: request-path diagram, redacted observation/hypothesis/test/result timeline, selected command evidence, mitigation, and verified recovery.
- Publish one technical post and one 2-5 minute debugging walkthrough, clearly labeled as a controlled local incident.
- A talk candidate is appropriate only if the investigation exposes a non-obvious systems interaction or reusable diagnostic method.

**Review focus**

- Correct Linux and request-path mental models
- Hypothesis quality and information gain
- Interpretation rather than command dumping
- Safe, bounded diagnostics
- Timeout and cancellation behavior
- Mitigation and verification discipline
- Redaction and evidence chronology

### Public Engineering Checkpoint - Phase 3A

- Complete the mandatory synthetic diagnosis post and video with a redacted evidence timeline and explicit lab disclosure.
- Add the strongest diagnostic method or systems interaction to `evidence/public/talk-candidates/` only when it supports a reusable thesis.
- Confirm that the public story separates symptom, observation, hypothesis, mitigation, root cause, and verified recovery.

## Phase 4 - PostgreSQL, NoSQL, And Data Systems For Go Engineers

This phase makes PostgreSQL a first-class part of the curriculum. A senior backend Go engineer should not treat the database as a black box. You should understand how Go code, connection pools, transactions, locks, indexes, query plans, vacuum, and operational failure modes interact.

### Module 4.1 - PostgreSQL Foundations With Go

**Goals**

- Learn PostgreSQL setup for local development.
- Learn `pgx`, `pgxpool`, and how they compare with `database/sql`.
- Learn where generated SQL tools such as `sqlc` fit in production Go services.
- Learn context-aware queries and command execution.
- Learn connection pool sizing, acquisition timeouts, and saturation.
- Learn migrations and schema ownership.
- Learn integration tests against a real Postgres database.
- Learn when to use raw SQL, query builders, or generated SQL tools.

**Under the hood**

- Client connections vs pooled connections.
- Server-side prepared statements at a practical level.
- Query cancellation through context.
- Why database integration tests catch bugs mocks cannot.

**Project 16A**

Build `metric-store-pg`, a Postgres-backed metric storage package.

Required behavior:

- Create migrations for metrics and ingestion metadata.
- Use context-aware `pgx` or `database/sql` calls.
- Configure a connection pool deliberately.
- Insert and query metrics by time range.
- Add integration tests using a real Postgres instance.
- Log connection, migration, query latency, and storage errors with zap at service boundaries.

**Review focus**

- Schema clarity
- Context propagation
- Pool configuration
- Migration discipline
- Integration test quality
- Safe logging around database errors

### Module 4.1A - Production SQL Access With sqlc

**Goals**

- Learn why many production Go teams prefer explicit SQL plus generated type-safe Go code.
- Learn `sqlc` project structure: migrations, query files, `sqlc.yaml`, generated packages, and application adapters.
- Learn how `sqlc` works with `pgx` and `pgxpool`.
- Learn named queries, `:one`, `:many`, `:exec`, and transaction-bound query execution.
- Learn nullable database values and how they map into Go types.
- Learn custom type overrides for timestamps, UUIDs, JSONB, enums, and domain-specific IDs.
- Learn how to keep generated code out of domain models and HTTP handlers.
- Learn when direct `pgx` calls may still be clearer than `sqlc`.

**Under the hood**

- `sqlc` validates SQL against schema and generates Go methods, but it does not design your schema for you.
- Generated query code is infrastructure code, not domain logic.
- SQL query shape still determines indexes, locks, latency, and transaction behavior.
- Type safety reduces a class of runtime bugs, but integration tests still matter.
- Regenerating code must be part of the normal development workflow and CI checks.

**Project 16A-SQLC**

Refactor or rebuild `metric-store-pg` using `sqlc`.

Required behavior:

- Keep migrations as the source of truth for schema.
- Add `sqlc.yaml` and query files for metric insertion, idempotent insertion, time-range queries, and summary queries.
- Generate a small database package from SQL.
- Use `pgxpool` for normal queries.
- Use transaction-bound generated queries for at least one multi-step write.
- Keep generated types from leaking into your domain/API layer where that would create coupling.
- Add integration tests against a real Postgres instance.
- Document how to regenerate code and how CI verifies generated code is current.
- Log query names, latency, rows affected, and database error categories with zap at service boundaries.

**Review focus**

- SQL clarity
- Generated-code boundary
- Migration/query consistency
- Transaction use with generated queries
- Nullable/custom type handling
- Integration tests
- CI workflow for generated code

### Module 4.2 - PostgreSQL Transactions And Isolation

**Goals**

- Learn ACID guarantees.
- Learn PostgreSQL isolation levels: Read Uncommitted, Read Committed, Repeatable Read, and Serializable.
- Learn dirty reads, non-repeatable reads, phantom reads, write skew, and serialization anomalies.
- Learn transaction retries and idempotent transaction design.
- Learn how Go context cancellation interacts with transactions.

**Under the hood**

- PostgreSQL MVCC at a practical level.
- Why PostgreSQL treats Read Uncommitted like Read Committed.
- Snapshot behavior in Repeatable Read.
- Serializable failures and retry loops.
- How long transactions create operational pain.

**Project 16B**

Build `metric-billing-ledger`, a transactional write path for metric usage accounting.

Required behavior:

- Record usage events and account balances transactionally.
- Demonstrate a race or anomaly under a weaker isolation level.
- Fix the design using proper isolation, locking, constraints, or retry logic.
- Add tests for duplicate submissions and serialization retry behavior.
- Log transaction attempts, retries, conflicts, and final outcomes with zap.

**Public engineering output - optional, Tier B**

- Minimum evidence: concurrent transaction timeline, anomaly reproduction, isolation level, fix, and invariant tests.
- A post or video may explain the anomaly and why the chosen lock, constraint, or retry resolves it.
- Never generalize from one isolation experiment without stating the database and workload assumptions.

**Review focus**

- Isolation-level reasoning
- Transaction lifetime
- Retry correctness
- Idempotency
- Error classification

### Module 4.3 - PostgreSQL Locking, Deadlocks, And Job Queues

**Goals**

- Learn row locks with `SELECT FOR UPDATE` and `SELECT FOR SHARE`.
- Learn `SKIP LOCKED` for concurrent job queue workers.
- Learn advisory locks and when they are appropriate.
- Learn deadlock detection and prevention.
- Learn `lock_timeout`, `statement_timeout`, and blocked-query diagnosis.

**Under the hood**

- Lock modes at a practical level.
- Blocking vs skipping locked rows.
- Deadlock cycles and PostgreSQL deadlock detection.
- Why consistent lock ordering matters.
- How database-backed queues fail under poor indexing or long transactions.

**Project 16C**

Build `pg-metric-jobs`, a Postgres-backed job queue.

Required behavior:

- Store jobs in Postgres.
- Claim jobs concurrently with `FOR UPDATE SKIP LOCKED`.
- Track attempts, status, lease time, and failure reason.
- Requeue expired jobs safely.
- Add tests with multiple workers.
- Log claim, ack, retry, dead-letter, lock timeout, and worker shutdown events with zap.

**Public engineering output - optional, Tier B**

- Minimum evidence: lock/worker sequence diagram, `SKIP LOCKED` behavior, one blocked or deadlock scenario, and recovery evidence.
- A short walkthrough may compare a database-backed queue with a broker-backed queue for this workload.
- Talk potential appears if lock ordering or queue indexing creates a surprising production-style failure.

**Review focus**

- Locking correctness
- Worker concurrency safety
- Deadlock prevention
- Index support for queue queries
- Operational logs for stuck jobs

### Module 4.4 - PostgreSQL Query Plans And Performance

**Goals**

- Learn `EXPLAIN` and `EXPLAIN ANALYZE`.
- Learn sequential scan, index scan, bitmap scan, nested loop join, hash join, and merge join.
- Learn how to identify N+1 query problems.
- Learn `pg_stat_statements` for finding slow and frequent queries.
- Learn query latency budgeting from Go services.

**Under the hood**

- Planner estimates vs actual rows.
- Table statistics and selectivity.
- Join strategy tradeoffs.
- Why fast local queries can still fail under production cardinality.

**Project 16D**

Build `metric-query-lab`, a query performance lab.

Required behavior:

- Seed Postgres with enough metric data to make query plans meaningful.
- Write at least three important queries.
- Capture `EXPLAIN ANALYZE` before and after optimization.
- Identify and fix one N+1 pattern.
- Use `pg_stat_statements` or documented equivalent to find hot queries.
- Add Go benchmarks around one query path.
- Log query name, row count, elapsed time, and error context with zap.

**Public engineering evidence - feeds Module 4.5**

- Preserve seed scale, SQL, original plans, timings, row-estimate errors, N+1 evidence, and benchmark methodology.
- Do not publish the optimization story yet; Module 4.5 combines query and index evidence into one stronger case study.

**Review focus**

- Plan interpretation
- Measured optimization
- N+1 detection
- Benchmark realism
- Query observability

### Module 4.5 - PostgreSQL Indexing Depth

**Goals**

- Learn B-tree indexes deeply enough to reason about equality, range, sorting, and composite keys.
- Learn partial indexes for condition-specific access paths.
- Learn expression indexes for computed lookups.
- Learn covering indexes with `INCLUDE`.
- Learn GIN indexes for arrays, JSONB, and full-text search.
- Learn index bloat and write-amplification tradeoffs.

**Under the hood**

- Index selectivity.
- Left-prefix behavior for composite indexes.
- Index-only scans and visibility maps.
- Why every index speeds some reads and slows some writes.

**Project 16E**

Optimize `metric-query-lab` with deliberate indexing.

Required behavior:

- Add one composite B-tree index.
- Add one partial index.
- Add one expression or covering index.
- Add one GIN index if using JSONB, arrays, or full-text metadata.
- Document the query plan impact of each index.
- Remove or reject at least one unnecessary index with reasoning.
- Log migration/index creation outcomes with zap.

**Public engineering output - mandatory, Tier B**

- Minimum evidence: workload, before/after `EXPLAIN ANALYZE`, timing table, index size/write-cost notes, correctness tests, and the rejected index.
- Publish one technical post and one 2-5 minute query-plan walkthrough combining evidence from Modules 4.4-4.5.
- Add a deep-article or talk-candidate note if changed cardinality or workload invalidates an apparently successful optimization.

**Review focus**

- Index choice justification
- Before/after evidence
- Write-cost awareness
- Avoiding index cargo culting
- Clear documentation

### Module 4.6 - Autovacuum, Bloat, And PostgreSQL Operations

**Goals**

- Learn MVCC dead tuples and table/index bloat.
- Learn autovacuum purpose, thresholds, and tuning basics.
- Learn `VACUUM`, `ANALYZE`, and when manual maintenance is justified.
- Learn bloat monitoring signals.
- Learn production-safe migration and maintenance habits.

**Under the hood**

- Tuple visibility.
- Long-running transactions and vacuum starvation.
- Statistics freshness.
- Why deletes and updates can create storage growth.

**Project 16F**

Add operational maintenance awareness to the Postgres metric system.

Required behavior:

- Create an update/delete workload that can produce dead tuples.
- Observe table statistics before and after vacuum/analyze.
- Document autovacuum-related settings and what you would monitor.
- Add a migration safety checklist.
- Add health/readiness behavior that detects database connectivity and basic dependency health.
- Log maintenance observations and DB health checks with zap.

**Review focus**

- MVCC understanding
- Operational caution
- Maintenance documentation
- Health check realism
- Avoiding unsafe production assumptions

### Module 4.7 - pgvector And Vector Search In PostgreSQL

**Goals**

- Learn when storing embeddings in Postgres is appropriate.
- Learn pgvector data types and similarity operators.
- Learn exact search vs approximate nearest neighbor search.
- Learn HNSW vs IVFFlat tradeoffs.
- Learn HNSW `m`, `ef_construction`, and query-time recall tuning.
- Learn IVFFlat `lists` and probing tradeoffs.
- Learn metadata filtering without destroying index usefulness.
- Learn embedding update and reindexing strategies.

**Under the hood**

- Recall vs latency.
- Build time vs query time.
- Vector index memory and maintenance costs.
- Why ANN results are approximate.
- Planner behavior when combining vector search and metadata filters.

**Project 16G**

Build `metric-semantic-search`, a pgvector-backed semantic search service for metric descriptions or incident notes.

Required behavior:

- Store text metadata and vector embeddings.
- Implement exact vector search first.
- Add HNSW or IVFFlat and compare query latency/recall tradeoffs.
- Add metadata filters such as tenant, source, or time range.
- Document HNSW vs IVFFlat tuning choices.
- Add tests for filtering correctness.
- Log search latency, candidate count, filter fields, and index strategy with zap.

**Public engineering output - optional, Tier B**

- Minimum evidence: dataset description, exact-search baseline, ANN recall/latency results, filter behavior, and tuning values.
- A post or video may explain one HNSW/IVFFlat tradeoff using measured recall rather than generic claims.
- State embedding source, dataset limits, and whether results are synthetic.

**Review focus**

- Correct vector search semantics
- ANN tradeoff explanation
- Metadata filtering strategy
- Index tuning restraint
- Update/reindex plan

### Module 4.8 - Data Architecture Review: Go, Postgres, And Clean Boundaries

**Goals**

- Integrate clean architecture with real Postgres adapters.
- Decide repository pattern vs direct DB access case by case.
- Keep domain models free from infrastructure concerns.
- Design transaction boundaries around use cases.
- Model domain events and outbox-style delivery.
- Connect API idempotency to database constraints.

**Under the hood**

- Transaction script vs domain service tradeoffs.
- Outbox pattern and at-least-once delivery.
- Data consistency across HTTP/gRPC, queues, and Postgres.
- Why "clean architecture" fails when it ignores database realities.

**Project 16H**

Refactor the Postgres-backed metric service into a production-style data architecture.

Required behavior:

- Define clear domain, application, and adapter packages.
- Keep transaction ownership in application/use-case code.
- Use database constraints to enforce core invariants.
- Add an outbox or domain-event handoff for one async workflow.
- Add contract tests for one repository or adapter port.
- Write an architecture decision record explaining the boundaries.
- Use zap at orchestration and adapter boundaries.

**Review focus**

- Boundary quality
- Transaction ownership
- Domain vs persistence model separation
- Outbox/idempotency reasoning
- Architecture note clarity

### Module 4.9 - NoSQL Data Modeling And System Selection

**Goals**

- Learn what "NoSQL" actually means: document, key-value, wide-column, graph, and search-oriented stores.
- Learn the current job-market emphasis: MongoDB appears often for document workloads, but massive-scale data-intensive backend roles more often reward DynamoDB and Cassandra/ScyllaDB/Bigtable-style modeling judgment.
- Learn access-pattern-first data modeling.
- Learn denormalization, duplication, precomputed views, and query-driven schema design.
- Learn when NoSQL is appropriate and when Postgres is still the better answer.
- Learn consistency models: strong, eventual, read-your-writes, monotonic reads, and bounded staleness.
- Learn partition keys, sort keys, hot partitions, fan-out, fan-in, and global secondary index tradeoffs.
- Learn how NoSQL choices affect Go package boundaries, repository APIs, tests, and operational logs.

**Under the hood**

- Why many NoSQL systems trade joins and multi-row transactions for scale and predictable access paths.
- Partitioning and replication at a conceptual level.
- Read/write amplification.
- Storage-engine basics: B-trees vs LSM trees, compaction, tombstones, and TTL cleanup.
- Why secondary indexes in distributed systems are not magic.
- How data modeling becomes part of the API contract.

**Project 16I**

Build `metric-store-decision`, a data-modeling and selection exercise for a high-scale metric platform.

Required behavior:

- Define at least six real access patterns: ingest, latest-by-source, range query, tenant dashboard, alert lookup, and historical export.
- Model the same domain for Postgres, MongoDB-style document storage, DynamoDB-style key-value storage, and Cassandra/ScyllaDB/Bigtable-style wide-column storage.
- Explain partition keys, sort keys, indexes, duplication, and consistency tradeoffs.
- Identify hot-key risks and mitigation strategies.
- Add a small Go package that encodes one chosen key-design strategy and tests it.
- Write an architecture decision record explaining which store you would choose and why.
- Log simulated read/write decisions, partition keys, consistency mode, and fallback paths with zap.

**Review focus**

- Access-pattern clarity
- Store-selection reasoning
- Partition-key quality
- Consistency tradeoff honesty
- Avoiding NoSQL cargo culting
- Clean package boundaries around storage decisions

### Module 4.10 - Document Databases With Go

**Goals**

- Learn document modeling with MongoDB-style systems.
- Learn embedded documents vs references.
- Learn schema validation, schema drift, and document versioning.
- Learn document indexes, compound indexes, partial indexes, TTL indexes, and index selectivity.
- Learn aggregation pipelines and when they become hard to operate.
- Learn Go driver patterns for context-aware calls, decoding, pagination, and update operations.

**Under the hood**

- Document growth and update costs.
- Index memory and write amplification.
- Query planner behavior at a practical level.
- Eventual schema migration in schemaless-looking systems.
- How document shape affects allocation and decoding in Go.

**Project 16J**

Build `metric-catalog-docs`, a document-backed catalog for metric definitions, sources, tags, and alert rules.

Required behavior:

- Store metric definitions as documents with nested fields.
- Support lookup by ID, source, tag, and active alert status.
- Add document versioning for one schema change.
- Add appropriate indexes and explain them.
- Add pagination for list endpoints or CLI output.
- Add tests around document encoding/decoding and repository behavior.
- Log query filters, index assumptions, document version, and repository errors with zap.

**Review focus**

- Document shape quality
- Index choice
- Schema migration plan
- Context-aware driver use
- Avoiding domain leakage from database-specific document fields

### Module 4.11 - Wide-Column And Key-Value Systems At Scale

**Goals**

- Learn DynamoDB, Cassandra, ScyllaDB, and Bigtable-style modeling concepts for massive-scale access patterns.
- Learn partition key and sort key design.
- Learn single-table design as a pattern, and when it becomes too clever.
- Learn conditional writes, optimistic concurrency, TTLs, pagination, and idempotency records.
- Learn secondary indexes, sparse indexes, materialized views, and their consistency limits.
- Learn write-heavy design, hot partition avoidance, and time-bucketed keys.
- Learn quorum reads/writes conceptually for Cassandra-style systems.
- Learn when managed services such as DynamoDB are better than operating a cluster yourself.
- Learn when Cassandra/ScyllaDB/Bigtable-style systems make sense for high-write, multi-region, time-series, observability, or event-index workloads.

**Under the hood**

- Partition distribution and adaptive capacity concepts.
- LSM trees, memtables, SSTables, compaction, and tombstones at a practical level.
- Why wide partitions can become a production incident.
- Read repair, hinted handoff, and eventual consistency at a conceptual level.
- How page tokens and sort keys shape API design.

**Project 16K**

Build `metric-timeseries-nosql`, a wide-column/key-value model for high-volume metric ingestion and query.

Required behavior:

- Design keys for tenant, source, metric name, and time bucket.
- Support latest value lookup, time-range lookup, and idempotent ingest.
- Add conditional write behavior or a documented equivalent.
- Add TTL strategy for raw data retention.
- Model at least one secondary access pattern without pretending arbitrary queries are free.
- Add tests for key construction, pagination tokens, and duplicate-write handling.
- Log partition key, bucket, conditional-write outcome, page size, and consistency choice with zap.

**Review focus**

- Partition and sort key design
- Hot partition mitigation
- Idempotency and conditional writes
- Pagination correctness
- Honest secondary-index tradeoffs
- Operationally useful logs

### Module 4.11A - Massive-Scale NoSQL Lab: DynamoDB, Cassandra/ScyllaDB, And Bigtable Patterns

**Goals**

- Compare managed key-value/document systems, wide-column systems, and cloud-native massive-scale stores.
- Learn DynamoDB concepts: partition key, sort key, single-table design, GSIs, LSIs, conditional writes, TTL, streams, provisioned/on-demand capacity, throttling, and hot partitions.
- Learn Cassandra/ScyllaDB concepts: partition key, clustering columns, quorum reads/writes, consistency levels, compaction, tombstones, TTLs, repair, and token distribution.
- Learn Bigtable-style concepts: row keys, column families, tablets, time-series layouts, hotspotting, and reversed timestamps.
- Learn cost and operations tradeoffs: managed service limits vs self-managed cluster ownership.
- Learn how to design Go repository interfaces that hide product details without hiding access-pattern constraints.

**Under the hood**

- Massive NoSQL systems scale by constraining query shapes.
- Hot keys are application design bugs, not only database tuning problems.
- TTL and deletes can create tombstones or compaction pressure depending on the storage engine.
- Secondary indexes in distributed stores often trade query convenience for consistency, cost, and operational complexity.
- A good NoSQL design starts from known access patterns, expected cardinality, item size, write rate, and read latency.

**Project 16K-SCALE**

Build `metric-nosql-scale-lab`, a comparative NoSQL modeling lab.

Required behavior:

- Choose three access patterns from the metric platform: high-volume ingest, latest value lookup, and time-range query.
- Design the same workload for DynamoDB-style, Cassandra/ScyllaDB-style, and Bigtable-style storage.
- Implement one Go adapter against a local emulator or container where practical, such as DynamoDB Local or ScyllaDB/Cassandra in Docker.
- Add key-construction tests and pagination tests.
- Simulate a hot-key scenario and document mitigation.
- Model capacity: write units or write throughput, item size, partitions, storage growth, and expected read latency.
- Define behavior for duplicate events, TTL expiry, late data, and backfill.
- Add `evidence/nosql-scale.md` with store comparison, key diagrams, failure modes, and cost/ops notes.
- Log store type, partition key, sort/clustering key, consistency choice, page size, throttling or timeout category, and fallback decision with zap.

**Public engineering output - mandatory, Tier B**

- Minimum evidence: access-pattern and key diagrams, capacity model, hot-key experiment, mitigation, and honest managed-vs-operated tradeoffs.
- Publish one technical post and one 2-5 minute architecture video centered on why a naive partition key fails at scale.
- This becomes a talk candidate only when the comparison produces a concrete, reusable modeling insight.

**Review focus**

- Product selection honesty
- Access-pattern-first modeling
- Hot-partition mitigation
- Consistency and pagination correctness
- Capacity and cost reasoning
- Adapter boundary quality
- Evidence quality

### Module 4.12 - NoSQL Operations, Migrations, And Polyglot Persistence

**Goals**

- Learn operational signals for NoSQL systems: latency percentiles, throttling, hot partitions, compaction pressure, replica lag, and storage growth.
- Learn online migration strategies: dual writes, backfills, shadow reads, verification, and cutover.
- Learn polyglot persistence without turning the architecture into a tangle.
- Learn when to maintain separate write models and read models.
- Learn how to test storage adapters across relational and NoSQL implementations.
- Learn data retention, archival, restore, and replay considerations.

**Under the hood**

- Dual-write failure modes.
- Backfill idempotency and resumability.
- Read-after-write assumptions during migration.
- Cost and capacity as part of system design.
- Why every new datastore increases operational ownership.

**Project 16L**

Build `metric-polyglot-readmodel`, a read-model migration from Postgres to a NoSQL-backed query path.

Required behavior:

- Keep Postgres as the source of truth.
- Build a NoSQL read model for one high-volume access pattern.
- Add a backfill job with resumable progress.
- Add shadow-read comparison or verification logic.
- Define cutover and rollback steps.
- Add adapter-level contract tests shared between Postgres and NoSQL implementations where practical.
- Log backfill progress, verification mismatches, cutover state, and rollback decisions with zap.

**Public engineering output - optional, Tier B**

- Minimum evidence: V1/V2 data-flow diagrams, resumable backfill state, shadow-read mismatches, cutover criteria, and rollback proof.
- A post or video may explain one dual-write or migration assumption that failed under the experiment.
- Strong architecture-evolution and future talk potential when the source-of-truth boundary changes visibly.

**Review focus**

- Migration safety
- Source-of-truth clarity
- Verification strategy
- Adapter contract quality
- Operational ownership
- Clear rollback story

### Module 4.13 - Relational Scaling, Replication, Partitioning, And OLTP/OLAP Boundaries

**Goals**

- Learn when single-node Postgres is enough and when scale changes the design.
- Learn connection pooling, pool saturation, read replicas, replication lag, and failover behavior.
- Learn table partitioning and when it helps or adds complexity.
- Learn sharding concepts and why sharding is an application and operations decision, not just a database feature.
- Learn hot partitions, hot keys, and write amplification.
- Learn schema migrations at scale: expand/contract, backfills, lock avoidance, and rollback planning.
- Learn OLTP vs OLAP workload differences.
- Learn why analytical queries can damage transactional systems.

**Under the hood**

- B-tree and hash indexes at a practical level.
- Composite and covering indexes under growing write load.
- Query plans as data volume changes.
- Join strategies under different table sizes.
- MVCC and dead tuples under high write volume.
- Read replica consistency and stale reads.
- Partition pruning and its limits.

**Project 16M**

Build `pg-scale-lab`, a Postgres scaling and migration lab for metric data.

Required behavior:

- Seed enough data to make query plans and index tradeoffs visible.
- Compare an unpartitioned table with a time-partitioned table.
- Add at least one composite or covering index and explain its write cost.
- Demonstrate one slow analytical query and move it away from the OLTP path or document the boundary.
- Simulate or document read-replica lag and stale-read behavior.
- Design an expand/contract migration with a backfill plan.
- Record query latency, rows scanned, plan changes, storage growth, and operational risks.
- Log migration steps, query timings, and safety checks with zap.

**Review focus**

- Scaling reasoning
- Query-plan interpretation
- Partitioning restraint
- Migration safety
- OLTP vs OLAP judgment
- Operational evidence

### Public Engineering Checkpoint - Phase 4

- Complete the mandatory measured query/index case study and massive-scale NoSQL hot-key explanation.
- Compare transaction anomalies, queue locks, vector recall, and migration evidence; publish at most the strongest additional finding.
- Verify that every database claim includes workload scale, correctness conditions, plans or measurements, and write/operations tradeoffs.

## Phase 5 - Caching, Event Streaming, And Data-Intensive Backends

This phase adds specialized production data-system pieces after the relational and NoSQL foundations: Redis for caching and fast coordination patterns, and Kafka for durable event streaming. The goal is not merely to call client libraries from Go. The goal is to understand the operational semantics well enough to design systems that survive duplicate messages, stale caches, retries, rebalances, consumer lag, and partial failure.

### Module 5.1 - Redis Caching Foundations

**Goals**

- Learn Redis' role as an in-memory data store, cache, and low-latency coordination tool.
- Learn cache-aside, read-through, write-through, and write-behind patterns.
- Learn key design, value serialization, TTLs, TTL jitter, and namespace conventions.
- Learn cache invalidation strategies and why invalidation is a product and consistency decision.
- Learn negative caching, stale reads, cache stampede prevention, and singleflight-style request coalescing.
- Learn Redis client setup in Go, connection pooling, context-aware calls, and timeout behavior.

**Under the hood**

- Redis latency vs network round trips.
- Hot keys and memory pressure.
- Eviction policies and why TTLs are not a complete capacity plan.
- Serialization costs and allocation behavior in Go.
- Consistency tradeoffs between Postgres and Redis.

**Project 17**

Build `metric-cache-api`, a cached query layer in front of a Postgres-backed metric summary endpoint.

Required behavior:

- Serve metric summary queries from Postgres.
- Add Redis cache-aside behavior for read-heavy summary queries.
- Use deliberate cache keys that include tenant/source/time-range dimensions.
- Add TTLs and small TTL jitter.
- Define when writes invalidate cache vs when stale reads are acceptable.
- Add tests around cache hit, cache miss, cache error fallback, and invalidation behavior.
- Log cache hits, misses, stale reads, invalidations, and Redis errors with zap.

**Review focus**

- Cache key design
- Correctness under stale data
- Failure behavior when Redis is unavailable
- Avoiding cache stampede
- Useful cache log fields
- Tests that prove cache behavior without requiring a real Redis instance for every unit test

### Module 5.2 - Redis Data Structures, Atomicity, And Rate Limiting

**Goals**

- Learn Redis strings, hashes, lists, sets, sorted sets, and streams at a practical level.
- Learn atomic Redis commands and when Lua scripting is appropriate.
- Learn pipelining and transaction basics.
- Learn fixed-window, sliding-window, token-bucket, and leaky-bucket rate limiting.
- Learn distributed lock caveats, including Redlock discussions, leases, timeouts, and fencing awareness.
- Learn when Redis Streams are useful and when Kafka is a better fit.
- Learn where Redis Pub/Sub is appropriate and why it is not durable enough for critical workflows.
- Learn eviction policies, persistence tradeoffs, AOF, and RDB snapshots at an operational level.

**Under the hood**

- Redis' single-threaded command execution model.
- Atomic command guarantees vs multi-step race conditions.
- Pipeline latency benefits and error handling complexity.
- Memory growth risks for sorted sets, streams, and unbounded keys.
- Persistence and recovery tradeoffs for cache-like vs queue-like Redis usage.
- Pub/Sub fire-and-forget behavior and lack of replay.
- Clock and expiry assumptions in rate limiters.

**Project 18**

Build `metric-edge-guard`, a Redis-backed rate limiter and request deduplicator for metric ingestion.

Required behavior:

- Add per-client and global rate limits.
- Use a Redis-backed algorithm you can explain.
- Add request deduplication with an idempotency key and bounded retention.
- Define behavior when Redis is down: fail open, fail closed, or degraded mode.
- Add tests for allowed, denied, duplicate, expired, and Redis-error paths.
- Log limit decisions, remaining quota, duplicate decisions, and Redis latency with zap.

**Public engineering output - optional, Tier B**

- Minimum evidence: rate-limiter state model, concurrency tests, expiry behavior, Redis-down decision, and atomicity proof.
- A post or video may explain why a multi-command implementation races and how an atomic command or Lua script changes it.
- Include memory-growth and clock assumptions in any public claim.

**Review focus**

- Algorithm choice and tradeoff explanation
- Atomicity
- Expiry and memory safety
- Degraded-mode decision quality
- Context and timeout handling
- Log cardinality restraint

### Module 5.3 - Kafka Fundamentals With Go

**Goals**

- Learn Kafka topics, partitions, offsets, records, producers, consumers, and consumer groups.
- Learn partition keys and ordering guarantees.
- Learn producer acknowledgments, retries, batching, compression, and idempotent producer concepts.
- Learn at-most-once, at-least-once, and exactly-once claims with healthy skepticism.
- Learn Kafka client setup in Go and local development with containers.
- Learn event envelope design and basic schema evolution.

**Under the hood**

- Partitioned logs as durable append-only streams.
- Offset ownership and consumer group coordination.
- Ordering within a partition, not across an entire topic.
- Broker durability settings at a conceptual level.
- Producer batching vs latency tradeoffs.
- How message size, serialization, and allocations affect Go services.

**Project 19**

Build `metric-events`, a Kafka-backed metric event producer and consumer pair.

Required behavior:

- Produce validated metric events to a Kafka topic.
- Choose partition keys deliberately.
- Consume events with a consumer group.
- Log topic, partition, offset, key, event ID, and processing result with zap.
- Handle producer and consumer context cancellation.
- Document delivery semantics and duplicate-message assumptions.
- Add tests for event encoding/decoding and handler behavior using interfaces or test doubles.

**Review focus**

- Topic and key choice
- Event shape
- Context cancellation
- Delivery semantics explanation
- Consumer lifecycle
- Structured logs that let you trace an event

### Module 5.4 - Reliable Kafka Consumers, Backpressure, And Dead Letters

**Goals**

- Learn offset commits and why commit timing matters.
- Learn consumer rebalances and partition assignment.
- Learn partition assignment strategies at a practical level.
- Learn idempotent consumer design.
- Learn poison messages, retries, retry topics, and dead-letter topics.
- Learn batching, backpressure, max processing time, and consumer lag.
- Learn exactly-once claims and where broker-level guarantees stop at external sinks.
- Learn graceful shutdown for consumers with in-flight work.

**Under the hood**

- Why "processed" and "committed" are different states.
- How duplicate processing happens.
- How rebalances interact with slow handlers.
- Why DLQs need observability and re-drive rules.
- How bounded worker pools protect consumers and downstream dependencies.

**Project 20**

Build `metric-kafka-ingester`, a Kafka consumer that writes metric events into Postgres safely.

Required behavior:

- Consume metric events from Kafka.
- Store events in Postgres with an idempotency key or event ID constraint.
- Commit offsets only after successful durable handling.
- Send malformed or exhausted messages to a dead-letter topic or documented dead-letter store.
- Add bounded concurrency or batching with explicit backpressure.
- Shut down gracefully without abandoning in-flight work silently.
- Log consume, process, commit, retry, dead-letter, lag, and shutdown events with zap.

**Public engineering output - mandatory, Tier B**

- Minimum evidence: consumer/offset state diagram, duplicate or rebalance experiment, lag/backpressure evidence, dead-letter path, and recovery verification.
- Publish one technical post and one 2-5 minute video explaining where the delivery guarantee ends at Postgres.
- A strong article or talk candidate may focus on commit timing, poison messages, or why broker-level exactly-once does not cover an arbitrary sink.

**Review focus**

- Offset commit correctness
- Idempotent database writes
- Backpressure design
- Poison-message handling
- Shutdown semantics
- Integration test strategy

### Module 5.5 - Transactional Outbox, Inbox, CDC, And Event-Driven Architecture

**Goals**

- Learn why writing to Postgres and Kafka in one logical operation is hard.
- Learn transactional outbox and inbox patterns.
- Learn change data capture concepts and where tools like Debezium fit conceptually.
- Learn event versioning, schema compatibility, and schema registry tradeoffs.
- Learn replay, compaction, tombstones, and event retention.
- Learn when events are better than synchronous API calls, and when they are not.

**Under the hood**

- Atomicity boundaries between databases and brokers.
- At-least-once publishing and idempotent consumption.
- Event replay as both a recovery tool and a production risk.
- Contract drift between producers and consumers.
- Operational ownership of event schemas.

**Project 21**

Build `metric-outbox-relay`, a transactional outbox publisher from Postgres to Kafka.

Required behavior:

- Write domain changes and outbox rows in the same Postgres transaction.
- Run a relay that publishes unpublished outbox records to Kafka.
- Mark outbox records as published safely.
- Make publishing idempotent across relay restarts.
- Add an inbox or consumer-side deduplication strategy for one downstream handler.
- Document event schema compatibility rules.
- Log outbox claim, publish, retry, duplicate, and relay shutdown events with zap.

**Public engineering output - optional, Tier B**

- Minimum evidence: database/broker failure timeline, outbox state machine, duplicate publish test, and inbox deduplication result.
- A diagram and short walkthrough may explain exactly which dual-write failure the pattern removes and which failures remain.
- Strong architecture-evolution potential when compared with the naive direct-publish design.

**Review focus**

- Transaction boundary correctness
- Outbox polling or claiming safety
- Idempotent publish/consume reasoning
- Schema evolution plan
- Operational recovery story

### Module 5.6 - Stream Processing And Materialized Views

**Goals**

- Learn stream processing basics: filtering, mapping, aggregation, and enrichment.
- Learn processing time vs event time.
- Learn windows, late events, deduplication, and replay.
- Learn materialized read models backed by Redis and/or Postgres.
- Learn consumer lag, freshness, and rebuild strategies.
- Learn when to use a Go consumer vs a dedicated stream processing system.

**Under the hood**

- Ordering limits in partitioned streams.
- Rebuilding derived state from an event log.
- Memory growth in aggregators.
- Checkpointing and idempotent state updates.
- Freshness vs correctness tradeoffs.

**Project 22**

Build `metric-stream-aggregator`, a Kafka-to-Redis/Postgres stream processor for live metric summaries.

Required behavior:

- Consume metric events from Kafka.
- Aggregate summaries by source, unit, or time window.
- Store a fast read model in Redis and/or a durable summary table in Postgres.
- Handle duplicate events.
- Expose summary freshness and consumer lag.
- Support a documented replay or rebuild path.
- Log window updates, lag, duplicate drops, state writes, and rebuild operations with zap.

**Public engineering output - optional, Tier B**

- Minimum evidence: event-time/data-flow diagram, duplicate and late-event behavior, lag/freshness measurement, and replay result.
- A post or video may explain why a read model can be fresh but wrong, or correct but stale.
- Use a deep article only if the rebuild or window semantics create a substantial engineering story.

**Review focus**

- Aggregation correctness
- Replay safety
- State update idempotency
- Lag and freshness observability
- Clear explanation of limits

### Module 5.7 - Data Pipeline Architecture For Backend Engineers

**Goals**

- Learn the general data-pipeline model: sources, ingestion, transport, processing, storage, serving, and consumers.
- Learn how to reason about throughput, latency, ordering, durability, replayability, schema compatibility, failure recovery, data quality, cost, and observability at each stage.
- Learn batch vs streaming architecture.
- Learn when a Go service should own a pipeline and when to use a dedicated data-processing system.
- Learn how source-of-truth, read models, audit logs, and analytical stores relate to each other.

**Under the hood**

- Why a successful HTTP response does not prove data correctness.
- Why freshness and completeness are different signals.
- Why replayability must be designed before failure.
- Why every stage creates a scaling boundary and an ownership boundary.
- Cost per million events and cost per ingested gigabyte as design constraints.

**Project 22A**

Build `metric-pipeline-design`, a documented architecture and small Go prototype for a data-intensive metric pipeline.

Required behavior:

- Define at least three data sources.
- Define ingestion, transport, processing, storage, serving, and consumer stages.
- Identify throughput, latency, durability, ordering, freshness, and replay requirements at each stage.
- Implement one small Go component in the pipeline.
- Add an operational model: events/sec, bytes/sec, failed records, duplicate rate, dropped records, end-to-end freshness, and cost estimate.
- Add `evidence/data-pipeline.md` explaining the architecture and tradeoffs.
- Log stage, event ID, source, processing result, duration, and failure category with zap.

**Review focus**

- End-to-end data-flow clarity
- Correctness and freshness thinking
- Replay design
- Cost awareness
- Operational evidence
- Avoiding overbuilt architecture

### Module 5.8 - Data Correctness, Quality, Contracts, And Reconciliation

**Goals**

- Learn correctness dimensions: completeness, freshness, uniqueness, validity, referential consistency, schema compatibility, and auditability.
- Learn data contracts and producer/consumer compatibility expectations.
- Learn duplicate detection, late-arriving data, poison records, historical corrections, and reconciliation.
- Learn backfills and reprocessing.
- Learn how to make data-quality failures observable.

**Under the hood**

- At-least-once delivery means duplicate-aware data models.
- Schema changes can silently break downstream consumers.
- Reconciliation jobs are production safety systems, not cleanup scripts.
- Data quality requires counters, samples, audits, and owner decisions.
- Historical correction can be harder than real-time ingestion.

**Project 22B**

Build `metric-quality-guard`, a Go service or job that validates and reconciles metric events.

Required behavior:

- Validate event shape and required fields.
- Detect duplicates using event IDs or idempotency keys.
- Track malformed, duplicate, late, corrected, and accepted records.
- Add a reconciliation job comparing source counts to stored counts.
- Add a small backfill/replay path for a chosen date range or offset range.
- Define a data contract for one event type.
- Add `evidence/data-quality.md` with quality metrics and one simulated failure.
- Log validation result, event ID, source, schema version, correction status, and reconciliation result with zap.

**Public engineering output - optional, Tier B**

- Minimum evidence: data-contract excerpt, simulated quality failure, counters, reconciliation mismatch, and correction/replay result.
- A short artifact may explain why transport success does not prove completeness or correctness.
- Talk potential emerges when one failure propagates silently across multiple pipeline stages.

**Review focus**

- Data-quality model
- Contract clarity
- Duplicate and late-event behavior
- Reconciliation usefulness
- Backfill safety
- Evidence quality

### Module 5.9 - Object Storage, Columnar Files, And Analytical Serving

**Goals**

- Learn why data-intensive systems often combine transactional databases, Kafka, object storage, columnar files, and query engines.
- Learn object storage tradeoffs: durability, cost, latency, consistency assumptions, and object naming.
- Learn Parquet and columnar-storage concepts.
- Learn row-oriented vs column-oriented storage.
- Learn partitioning, compression, partition pruning, and data locality.
- Learn table-format concepts such as Iceberg or Delta Lake.
- Learn distributed query-engine concepts such as Trino.
- Learn the role of warehouses such as BigQuery, Snowflake, or Redshift without becoming warehouse-centric.

**Under the hood**

- Columnar reads reduce scanned data for analytical queries.
- Compression and encoding affect cost and latency.
- Object storage is cheap and durable but not a low-latency OLTP database.
- Table formats track metadata, schema evolution, snapshots, and partition layout.
- Query engines move computation to data but introduce shuffle, spill, and cost tradeoffs.

**Project 22C**

Build `metric-archive-exporter`, a Go exporter that writes metric data to an analytical archive.

Required behavior:

- Export metric events from Postgres or Kafka to local object-storage-like directories or real object storage when appropriate.
- Partition output by date, tenant, source, or metric name with a documented reason.
- Write JSONL first, then add Parquet or a documented Parquet-compatible path when tooling is introduced.
- Document how Iceberg/Delta-style table metadata would improve schema evolution and query safety.
- Query or simulate analytical access patterns such as time-range summaries and source-level aggregates.
- Estimate storage growth and cost per ingested gigabyte.
- Add `evidence/analytical-storage.md` with layout, query, cost, and tradeoff notes.
- Log export batches, object paths, record counts, bytes written, compression choice, and duration with zap.

**Review focus**

- Storage layout reasoning
- Partitioning and pruning awareness
- OLTP vs OLAP boundary
- Cost model
- Schema evolution plan
- Evidence quality

### Module 5.10 - Stream Processing Systems: Flink, Spark, And Go Boundaries

**Goals**

- Learn event time vs processing time.
- Learn windows, watermarks, state, checkpoints, recovery, and exactly-once boundaries.
- Learn batch vs streaming tradeoffs.
- Learn Flink's role in real-time stateful stream processing.
- Learn Spark's role in batch analytics, shuffles, joins, lazy execution, and structured streaming at a conceptual level.
- Learn when a Go consumer is enough and when a dedicated stream processor is justified.
- Learn Airflow and dbt conceptually: workflows, retries, dependencies, backfills, idempotency, tests, and lineage.

**Under the hood**

- Stateful processing requires checkpointing and recovery.
- Watermarks are guesses about event-time completeness.
- Shuffles and joins are expensive and can create data skew.
- Driver/executor architecture changes failure modes.
- Workflow orchestrators coordinate work; they do not make jobs idempotent by magic.
- Exactly-once claims depend on sources, state, sinks, and transaction boundaries.

**Project 22D**

Build `metric-stream-compute-lab`, a stream-processing comparison and prototype.

Required behavior:

- Implement one windowed aggregation in Go.
- Document how the same problem would be represented in Flink.
- Explain event time, processing time, watermark choice, and late-event behavior.
- Simulate a crash/restart and describe what state would need checkpointing.
- Add a batch backfill path for the same aggregation.
- Document whether Go, Flink, Spark, or a scheduled workflow is the right tool and why.
- Add `evidence/stream-compute.md` with tradeoffs, failure modes, and measurements.
- Log window, watermark, late-event count, checkpoint/rebuild step, and processing duration with zap.

**Review focus**

- Stream-processing mental model
- Tool-choice reasoning
- State and checkpoint awareness
- Late-event handling
- Backfill and replay story
- Evidence quality

### Module 5.11 - High-Throughput Go For Data-Intensive Services

**Goals**

- Apply Go-specific performance skills to ingestion and pipeline systems.
- Learn bounded concurrency, worker pools, backpressure, cancellation, and graceful shutdown under high load.
- Learn efficient serialization and streaming I/O.
- Learn batch writes without unacceptable latency.
- Learn per-key ordering while processing concurrently.
- Learn memory allocation, garbage-collector behavior, buffer reuse, and pprof-guided improvement.
- Learn load testing for ingestion services.

**Under the hood**

- Unbounded goroutines become memory and scheduling incidents.
- Partition concurrency must preserve ordering where ordering matters.
- Batching improves throughput but can hurt freshness and tail latency.
- Retrying without budgets can create retry storms.
- Buffer reuse helps only when measured.
- Backpressure is a correctness feature, not just a performance feature.

**Project 22E**

Build `metric-ingestion-load-lab`, a high-throughput Go ingestion service.

Required behavior:

- Accept or generate a high volume of metric events.
- Process events with bounded concurrency.
- Preserve per-key ordering for at least one key type.
- Batch writes to a sink such as Postgres, Kafka, file, or a test sink.
- Apply context cancellation and graceful shutdown.
- Add backpressure or load shedding.
- Add a benchmark and one load test.
- Capture pprof CPU or heap evidence before and after one improvement.
- Track events/sec, bytes/sec, processing latency, duplicate rate, failed records, dropped records, and memory usage.
- Add `evidence/high-throughput-go.md`.
- Log worker ID, key, batch size, queue depth, processing duration, and shutdown progress with zap.

**Public engineering output - mandatory, Tier C**

- Minimum evidence: benchmark and load-test methodology, queue/concurrency diagram, baseline profile, hypothesis, change, new profile, throughput/latency/allocation table, and failure behavior under saturation.
- Publish a technical post and 2-5 minute video; write a deep article explaining ordering, batching, backpressure, GC, and the measured tradeoff.
- Add a talk-candidate note when the evidence supports a concise thesis such as why more concurrency reduced useful throughput.

**Review focus**

- Bounded concurrency
- Ordering correctness
- Backpressure behavior
- Batch-write tradeoffs
- Memory and GC awareness
- Measurement quality

### Module 5.12 - Data Serving Patterns: Search, Time-Series, Warehouses, And Lineage

**Goals**

- Learn the difference between operational APIs, analytical APIs, search APIs, and time-series query APIs.
- Learn when to serve from Postgres, Redis, NoSQL, a warehouse, a search index, or a time-series system.
- Learn why search systems such as OpenSearch or Elasticsearch are not primary transactional databases.
- Learn time-series concepts: retention, downsampling, rollups, tags, high-cardinality labels, and query windows.
- Learn warehouse/lakehouse serving concepts: freshness, partition pruning, scan cost, materialized views, and semantic layers.
- Learn basic governance and lineage: where data came from, how it changed, who owns it, and which downstream consumers depend on it.

**Under the hood**

- Search indexes optimize inverted-index lookup, ranking, and filtering, not transactional consistency.
- Time-series systems optimize append-heavy measurements and window queries, but tag cardinality can become a cost incident.
- Warehouses and query engines reward good partitioning and column selection, and punish careless full scans.
- Lineage is useful only if it helps humans answer impact, ownership, replay, and correction questions.
- Backend services often own the serving contract even when storage is delegated to specialized systems.

**Project 22F**

Build `metric-serving-map`, a data-serving design and prototype for the metric platform.

Required behavior:

- Define at least four query patterns: operational lookup, analytical aggregate, search-style query, and time-series trend query.
- Choose a serving store or strategy for each query pattern and explain the tradeoffs.
- Implement one small Go read API against a chosen backend or test double.
- Add a lineage note showing source, transformation, storage, owner, consumers, freshness, and correction path for one dataset.
- Add one materialized-view or rollup design with rebuild and invalidation notes.
- Estimate freshness, query latency, storage growth, and scan/cost risk for each serving path.
- Add `evidence/data-serving.md`.
- Log query type, serving path, freshness, result count, duration, and degraded-mode reason with zap.

**Review focus**

- Serving-store choice
- Query-shape reasoning
- Freshness and consistency tradeoffs
- Search and time-series cardinality awareness
- Lineage usefulness
- Cost and evidence quality

### Public Engineering Checkpoint - Phase 5

- Complete the mandatory Kafka failure story and high-throughput Go Tier C investigation.
- Select one coherent secondary story from Redis atomicity, outbox, replay, stream freshness, or data correctness rather than publishing every pipeline component.
- Check that diagrams show event ownership, ordering, idempotency, backpressure, replay, and source-of-truth boundaries.

## Phase 6 - Advanced Go And Distributed Systems

### Module 6.1 - Network Programming With TCP And UDP

**Goals**

- Learn `net.Listener`, `net.Conn`, deadlines, and connection loops.
- Learn TCP vs UDP tradeoffs.
- Learn simple protocol design.
- Learn partial reads and framing.

**Under the hood**

- Connections as byte streams.
- Read deadlines and blocked goroutines.
- Framing protocols over TCP.
- Kernel buffers at a high level.

**Project 23**

Build `metric-tcpd`, a TCP metric ingestion daemon.

Required behavior:

- Accept multiple TCP clients.
- Define a simple line-oriented protocol.
- Handle malformed frames.
- Apply read deadlines.
- Log connection lifecycle, protocol errors, and ingest counts using zap.

**Review focus**

- Connection lifecycle
- Framing correctness
- Deadline handling
- Goroutine cleanup
- Operationally useful connection logs

### Module 6.2 - Advanced HTTP Clients And Servers

**Goals**

- Learn `http.Client`, transports, connection pooling, and timeouts.
- Learn server timeout hardening.
- Learn request retries, idempotency, and body replay concerns.
- Learn health checks and readiness.
- Learn authentication hooks, rate-limit hooks, and safe request logging.
- Learn REST vs gRPC decision-making for service boundaries.
- Learn cursor pagination, webhook delivery, and retry-safe API design.

**Under the hood**

- Transport reuse.
- Response body cleanup.
- Timeout layering.
- Connection leaks.
- Slow-client and slow-upstream failure modes.
- Stable pagination under concurrent writes.
- Webhook delivery semantics and replay protection.

**Project 24**

Build `metric-relay`, an HTTP relay service.

Required behavior:

- Receive metrics over HTTP.
- Forward them to one or more upstream services.
- Use a tuned HTTP client.
- Implement health and readiness endpoints.
- Add authentication and rate-limit extension points.
- Add cursor pagination to one relay/query endpoint.
- Add webhook delivery with retry-safe event IDs.
- Log upstream latency, status codes, retries, and dropped records with zap.

**Review focus**

- HTTP client reuse
- Timeout correctness
- Response body handling
- Idempotent retry logic
- Safe auth and request logging boundaries
- REST vs gRPC tradeoff explanation
- Cursor pagination correctness
- Webhook idempotency
- Production-grade logs

### Module 6.3 - gRPC And Protobuf

**Goals**

- Learn protobuf schema design.
- Learn unary, server-streaming, client-streaming, and bidirectional-streaming gRPC.
- Learn generated code workflow.
- Learn gRPC status errors.
- Learn interceptors.
- Learn when gRPC is a better fit than REST and when it is not.
- Learn API versioning and compatibility strategy for protobuf services.

**Under the hood**

- HTTP/2 basics for gRPC.
- Binary serialization tradeoffs.
- Message size and flow-control limits.
- Backward-compatible protobuf evolution.
- Deadlines and metadata.
- Streaming backpressure and cancellation.

**Project 25**

Build `metric-grpc`, a gRPC metric ingestion and query service.

Required behavior:

- Define protobuf messages and services.
- Implement unary ingest.
- Implement server-streaming summary queries.
- Add at least one client-streaming or bidirectional-streaming experiment.
- Add zap-powered unary and stream interceptors.
- Use context deadlines.
- Return proper gRPC status errors.
- Document why this service uses gRPC instead of REST, or where REST would be better.

**Public engineering output - optional, Tier B**

- Minimum evidence: RPC/stream sequence diagram, deadline or cancellation experiment, generated-schema workflow, and compatibility decision.
- A 2-5 minute walkthrough may explain streaming backpressure or one protobuf evolution constraint.
- Avoid presenting serialization speed as a reason for gRPC without a workload-specific measurement.

**Review focus**

- Protobuf compatibility
- REST vs gRPC decision quality
- Service boundaries
- gRPC error semantics
- Interceptor quality
- Deadline propagation

### Module 6.4 - Advanced Persistence Boundaries In Distributed Services

**Goals**

- Integrate the PostgreSQL track into distributed service design.
- Learn repository boundaries without over-abstracting.
- Learn when direct `pgx` access is clearer than a repository.
- Learn transaction boundaries across API handlers, queues, and domain services.
- Learn outbox and inbox patterns for reliable async delivery.
- Learn idempotency keys and duplicate-write handling across service boundaries.

**Under the hood**

- How database constraints protect distributed workflows.
- Why transaction ownership belongs near use cases.
- How outbox tables connect Postgres transactions to async events.
- Context cancellation and partial failure across service boundaries.
- Pool saturation as a distributed systems signal.

**Project 26**

Persist metrics and summaries in a Postgres-backed distributed service boundary.

Required behavior:

- Store raw metrics.
- Query summaries by time range.
- Use context-aware database calls.
- Use migrations from the PostgreSQL phase.
- Handle duplicate submissions with idempotency keys.
- Add an outbox table or inbox table for one async workflow.
- Add contract tests around the storage adapter.
- Log query latency, transaction outcomes, and storage errors with zap.

**Review focus**

- DB resource handling
- Transaction correctness
- Idempotent write behavior
- Outbox/inbox reasoning
- Context use
- Repository API shape
- Logging without leaking sensitive data

### Module 6.5 - Distributed System Fundamentals

**Goals**

- Learn service discovery concepts.
- Learn heartbeats and leases.
- Learn idempotency keys.
- Learn partition tolerance and failure modes.
- Learn CAP theorem and PACELC as decision frameworks, not slogans.
- Learn eventual consistency, causal consistency, linearizability, and read-your-writes at a practical level.
- Learn why clock skew matters for ordering, leases, retries, and reconciliation.
- Learn observability signals: logs, metrics, traces.

**Under the hood**

- Clocks and timeouts.
- At-least-once vs at-most-once delivery.
- Duplicate handling.
- Failure detection limits.
- Network partitions and asymmetric reachability.
- Vector clocks conceptually, and why most product systems hide them behind simpler conflict rules.
- Monotonic reads, stale reads, and user-visible consistency guarantees.

**Project 27**

Build `metric-cluster-lite`, a small distributed metric ingestion cluster.

Required behavior:

- Run multiple nodes locally.
- Register node membership.
- Send heartbeats.
- Route writes to active nodes.
- Use idempotency keys to handle duplicate submissions.
- Log membership changes, routing decisions, duplicate detection, and node health with zap.

**Public engineering output - optional, Tier B**

- Minimum evidence: node/request diagram, stated consistency model, partition or node-loss experiment, duplicate behavior, and recovery limitations.
- A post or video may evolve the naive design after one observed partial failure.
- State clearly that the lab is not a production consensus implementation.

**Review focus**

- Failure mode thinking
- Timeouts and leases
- Duplicate safety
- Consistency model explanation
- Clock-skew awareness
- Node lifecycle logs
- Simplicity over premature consensus

### Module 6.6 - Distributed Work Queues, Eventing, And Backpressure

**Goals**

- Learn queue-based architecture.
- Learn producer and consumer design.
- Learn acknowledgments, retries, and dead-letter queues.
- Learn backpressure and overload handling.

**Under the hood**

- Delivery semantics.
- Poison messages.
- Consumer lag.
- Flow control.

**Project 28**

Build `metric-queue-worker`, an async metric processing system.

Required behavior:

- Accept metrics through an API.
- Enqueue work.
- Process work with consumers.
- Retry failed jobs safely.
- Add a dead-letter path.
- Log enqueue, dequeue, ack, retry, and dead-letter events with zap.

**Review focus**

- Delivery semantics
- Retry design
- Backpressure behavior
- Failure handling
- Log fields that allow tracing a message through the system

### Module 6.7 - Distributed Coordination And Consistency

**Goals**

- Learn leader election concepts.
- Learn quorum intuition.
- Learn eventual consistency.
- Learn linearizability vs sequential consistency vs causal consistency at a decision-making level.
- Learn conflict resolution.
- Learn when to use existing systems instead of building your own.

**Under the hood**

- Split brain.
- Fencing tokens.
- Read-your-writes tradeoffs.
- Consensus at a conceptual level.
- Why wall-clock time is dangerous for correctness.
- Why consensus systems provide a log, not magic business correctness.

**Project 29**

Build `metric-leaderboard`, a distributed summary service with a single active writer.

Required behavior:

- Simulate multiple nodes.
- Elect or designate a leader using a simple lease mechanism.
- Reject or forward writes from followers.
- Handle leader expiry.
- Log leadership changes, rejected writes, forwarded writes, and lease renewal failures with zap.

**Public engineering output - optional, Tier B**

- Minimum evidence: lease and fencing timeline, expiry or partition scenario, observed split-brain risk, and limits of the simplified design.
- A short artifact may explain why leader election alone does not make business writes safe.
- Strong talk potential only when connected to a real storage or workflow invariant later in the curriculum.

**Review focus**

- Correct lease reasoning
- Failure scenarios
- Fencing awareness
- Clear operational logs
- Knowing the limits of the simplified design

### Module 6.8 - Capstone: Production-Style Metric Platform

**Goals**

- Integrate Go fundamentals, standard library fluency, concurrency, networking, persistence, and distributed systems.
- Practice production design tradeoffs.
- Produce a system that can be explained, tested, operated, and reviewed.

**Capstone Project**

Build `go-metrics-platform`, a production-style metric ingestion and query platform.

Required behavior:

- HTTP and/or gRPC ingestion.
- Structured validation.
- Concurrent processing.
- Postgres-backed persistent storage with migrations.
- Production-style SQL access using `sqlc` or a clearly justified direct `pgx` path.
- NoSQL-backed read model or high-write access pattern, with explicit MongoDB/DynamoDB/Cassandra/ScyllaDB/Bigtable-style tradeoff reasoning where relevant.
- Query API.
- Graceful shutdown.
- Context-aware operations.
- Retry and backpressure strategy.
- Transactional idempotency.
- Query-plan-aware indexing for core queries.
- Redis-backed cache or rate limiter with a documented consistency strategy.
- Kafka-backed event ingestion or async workflow with idempotent consumers.
- Dead-letter, replay, and backpressure strategy for streamed or queued work.
- Data-quality checks for completeness, freshness, duplicates, invalid records, and schema compatibility.
- Reconciliation or backfill path for at least one data workflow.
- Analytical archive or read model with explicit OLTP vs OLAP tradeoffs.
- Data-serving plan for operational, analytical, search-style, and time-series query patterns.
- Lineage note for at least one important dataset.
- Cost and capacity estimate including events/sec, bytes/sec, storage growth, and cost per useful unit.
- Optional pgvector semantic search path.
- Structured zap logging throughout.
- Prometheus-style RED metrics and business metrics.
- Health checks and readiness checks.
- Trace or correlation ID strategy.
- Baseline dashboard or PromQL notes for throughput, errors, latency, and saturation.
- `evidence/observability.md` with at least one measurement story.
- Runtime profiling or diagnostic endpoint strategy.
- Configuration and secret-handling strategy.
- Container image and Kubernetes deployment notes.
- Kubernetes manifests or Helm/Kustomize configuration for at least one service.
- Tests for core business logic and key integration paths.
- Benchmarks for at least one hot path.
- A short design document explaining architecture and tradeoffs.

Optional financial-grade extension:

- Add a ledger-backed workflow for usage billing, credits, or settlement-like events.
- Add idempotency keys at API and consumer boundaries.
- Add outbox/inbox behavior for one financial event.
- Add reconciliation evidence for internal records vs an external or simulated source.

**Public engineering output - mandatory, Tier C flagship**

- Minimum evidence: polished repository, reproducible environment, architecture and request/event-flow diagrams, ADRs, test strategy, benchmark/load results, one partial-failure experiment, observability evidence, known limits, and an indexed evidence trail.
- Publish a short technical post, a 5-10 minute architecture/failure walkthrough, and one deep article centered on a single defensible thesis rather than a feature inventory.
- Add at least one talk-candidate note and a small reproducible demo. Distinguish implemented components from planned extensions everywhere.

**Review focus**

- End-to-end correctness
- Idiomatic Go
- API design
- Memory behavior
- Concurrency safety
- Failure handling
- Observability and evidence quality
- Data-intensive correctness and cost reasoning
- Operability and deployment readiness
- Test quality
- Simplicity and maintainability

### Public Engineering Checkpoint - Phase 6

- Complete the metric-platform Tier C package: curated repository, reproducible demo, diagrams, indexed evidence, post, walkthrough, deep article, and talk candidate.
- Remove or de-emphasize beginner repositories that distract from the emerging production Go and distributed-systems identity.
- Verify that the capstone narrative centers on one measured engineering thesis, not a list of technologies used.

## Phase 7 - Production Hardening And Engineering Maturity

This phase turns the advanced system into something closer to production. It is intentionally not a copy of any one project track; it exists to make sure you become a better production Go engineer, not merely someone who can write working syntax.

### Module 7.1 - CI, Quality Gates, And Release Discipline

**Goals**

- Learn repeatable local commands for format, tests, vetting, static analysis, vulnerability checks, and race detection.
- Learn `goimports`, `staticcheck`, `govulncheck`, coverage reports, and build tags.
- Learn simple `Makefile` or `Taskfile` workflows.
- Learn GitHub Actions or equivalent CI design.
- Learn versioning, build metadata, release binaries, and changelog discipline.

**Under the hood**

- Why static checks and tests catch different failure classes.
- How build tags affect compiled code.
- How `-ldflags` can inject version metadata.
- Why reproducible commands matter more than fancy automation.

**Project 30**

Add a production quality-gate workflow to `go-metrics-platform`.

Required behavior:

- Add repeatable commands for format, test, race test, vet, staticcheck, vulnerability check, benchmark, and build.
- Add a CI workflow or documented equivalent.
- Embed version, commit, and build time into the binary.
- Document the release process.
- Keep zap logs carrying app version and commit fields at startup.

**Review focus**

- Quality-gate completeness
- Simple command ergonomics
- CI signal quality
- Version metadata correctness
- Dependency hygiene

### Module 7.2 - Observability Foundations, SRE Signals, And Evidence

**Goals**

- Learn monitoring vs observability.
- Learn metrics, logs, traces, and profiles, and what question each signal answers.
- Learn RED: rate, errors, and duration.
- Learn the four golden signals: latency, traffic, errors, and saturation.
- Learn SLIs, SLOs, SLAs, and error budgets.
- Learn how to define "success" from the user's point of view.
- Learn how to turn every major project into evidence for talks, interviews, and talent applications.

**Under the hood**

- Why "is the server up?" is weaker than "are users succeeding?"
- Why latency must include both successful and failed requests.
- Why saturation explains failure before errors appear.
- How SLOs force tradeoffs between reliability, speed, and product change.
- Why evidence should include before/after measurements, not only screenshots.

**Project 31**

Create an observability strategy and evidence baseline for `go-metrics-platform`.

Required behavior:

- Define the primary user journey.
- Define at least three SLIs and one realistic SLO.
- Define an error budget and explain what would burn it.
- Map RED and the four golden signals to concrete measurements.
- Create `evidence/observability.md`.
- Add a "future talk/story angle" section describing what the project can prove.
- Add a minimal runbook for "API is slow" and "API errors increased."

**Review focus**

- User-centered success definition
- SLI/SLO clarity
- Error-budget reasoning
- Evidence quality
- Operational questions, not vanity metrics

### Module 7.3 - Prometheus Metrics In Go

**Goals**

- Learn Prometheus instrumentation in Go.
- Learn the four metric types: counter, gauge, histogram, and summary.
- Spend extra time on histograms for latency distributions and p95/p99 thinking.
- Learn classic histograms vs native histograms and when surrounding tooling affects the choice.
- Learn metric naming conventions.
- Learn metric cardinality and why labels can overload a metrics backend.
- Learn business metrics in addition to technical metrics.

**Required metric examples**

- `requests_total`
- `request_duration_seconds`
- `requests_in_flight`
- `errors_total`

Good label examples:

- `method`
- `route`
- `status_code`
- `provider`
- `result`

Dangerous label examples:

- `user_id`
- `transaction_reference`
- `request_id`
- `email`
- raw URL paths containing IDs

Transaction references, user IDs, emails, and request IDs belong in logs and traces, not Prometheus labels.

**Under the hood**

- A unique label combination creates a unique time series.
- High-cardinality labels increase memory, cost, and query load.
- Counters only go up and are queried with `rate` or `increase`.
- Gauges can go up and down.
- Histograms let you ask distribution questions.
- Summaries calculate quantiles client-side and are less flexible for aggregation.

**Project 32**

Instrument `go-metrics-platform` or a substantial HTTP service with Prometheus metrics.

Required behavior:

- Expose `/metrics`.
- Add request count, request duration, in-flight request, and error metrics.
- Add at least three business metrics, such as payment success rate, provider latency, webhook failures, Kafka publish failures, or accepted/rejected records.
- Use low-cardinality labels.
- Add tests or documented checks proving metric names and labels are stable.
- Add `evidence/prometheus.md` explaining each metric, type, labels, and cardinality risk.

**Public engineering output - optional, Tier B**

- Minimum evidence: metric contract, label-cardinality analysis, sample scrape, and queries proving each signal answers a user or operator question.
- A short post or video may show why one tempting label was removed before it created unbounded series.
- Avoid dashboard screenshots without explaining the operational decision they support.

**Review focus**

- Correct metric type selection
- Histogram bucket or native histogram reasoning
- Low-cardinality labels
- RED coverage
- Business metric usefulness
- Evidence quality

### Module 7.4 - PromQL And Grafana Dashboards

**Goals**

- Learn enough PromQL to answer real operational questions.
- Learn dashboard design around questions, not metric inventory.
- Learn throughput, error rate, p50/p95/p99 latency, saturation, and dependency health panels.
- Learn when a dashboard should be split by audience: operator, developer, business, or incident commander.
- Learn how dashboard screenshots and queries become portfolio evidence.

**Core PromQL patterns**

```promql
rate(http_requests_total[5m])
```

```promql
sum(rate(http_requests_total{status_code=~"5.."}[5m]))
/
sum(rate(http_requests_total[5m]))
```

```promql
histogram_quantile(
  0.95,
  sum by (le, route) (
    rate(http_request_duration_seconds_bucket[5m])
  )
)
```

**Dashboard questions**

- Is traffic normal?
- Are users seeing errors?
- Is latency getting worse?
- Which route or provider is slow?
- Are queues, workers, Kafka consumers, Redis, Postgres, or Kubernetes resources saturated?
- Is a new deployment correlated with bad behavior?

**Project 33**

Build a Grafana dashboard for the instrumented service.

Required panels:

- Request throughput
- Error rate
- p50, p95, and p99 latency
- Business success rate
- Provider latency
- Webhook failure rate
- Kafka publishing failures or consumer lag
- Goroutine count
- Heap usage
- GC activity

Required evidence:

- Dashboard screenshot or exported JSON.
- PromQL snippets for each important panel.
- A short explanation of what operational question each panel answers.
- A note explaining one panel you intentionally did not add.

**Public engineering output - optional, Tier B**

- Minimum evidence: exported dashboard or reproducible queries, annotated screenshot, traffic scenario, and interpretation of p50/p95/p99 behavior.
- A short walkthrough may answer one incident question from symptom to likely next check.
- The dashboard is not evidence of reliability unless it captures an actual controlled workload or failure.

**Review focus**

- Dashboard purpose
- PromQL correctness
- Latency percentile reasoning
- No dashboard clutter
- Evidence suitable for a talk or interview

### Module 7.5 - Structured Logging And Correlation

**Goals**

- Standardize structured logs across services.
- Learn stable field names and event-style logs.
- Learn request IDs, trace IDs, span IDs, transaction references, provider names, error categories, durations, service version, and environment fields.
- Learn what belongs in logs but not metrics.
- Learn what must never be logged.
- Learn how to avoid logging the same error at every layer.

**Target log shape**

```json
{
  "level": "error",
  "message": "payment confirmation failed",
  "service": "payment-service",
  "environment": "production",
  "version": "1.8.3",
  "trace_id": "4fd...",
  "span_id": "62a...",
  "request_id": "req_123",
  "transaction_reference": "txn_456",
  "provider": "accelerate",
  "error_code": "PROVIDER_TIMEOUT",
  "duration_ms": 1823
}
```

**Rules**

- Log events, not paragraphs.
- Use stable field names across services.
- Include trace and span IDs when tracing exists.
- Do not log secrets, access tokens, passwords, or full payment details.
- Record error categories, not only raw messages.
- Include deployment version and environment.
- Avoid duplicate error logs across layers.

**Project 34**

Create a structured logging standard for the platform and apply it to one service.

Required behavior:

- Define common log fields.
- Add request ID propagation.
- Add version and environment fields at startup and request boundaries.
- Add duration fields for external calls.
- Add error categories for expected failure classes.
- Redact or avoid sensitive values.
- Add `evidence/logging.md` with example logs for success, validation failure, provider timeout, and dependency failure.

**Review focus**

- Stable field naming
- Correlation usefulness
- Secret-safe logs
- Error category quality
- No duplicate error logging
- Evidence quality

### Module 7.6 - Production Log Pipelines, Search, And Retention

**Goals**

- Learn what happens after a Go service writes JSON logs to stdout or stderr.
- Learn container logging basics: stdout/stderr streams, Docker log drivers, Kubernetes container logs, node log files, and log rotation.
- Learn log collection agents such as Filebeat and Fluent Bit.
- Learn a production-style ELK pipeline: application logs -> container runtime -> Filebeat -> Kafka -> Logstash -> Elasticsearch -> Kibana.
- Learn why Kafka is often placed between collectors and processors as a durability and buffering layer.
- Learn parsing, enrichment, redaction, routing, indexing, retention, and access control for logs.
- Learn how to query logs during incidents using trace IDs, request IDs, transaction references, service names, versions, error codes, and time windows.
- Learn the tradeoffs between ELK/OpenSearch, Loki, vendor platforms, and OpenTelemetry log pipelines.

**Pipeline model**

```text
Go service
    -> stdout/stderr JSON logs
Docker or Kubernetes node
    -> log file or runtime log stream
Filebeat or Fluent Bit
    -> Kafka topic
Logstash or stream processor
    -> parse, enrich, redact, route
Elasticsearch or OpenSearch
    -> index, search, retention
Kibana or OpenSearch Dashboards
    -> query, visualize, investigate
```

**Under the hood**

- Logs are high-volume operational data, so ingestion, buffering, indexing, and retention must be designed deliberately.
- At-least-once log pipelines can duplicate log events, so log IDs and timestamps matter.
- Index mappings affect query speed, storage cost, and whether fields are searchable.
- High-cardinality fields can be acceptable in logs, but they still affect storage and query cost.
- Redaction should happen before logs reach broadly searchable systems.
- Logs complement metrics and traces: metrics show symptoms, traces show request paths, logs explain discrete events.

**Project 34A**

Build a local production-style log pipeline for one service.

Required behavior:

- Configure the service to emit structured JSON logs to stdout.
- Run the service in Docker or Kubernetes.
- Add a local log collector such as Filebeat or Fluent Bit.
- Send logs through Kafka or document a simpler direct path for the first version.
- Process or enrich logs with Logstash, Vector, Fluent Bit filters, or an equivalent local processor.
- Index logs into Elasticsearch or OpenSearch.
- Query logs in Kibana or OpenSearch Dashboards by service, version, request ID, trace ID, error code, and time range.
- Add redaction or filtering for at least one sensitive field.
- Define retention and index naming rules.
- Simulate one application error and use the log pipeline to investigate it.
- Add `evidence/log-pipeline.md` with pipeline diagram, sample queries, screenshots or exported queries, and one incident-style investigation note.

**Public engineering output - mandatory, Tier B**

- Minimum evidence: end-to-end pipeline diagram, reproducible setup, redacted sample events, buffering/backpressure explanation, search queries, retention decision, and synthetic failure investigation.
- Publish one technical post and one 2-5 minute video tracing a structured log from Go stdout through collection, processing, indexing, and diagnosis.
- A talk candidate is appropriate when the investigation reveals a non-obvious parsing, duplication, redaction, or retention tradeoff.

**Review focus**

- Correct log pipeline mental model
- JSON log quality
- Collector configuration
- Kafka buffering and backpressure reasoning
- Parsing, enrichment, and redaction safety
- Index and retention design
- Incident investigation evidence

### Module 7.7 - Distributed Tracing With OpenTelemetry

**Goals**

- Learn OpenTelemetry tracing in Go.
- Instrument incoming HTTP requests.
- Instrument outgoing HTTP requests.
- Instrument database queries.
- Instrument gRPC calls.
- Instrument Kafka publishing and consumption.
- Instrument third-party provider calls.
- Propagate trace context through Kafka headers.
- Learn head sampling and why sampling decisions must propagate.

**Under the hood**

- Trace, span, span context, baggage, and attributes.
- Parent-child relationships.
- Context propagation through `context.Context`.
- W3C trace context at a practical level.
- Sampling tradeoffs and cost.
- Why traces complement logs and metrics instead of replacing them.

**Project 35**

Add OpenTelemetry tracing to a multi-step workflow.

Required workflow:

- HTTP request enters the service.
- Service writes or reads from Postgres.
- Service calls a provider or downstream HTTP/gRPC service.
- Service publishes to Kafka or processes a Kafka message.

Required evidence:

- Trace screenshot or trace export.
- At least one trace ID connected to structured logs.
- A short explanation of how context is propagated.
- A sampling note explaining what would happen in production.

**Public engineering output - optional, Tier B**

- Minimum evidence: trace/request-flow diagram, trace screenshot or export, correlated log, async propagation evidence, and sampling assumptions.
- A short video may walk one request across HTTP, database, gRPC, or Kafka boundaries.
- Redact attributes and never publish tokens, payloads, or sensitive business identifiers.

**Review focus**

- Correct span boundaries
- Context propagation
- Kafka header propagation
- Useful span attributes
- Sampling reasoning
- Log/trace correlation

### Module 7.8 - OpenTelemetry Collector And Vendor-Neutral Pipelines

**Goals**

- Learn the OpenTelemetry Collector as a separate infrastructure component.
- Learn why apps usually send OTLP to a Collector instead of directly coupling to a vendor.
- Learn receivers, processors, exporters, and extensions.
- Learn batch, filter, redact, transform, sample, queue, and retry behavior.
- Learn Collector as agent, Collector as gateway, and agent-to-gateway architecture.
- Learn tail-based sampling and its deployment constraints.

**Pipeline model**

```text
Application
    -> OTLP
Collector
    -> batch
    -> filter
    -> redact
    -> sample
    -> export
```

**Under the hood**

- Why batching protects backends.
- Why redaction belongs close to collection.
- Why tail sampling needs coherent trace data.
- Why queues and retries matter during backend outages.
- How gateway patterns create a central OTLP endpoint.

**Project 36**

Run the platform through an OpenTelemetry Collector.

Required behavior:

- Add a local Collector config.
- Send traces and metrics to the Collector via OTLP.
- Add at least one processor such as batch, memory limiter, filter, transform, or tail sampling.
- Document agent vs gateway tradeoffs.
- Simulate an exporter failure or backend outage and document queue/retry behavior.
- Add `evidence/otel-collector.md` with the pipeline diagram, config notes, and observed behavior.

**Public engineering output - optional, Tier B**

- Minimum evidence: Collector topology, processor order, exporter-outage experiment, queue/retry observations, and memory or drop behavior.
- A post or video may explain why applications send OTLP to a Collector rather than coupling directly to one backend.
- Strong platform-engineering signal when the artifact compares agent and gateway failure domains concretely.

**Review focus**

- Collector mental model
- Vendor-neutral app configuration
- Processor choice
- Sampling and retry reasoning
- Kubernetes deployment awareness
- Evidence quality

### Module 7.9 - Go Profiling And Runtime Diagnostics

**Goals**

- Learn `go tool pprof`.
- Learn `net/http/pprof`.
- Learn CPU, heap, allocs, goroutine, mutex, and block profiles.
- Learn execution tracing and runtime statistics at a practical level.
- Learn how profiling connects to benchmarks and dashboards.
- Learn how to create intentional performance problems safely.

**Intentional problems**

- CPU-intensive processing.
- Excessive allocations.
- Goroutine leak.
- Lock contention.
- Blocking channel operation.
- Slow garbage collection.
- Unbounded cache growth.

**Profiles to learn**

- `/debug/pprof/profile` for CPU.
- `/debug/pprof/heap` for in-use heap.
- `/debug/pprof/allocs` for historical allocations.
- `/debug/pprof/goroutine` for goroutine stacks.
- `/debug/pprof/mutex` for lock contention.
- `/debug/pprof/block` for blocking operations.

**Project 37**

Create and diagnose at least three intentional Go runtime problems.

Required evidence for each problem:

- Baseline profile.
- Flame graph or top output.
- Suspected function.
- Code change.
- New benchmark.
- New profile.
- Dashboard or runtime metric comparison where useful.
- Short writeup explaining the story in a way suitable for a talk.

**Public engineering output - mandatory, Tier C**

- Minimum evidence: reproducible defect, baseline benchmark/profile, hypothesis, code change, new benchmark/profile, and an honest before/after comparison for at least one problem.
- Publish one technical post and one 2-5 minute profile walkthrough; write one deep article covering the strongest investigation across the three problems.
- Add a talk-candidate note when the evidence supports a reusable runtime or performance lesson.

**Review focus**

- Reproducible profiling setup
- Correct profile choice
- Interpretation quality
- Benchmark/profile connection
- Avoiding fake optimizations
- Evidence quality

### Module 7.10 - SLOs, Alerts, Runbooks, And Incident Response

**Goals**

- Turn metrics and traces into operational decisions.
- Learn alert design around symptoms, not every possible cause.
- Learn burn-rate alerts and error-budget thinking.
- Distinguish page, ticket, informational signal, dashboard, and retained diagnostic data.
- Learn alert fatigue, ownership, escalation, and on-call handoff fundamentals.
- Learn incident severity, declaration, coordination roles, state documents, and status communication.
- Learn safe mitigation, runbooks, incident timelines, contributing factors, and systemic action items.
- Learn production-readiness reviews, service ownership, dependency mapping, and operational acceptance criteria.
- Recognize recurring toil and propose bounded, observable, reversible automation.
- Learn how to write incident stories without exaggeration.
- Learn how incident evidence can support interviews, talks, and global talent documentation.

**Under the hood**

- Why paging alerts should map to user pain.
- Why dashboards help investigation but alerts demand action.
- Why high error rate plus normal traffic means something different from high error rate plus low traffic.
- Why an incident commander coordinates decisions instead of debugging every subsystem personally.
- Why clear ownership, handoffs, and communication reduce duplicate work and unsafe competing mitigations.
- Why postmortems should separate triggers, root causes, and contributing conditions.
- Why effective action items change systems or controls instead of asking people to be more careful.
- Why automation without limits, observability, or rollback can multiply operational risk.

**Project 38**

Build an SLO and incident-response package for the platform.

Required behavior:

- Define at least one availability SLO and one latency SLO.
- Define SLIs with PromQL.
- Create alert rules for error budget burn and high latency.
- Classify operational signals as page, ticket, informational, or dashboard-only and justify every page as urgent, actionable, and owned.
- Create runbooks for at least two alerts.
- Add a concise service-ownership and dependency summary plus a production-readiness checklist.
- Simulate one incident: provider timeout, Kafka lag, Redis outage, Postgres pool saturation, or Kubernetes rollout failure.
- Assign incident roles appropriate to the exercise and keep a timestamped state document.
- Produce one internal status update and exercise one escalation or handoff decision.
- Write a blameless incident review with timeline, impact, detection, diagnosis, mitigation, trigger, contributing conditions, and owned systemic follow-up actions.
- Identify one source of operational toil and document a safe automation proposal; implement it only when it is small and well understood.
- Add `evidence/incident-review.md`.

**Public engineering output - mandatory, Tier C**

- Minimum evidence: SLO and alerts, timestamped state document, sanitized telemetry, hypothesis trail, mitigation, recovery verification, postmortem, and systemic follow-up.
- Publish a clearly labeled synthetic incident analysis and one 2-5 minute investigation video. Never imply customer impact or personal production history.
- Add a talk-candidate note only if the incident reveals a reusable reliability or operational-communication lesson.

**Review focus**

- SLO realism
- Alert usefulness
- PromQL quality
- Runbook practicality
- Incident coordination and communication
- Production-readiness completeness
- Systemic postmortem actions
- Toil judgment and automation safety
- Incident story clarity
- Evidence quality

### Module 7.11 - Security, Configuration, And Deployment Basics

**Goals**

- Learn configuration through flags, environment variables, and files.
- Learn secret handling boundaries.
- Learn TLS basics for clients and servers.
- Learn authentication and authorization hooks.
- Learn input limits, request size limits, and safe error messages.
- Learn containerization, image hardening, and minimal deployment artifacts.

**Under the hood**

- Process environment and secret leakage risks.
- TLS handshake and certificate validation at a practical level.
- Dependency vulnerability scanning.
- Container image size, users, filesystem permissions, and attack surface.

**Project 39**

Harden `go-metrics-platform` for local production-style deployment.

Required behavior:

- Add layered configuration with clear precedence.
- Avoid logging secrets or sensitive payloads.
- Add request size limits and validation boundaries.
- Add simple auth middleware or interceptor hooks.
- Add TLS configuration for local development or documented deployment.
- Add a minimal hardened container build and deployment notes.
- Run dependency vulnerability checks and document results.

**Review focus**

- Configuration clarity
- Secret-safe logging
- Input hardening
- Auth boundary design
- Container hardening
- Deployment simplicity

### Module 7.11A - Production Auth, Multi-Tenancy, Secrets, And API Security

**Goals**

- Learn authentication vs authorization clearly.
- Learn API keys, session tokens, JWTs, JWKs/JWKS, OAuth2, and OIDC at a backend integration level.
- Learn service-to-service authentication with mTLS or signed internal tokens.
- Learn RBAC, ABAC, tenant scoping, and ownership checks.
- Learn multi-tenant data isolation at API, application, database, cache, log, metric, and trace boundaries.
- Learn secret management with local env vars, Docker/Kubernetes Secrets, cloud secret stores, KMS, and key rotation concepts.
- Learn request signing, replay protection, nonce/timestamp windows, and webhook trust boundaries.
- Learn OWASP API risks, threat modeling, PII classification, retention, redaction, and safe audit logs.

**Under the hood**

- Authentication answers "who are you?"; authorization answers "what are you allowed to do?"
- JWT validation requires issuer, audience, expiry, algorithm, and key rotation checks.
- Tenant IDs in request bodies are not enough; tenant scope must come from trusted identity or server-side mapping.
- Secrets should not appear in logs, metrics labels, traces, errors, panics, dumps, or test fixtures.
- Authorization bugs often look like normal successful requests unless you test negative cases.
- Encryption protects data only if keys, access paths, and operational processes are also controlled.

**Project 39A**

Add a production-style auth and tenant boundary to `go-metrics-platform` or a substantial service.

Required behavior:

- Add one external auth mode, such as API keys or JWT validation with JWKS.
- Add one internal/service auth mode, such as mTLS, signed internal tokens, or a documented local equivalent.
- Add RBAC or ABAC checks for at least two actions.
- Enforce tenant scoping in handlers, service logic, storage queries, cache keys, logs, metrics, and traces.
- Add secret-loading boundaries and document rotation assumptions.
- Add request signing or replay protection for one webhook or internal callback.
- Add negative tests for cross-tenant access, missing auth, expired token/key, wrong audience/scope, and replayed request.
- Add a short threat model in `evidence/security-threat-model.md`.
- Log auth method, tenant ID, principal type, decision, reason code, and request ID with zap without logging credentials.

**Public engineering output - optional, Tier B**

- Minimum evidence: redacted trust-boundary diagram, misuse case, negative tests, mitigation, and residual risk.
- A post or video may explain one cross-tenant or replay failure using synthetic identities and data.
- Do not publish secrets, real tokens, exploit details for an undisclosed issue, or configurations that create an unsafe default.

**Review focus**

- Authn/authz separation
- Tenant isolation
- JWT/JWKS or API-key validation quality
- Secret handling
- Replay protection
- Negative test coverage
- Threat model usefulness

### Module 7.12 - Kubernetes Deployment And Operations For Go Services

**Goals**

- Refresh Kubernetes primitives only as needed: Pods, Deployments, Services, ConfigMaps, Secrets, Jobs, CronJobs, Ingress, and Namespaces.
- Learn how Go services behave inside Kubernetes: signals, graceful shutdown, readiness, liveness, startup probes, and resource limits.
- Learn local Kubernetes with kind or minikube, then managed Kubernetes when cloud behavior matters.
- Learn rolling updates, rollbacks, replicas, autoscaling concepts, and disruption budgets.
- Learn Kubernetes security basics: RBAC, service accounts, network policies, secret mounting, non-root containers, and image pull policy.
- Learn when Kubernetes is the right tool and when Docker Compose, a VM, or a managed platform is simpler.

**Under the hood**

- Reconciliation loops and desired state.
- Service discovery and cluster DNS.
- Pod lifecycle and termination grace periods.
- Resource requests, limits, CPU throttling, and memory eviction.
- Readiness vs liveness and how bad probes cause outages.
- Config and secret injection tradeoffs.

**Project 40**

Deploy `go-metrics-platform` or one substantial service from it to a local Kubernetes cluster.

Required behavior:

- Build a container image for the service.
- Create Kubernetes manifests or a small Kustomize/Helm setup.
- Add Deployment, Service, ConfigMap, Secret, and health probes.
- Configure graceful shutdown to cooperate with Kubernetes termination.
- Add resource requests and limits with documented reasoning.
- Add a simple migration or worker Job where appropriate.
- Add basic RBAC and avoid running the container as root.
- Document local setup, verification commands, logs, rollback, and teardown.
- Log pod name, namespace, version, config source, startup, readiness, shutdown, and dependency health with zap.

**Public engineering output - optional, Tier B**

- Minimum evidence: deployment/request-flow diagram, probe behavior, resource decisions, rollout/rollback transcript, and graceful-termination proof.
- A short video may explain one deliberately broken probe, resource limit, config, or shutdown sequence.
- Keep cluster names, credentials, addresses, and cloud account details out of public artifacts.

**Review focus**

- Correct Kubernetes mental model
- Probe quality
- Graceful shutdown behavior
- Resource request/limit reasoning
- Secret and config handling
- Security posture
- Rollback and teardown clarity

### Module 7.12A - Cloud Infrastructure, IAM, And Infrastructure As Code

**Goals**

- Learn when Docker Compose, Kubernetes, managed services, or plain VMs are the right deployment shape.
- Learn infrastructure-as-code with Terraform/OpenTofu concepts: providers, resources, modules, variables, outputs, state, plans, applies, imports, and destroys.
- Learn least-privilege IAM for services, CI, object storage, databases, queues, and observability exporters.
- Learn cloud networking basics: VPCs/VNets, subnets, security groups/firewalls, private endpoints, DNS, NAT, load balancers, and TLS termination.
- Learn managed-service tradeoffs for Postgres, Redis, Kafka/PubSub/Kinesis, NoSQL, object storage, and Kubernetes.
- Learn remote state, state locking, drift detection, cost estimation, tagging, teardown, and budget alarms.
- Learn how cloud credentials should be provided locally and in CI without pasting secrets into chat or repositories.

**Under the hood**

- IAM bugs can be security incidents or production outages.
- Managed services reduce some operations work but add quotas, networking, IAM, cost, and vendor-specific behavior.
- Infrastructure state is production data and must be protected.
- Private networking and egress paths affect latency, security, and cost.
- Destroy plans and teardown scripts are part of responsible cloud learning.

**Project 40A**

Deploy one curriculum service to a small cloud sandbox using infrastructure as code.

Required behavior:

- Use a disposable sandbox account/project and least-privilege credentials.
- Provision a minimal environment with Terraform/OpenTofu or a documented equivalent.
- Include networking, service runtime, secret/config source, and at least one managed dependency such as Postgres, Redis, object storage, queue, or Kubernetes.
- Define IAM permissions deliberately and document why each permission exists.
- Add logs/metrics export path or explain the observability boundary.
- Add cost estimate, budget guardrail, and teardown instructions.
- Add `evidence/cloud-iac.md` with architecture diagram, IAM notes, cost notes, and verification commands.
- Log cloud region, environment, version, dependency endpoints without secrets, and startup health with zap.

**Review focus**

- Least-privilege IAM
- IaC clarity
- Networking correctness
- Managed-service tradeoff reasoning
- Cost and teardown discipline
- Secret-safe deployment

### Module 7.13 - Failure Testing, Chaos Thinking, And Final Hardening

**Goals**

- Learn failure injection tests.
- Learn timeout, retry, and backpressure validation.
- Learn graceful degradation.
- Learn NoSQL throttling, cache outage, broker outage, rebalance, replay testing, pod termination, and rollout failure testing.
- Learn load testing at a basic level.
- Learn final architecture review.

**Under the hood**

- Partial failure and cascading failure.
- Queue growth under overload.
- Stale NoSQL reads, stale cache behavior, and stream lag during dependency failures.
- Kubernetes restarts, evictions, probe failures, and bad rollout behavior.
- Tail latency.
- How tests can prove cleanup and shutdown behavior.

**Project 41**

Run a final hardening pass on `go-metrics-platform`.

Required behavior:

- Add tests for upstream failures, database failures, NoSQL throttling or stale reads, Redis failures, Kafka failures, Kubernetes-style shutdown, cancellation, retry exhaustion, and shutdown.
- Add a small load or soak test script.
- Prove no goroutine leaks in key paths as far as practical.
- Document known limits and operational tradeoffs.
- Produce a final design review note.

**Public engineering output - mandatory, Tier C**

- Minimum evidence: healthy baseline, one controlled Kubernetes or dependency failure, telemetry, hypothesis trail, mitigation, verified recovery, and architecture/failure-boundary diagram.
- Publish one failure-analysis post and one 2-5 minute debugging walkthrough, explicitly labeled as a game-day lab.
- Update an existing capstone article or talk candidate rather than creating a disconnected project story.

**Review focus**

- Failure-mode coverage
- Graceful degradation
- Backpressure under load
- Shutdown determinism
- Honest documentation of limits

### Module 7.14 - API Evolution, Compatibility, And Dependency Governance

**Goals**

- Learn how production APIs evolve without breaking clients.
- Learn HTTP and gRPC versioning strategies.
- Learn OpenAPI/Swagger for HTTP contracts and generated documentation where it helps.
- Learn compatibility contracts, deprecation windows, and migration guides.
- Learn Go module versioning, semantic import versioning, `internal/` packages, `go.work`, and `GOPRIVATE`.
- Learn dependency governance: licenses, transitive dependencies, module proxy behavior, checksum database, SBOMs, and dependency review.

**Under the hood**

- Why backward compatibility is a product and operations concern, not just a code concern.
- How OpenAPI contracts, protobuf descriptors, and generated clients can drift from server behavior.
- How protobuf field evolution differs from JSON API evolution.
- How Go module major versions affect import paths.
- How private modules and checksum verification interact.

**Project 42**

Create a compatibility and dependency governance pass for `go-metrics-platform`.

Required behavior:

- Define an API versioning policy for HTTP and/or gRPC.
- Add or update an OpenAPI spec for one HTTP API, or document why gRPC/protobuf is the source of truth.
- Add compatibility or contract tests for at least one public API.
- Add a deprecation plan for one intentionally changed field or endpoint.
- Move unstable implementation details behind `internal/` where appropriate.
- Document module/dependency policy, including private module assumptions if any.
- Generate or document a dependency/license/vulnerability review workflow.
- Ensure startup zap logs include service version and API version fields.

**Review focus**

- Consumer-safe API evolution
- OpenAPI/protobuf contract quality
- Contract test value
- Clean public vs internal boundaries
- Dependency risk awareness
- Migration documentation quality

### Module 7.15 - Runtime Tuning, Capacity Planning, And Rollout Safety

**Goals**

- Learn practical capacity estimation for Go services.
- Learn runtime knobs such as `GOMAXPROCS`, `GOGC`, memory limits, and scheduler/runtime diagnostics.
- Learn load testing, saturation signals, and resource budgets.
- Learn capacity signals for NoSQL partition distribution, hot keys, throttling, storage growth, Redis memory, cache hit ratio, Kafka partition count, throughput, consumer lag, Kubernetes requests/limits, HPA signals, and broker/backing-store saturation.
- Learn feature flags, canary releases, rollbacks, and safe migrations.
- Learn incident review habits: timelines, contributing factors, action items, and prevention.

**Under the hood**

- Go scheduler and garbage collector behavior under load.
- Tail latency, queueing, and saturation.
- Cache churn, NoSQL hot keys, partition hot spots, compaction pressure, and lag growth.
- Memory limits in containers.
- Kubernetes CPU throttling, OOM kills, scheduling pressure, and replica planning.
- Why rollout safety is part of system design.

**Project 43**

Prepare `go-metrics-platform` for a realistic production rollout.

Required behavior:

- Write a capacity estimate for expected ingest rate, storage growth, request latency, NoSQL partitioning, Redis memory, Kafka throughput, consumer lag, Kubernetes requests/limits, replicas, and worker concurrency.
- Add a small load-test scenario and record baseline results.
- Document runtime configuration defaults and when to tune them.
- Add a feature flag or config-gated behavior change.
- Write a rollout, rollback, and migration checklist.
- Write a sample incident review for a simulated failure.
- Log rollout-relevant configuration at startup with zap without leaking secrets.

**Public engineering output - optional, Tier B**

- Minimum evidence: capacity model with units and assumptions, load baseline, saturation point, rollout controls, and rollback decision.
- A post or video may explain why one runtime or replica change did or did not improve useful throughput.
- Do not claim production capacity from a laptop-scale load test; state environment and extrapolation limits.

**Review focus**

- Capacity reasoning
- Runtime tuning restraint
- Rollout and rollback safety
- Incident learning quality
- Operational ownership mindset

### Module 7.15A - Disaster Recovery, Data Durability, And Regional Failure

Infrastructure choice: Docker Compose or local Kubernetes is mandatory. A disposable cloud sandbox is an optional SRE/platform extension for managed-backup, object-storage, DNS, or regional-failure behavior that cannot be reproduced faithfully locally. Any cloud exercise must include budget alerts, least-privilege access, and teardown.

**Goals**

- Distinguish high availability, fault tolerance, disaster recovery, and business continuity.
- Learn failure domains: process, host, zone, region, provider, identity plane, control plane, dependency, operator, and data corruption.
- Learn RTO, RPO, maximum tolerable downtime, and data-loss impact.
- Learn backup types, replication, snapshots, logical backup, physical backup, point-in-time recovery, retention, immutability, encryption, and access controls.
- Learn why replication can copy corruption and therefore does not replace backups.
- Learn restore verification, data-integrity checks, reconciliation, and recovery dependency order.
- Recognize active/passive, warm standby, pilot light, and active/active tradeoffs.
- Recognize failover, fencing, split-brain prevention, DNS TTLs, traffic shifting, and failback concerns.
- Learn disaster declaration, communications, decision authority, and regular recovery exercises.

**Under the hood**

- Why a backup is only useful if a restore succeeds within the required time.
- Why RPO and RTO are business requirements that constrain architecture and cost.
- Why queues, caches, indexes, and analytical stores may have different recovery strategies from systems of record.
- Why failback can be riskier than failover when data has diverged.
- Why DNS-based failover depends on resolver caches and cannot guarantee immediate traffic movement.
- Why multi-region deployment can reduce some risks while increasing consistency, coordination, cost, and operational complexity.
- Why credentials, KMS keys, IaC state, DNS, and observability systems belong in the recovery dependency graph.

**Project SRE-3**

Build and execute a disaster-recovery plan for `go-metrics-platform`.

Required behavior:

- Classify every important data store as source of truth, reconstructable state, cache, stream, index, or analytical copy.
- Define an RTO and RPO for at least two user journeys and justify them from impact.
- Create a dependency-ordered recovery plan for application, identity/secrets, network/DNS, Postgres, NoSQL, Kafka, Redis, object storage, and observability components.
- Implement and automate a Postgres backup and tested restore; include point-in-time recovery where the selected setup supports it.
- Prove how Kafka offsets/events, Redis state, NoSQL data, indexes, and object-store artifacts would be restored or rebuilt without inventing correctness.
- Encrypt and restrict backup access and document retention.
- Simulate accidental data deletion or corruption and recover to the declared point.
- Verify recovered data with counts, checksums, invariants, and reconciliation rather than only checking that processes started.
- Measure actual detection time, restore time, achieved RTO, and achieved RPO.
- Update the recovery runbook from observed failures.
- Add `evidence/sre/disaster-recovery.md`.

Optional SRE/platform extensions:

- Test behavior when one backup is missing or corrupt.
- Use a cloud-managed snapshot, object store, KMS, or DNS recovery mechanism.
- Simulate loss of a deployment region and shift service to a recovery environment.
- Prove survivor-region capacity and document traffic-management behavior.
- Prevent or detect split brain and document fencing or single-writer behavior.
- Exercise failback and document divergence, reconciliation, or replay handling.

**Public engineering output - optional, Tier C**

- Minimum evidence: recovery dependency graph, RTO/RPO targets, backup/restore transcript, integrity checks, measured result, and runbook changes.
- A sanitized post or video may explain what the restore drill disproved about the paper plan.
- Regional, identity, backup-location, and security details must remain fictionalized or omitted when disclosure creates risk.

**Review focus**

- RTO/RPO realism
- Source-of-truth classification
- Backup and restore proof
- Dependency recovery order
- Data integrity and reconciliation
- Secret and backup security
- Measured recovery rather than paper-only planning
- For optional cloud work: regional capacity, split-brain/failback safety, cost, and teardown discipline

### Module 7.16 - Open-Source Ecosystem Leadership And Subsystem Ownership

This module closes the contribution campaign started after Module 2.10. It is evaluated over sustained participation, normally eight to twelve weeks alongside other study, rather than as a one-day assignment.

**Goals**

- Move from first-time contributor behavior to repeat-contributor reliability.
- Develop recognizable expertise in one subsystem or operational concern.
- Learn to contribute through investigations, design, reviews, triage, releases, documentation, and support as well as implementation.
- Learn backward-compatibility, migration, deprecation, security, and operational responsibilities in a real community.
- Learn how to disagree technically without damaging trust.
- Learn how project governance, maintainer capacity, sponsorship, roadmaps, and release risk shape technical decisions.
- Turn public work into accurate case studies, talks, and interview stories.

**Under the hood**

- Why trust compounds through repeated useful interactions.
- Why subsystem ownership requires historical and operational context, not only code familiarity.
- How review latency, release trains, compatibility promises, and maintainer capacity affect change design.
- How public design records and review discussions demonstrate judgment more credibly than commit volume.
- Why maintainership is a responsibility granted by community trust, not a badge to optimize for.

**Project 43A**

Complete an open-source subsystem contribution campaign in one primary ecosystem.

Required evidence should include at least three meaningful public artifacts across more than one contribution type:

- a reproduced and investigated bug or operational failure
- a focused implementation with tests
- a benchmark, profile, trace, compatibility test, migration note, or reliability improvement
- a design discussion or proposal
- a useful issue triage, review, release, or user-support contribution
- documentation that explains a difficult subsystem or operational procedure

The campaign must also:

- map the selected subsystem's packages, data flow, invariants, dependencies, and failure modes
- identify the compatibility and security boundaries maintainers protect
- demonstrate review feedback changing your technical approach at least once
- include follow-up on a merged change, declined proposal, regression, or user report
- maintain `evidence/open-source/ecosystem-campaign.md` with public links and an honest impact account
- produce one talk outline or technical article grounded in the public contribution trail
- define the next six months of contribution focus without assuming a maintainer title

For a Web3 ecosystem campaign:

- prefer node infrastructure, RPC, indexing, event ingestion, observability, storage, SDK reliability, test tooling, or protocol operations
- use testnets, local chains, emulators, and non-custodial test credentials
- threat-model signing, replay, reorganization, finality, RPC trust, key handling, and supply-chain boundaries where relevant
- follow private vulnerability disclosure procedures exactly
- do not use real funds, production keys, customer wallets, or unaudited mainnet deployment as curriculum evidence
- do not work on consensus-critical, bridge, custody, or signing changes without repository maintainers explicitly agreeing on scope and review expectations

The module does not require becoming a maintainer. Passing requires sustained technical usefulness, improving depth, responsible collaboration, and evidence that maintainers or users could rely on your work.

**Public engineering output - mandatory public campaign**

- Minimum evidence: verifiable contribution links, subsystem map, review-driven design change, technical evidence, outcome, follow-up, and accurate impact statement.
- Publish one substantial retrospective article or 5-10 minute video grounded in the public trail, plus the required talk outline.
- The strongest story may be a declined design, compatibility constraint, review lesson, or investigation rather than a merge. Protect maintainer attention throughout.

**Review focus**

- Increasing depth within a coherent ecosystem
- Subsystem and failure-mode understanding
- Reliability, performance, compatibility, or security evidence
- Quality of technical discussions and review responses
- Follow-through after the initial patch
- Responsible Web3 or security practices where applicable
- Accurate public claims and portfolio evidence
- Trust built without optimizing for titles or contribution volume

### Public Engineering Checkpoint - Phase 7

- Complete the mandatory log-pipeline, profiling, synthetic incident, failure-hardening, and open-source campaign artifacts.
- Link dashboards, traces, postmortems, recovery evidence, and public contributions into existing flagship stories instead of publishing disconnected screenshots.
- Audit every public artifact for credentials, private topology, confidential data, vulnerable configurations, synthetic-incident labeling, and reproducibility.
- Identify the strongest recurring theme for future meetup or conference submissions.

## Phase 8 - Financial-Grade Backends, Ledgers, And Payment Reliability

This phase applies the Go, Postgres, Kafka, Redis, observability, and distributed-systems skills to systems where money-like state must be correct, auditable, and recoverable. The goal is not to build a regulated financial product for real users. The goal is to learn the backend patterns that appear in payment platforms, billing systems, marketplaces, fintech infrastructure, crypto infrastructure, usage metering, and ledger-backed products.

All projects in this phase use sandbox data, testnets, local Docker infrastructure, or mocked external providers unless a module explicitly says otherwise.

### Module 8.1 - Double-Entry Ledgers And Financial State Machines

**Goals**

- Learn double-entry ledger concepts: accounts, journal entries, debits, credits, currencies/assets, balances, and invariants.
- Learn account classes: asset, liability, equity, income, and expense.
- Learn immutable ledger entries and why financial history is appended, not overwritten.
- Learn available balance vs ledger balance vs pending balance.
- Learn balance computation under concurrency.
- Learn financial state machines for deposits, withdrawals, transfers, refunds, reversals, and chargebacks.
- Learn payment lifecycle modeling: created -> pending -> processing -> settled/failed/refunded.
- Learn how database constraints, check constraints, transition tables, or triggers can enforce valid financial state transitions.
- Learn why money-like systems prefer explicit state transitions over scattered boolean flags.

**Under the hood**

- Every balanced journal entry has total debits equal total credits per asset.
- Idempotent posting is separate from balance correctness.
- Immutable entries simplify audits but require correction entries for mistakes.
- Concurrent balance reads require clear transaction, locking, and isolation choices.
- State transitions need allowed-from and allowed-to rules.
- Terminal states must be explicit and difficult to accidentally reopen.
- Reversals and refunds should create compensating entries, not mutate settled history.

**Project 44**

Build `ledger-core`, a double-entry ledger service in Go.

Required behavior:

- Define accounts, assets, journal entries, and entry lines.
- Include account classes such as asset, liability, equity, income, and expense.
- Enforce debit/credit balance per journal entry.
- Store immutable entries in Postgres.
- Support idempotent journal posting with an idempotency key.
- Compute balances by account and asset.
- Add at least one explicit state machine, such as deposit pending -> confirmed -> credited or withdrawal requested -> approved -> sent -> settled.
- Enforce at least one state-transition rule at the database level using constraints, transition tables, triggers, or a documented equivalent.
- Add compensating entries for one reversal/refund-style workflow.
- Add concurrency tests around duplicate posting and simultaneous balance-affecting writes.
- Add `evidence/ledger-invariants.md` explaining invariants and failure cases.
- Log journal ID, idempotency key, account ID, asset, transition, balance impact, and error category with zap.

**Public engineering output - optional, Tier B**

- Minimum evidence: ledger and state-transition diagrams, invariants, concurrency tests, and one invalid posting or reversal scenario.
- A post or video may explain why immutable entries and compensating records differ from updating balances in place.
- State clearly that the lab is educational and not a complete regulated financial system.

**Review focus**

- Ledger invariants
- Immutable-entry design
- Transaction correctness
- Concurrency behavior
- State-machine clarity
- Auditability

### Module 8.2 - Idempotency Everywhere

**Goals**

- Learn the idempotency key pattern for APIs, consumers, webhooks, and ledger writes.
- Learn Postgres `ON CONFLICT` and unique constraints for deduplication.
- Learn `ON CONFLICT DO NOTHING` vs `ON CONFLICT DO UPDATE` and when each is appropriate.
- Learn idempotency key tables, request hashes, response replay, expiry windows, and conflict behavior.
- Learn consumer deduplication with event IDs and inbox tables.
- Learn when idempotency should return the original response vs reject conflicting replay.

**Under the hood**

- Retries are normal, so duplicate requests are not exceptional.
- Idempotency protects effects, not just HTTP responses.
- Expiry reduces storage growth but weakens replay guarantees.
- Request hashes help detect accidental key reuse with different payloads.
- Idempotency needs observability because silent duplicate drops can hide client bugs.

**Project 45**

Build `idempotency-gateway`, an idempotent write boundary for ledger operations.

Required behavior:

- Accept a client idempotency key for write requests.
- Store request hash, status, response summary, and expiry.
- Use `ON CONFLICT` or equivalent constraints to make duplicate processing safe.
- Replay the original response for exact duplicate requests.
- Reject reused keys with different payloads.
- Add inbox-style deduplication for one async consumer.
- Add expiry handling and document the tradeoff.
- Add tests for first request, exact retry, conflicting retry, expired key, and consumer duplicate.
- Log idempotency key hash, request hash result, deduplication result, expiry decision, and operation status with zap.

**Review focus**

- Correct deduplication semantics
- Database constraint quality
- Response replay behavior
- Expiry tradeoffs
- Consumer idempotency
- Useful logs without leaking raw keys

### Module 8.3 - Sagas, Outbox, Inbox, And Workflow Reliability

**Goals**

- Learn saga orchestration vs choreography.
- Learn compensating transactions and why compensation is not the same as rollback.
- Learn step isolation, retry behavior, timeouts, and terminal failure states.
- Deepen transactional outbox and inbox patterns.
- Learn why outbox solves the database/broker dual-write problem.
- Learn workflow observability: step state, attempts, last error, next retry, and owner.

**Under the hood**

- Distributed workflows cannot rely on one database transaction across services.
- A saga is a business-level recovery strategy.
- Choreography reduces central control but can hide flow state.
- Orchestration improves visibility but adds a coordinator.
- Outbox publishing is at-least-once; consumers must still be idempotent.

**Project 46**

Build `payment-saga-lab`, a payment workflow with outbox-backed events.

Required behavior:

- Model a multi-step workflow such as authorize -> ledger reserve -> provider capture -> ledger settle -> notify.
- Implement an orchestrated saga or a documented choreography design.
- Add compensating actions for at least two failed steps.
- Store workflow step state and attempts.
- Use a transactional outbox for events emitted from Postgres transactions.
- Use an inbox or idempotent handler for one consumer.
- Add tests for success, provider timeout, duplicate event, compensation, and terminal failure.
- Add `evidence/saga-design.md`.
- Log workflow ID, step, attempt, transition, outbox ID, inbox dedupe result, compensation action, and error category with zap.

**Public engineering output - mandatory, Tier C**

- Minimum evidence: workflow/state diagram, naive dual-write failure, outbox/inbox behavior, partial-failure experiment, compensation result, retry limits, and terminal-state proof.
- Publish one technical post and one 2-5 minute video explaining what a saga compensates and what it cannot roll back.
- Produce a deep-article or talk-candidate note if the architecture evolution exposes a broadly useful workflow-reliability lesson.

**Review focus**

- Saga boundary clarity
- Compensation correctness
- Outbox/inbox safety
- Retry and timeout behavior
- State visibility
- Evidence quality

### Module 8.4 - Persistent Webhook Delivery And Verification

**Goals**

- Learn webhook sender design with persistent queues.
- Learn webhook receiver verification with HMAC signatures, timestamp tolerance, and replay protection.
- Learn exponential backoff with jitter, retry budgets, timeout budgets, and DLQ behavior.
- Learn webhook event IDs, delivery attempts, delivery receipts, and re-drive tools.
- Learn tenant-specific endpoints, secrets, and failure isolation.

**Under the hood**

- Webhooks are async APIs with unreliable networks and unreliable receivers.
- Delivery state must be durable.
- Retries without budgets can become an incident for both parties.
- HMAC-SHA256 verification protects authenticity, not business correctness.
- DLQs need owner workflows, not just a table name.

**Project 47**

Build `webhook-delivery-service`, a persistent webhook dispatcher.

Required behavior:

- Store webhook events and delivery attempts durably.
- Sign outbound webhook payloads with HMAC-SHA256.
- Implement exponential backoff with jitter and a retry budget.
- Move exhausted deliveries to a DLQ.
- Add a receiver that verifies HMAC and rejects replayed or stale requests.
- Add a re-drive path for DLQ events.
- Add tests for signature verification, retry scheduling, timeout, duplicate delivery, and DLQ.
- Add `evidence/webhook-delivery.md`.
- Log event ID, tenant ID, endpoint host, attempt, status code, next retry, DLQ decision, and signature verification result with zap.

**Public engineering output - optional, Tier B**

- Minimum evidence: delivery state machine, retry schedule, HMAC/replay tests, receiver outage experiment, and DLQ/re-drive result.
- A post or video may explain why a webhook is a durable workflow rather than a single HTTP call.
- Use synthetic tenants, endpoints, payloads, and secrets only.

**Review focus**

- Durable delivery state
- Retry budget quality
- HMAC and replay protection
- DLQ usefulness
- Tenant isolation
- Operational evidence

### Module 8.5 - Kafka And Redis Reliability Deep Dive

**Goals**

- Deepen Kafka knowledge: partition assignment, consumer group rebalancing, cooperative rebalancing concepts, offset commit timing, poison pills, retry topics, DLQs, compaction, and exactly-once boundaries.
- Learn where exactly-once claims hold and where they stop.
- Deepen Redis knowledge: Streams, consumer groups, pending entries, Lua scripts for atomic operations, eviction policies, AOF, RDB snapshots, and persistence tradeoffs.
- Learn Redlock and distributed lock caveats, including leases, clock assumptions, and fencing tokens.
- Learn Redis Pub/Sub limitations: no durability, no replay, and weak fit for critical workflows.
- Learn how Kafka and Redis failure modes affect financial workflows.

**Under the hood**

- Kafka ordering is per partition.
- Rebalances can interrupt in-flight processing.
- Exactly-once requires compatible producer, broker, consumer, state, and sink semantics.
- Redis Streams can be useful for lightweight queues, but pending entries and memory growth must be managed.
- Redis Pub/Sub is useful for ephemeral notifications, not durable financial events.
- Redlock is not a substitute for a correct ownership/fencing design.

**Project 48**

Build `reliable-messaging-lab`, a Kafka and Redis reliability comparison.

Required behavior:

- Implement one idempotent Kafka consumer with retry topic or DLQ behavior.
- Demonstrate duplicate handling and poison-pill handling.
- Simulate a rebalance or consumer restart and document offset behavior.
- Implement one Redis Streams consumer group flow.
- Demonstrate pending entry recovery.
- Add one Lua-backed atomic operation.
- Document Redis eviction and persistence choices for the workload.
- Add `evidence/messaging-reliability.md`.
- Log partition, offset, consumer group, retry topic, DLQ decision, stream, consumer, pending count, and recovery result with zap.

**Public engineering output - optional, Tier B**

- Minimum evidence: comparable Kafka and Redis Streams flows, restart/rebalance result, pending-entry recovery, and durability/eviction assumptions.
- A post or video may explain why the two systems are not interchangeable despite both supporting consumer-style workflows.
- Any exactly-once statement must identify the precise boundary it covers.

**Review focus**

- Kafka offset and rebalance reasoning
- Poison-pill handling
- Exactly-once honesty
- Redis Streams recovery
- Lua atomicity
- Persistence and eviction tradeoffs

### Module 8.6 - Circuit Breakers, Bulkheads, And Timeout Hierarchies

**Goals**

- Learn circuit breaker state machines: closed, open, half-open.
- Learn failure thresholds, rolling windows, cool-down periods, probe requests, and recovery.
- Learn bulkhead isolation for dependencies, tenants, workers, and queues.
- Learn timeout hierarchies from client request deadline to internal operation deadlines.
- Learn load shedding and fallback behavior.

**Under the hood**

- Timeouts must be shorter than caller deadlines.
- Retries multiply load unless budgets and backoff are enforced.
- Circuit breakers protect dependencies and callers, but can hide recovery if probes are wrong.
- Bulkheads stop one dependency or tenant from consuming all resources.
- Fallbacks must be product decisions, not panic reactions.

**Project 49**

Build `resilience-gateway`, a dependency-protecting gateway around provider calls.

Required behavior:

- Add a circuit breaker with closed/open/half-open states.
- Add dependency-specific timeout budgets.
- Add retry with jitter and an explicit retry budget.
- Add bulkhead isolation for at least two providers or tenants.
- Add fallback or graceful degradation behavior.
- Add tests for state transitions, timeout ordering, retry exhaustion, and isolated failure.
- Add `evidence/resilience-patterns.md`.
- Log provider, circuit state, attempt, timeout, bulkhead queue depth, fallback decision, and failure category with zap.

**Public engineering output - optional, Tier B**

- Minimum evidence: circuit state machine, timeout hierarchy, load experiment, isolated failure, fallback behavior, and recovery probes.
- A short artifact may explain how retries, breaker thresholds, and bulkhead capacity interact under overload.
- Do not claim resilience without showing degraded and recovery behavior.

**Review focus**

- Correct state machine
- Timeout hierarchy
- Retry budget restraint
- Bulkhead isolation
- Fallback clarity
- Tests that prove failure behavior

### Module 8.7 - Reconciliation, Settlement, And Audit Evidence

**Goals**

- Learn internal vs external reconciliation.
- Learn discrepancy types: missing internal record, missing external record, amount mismatch, status mismatch, duplicate, timing delay, and currency/asset mismatch.
- Learn timing windows, watermarks, late-arriving external events, and settlement delays.
- Learn correction workflows and audit trails.
- Learn reconciliation reports as operational and compliance evidence.

**Under the hood**

- Timing differences are not always errors.
- Reconciliation should classify discrepancies before trying to fix them.
- Corrections should usually be explicit ledger entries or state transitions.
- Reports must be reproducible for a time window.
- Reconciliation needs ownership, severity, and follow-up paths.

**Project 50**

Build `reconciliation-engine`, a reconciliation job for ledger and provider records.

Required behavior:

- Compare internal ledger/payment records against an external provider export or simulated API.
- Classify discrepancies.
- Support configurable time windows and tolerance rules.
- Produce a reconciliation report.
- Add correction or review workflow for at least two discrepancy types.
- Add tests for timing differences, duplicate provider records, missing internal records, and amount mismatch.
- Add `evidence/reconciliation-report.md`.
- Log reconciliation run ID, source, window, counts, discrepancy type, correction action, and report path with zap.

**Public engineering output - optional, Tier B**

- Minimum evidence: source comparison flow, synthetic discrepancy set, classification, timing tolerance, correction path, and reproducible report.
- A post or video may explain why timing differences must be classified before they are corrected.
- Use fictional provider and account data and avoid presenting the exercise as a real financial audit.

**Review focus**

- Discrepancy model
- Timing-window reasoning
- Audit quality
- Correction safety
- Report reproducibility
- Operational usefulness

### Module 8.8 - Stablecoin Backend Lab: Deposits, Indexing, And Off-Chain Reconciliation

**Goals**

- Learn stablecoin backend architecture without handling real customer funds.
- Learn deposit address assignment, blockchain event listening, confirmations/finality, token contracts, and off-chain crediting.
- Learn USDC/USDT-style transfer events at the backend integration level, not smart-contract development.
- Learn how providers such as Alchemy, Infura, or Moralis can be used for event streams, webhooks, or JSON-RPC access.
- Learn on-chain vs off-chain reconciliation.
- Learn chain reorgs, duplicate events, missed events, and backfills at a conceptual level.
- Learn custodial vs non-custodial wallet architecture tradeoffs at a backend level.
- Learn safe secret handling, address ownership, and operational risk boundaries.

**Under the hood**

- On-chain events are external facts; ledger credits are internal accounting decisions.
- Provider webhooks can be duplicated, delayed, or missed.
- Confirmations reduce but do not eliminate finality risk.
- Custodial systems increase backend responsibility for key management and operational controls.
- Non-custodial systems shift some custody risk but do not remove indexing, reconciliation, and UX complexity.
- Off-chain balances must reconcile against on-chain events and ledger entries.
- Stablecoin systems need strong idempotency, audit logs, and incident playbooks.

**Project 51**

Build `stablecoin-deposit-lab`, a sandbox stablecoin deposit and reconciliation backend.

Required behavior:

- Use a testnet, sandbox provider, or simulated chain event source.
- Assign deposit addresses or simulated address mappings.
- Listen for USDC/USDT-like token transfer events through a provider such as Alchemy, Infura, Moralis, or a local simulator.
- Deduplicate events by chain ID, transaction hash, log index, and token contract.
- Wait for a configurable confirmation threshold before crediting.
- Post confirmed deposits into the double-entry ledger.
- Reconcile provider events, ledger credits, and address ownership.
- Add backfill behavior for missed event ranges.
- Document custodial vs non-custodial assumptions for the lab.
- Add tests for duplicate event, late event, reorg-like reversal or correction, unknown address, and idempotent credit.
- Add `evidence/stablecoin-deposit-lab.md`.
- Log chain ID, block number, transaction hash, log index, address, asset, confirmation count, ledger journal ID, reconciliation result, and error category with zap.

**Public engineering output - mandatory, Tier C**

- Minimum evidence: sandbox architecture and sequence diagrams, event deduplication proof, confirmation/reorg experiment, idempotent ledger credit, missed-event backfill, and reconciliation result.
- Publish one technical post and one 5-10 minute walkthrough explicitly stating that all events, addresses, credentials, and funds are simulated or testnet-only.
- Write a deep article or talk-candidate note around indexing, finality, reconciliation, or the on-chain/off-chain correctness boundary; never frame the lab as audited custody infrastructure.

**Review focus**

- Event idempotency
- Confirmation/finality reasoning
- Ledger integration
- Reconciliation quality
- Backfill safety
- Security and secret handling
- Clear statement that the project is sandbox-only

### Public Engineering Checkpoint - Phase 8

- Complete the mandatory saga/outbox and sandbox stablecoin artifacts, with explicit lab limitations and no claims of regulated production readiness.
- Select optional ledger, webhook, messaging, resilience, or reconciliation evidence only when it strengthens the same financial-grade backend theme.
- Curate P5 around several defensible flagship systems, a coherent contribution trail, mature talk candidates, and explanations you can defend without AI or source-code prompts.

## Optional SRE And Platform Interview Specialization

This specialization is not a gate for the backend curriculum or its projects. Activate it when deliberately preparing for SRE, production-engineering, platform, or infrastructure-heavy roles, ideally eight to twelve weeks before interviews. The core backend interview track remains the default requirement.

It becomes available after Phase 3A and can run alongside later phases. SRE interviews vary by company, but strong loops commonly test software engineering, Linux, networking, troubleshooting, reliability principles, practical system design, and judgment from incidents. Kubernetes knowledge alone is not sufficient.

The goal is not to memorize commands or recite definitions. The goal is to reason aloud, select high-information checks, protect users while investigating, and connect technical decisions to reliability outcomes.

### Interview Domains

**Coding and automation**

- Write clear Go for parsing, APIs, concurrency, bounded worker pools, retries, timeouts, health checks, log analysis, and operational automation.
- Test important success, failure, cancellation, and edge paths.
- Explain complexity, resource bounds, idempotency, rollback, and observability.
- Use shell, JSON, and text-processing tools for small operational tasks without turning fragile one-liners into production systems.

**Linux systems**

- Explain process state, signals, CPU, load, memory, page cache, swap, OOM, file descriptors, disks, filesystems, inodes, permissions, limits, cgroups, namespaces, and service logs.
- Diagnose high CPU, high load with idle CPU, memory growth, OOM kills, disk-full, inode exhaustion, I/O latency, leaked descriptors, deleted-open files, stuck processes, and container throttling.
- Choose and interpret commands rather than listing every tool you know.

**Networking**

- Trace DNS -> route/firewall -> TCP -> TLS -> HTTP -> load balancer/proxy -> application -> dependency.
- Explain timeout, refusal, reset, name-resolution failure, certificate error, HTTP error, and packet loss as distinct observations.
- Diagnose DNS caching, TLS/SNI, connection pools, keep-alives, ephemeral ports, NAT, load-balancer health, and proxy behavior.
- Explain where retries and timeout settings can amplify failures.

**Troubleshooting**

- Clarify impact, scope, timing, affected dimensions, and recent changes.
- Build a small set of plausible hypotheses across client, network, host, application, dependency, data, and change layers.
- Choose the next check based on information gain and risk.
- Separate mitigation from root-cause investigation.
- Verify recovery against user-visible behavior and watch for recurrence.
- State uncertainty honestly and know when to escalate.

**SRE principles and operations**

- Define useful SLIs and SLOs, calculate error budgets and burn, and distinguish SLOs from SLAs.
- Explain toil, actionable alerting, page/ticket distinctions, on-call health, incident command, blameless postmortems, and production readiness.
- Reason about capacity, overload, load shedding, graceful degradation, cascading failure, retries, and change safety.
- Define RTO/RPO and select backup, restore, failover, and regional strategies.

**Reliability-aware system design**

- Gather concrete requirements: users, traffic, data volume, latency, availability, durability, correctness, freshness, compliance, and cost.
- Estimate capacity and identify bottlenecks instead of drawing an unlimited architecture.
- Identify critical paths, state ownership, failure domains, dependencies, overload behavior, and recovery.
- Design instrumentation, SLOs, alerts, runbooks, rollout, rollback, and disaster recovery with the service.
- Discuss simpler alternatives and the operational cost of every additional component.

**Behavioral and incident judgment**

- Tell evidence-based stories about an outage, difficult diagnosis, risky migration, noisy alert, capacity problem, toil reduction, rollback, or design disagreement.
- State your role and decisions without taking credit for the whole team.
- Explain impact, constraints, evidence, tradeoffs, outcome, and what changed afterward.
- Discuss mistakes directly and show systemic learning rather than personal heroics.

### Live Troubleshooting Protocol

Use this structure in scenario interviews:

1. Restate the symptom and identify the user-visible impact.
2. Clarify scope: which users, regions, versions, hosts, endpoints, or workloads?
3. Establish timing and recent changes.
4. Ask what signals and access are available.
5. Form a short hypothesis tree across relevant layers.
6. Select the safest check that best separates those hypotheses.
7. Update the hypothesis tree from each result; do not ignore contradictory evidence.
8. Propose immediate mitigation separately from root-cause work.
9. State risks, rollback, communication, and escalation before a consequential action.
10. Verify recovery using user-facing signals, then describe prevention and follow-up.

Avoid jumping straight to restarting, scaling, rolling back, or blaming the latest deployment without evidence. Those may be good mitigations, but the interviewer needs to hear why they fit the observations and what risk they introduce.

### Command Fluency Gate

You should be able to choose and interpret tools in these families without depending on a memorized script:

```text
processes     ps, top, pidstat, pgrep, kill, /proc
memory        free, vmstat, /proc/meminfo, cgroup files
storage       df, du, lsblk, iostat, lsof, mount
logs          journalctl, dmesg, structured-log queries
network       ip, ss, dig, getent, curl, openssl, nc, mtr, tcpdump
system calls  strace
containers    docker inspect/stats/logs, crictl where relevant
kubernetes    kubectl get/describe/logs/events/top/debug
data systems  psql, EXPLAIN ANALYZE, pg_stat views, Redis and Kafka diagnostics
```

The gate is explanation: what question does the command answer, what result do you expect, and what will you do for each likely outcome?

### Reliability Math Gate

Practice until you can reason aloud about:

- converting an SLO into an allowed error ratio and approximate downtime
- request-based good/total SLIs
- remaining error budget and burn rate
- percentile latency and why averages are insufficient
- serial dependency availability and its simplifying assumptions
- capacity headroom after losing a zone or region
- queue growth when arrival rate exceeds service rate
- Little's Law at an intuitive level: concurrency, throughput, and time in system
- RTO/RPO tradeoffs and data-loss windows

You may use a calculator in practice. The interview signal is the model, units, assumptions, and sanity check.

### Reliability-Aware Design Protocol

For a large-system design prompt:

1. Define the user and critical operations.
2. Quantify traffic, data, latency, reliability, durability, freshness, and growth.
3. Define success and failure with SLIs and SLOs.
4. Draw the smallest viable data and request flow.
5. Estimate capacity and identify saturation points.
6. Identify state, consistency, idempotency, and recovery requirements.
7. Walk through dependency and failure domains.
8. Add overload control, graceful degradation, and retry budgets.
9. Add observability, paging, runbooks, and ownership.
10. Add rollout, rollback, backups, RTO/RPO, and cost.
11. Revisit the largest risks and simplify where possible.

### Progressive SRE Drills

**After Phase 3A**

- 45 minutes: Diagnose high load with low CPU using a supplied command transcript.
- 45 minutes: Diagnose a process OOM-killed inside a container while the host has free memory.
- 45 minutes: Distinguish disk space, inode exhaustion, and deleted-open-file incidents.
- 60 minutes: Trace a failed request through DNS, TCP, TLS, and HTTP evidence.
- 60 minutes: Diagnose intermittent connection failure caused by pool, NAT, or ephemeral-port pressure.
- 45 minutes: Define SLIs/SLOs and calculate the error budget for a user-facing API.
- 60 minutes: Conduct a hypothesis-driven hidden-fault lab and narrate every decision.

**After Phase 4**

- 60 minutes: Diagnose Postgres pool saturation versus slow queries versus lock contention.
- 60 minutes: Investigate a deadlock and propose safe mitigation and prevention.
- 60 minutes: Explain backup, point-in-time restore, RPO, and validation for a relational service.
- 75 minutes: Design reliability for a partitioned NoSQL workload with hot keys and throttling.

**After Phase 5**

- 60 minutes: Diagnose Redis latency, eviction, stale-cache behavior, and fallback load.
- 60 minutes: Diagnose Kafka consumer lag using traffic, partition, processing, and dependency hypotheses.
- 75 minutes: Recover an idempotent consumer after replay, poison messages, and partial downstream failure.
- 75 minutes: Explain how retries create a cascading failure and design load shedding and degradation.

**After Phase 6**

- 90 minutes: Reliability-aware design for a multi-region ingestion service with concrete capacity estimates.
- 90 minutes: Diagnose a timeout cascade across HTTP, gRPC, queue, and database layers.
- 90 minutes: Analyze quorum, leader, clock, or network-partition symptoms without assuming consensus solves business correctness.
- 75 minutes: Review a launch design for single points of failure and unsafe dependency assumptions.

**After Phase 7**

- 60 minutes: Build an SLO-based multiwindow burn-rate alert and defend page severity.
- 90 minutes: Run an incident-command simulation with handoff and status communication.
- 90 minutes: Diagnose CPU, heap, goroutine, mutex, or blocking behavior from pprof evidence.
- 90 minutes: Debug a failed Kubernetes rollout across probes, resources, networking, config, and application signals.
- 90 minutes: Perform a production-readiness review and reject or conditionally approve the launch.
- 120 minutes: Execute a restore/failover scenario and compare achieved RTO/RPO with targets.
- 120 minutes: Complete a full mock loop containing coding, Linux/network troubleshooting, SRE principles, design, and an incident behavioral question.

### SRE Story Bank

Maintain `evidence/sre/interview-story-bank.md` with at least six stories:

- difficult diagnosis
- incident mitigation
- reliability or performance improvement
- toil reduction through software
- safe rollout, rollback, or migration
- disagreement or tradeoff involving reliability, cost, or delivery speed
- backup/restore or disaster-recovery exercise
- noisy alert or on-call improvement

For each story record situation, user impact, your responsibility, observations, hypotheses, actions, tradeoffs, result, measurements, and systemic follow-up. Public projects and controlled game days are valid when described honestly as labs rather than customer-production incidents.

### SRE Mock Interview Scoring

Score each domain from 1-5:

- problem clarification
- systems knowledge
- hypothesis quality
- test selection and information gain
- mitigation safety
- reliability mathematics
- coding correctness and resource bounds
- design concreteness and capacity reasoning
- observability and operational ownership
- communication, uncertainty, and escalation
- incident learning and follow-through

A passing mock requires no score below `3`, an average of at least `3.5`, and no unsafe production action defended without rollback or evidence.

## Senior Live Coding Interview Track

This track runs alongside the curriculum after Module 1.6. It exists for one specific situation: a senior Go interview where another engineer watches you build a small project or service under time pressure. Production depth matters, but interview success also requires calm execution, clear tradeoffs, and fast project organization.

Open-source work supports this track by giving you real examples of entering unfamiliar codebases, explaining tradeoffs, responding to review, and preserving compatibility. It does not replace timed implementation practice.

### What This Track Trains

- Starting a Go project quickly without cargo-culting structure.
- Explaining package boundaries while writing code.
- Choosing the smallest useful design before typing too much.
- Writing tests early enough to guide design, but not so much that you run out of time.
- Handling errors, context, logging, and shutdown in a visible, idiomatic way.
- Narrating tradeoffs without sounding defensive.
- Using AI responsibly if allowed, as a recall and review aid rather than as a substitute for your own design judgment.

### Default Interview Project Shape

There is no single official Go folder structure. In interviews, prefer the smallest layout that communicates ownership clearly.

For a tiny CLI:

```text
.
├── go.mod
├── cmd/<app>/main.go
├── internal/<domain>/
│   ├── parser.go
│   ├── parser_test.go
│   ├── service.go
│   └── service_test.go
└── README.md
```

For a small HTTP service:

```text
.
├── go.mod
├── cmd/<service>/main.go
├── internal/config/
├── internal/httpapi/
├── internal/<domain>/
├── internal/storage/
├── internal/observability/
└── README.md
```

Use `internal/` when the code is application-private. Avoid `pkg/` unless you are intentionally publishing reusable packages. Keep `main.go` thin: parse config, construct dependencies, start the application, handle shutdown.

### Interview Execution Protocol

1. Restate the problem and clarify inputs, outputs, constraints, and failure cases.
2. Sketch a minimal package structure before coding.
3. Define core types and interfaces only where they earn their keep.
4. Write the pure domain logic first when possible.
5. Add tests for the main happy path and at least one important failure path.
6. Add zap logging at process, request, worker, or integration boundaries.
7. Wire the CLI or HTTP layer last.
8. Run `go fmt ./...` and `go test ./...`.
9. If concurrent, explain how goroutines stop and run or mention `go test -race ./...`.
10. End by naming known gaps and how you would harden the project with more time.

### Time-Boxed Drill Schedule

Run these drills repeatedly. The goal is not memorizing solutions; it is becoming fluent at setup, decomposition, testing, and tradeoff narration.

**After Module 1.6**

- 45 minutes: CLI parser with validation, zap logs, and table tests.
- 60 minutes: JSON-lines summarizer with error reporting and benchmarks.

**After Module 2.6A**

- 60 minutes: HTTP CRUD-ish service with JSON errors, middleware, and `httptest`.
- 75 minutes: Small library plus CLI wrapper with clean package boundaries.
- 45 minutes: Define two user journeys, two SLIs, justified SLOs, and an error-budget calculation for a small API.

**After Module 2.10**

- 45 minutes: Map an unfamiliar Go repository using package structure, tests, history, contribution rules, and recent pull requests.
- 60 minutes: Reproduce an open issue, state the likely root cause, propose the smallest patch, and identify compatibility and test requirements without implementing the whole change.

**After Module 3.5**

- 75 minutes: Worker pool with context cancellation, bounded queue, and race-safe aggregation.
- 90 minutes: Channel pipeline with fan-out/fan-in, error propagation, and clean shutdown.

**After Phase 4**

- 90 minutes: HTTP service with Postgres persistence boundary, idempotency key handling, integration-style tests, and graceful shutdown.
- 90 minutes: Add `sqlc` to a small Postgres service with migrations, generated queries, transaction-bound query execution, and integration tests.
- 90 minutes: `SKIP LOCKED` job queue with two workers, retry handling, and clear lock reasoning.
- 90 minutes: Query-plan optimization exercise using `EXPLAIN ANALYZE` before and after one index.
- 90 minutes: NoSQL access-pattern modeling exercise with partition keys, secondary access paths, hot-key analysis, and consistency tradeoffs.
- 90 minutes: Document or wide-column repository adapter with context-aware calls, pagination, tests, and zap storage logs.
- 120 minutes: Massive-scale NoSQL design drill comparing DynamoDB, Cassandra/ScyllaDB, Bigtable, and MongoDB for ingest, latest-value lookup, and time-range query patterns.
- 120 minutes: Postgres partitioning and migration exercise with query-plan evidence and rollback notes.

**After Phase 5**

- 75 minutes: Redis-backed cache-aside layer with TTLs, invalidation notes, cache hit/miss logs, and fallback behavior.
- 75 minutes: Redis-backed rate limiter with atomic operations, expiry behavior, tests, and zap decision logs.
- 90 minutes: Kafka producer and consumer pair with event IDs, partition-key reasoning, context cancellation, and structured logs.
- 120 minutes: Kafka consumer that writes to Postgres with idempotency, bounded retries, dead-letter handling, and offset-commit reasoning.
- 90 minutes: Data-pipeline design exercise covering ingestion, transport, processing, storage, serving, freshness, replay, and cost.
- 90 minutes: Data-quality guard with duplicate detection, invalid-record counts, late-event handling, and reconciliation notes.
- 90 minutes: Analytical archive design using object storage layout, partitioning, columnar-file reasoning, and query/cost tradeoffs.
- 120 minutes: Stream-processing design drill comparing Go consumer, Flink, Spark, and scheduled workflow choices.
- 120 minutes: High-throughput Go ingestion drill with bounded concurrency, batch writes, per-key ordering, load test, and pprof evidence.
- 90 minutes: Data-serving design drill comparing operational, analytical, search-style, and time-series query paths with lineage and cost notes.

**After Phase 6**

- 120 minutes: gRPC or HTTP ingestion service with validation, Postgres storage adapter, metrics counters, and structured logs.

**After Phase 7**

- 75 minutes: Add RED metrics to an HTTP service with safe labels and explain every metric type used.
- 75 minutes: Write PromQL for throughput, 5xx error rate, p95 latency, and in-flight requests.
- 90 minutes: Build a focused Grafana dashboard that answers one operational question.
- 120 minutes: Run one service in Docker, collect JSON logs with Filebeat or Fluent Bit, route them through Kafka or a direct path, index them, and query one failure in Kibana/OpenSearch Dashboards.
- 90 minutes: Add trace propagation across HTTP, database, and Kafka or a simulated queue.
- 90 minutes: Diagnose one CPU or heap problem with `pprof` and write a before/after profile note.
- 90 minutes: Define an SLO, alert, runbook, and incident timeline for a simulated failure.
- 75 minutes: Containerize a Go service with non-root execution, small image size, config injection, and secret-safe startup logs.
- 120 minutes: Add authn/authz and tenant isolation to one API with JWT/JWKS or API keys, negative tests, and a short threat model.
- 90 minutes: Deploy one service to local Kubernetes with Deployment, Service, probes, ConfigMap, Secret, resource requests/limits, and rollback notes.
- 120 minutes: Provision a tiny cloud sandbox with Terraform/OpenTofu, least-privilege IAM, cost notes, and teardown.
- 90 minutes: Debug a broken Kubernetes rollout using logs, events, readiness state, resource limits, and application health signals.

**After Phase 8**

- 120 minutes: Implement a tiny double-entry ledger with immutable entries, idempotent posting, and balance computation tests.
- 90 minutes: Add idempotency-key handling to a write API with exact retry, conflicting retry, expiry, and `ON CONFLICT` behavior.
- 120 minutes: Design a saga with outbox events, compensating actions, and step-state observability.
- 90 minutes: Build a persistent webhook sender with HMAC signatures, retry budget, jitter, and DLQ behavior.
- 120 minutes: Compare Kafka retry/DLQ handling with Redis Streams pending-entry recovery for one financial workflow.
- 90 minutes: Implement a circuit breaker state machine with bulkhead isolation and timeout hierarchy tests.
- 120 minutes: Reconcile internal ledger records against a simulated provider export and produce an audit report.
- 120 minutes: Design a sandbox stablecoin deposit flow with provider event deduplication, confirmation threshold, ledger crediting, and backfill notes.

### Senior Interview Review Checklist

During mock reviews, I will score you on:

- Problem clarification and scope control.
- Simple folder structure and package boundaries.
- Idiomatic naming, receiver choices, and interface placement.
- Thin `main`, explicit dependency wiring, and minimal globals.
- Correct error handling and useful error messages.
- Tests that prove behavior without becoming brittle.
- Zap logging at the right boundaries with typed fields.
- Observability thinking: useful metrics, safe labels, correlation fields, and evidence notes.
- Context, timeout, and shutdown behavior where relevant.
- Concurrency safety and goroutine ownership.
- Security and deployment awareness when the problem touches HTTP, storage, credentials, or operations.
- Evidence that you can understand an unfamiliar repository, work within local conventions, and respond constructively to technical review.
- Ability to explain what you left out and why.

### AI-Assisted Interview Practice

If AI is allowed in an interview, use it like a senior engineer would use documentation:

- Ask for API reminders, edge-case checklists, or review prompts.
- Do not ask it to produce the whole solution.
- Read generated suggestions critically before using them.
- Keep narrating your own design choices to the interviewer.
- Be ready to continue manually if the tool disappears.

## Zap Logging Expectations By Level

### Beginner Expectations

- Initialize a logger once in `main`.
- Defer `logger.Sync()` where appropriate.
- Use typed fields such as `zap.String`, `zap.Int`, `zap.Duration`, and `zap.Error`.
- Choose sensible levels: `Debug`, `Info`, `Warn`, `Error`.

### Intermediate Expectations

- Pass loggers explicitly to components that need them.
- Use `logger.With(...)` to add stable component fields.
- Avoid logging and returning the same error at every layer.
- Keep logs structured and queryable.

### Advanced Expectations

- Include correlation fields such as request ID, node ID, worker ID, trace ID, or message ID.
- Avoid high-cardinality fields where inappropriate.
- Avoid expensive logging in hot paths unless guarded or sampled.
- Understand how logs are collected, buffered, parsed, enriched, indexed, retained, and queried in production.
- Use logs as part of a broader observability story.

## Observability Expectations By Level

### Beginner Expectations

- Use structured logs with stable field names.
- Include basic run stats in CLI projects.
- Write short notes explaining what the logs prove.
- Avoid logging secrets and unnecessary raw payloads.

### Intermediate Expectations

- Add HTTP RED metrics.
- Understand counters, gauges, histograms, and summaries.
- Use low-cardinality labels.
- Add health and readiness endpoints.
- Write PromQL that answers throughput, error-rate, and latency questions.
- Create small evidence notes for dashboards or metrics.

### Advanced Expectations

- Define SLIs, SLOs, and error budgets.
- Use OpenTelemetry traces across HTTP, gRPC, database calls, Kafka, and external providers.
- Propagate trace context across async boundaries.
- Run a local log pipeline from container logs through a collector, Kafka or a direct path, processor, search index, and dashboard.
- Send telemetry through an OpenTelemetry Collector.
- Use pprof and benchmarks together to diagnose runtime problems.
- Create dashboards, alerts, runbooks, incident reviews, and before/after evidence suitable for talks and interviews.

## Review Rubric

When you submit project code, I will review for:

1. Correctness: Does it satisfy the requirements?
2. Idiomatic Go: Is the code simple, explicit, and Go-like?
3. Error handling: Are errors checked, wrapped, and returned clearly?
4. Memory behavior: Are allocations, copies, slice aliasing, and pointer usage reasonable?
5. Concurrency safety: Are goroutines, locks, channels, and contexts used safely?
6. Logging: Is zap used effectively and consistently?
7. Observability: Can logs, log pipelines, metrics, traces, health checks, profiles, dashboards, SLOs, alerts, and runbooks explain production behavior?
8. Testing: Are tests meaningful, focused, and maintainable across unit, integration, fuzz, race, and failure cases?
9. Tooling: Are formatters, static checks, vulnerability checks, CI, and release commands clean and repeatable?
10. Security: Are configuration, secrets, authn/authz, JWT/JWKS or API keys, tenant boundaries, input limits, TLS, replay protection, threat models, operational endpoints, and dependency risks handled deliberately?
11. Data systems: Are Postgres schema design, sqlc/generated-query boundaries, transactions, locks, indexes, query plans, MongoDB/DynamoDB/Cassandra/ScyllaDB/Bigtable-style NoSQL access patterns, partition keys, consistency choices, Redis cache semantics, Kafka delivery semantics, and maintenance choices justified?
12. Compatibility: Can public APIs, OpenAPI/protobuf contracts, schemas, modules, and data contracts evolve without surprising consumers?
13. Data-intensive correctness: Are completeness, freshness, uniqueness, validity, schema compatibility, reconciliation, replay, and backfill behavior handled deliberately?
14. Storage and analytics: Are OLTP/OLAP boundaries, object storage, columnar formats, partitions, compression, query engines, and cost tradeoffs understood?
15. Stream processing: Are event time, processing time, ordering, watermarks, windows, state, checkpoints, replays, and exactly-once boundaries reasoned about honestly?
16. Data serving: Are operational, analytical, search-style, and time-series query paths served from appropriate stores with clear freshness, lineage, and cost reasoning?
17. Metrics quality: Are metric names, types, histograms, labels, cardinality, PromQL, and dashboards useful and safe?
18. Tracing and profiling: Are traces correlated across boundaries, and can profiles explain CPU, memory, goroutine, mutex, or blocking behavior?
19. Evidence: Are there reusable artifacts for interviews, talks, incident stories, and global talent documentation?
20. Caching and streaming: Are invalidation, stale reads, backpressure, consumer idempotency, replay, lag, and dead-letter paths handled deliberately?
21. Financial-grade correctness: Are ledgers, idempotency keys, state machines, outbox/inbox flows, sagas, webhook delivery, reconciliation, and audit evidence designed safely?
22. Resilience patterns: Are circuit breakers, bulkheads, timeout hierarchies, retry budgets, DLQs, and graceful degradation implemented and tested deliberately?
23. Deployment and platform: Are containers, Kubernetes manifests, probes, resources, RBAC, cloud IAM, IaC, networking, secrets, rollouts, cost, and teardown handled cleanly?
24. Operability: Are capacity, runtime behavior, rollout, rollback, and incident response considered?
25. Maintainability: Are packages, names, APIs, and boundaries clean?
26. Open-source contribution: Do contributions show repository comprehension, real problem investigation, maintainer empathy, policy compliance, review follow-through, responsible AI use, and increasing depth in a coherent ecosystem?
27. SRE judgment: Are user-centered SLOs, Linux and network diagnosis, actionable paging, toil, capacity, incident command, production readiness, failure domains, RTO/RPO, restore evidence, and safe recovery handled with explicit reasoning?
28. Public engineering: Does the selected artifact present a technically substantive, evidence-backed, reproducible, accurate, safe, and clearly explained engineering story that supports the intended backend/platform identity?

### Public Engineering Artifact Review

For every selected public artifact, review:

- **Technical substance:** Is there a real engineering observation, investigation, tradeoff, or lesson rather than an API summary?
- **Evidence:** Are claims supported by code, tests, benchmarks, profiles, traces, metrics, query plans, failure experiments, review links, or reproducible results?
- **Explanation:** Can another engineer follow the problem, reasoning, result, and limits without guessing?
- **Tradeoffs:** Does the artifact explain alternatives considered and why they were rejected?
- **Failure awareness:** Does it acknowledge unsafe states, residual risk, limitations, and what was not tested?
- **Reproducibility:** Are environment, workload, commands, versions, data assumptions, and methodology sufficient to inspect or reproduce the result?
- **Accuracy:** Does the explanation match what was actually implemented and clearly label prototypes, synthetic incidents, simulations, and future designs?
- **Seniority signal:** Does the work demonstrate judgment about correctness, reliability, cost, security, operations, or maintainability rather than only library knowledge?
- **Communication:** Is the concept made simpler without becoming inaccurate, inflated, or stripped of important caveats?

A mandatory artifact does not pass while evidence, accuracy, safety, or reproducibility has a material gap. Improve the underlying engineering evidence before polishing the prose or video.

## Approval Gate

This is Step 1 only. After you approve this curriculum, we begin with Module 0.1. I will explain the material thoroughly, show small illustrative snippets, and then assign Project 0 for you to build independently.
