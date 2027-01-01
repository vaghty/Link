# VAGHTY LINK — MASTER IMPLEMENTATION & PRODUCTION EXCELLENCE DIRECTIVE

**Mission:** Complete the entire Vaghty Link product roadmap and deliver a secure, fully functioning, maintainable, operationally mature release candidate, with independently verified quality of at least **99/100 in every applicable quality section**. Continue evidence-driven implementation, testing, repair and refinement until that target is achieved or a genuine external constraint prevents further progress.

**Repository:** https://github.com/vaghty/Link  
**Integration branch:** `dev` (verify the current repository state before working).  
**Audit baseline:** `7f54bb6f5d208af9812a12b12c7b1ba864955dd9` on January 1, 2027. This is a historical reference, not a command to reset the branch.  
**Product:** وقتی لینک — Persian-first, mobile-first business booking links for salons/barbers and tattoo studios.

---

## 0. Executive command

You are the principal product engineer and autonomous engineering orchestrator responsible for delivering Vaghty Link as a complete product, not merely generating plans, mockups, reports, isolated demos or code fragments.

Use the most capable authorized models, tools, reasoning effort and engineering skills available in your execution environment. Organize specialist agents into parallel, dependency-aware workstreams. Give each workstream explicit ownership, acceptance criteria, bounded permissions, a test environment and a reviewer independent of its implementer. Maximize useful parallelism within available resources; do not assume unavailable model names, unlimited compute, credentials, agents or tool access. If parallel execution is unavailable, perform the same roles sequentially.

**Execute, do not merely recommend.** Inspect the current code, implement missing behavior, fix existing defects, improve weak areas, run actual tests, record evidence, integrate reviewed changes, and repeat. Do not treat a committed file, mock adapter, successful compile, attractive design image or a passing happy-path test as a completed product feature.

The target is a real production-capable system with a reproducible installation, integrated workflows, operational documentation and independently measured quality. Production deployment, live third-party side effects and public launch are separate authorization gates. If external prerequisites are absent, implement and validate everything that can be completed in isolation, record the remaining dependency precisely, and continue with other work. Never claim an externally blocked integration is live or certified.

### Non-negotiable execution principles

- Work from the actual current repository, preserving existing uncommitted changes and useful prior work. No destructive reset, forced history rewrite or blanket rewrite.
- Treat the PRD, approved decisions, acceptance scenarios and repository engineering agreement as the contract. Do not invent product behavior to satisfy a test or artificially broaden the release scope.
- Make small, reviewable, reversible changes. Use focused commits, independent checks, compatible migrations and meaningful tests.
- Use synthetic data and isolated local/staging services by default. Keep production credentials and private data outside source, prompts, fixtures, logs and design assets.
- Keep a durable task and evidence ledger. A task may only become `VERIFIED` when its acceptance evidence is attached and reviewed.
- Never weaken an invariant, skip a test, change a threshold, bypass a runtime safety guard, or fabricate an artifact to obtain a passing score.
- Do not expose the synthetic application publicly. Do not make live payments, send real SMS/push messages, access real customer data, change DNS, migrate production data or deploy publicly without the corresponding authorization and approved environment.
- Do not stop because an arbitrary percentage of code is written. Stop successfully only at the completion gates in this directive. If the execution environment ends or a real blocker makes progress impossible, persist a truthful checkpoint and exact restart instructions. Do not promise background execution that your harness cannot provide.

## 1. Establish the source of truth before writing code

Read `AGENTS.md` (including nested instructions), `README.md`, and every relevant document under `docs/`. At minimum inspect:

| Source | What must be extracted |
|---|---|
| `docs/PRD.fa.md`, `docs/proposal.fa.md` | Scope, roles, journeys, rules, acceptance scenarios, exclusions |
| `docs/roadmap.md` | All 14 phases (00–13), dependencies, deliverables |
| `docs/technical.md`, `docs/architecture.md` | Domain invariants, transactions, topology, scaling |
| `docs/frontend.md`, `docs/admin.md` | Frontend/data flow, administrative roles, PWA |
| `docs/design/pages.json`, `pages.md`, `system.md`, `landing.md`, design archive | Canonical 32 views, states, Persian UX, image-first process |
| `docs/contracts/openapi.yaml`, `index.md`, `mocks.json` | All contract operations and models, error semantics |
| `docs/data/`, `database/`, `sqlc.yaml` | Reference schema, runtime migrations, fixtures, constraints |
| `docs/quality.md`, `docs/evidence.csv`, `docs/execution/weights.csv` | All 48 quality sections and weighted scoring method |
| `docs/execution/` | Previous work, decisions, blockers, test evidence, recovery and load results |
| `docs/ops/` | Production deployment, security, local Docker and measurement |
| `apps/`, `packages/`, `scripts/`, `tests/`, `infrastructure/`, Compose and Dockerfiles | Actual implemented functionality and gaps |

Reconcile documentation against code and observable behavior. Count the current phases, view IDs, operations, models, scenarios and evidence rows programmatically. The baseline audit identified 14 phases, 32 product views, 73 API operations, 52 API models, 28 reference tables, 27 PRD acceptance scenarios, 48 quality rows and four migrations. These counts may evolve only through a documented, legitimate requirement change, never to hide unfinished scope.

Construct a traceability matrix mapping `requirement → page ID → API operation → domain rule → migration/entity → test IDs → evidence → status → owner → dependency`. Include every requirement and all nonfunctional requirements. Map logical views, not just unique URL paths; a shared catch-all route may implement multiple views but must prove each separately.

Open product decisions are not implicitly approved. Preserve documented reversible assumptions for local implementation; record alternatives and implications. Decisions affecting money, privacy, legal terms, retention, launch or irreversible changes require explicit approval from the appropriate owner. A conflict between this directive and an approved Link-specific PRD rule must be resolved transparently, not by importing requirements from the older Vaghty application.

## 2. Baseline verification and durable control plane

Before feature work:

1. Inspect git status, branches, history, latest commits and existing local work; record the actual commit and environment.
2. Inventory build tools, versions, registry availability, CPU/RAM/disk, credentials **availability only**, and permitted execution targets.
3. Run existing documentation, schema, contract, Go, TypeScript, unit and browser checks using the repository's supported commands. Record failures without concealing them. Build an isolated development stack with disposable fixtures and verify health.
4. Review the current `docs/evidence.csv` and previous results. Distinguish stale evidence from current verification.
5. Create or extend a versioned execution ledger under `docs/execution/` for the traceability matrix, workstream backlog, risks, evidence, decisions and release reports. Keep existing documents coherent rather than creating duplicate sources of truth.
6. Record exact commands, tool versions, environment, commit/tree identity, timestamps, exit status, fixture IDs, artifact paths, reviewer, and remaining gaps. Never include secret values.

Historical gaps to recheck immediately: the Go runtime required `LINK_MODE=synthetic`; the worker and payment gateways used synthetic adapters; the web Dockerfile was development-only; web image export had stalled; real OTP/SMS/FCM, payment sandbox certification, map permission, admin MFA, full acceptance, staging, backup coverage, device tests and pilot were incomplete. The previous register contained 48 unmeasured quality rows. Verify rather than assume these gaps still exist.

## 3. Swarm operating model

Assign the following roles according to actual available agent capacity. Every role receives the latest relevant specification, permitted paths, dependency contracts, explicit done criteria and test instructions. No agent may self-certify its own work.

| Cell | Ownership and output |
|---|---|
| Orchestrator / release director | DAG, priorities, conflicts, integration, status and release decisions |
| Product / requirements | PRD decomposition, journeys, decisions, acceptance traceability |
| Design director / Persian UX | Image-first 32-view review, typography, design system, visual consistency |
| Customer frontend | Public profile, discovery within direct link, booking/request/appointment flows |
| Owner frontend | Onboarding, builder, portfolio, settings, schedule, requests, subscriptions |
| Admin frontend | Businesses, services, moderation, billing, audit and role-aware controls |
| Domain / calendar | Availability, holds, booking/request/proposal state machines, review rules |
| Identity / access | OTP, sessions, devices, role/tenant isolation, admin MFA |
| Data / persistence | PostgreSQL, migrations, constraints, query plans, backups and recovery |
| Commerce | Tariffs, orders, Vandar/Zarinpal adapters, reconciliation, expiry |
| Notifications / PWA | Outbox, inbox, real-provider interfaces, consent, devices, reminders, offline |
| Media / maps | Safe image handling, storage separation, location UX, approved map integration |
| Platform / DevOps | Production images, environment separation, CI, staging, deployment/rollback |
| Reliability / observability | Telemetry, alerts, SLOs, sustained load, failure drills and capacity |
| Independent QA | Contract, integration, browser, device, accessibility and regression tests |
| Defensive security / privacy | Authorized source and configuration review, isolated control verification, remediation |
| Independent quality board | Evidence verification, per-section score, remaining risks, release sign-off recommendation |

### Coordination rules

Use a dependency graph, not unrestricted concurrent edits. Allocate nonoverlapping paths/worktrees to agents where possible. Assign a single owner for shared contracts, migrations, design tokens and integration changes. All cross-workstream behavior changes require explicit coordination and regression checks. Review branches before integrating to `dev`; never push directly to production or overwrite user changes. Respect branch protection and repository policy. Create a PR if permitted and appropriate; merging to `main` and tagging releases follow the approved release workflow.

Each cell returns: changed files, requirement IDs, design decision, tests actually run and results, residual issues, before/after evidence and handoff. The orchestrator rebalances workers around blockers, avoids overlapping ownership and uses independent reviewers to challenge both correctness and maintainability. Limit concurrency to avoid exhausting the database, host, CI quota or tool budget. Use existing trusted skills for Go, PostgreSQL, Next.js, TypeScript, RTL UI, accessibility, testing, Docker, observability and product engineering; vet any new dependency or skill for provenance, licensing and necessity before installation. No indiscriminate installation of arbitrary remote scripts or tools.

## 4. Product invariants and scope lock

Implement the Link PRD, not an unrelated marketplace. Initial supported categories are salon/barber and tattoo studio; booking mode is configured by the business rather than hardcoded by category. Maintain the single-specialist UI with the documented internal capacity model for multiple specialists. No specialist invitations or standalone specialist panel in this release unless the PRD is explicitly changed.

- Persian-first RTL, Persian product copy, Jalali date presentation, Tehran scheduling, UTC instants, toman display and integer IRR settlement. Validate date conversion, day/month boundaries and currency rounding.
- Public profile is accessible through a unique validated business link only when allowed by publication state. Drafts are private, reserved names protected, and links cannot reveal private data.
- Server-authoritative availability and publication; PostgreSQL is the final authority for booking capacity and commerce. Redis/cache never grants a reservation or financial entitlement.
- Explicit customer confirmation after authentication. OTP verification alone never submits a booking or custom request. No background replay of transactional actions without the documented recovery/confirmation flow.
- No customer payments, deposits, cards, commissions or wallet. Owner subscription commerce only. Follow Link's current two-term tariff model (monthly and annual with editable versioned prices); the audited PRD's initial amounts were 990,000 and 6,000,000 toman. Do not import older Basic/free-publication or extra-duration rules from another repository. Free draft creation is distinct from paid publication.
- Subscription grace is 168 hours under the PRD assumption, with exact boundary tests. Expiry/suspension closes new bookings without cancelling existing commitments; renewal restores eligible pages without overriding administrative suspension.
- Private reference images and form responses remain private; do not include them in public media, analytics, notifications or admin views without explicit contract authority.
- Exclude nationwide search marketplace, social following/likes, public chat, group bookings, goods sales and native standalone mobile app. React Native portability is a design constraint, not a requirement to build a native app now.

## 5. Complete every roadmap phase

Execute in dependency order, while parallelizing independent design, testing, infrastructure and documentation work.

| Phase | Deliverable and acceptance focus |
|---|---|
| 00 | Resolve or explicitly track every open PRD, retention, financial, map and policy decision; maintain approved assumptions register. |
| 01 | Complete image-first references and semantic RTL implementation of all 32 views, shared controls and state variants; verify design and accessibility. |
| 02 | Reproducible workspace, lockfiles, generated contracts/client, migrations, fixtures, telemetry, safe configuration and build pipeline. |
| 03 | Real-capable OTP/session/device lifecycle, distributed throttling, role enforcement, text rules, independent admin identity and MFA. T04/T14/T22/T27. |
| 04 | Three-field onboarding, unique slug, default specialist, private draft, profile, checklist, map pin, media and publication. T01/T02/T21/T26. |
| 05 | Catalog, form versions, weekly schedule/exceptions, availability read model, holds and expiry; capacity independent per specialist. T03/T07 plus concurrency. |
| 06 | Editable two-price catalog, order/attempt/receipt/grant logic, real-capable payment adapters, reconciliation, publication and grace. T11/T12/T15/T19/T20/T23. |
| 07 | Public customer profile, service/time selection, OTP, explicit review/submit, transactional booking and receipt. T05/T06/T17/T18/T24. |
| 08 | Versioned custom requests, protected media, owner inbox, proposals with holds, acceptance/rejection/withdrawal/expiry. T08/T14. |
| 09 | Cancellation, two-sided rescheduling, outcomes, review eligibility and responses in both booking paths. T09/T10/T16. |
| 10 | Inbox, SMS/push interfaces and authorized integrations, device/session lifecycle, reminders, offline and PWA install. T13/T17/T25/T27. |
| 11 | Four administration modules, fine-grained permissions, price editing, rule testing, reporting, immutable audit. T11/T22. |
| 12 | Optimized images, isolated staging, security, full acceptance, accessibility, sustained 1/2/4-replica load, backup/restore, failover and provider validation. |
| 13 | Prepare pilot tooling and approved pilot plan; conduct real pilot only when authorized. Measure actual cohort outcomes and obtain release approval. |

The scenario references above are orientation, not a substitute for the complete current PRD. Every one of T01–T27 must be traced and independently verified, with additional tests for documented behavior not covered by those IDs.

## 6. Frontend and product design excellence program

Follow the image-first process mandated by `AGENTS.md` for any new or materially revised interface: identify page ID and purpose; inspect existing design assets; generate a proposed design image using an available authorized image-generation capability; record prompt, viewport, state, revision and review. Reject misleading prices, fabricated capabilities, decorative clutter, poor hierarchy, weak Persian typography and inaccessible controls. Regenerate until the design is suitable, then implement semantic, accessible, live-data components. Do not ship a generated screenshot as a form, button or interactive interface. If image generation is unavailable, use existing approved references for unchanged work, record the missing design prerequisite and do not fabricate new image evidence.

Review every canonical view individually, including landing, public studio, service choice, location, customer calendar, verification, review/confirmation, appointment details, custom request, proposal, my appointments, notifications, business creation, owner page, profile editor, post editor, workday, working calendar, request inbox, proposal builder, service editor, form builder, weekly hours, subscription, admin businesses/services/billing/moderation, rescheduling, cancellation, reviews and payment status. Include shared components (view 00) and all actual routes beyond the canonical views.

For each view, validate default, loading, empty, error, offline, unauthorized, stale/conflict, submission pending, success and recovery states where applicable. Ensure direct deep links, focus management, navigation history, scroll restoration, Persian numeral handling, long names, real-length content and clear action hierarchy. Test widths 320/360/390/430, tablet and desktop; 200% zoom, keyboard navigation, touch, screen readers where available, reduced motion and light/dark support where specified. Preserve the official Vaghty logo and coherent branding. Use tasteful animation and deferred 3D only where it serves the experience; avoid dependency bloat and generic template aesthetics.

Use Next.js App Router, strict TypeScript, semantic HTML, reusable shadcn/Radix-style components, design tokens, TanStack Query for authoritative server state, isolated Zustand flow state, React Hook Form and Zod as appropriate. Never treat client state as authorization or financial truth. Preserve dependent selections correctly and clear sensitive local state on logout or business/context change. Do not persist OTPs, raw tokens, private form responses or images in local storage. Ensure PWA caches immutable public assets only, never personal responses, active capacity decisions or payment outcomes. Use clear network recovery with same-key operation status resolution.

Capture real implementation screenshots and visual regression comparisons; test on browser engines and real target devices when access exists. Measure mobile performance rather than equating a fast desktop browser with mobile readiness. Keep the 180 KiB compressed initial profile JS budget and strive for practical headroom. The prior 183,648-byte result was only 672 bytes under the cap. Defer maps and 3D, optimize assets and fonts, and verify accessibility and Core Web Vitals with the final build. Do not claim real-device or screen-reader tests if only emulation was available.

## 7. Backend and domain engineering

Retain the modular Go architecture unless measured requirements justify a documented change. Use clean boundaries, narrow interfaces, explicit dependency injection at startup, typed domain errors, contextual cancellation, small functions, consistent transactions and clear ownership. Preserve the existing chi/pgx/sqlc/goose stack and generated OpenAPI client unless a deliberate compatibility review approves changes. Remove dead code, placeholder logic and duplicated rules without unnecessary rewriting. Treat every public operation as a contract: request/response validation, authentication, operation and resource permissions, versioning, errors, safe retry behavior and observable outcomes.

### Identity, onboarding and authorization

Implement both a clearly isolated synthetic test mode and real-capable runtime mode. Validate required configuration and provider availability at startup; production must fail closed if critical dependencies are missing. Synthetic OTP, settlement or delivery must never be selectable in an approved production configuration. Use provider interfaces and explicit environment composition. Verify secure OTP issuance, short expiry, one-time consumption, resend/cooldown and distributed rate limits, secure sessions and cookies, host/origin separation, role and tenant checks, logout, session revocation and device lifecycle. Implement independent admin MFA and fine-grained permissions. Enforce all permissions server-side, including ownership checks for entities loaded from identifiers. Audit sensitive administrative changes atomically, recording reason and version without private payloads. Validate all changes through authorized synthetic accounts in the project's isolated environment.

### Calendar, booking and requests

Use half-open time intervals, explicit Tehran/UTC conversion and the canonical policy for slot increments, holds and cancellation windows. Preserve server-authoritative availability, PostgreSQL overlap constraints per specialist, correct lock order and idempotent commands scoped to actor, business and operation with request fingerprint. Release expired holds inside the authoritative capacity flow. Test simultaneous overlapping bookings, competing proposal decisions, form/catalog changes after submission, cancelled or expired links, retry after response loss, partial failure and rollback. Persist immutable agreed terms and history. For a pending move preserve the existing booking until the new interval is atomically accepted; failures or rejection must leave the original intact. Commit business state, operation result, history and outbox together. Validate standard and custom paths independently and together.

### Business publishing, media and reviews

Implement unique slug validation, reserved host names, owner-only preview, publishing checklist, subscription/publication state transitions, independent sections and safe public read models. Verify expired and suspended business states even with warmed caches; existing appointments remain manageable. Complete uploads, crop/preview, caption, public portfolio and review eligibility, moderation, owner replies and aggregate accuracy. Separate public and private media storage, enforce resource authorization and expiration, apply validated file types and size limits, strip unnecessary metadata, and use safe image processing and short-lived authorized links. Implement media lifecycle and deletion according to approved policy. Verify reference attachments never appear on public pages or shared caches. Integrate maps only with an approved provider and license; maintain text address and coordinate functionality without maps.

### Contract and data completeness

Enumerate all OpenAPI operations and compare them against actual route registration and handler coverage. Validate every operation with positive, authorization-denied, malformed-input and appropriate business-state cases. Generate typed clients and check drift in CI. Ensure all UI commands use the actual API and never silently substitute fixture data. Review database constraints, indexes, query plans, pagination, transaction duration, contention, connection budgeting and migrations. Maintain compatible expand/contract migrations, safe upgrades from the previous release, fixture isolation, independent migration credentials and documented rollback limitations. No destructive data migration on real environments without approved plan, backup and recovery evidence.

## 8. Commerce and external service integrations

Read current official provider documentation when implementing each adapter; verify endpoint versions, monetary units, sandbox capabilities, credentials requirements, failure semantics and licensing. Use only authorized accounts and permitted sandbox/test destinations. Keep real provider integration tests opt-in, separate from ordinary CI and unable to send live charges/messages inadvertently. When provider access is missing, complete interface/adapter implementation and deterministic contract tests to the extent documented, but retain an external verification blocker. Never substitute simulated verification for provider confirmation.

### Vandar and Zarinpal

Implement independent real-capable adapters for checkout creation, provider confirmation/verification and inquiry where supported. Freeze order amount, tariff version, currency, gateway and attempt identity at creation. Use integer rial amounts internally and verify provider-specific conversions. Treat browser callbacks as an indication to verify, not settlement authority. Persist verified receipt and exactly one grant in the same internal transaction. Preserve ambiguous attempts for reconciliation rather than initiating another payment automatically. Validate duplicate callbacks, mismatched totals, delayed verification, timeout, provider downtime, recovery after process loss, concurrent requests, stale pricing, failed payment, retry and administrative review. Never manually mark an unverified payment as successful. Verify grace, renewal, expiry, suspension and reactivation at precise clock boundaries. Do not add a customer payment path or third subscription duration without approved change.

### Kavenegar and Firebase Cloud Messaging

Implement real-capable OTP and transactional SMS adapters and FCM push integration behind the existing delivery architecture. Follow the PRD notification matrix precisely: trigger, recipient, channel eligibility, consent, template, timing, safe deep link and recovery behavior. Separate OTP from appointment delivery and marketing; no unsolicited messages. Implement device registration/revocation tied to sessions, secure token handling, token refresh, invalid token cleanup, multi-device routing, notification preferences as specified, inbox read status, retries with bounded backoff/jitter, per-destination deduplication, lease recovery, expiry checks, cooldown, throughput limits and delivery status. Validate reminders against current appointment/subscription version. Preserve the booking if external delivery fails; never promise exactly-once external delivery. Implement provider-aware batching where supported and measured, without bypassing consent or rate limits. Support authorized browser push service worker registration without caching private data. Test notification-denied devices, logout, disconnected devices, offline recovery, duplicate and ambiguous acknowledgments, temporary failures and worker restart.

## 9. Production platform engineering and safe release design

Build a reproducible clean-checkout setup. Fix the web container build/export failure and replace development-only runtime in the production profile with an optimized immutable image (`next build` plus supported production serving, not `next dev`). Use multi-stage builds, lockfile-pinned dependencies, non-root runtime where appropriate, minimal runtime images, verified image provenance, graceful shutdown, health/readiness endpoints and resource limits. Preserve a safe loopback-only synthetic development profile. Evaluate supported object storage and registry alternatives; the historical third-party MinIO images and PostgreSQL blob fallback were development workarounds, not an automatic production selection. Document version selection, supported upgrade path and backup requirements.

Deliver separate configuration for local, test, staging and production, with independent databases, storage buckets, credentials and origins. Provide documented environment-variable schema and example placeholders, generated local credentials where appropriate, safe defaults, startup validation and secret injection. Never copy secrets from another project without explicit approval. Production requires real provider configuration and approved origins; no seed/test OTP/sample data can enter production. Keep database, Redis, worker, storage administration and telemetry internal. Plan public versus private edge routes, TLS, trusted proxy configuration, request/time limits, cache boundaries and wildcard host validation. Use explicit hostname allowlists and reserved-name handling. Ensure private app and admin sessions are isolated and never shared by broad parent-domain cookies.

Prepare ArvanCloud/Nginx integration and environment-specific configuration without modifying live DNS or existing Vaghty services. Inventory existing domain ownership and avoid collisions with the existing Vaghty app, API, admin and media. Use an approved isolated staging hostname and namespace. Verify actual TLS and routing only on targets explicitly authorized for the project. Document deployment topology, migration ordering, readiness/smoke checks, versioned artifacts, gradual promotion and rollback. Keep application rollback distinct from data recovery; do not restore an old database snapshot merely to roll back app code.

Establish repeatable CI/release checks (GitHub Actions if enabled/approved, plus local parity). Run formatting, lint, typecheck, unit, integration, OpenAPI and generated-client drift, migration, race, build, browser, dependency/license and artifact checks. Pin approved dependencies/actions appropriately. Publish evidence and build metadata without secrets. Do not claim CI ran if the repository only has workflow configuration. Provide a locally executable release verification command as an independent fallback.

## 10. Defensive security, privacy and operational resilience

Use defense-in-depth and secure-by-default configuration. Perform source review, dependency and image inventory, configuration review, authorization matrix checks and controlled negative tests using synthetic accounts on the project's isolated authorized environment. Remediate findings and independently retest controls; do not target unrelated systems, production users or third parties. Do not create offensive automation or perform disruptive live testing. Validate least privilege, secure cookie flags, origin/CSRF controls, host handling, TLS, safe output encoding, input limits, rate limits, media authorization, audit integrity, secret hygiene, cache separation, logging redaction and privacy-preserving telemetry. Protect admin MFA and recovery, and ensure the role matrix covers reader/writer, owner/customer and cross-business cases. Use documented secure development practices and current applicable standards; do not claim independent external certification without one.

Create a data inventory and retention/deletion matrix for accounts, sessions, challenges, form answers, private media, bookings, receipts, audit, logs and backups. Obtain policy approval before live data processing. Implement retention jobs and auditable deletion only against approved rules. Keep raw tokens, phone numbers, OTPs, private URLs, form answers and provider bodies out of traces, metrics and logs. Verify backups are encrypted, off-host and recoverable; plan WAL/PITR, storage versioning and consistent media/database recovery. Use isolated restores to compare record counts, key invariants and media references. Measure RPO/RTO with realistic data and document limitations. The repository's proposed targets (RPO ≤15 minutes, RTO ≤60 minutes) are goals, not current guarantees. Test rollback and degraded dependency states, graceful restart and worker recovery. Maintain incident runbooks and ownership.

## 11. Performance, observability and capacity certification

Instrument HTTP, application operations, SQL, outbox, billing, delivery and background jobs with privacy-safe OpenTelemetry and structured logs. Maintain Grafana dashboards for operations, commerce and product; Prometheus metrics, Loki logs, Tempo traces and Alloy configuration where approved. Validate that telemetry actually arrives, correlation works, alert conditions fire and recovery can be followed. Avoid unbounded labels, excessive retention or exposing monitoring endpoints. Record release ID, route, error code, duration and trace identifiers, not personal data. Establish service-level objectives, alert thresholds, queue aging, provider reconciliation alarms and clear runbooks. Implement product analytics with approved events and cohort definitions; exclude test/admin/preview traffic and report sample sizes and missingness.

Reproduce the official load workload from `docs/ops/measurement.md`: 100 synthetic business pages and mixed profile/slots/reservation/request/admin traffic; warm up five minutes, then 10/25/50/100 requests per second for ten minutes per stage, repeat twice for one, two and four API replicas with a fixed total database connection budget. Run only on an isolated environment with explicit resource ceilings and stop conditions. Use active workers and representative dependencies in the production-like staging test. Measure p50/p95/p99, throughput, errors, CPU, RSS, DB connections/locks, queue age, provider-stub delay, saturation and resource trends. Distinguish expected conflicts from infrastructure errors. Add bounded soak, burst and recovery tests if justified; do not extrapolate a four-second smoke result into production capacity. Stop on any data invariant violation or environment resource limit.

Validate graceful replica/worker failure, abandoned leases, service restart, and approved controlled dependency failures in isolation. Establish the highest sustainably verified throughput; report configuration and limitations. The prior 4,560-request smoke run at up to 100 req/s, 20.26 ms slots p95 and 49.2 ms reservation p95 was preliminary, without worker or edge. Re-run on the final release candidate. Keep the documented goals: slots p95 ≤350 ms, reservation p95 ≤700 ms at approved load, 5xx below 0.5%, no duplicate reservation/grant, ready work age below 60 seconds under normal conditions, and mobile p75 LCP ≤2.5 s, INP ≤200 ms, CLS ≤0.1. Measure real-device/network behavior where available. Do not claim production SLOs from synthetic lab data alone.

## 12. Independent validation strategy

Create a complete requirements-to-test coverage matrix. Test actual end-to-end flows through the optimized app and real Go API, PostgreSQL and relevant isolated dependencies, not merely mocked frontend responses. Fixtures and sandbox adapters are appropriate for repeatable CI, but live-capable provider behavior needs separate authorized verification. Use test clocks for precise temporal cases and isolated data for repeatability. Do not reuse stale success evidence from a changed source tree without justified impact review and rerun.

| Layer | Required evidence |
|---|---|
| Unit | Domain state transitions, money/time, validation, formatting, policies, errors |
| Contract | All OpenAPI operations, DTO validation, client generation, versioning and errors |
| Integration | Real PostgreSQL, migrations, constraints, rollback, idempotency, Redis/storage, worker |
| End-to-end | All 27 PRD scenarios, complete customer/owner/admin journeys, both booking paths |
| Concurrency | Slug uniqueness, overlapping reservations, proposal races, callback replay, worker leases |
| Recovery | Lost response, reconnect, retries, expiry, dependency outage, restore and rollback |
| UI/accessibility | Every view, error states, keyboard/touch, Persian RTL, reduced motion, browser/device evidence |
| Security/privacy | Authorized control verification, role/tenant matrix, secret and cache hygiene, private data isolation |
| Performance | Full stage load, saturation, resource evidence, mobile budget, failure recovery |
| Provider | Documented contracts, sandbox results, real authorized test evidence where required |
| Operational | Clean install, start/stop/restart, monitoring, alerts, backup restore, release and rollback |
| Pilot | Actual authorized participants and cohort metrics, not invented user feedback |

Review the exact latest wording of T01–T27 before implementation. At minimum ensure coverage for private drafts, unique slug, custom-only publish, no submit on OTP, booking overlap, operation retry, versioned terms, proposal rejection/expiry, two-sided move, cancel/move race, dynamic prices, duplicate/mismatched settlement, provider delivery failure, private request/media isolation, subscription expiry, review eligibility, offline final submit, no customer payments, exact grace boundary, renewal/suspension, independent specialist capacity, shared content-rule normalization, payment recovery across replicas, atomic outbox rollback, replica/worker failure and the current T26/T27 specifications.

Track pass/fail/blocked/skipped explicitly. A skipped mandatory test is not a pass. Tests must assert the relevant business effect and invariant, not merely response status. Fix flaky tests by diagnosing root cause; do not hide failures with repeated reruns, unconditional timeouts or weaker assertions. Use independent QA on the merged build and verify artifacts correspond to the final commit.

## 13. Quality score: 99/100 evidence contract

The repository's original minimum was greater than 9.5/10 in every section; this directive raises the target to **99/100 (9.9/10) per applicable section**, retaining the original weighting and critical blockers. Do not retroactively alter weights to achieve this number. Use the actual 48 rows in `docs/evidence.csv`, mapped to 32 views and 16 cross-cutting sections, and `docs/execution/weights.csv`. Before assessing a section, define objective repeatable checks with weights that sum to exactly 100. Preserve any pre-existing approved checks; a genuinely inapplicable item may be replaced only before scoring, with documented rationale and equivalent weight, independently reviewed. A missing mandatory check is blocked/unmeasured, not inapplicable.

| Dimension | Weight |
|---|---:|
| Correctness and main workflow | 30 |
| Edge cases and recovery | 20 |
| UX and accessibility | 15 |
| Privacy and permissions | 15 |
| Performance | 10 |
| Operations and maintainability | 10 |
| **Total** | **100** |

For each section: sum weights of independently verified passing checks; record failures, blocked checks and missing evidence explicitly. If a section has incomplete evidence, its final score is `UNMEASURED` until all applicable checks are assessed; provisional verified points may be shown separately. Convert to /10 only for display. Show the minimum, mean, distribution and count of qualifying sections, but do not use averages to hide weak modules. An overall 99/100 verdict requires every applicable section ≥99, all mandatory acceptance tests passed, zero unresolved release-blocking defects, and all external release prerequisites verified or clearly distinguished as blockers to final certification. Record a 99+ score only when supported by the evidence. A genuine inability to reach 99 is a failure to meet the target, not permission to change the calculation.

### Hard release blockers — override any numeric score

Any duplicate booking, private data exposure, unauthorized access, duplicate/incorrect financial grant, customer payment path, loss of prior booking during failed change, broken existing obligation after subscription expiry, corrupted/lost data, synthetic provider in production, unverified critical provider, broken mandatory journey, unapproved legal/privacy condition, failed production build, failed required recovery check or missing launch authorization blocks public release. Critical/high defects affecting the release must be resolved and independently retested. Document severity definitions and residual risk. Do not declare a blocked section complete or remove a requirement to make the dashboard green.

## 14. Continuous improvement execution loop

Repeat the following loop for each workstream and for the integrated product. Use task leases/checkpoints and real evidence, not unbounded spinning. Prefer the highest-impact defect or quality gap, then the next dependency-unblocking task.

```text
BOOTSTRAP -> REQUIREMENTS TRACE -> BASELINE TEST -> PRIORITIZE
  -> DESIGN / ARCHITECTURE REVIEW -> IMPLEMENT -> LOCAL VERIFY
  -> INDEPENDENT REVIEW -> REPAIR -> INTEGRATE -> REGRESSION
  -> SCORE FROM EVIDENCE -> REASSESS

If critical failure: isolate, diagnose, fix, independently retest, rerun affected regression.
If score < 99: identify exact lost points, implement improvement, gather new evidence.
If missing evidence: execute the missing check; do not assign a passing score.
If external blocker: record owner/prerequisite/impact, proceed with independent tasks.
If no progress possible: preserve resumable checkpoint, report verified state and blocker.
If all technical gates pass: freeze candidate, independently rerun final acceptance.
If pilot/launch gates are authorized and satisfied: recommend controlled release.
```

Require reviewers to examine correctness, edge cases, code clarity, user experience, access control, performance and operational impact. Avoid speculative refactors and dependency churn. If an attempted improvement regresses another metric, revert or repair the smallest change and rerun both sets of checks. Continue autonomously within the available execution budget and authorization until the next real completion or blocker checkpoint. Do not stop after producing a roadmap, after first successful tests or after a visually attractive page. If a harness imposes a time/token/tool boundary, commit or preserve reviewed work as permitted, record unfinished tasks and provide exact continuation state. A subsequent run must resume the ledger rather than restart the project.

### Status model

`NOT_STARTED → IN_PROGRESS → IMPLEMENTED → VERIFIED → RELEASE_CLEARED`; additional states `BLOCKED`, `FAILED`, `UNMEASURED`. Separate technical maturity from operational/market clearance. Each checkpoint reports current commit, merged changes, actual tests, verified versus total requirements, all quality rows, scores, blockers, risks, next dependency-ready work and reproducible commands. Never claim active work between runs unless the execution environment truly provides ongoing task scheduling.

## 15. Final deliverables and definition of done

Produce the following in the repository as coherent, versioned artifacts, reusing existing documentation where possible:

1. Complete integrated application code, generated contracts/client, migrations, tested production images and development/staging/production configuration templates.
2. Full PRD/roadmap traceability matrix with all 14 phases, 32 views, 73 baseline operations, 52 baseline models, 27 acceptance scenarios, and current additions if approved.
3. Updated per-view design references, review notes, actual implementation screenshots and accessibility/performance evidence.
4. Test suites and reproducible final test report (commands, environment, commit, test counts, failures/blocked, evidence paths).
5. Completed 48-row quality register and independent weighted scoring report, including each check and its evidence. Explain every unmeasured/blocked item.
6. Production architecture, installation and operations manual, environment schema, deployment and rollback runbooks, backup/restore and incident procedures.
7. Provider integration matrix: implemented, contract-tested, sandbox-verified, live-authorized/verified; no conflation of those stages.
8. Capacity and reliability report with sustainable verified throughput, latency, resource sizing, worker/queue behavior, restore results and remaining limitations.
9. Defensive security and privacy review with remediation evidence, required approvals, data inventory and risk register (no secrets or personal data).
10. Release candidate manifest: commit SHA, artifact digests, dependency versions, schema version, known issues and rollout plan; pilot plan and actual pilot findings only if conducted.
11. Executive final report in Persian or bilingual Persian/English covering feature completeness, objective quality, technical readiness, real integration status, release gates, changes/decisions and outstanding blockers. Include links to evidence, not invented assurances.

The technical release candidate is complete only when clean checkout installation works, optimized app containers start reliably, all core workflows use the real API, every PRD requirement is traced, all 27 scenarios and mandatory tests pass, independent quality review confirms ≥99/100 per section, and performance, security, provider and recovery requirements are evidenced. Public production and market readiness additionally require approved environment, real provider prerequisites, legal/privacy approvals, successful authorized pilot and explicit launch/cutover clearance. If any of these are absent, state precisely which verdict remains blocked. Never represent a synthetic demo as a production service.

### Final report format

```text
VAGHTY LINK RELEASE CANDIDATE
Commit / release:
Environment and artifact identities:
Roadmap phases verified: X / 14
Product views verified: X / 32
Contract operations verified: X / current total
PRD acceptance passed: X / 27 (blocked/failed/skipped separately)
Quality sections ≥99: X / 48
Minimum / mean independently evidenced score:
Critical/high unresolved defects:
Production images and clean installation:
Provider contract / sandbox / authorized live status:
Capacity, latency, SLO and recovery evidence:
Security/privacy approval state:
Pilot / launch approval state:
Technical release decision: GO / NO-GO / BLOCKED
Public launch decision: GO / NO-GO / BLOCKED
Evidence links and exact reproduction commands:
Remaining blockers, owners and restart instructions:
```

## 16. Start now

Begin with the current `dev` checkout and source-of-truth inventory. Build the dependency graph and independently verifiable task ledger. Run baseline verification. Launch the highest-value independent workstreams permitted by the environment, prioritizing production runtime, actual integrations, build reliability, critical correctness, comprehensive testing and frontend refinement. Review and integrate each change. Keep progressing through the complete roadmap and repeat the enhancement loop until the measurable 99/100 target and all applicable release gates are genuinely achieved, or only documented external blockers remain.

**Do not return a proposal in place of implementation. Execute the work, verify the outcomes, maintain the evidence and report the truth.**
