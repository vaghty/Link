# Implementation Task List
**Status:** IN_PROGRESS | **Target:** 99/100 quality score

## Phase 00: Baseline & Planning (DONE)
- [x] Read and understand VAGHTY_LINK_MASTER_IMPLEMENTATION_DIRECTIVE.md
- [x] Read AGENTS.md, README.md, PRD.fa.md, technical.md, design/pages.json
- [x] Create execution ledger (docs/execution/ledger.md)
- [x] Create requirements traceability matrix (docs/execution/traceability.md)
- [x] Verify git status and commit baseline (7f54bb6)
- [x] Document current state and blockers

## Phase 01: Design & UX Foundation (TODO)
- [ ] Generate design reference images for all 32 views
  - [ ] Landing page variants (4)
  - [ ] Booking page variants (4)
  - [ ] Client page variants (4)
  - [ ] Studio page variants (4)
  - [ ] Workday page variants (4)
  - [ ] Manage page variants (4)
  - [ ] Admin page variants (4)
  - [ ] Actions page variants (4)
- [ ] Record prompts, viewports, revisions for each design
- [ ] Review designs with Persian RTL strings and accessibility
- [ ] Implement semantic RTL UI components
- [ ] Verify keyboard navigation and touch targets (44px min)
- [ ] Test on 320/360/390/430px widths, tablet, desktop
- [ ] Test reduced motion and screen reader accessibility

## Phase 02: Workspace & Infrastructure (TODO)
- [ ] Fix docker-seed-synthetic.sh script
- [ ] Fix database seeding (docs/data/seed.sql)
- [ ] Generate OpenAPI client from routes.json
- [ ] Create migration fixtures
- [ ] Set up synthetic development environment
- [ ] Configure logging and tracing
- [ ] Secure configuration (no secrets in git)
- [ ] Create build pipeline scripts
- [ ] Run baseline: npm run test, lint, typecheck, build
- [ ] Fix any build/test failures

## Phase 03: Identity & Access (TODO)
- [ ] Implement real-capable OTP (not synthetic)
- [ ] Implement secure session management
- [ ] Implement device lifecycle management
- [ ] Implement distributed rate limiting
- [ ] Implement role-based access control
- [ ] Implement text rules (forbidden words/sequences)
- [ ] Implement independent admin identity and MFA
- [ ] Test T04, T14, T22, T27
- [ ] Test OTP resend, cooldown, expiry
- [ ] Test session revocation and logout
- [ ] Test role and tenant isolation
- [ ] Test role matrix (reader/writer, owner/customer, cross-business)

## Phase 04: Business Onboarding (TODO)
- [ ] Implement three-field onboarding (name, slug, category)
- [ ] Implement unique slug validation
- [ ] Implement default specialist
- [ ] Implement private draft
- [ ] Implement profile with checklist
- [ ] Implement map pin selection
- [ ] Implement media upload
- [ ] Implement publication
- [ ] Test T01, T02, T21, T26
- [ ] Test slug uniqueness under contention
- [ ] Test draft preview isolation
- [ ] Test cross-business access prevention

## Phase 05: Calendar & Availability (TODO)
- [ ] Implement service definition
- [ ] Implement form versioning
- [ ] Implement weekly schedule with exceptions
- [ ] Implement availability read model
- [ ] Implement holds and expiry
- [ ] Implement capacity per specialist
- [ ] Implement calendar conflict detection
- [ ] Implement half-open time intervals
- [ ] Implement Tehran/UTC conversion
- [ ] Test T03, T07 and concurrency
- [ ] Test overlapping bookings
- [ ] Test hold expiry
- [ ] Test capacity independence

## Phase 06: Commerce & Payments (TODO)
- [ ] Implement two-price tariff model (monthly/annual)
- [ ] Implement order creation
- [ ] Implement Vandar adapter
- [ ] Implement Zarinpal adapter
- [ ] Implement payment verification
- [ ] Implement payment reconciliation
- [ ] Implement publication and grace period
- [ ] Test T11, T12, T15, T19, T20, T23
- [ ] Test price change isolation
- [ ] Test payment verification uniqueness
- [ ] Test grace boundary (exact 168 hours)
- [ ] Test renewal during grace/suspension
- [ ] Test payment recovery across replicas

## Phase 07: Customer Booking Flow (TODO)
- [ ] Implement public profile page
- [ ] Implement service selection
- [ ] Implement time slot selection
- [ ] Implement OTP verification
- [ ] Implement final review
- [ ] Implement transactional booking
- [ ] Implement booking receipt
- [ ] Test T05, T06, T17, T18, T24
- [ ] Test overlapping bookings
- [ ] Test lost response recovery
- [ ] Test network failure recovery
- [ ] Test idempotency

## Phase 08: Custom Requests & Proposals (TODO)
- [ ] Implement form builder
- [ ] Implement request submission
- [ ] Implement versioned form answers
- [ ] Implement inbox
- [ ] Implement proposal creation
- [ ] Implement proposal acceptance/rejection
- [ ] Implement proposal expiry
- [ ] Implement hold management
- [ ] Test T08, T14
- [ ] Test proposal rejection/expiry
- [ ] Test capacity release on expiry
- [ ] Test proposal race conditions

## Phase 09: Cancellation & Rescheduling (TODO)
- [ ] Implement cancellation
- [ ] Implement two-sided rescheduling
- [ ] Implement outcomes (done/absent)
- [ ] Implement review eligibility
- [ ] Implement review submission
- [ ] Test T09, T10, T16
- [ ] Test cancellation after move
- [ ] Test move after cancellation
- [ ] Test review eligibility
- [ ] Test moderation

## Phase 10: Notifications & PWA (TODO)
- [ ] Implement inbox delivery
- [ ] Implement Kavenegar SMS adapter
- [ ] Implement Firebase Cloud Messaging adapter
- [ ] Implement device/session lifecycle
- [ ] Implement reminders
- [ ] Implement offline mode
- [ ] Implement PWA manifest
- [ ] Implement service worker
- [ ] Implement push notifications
- [ ] Test T13, T17, T25, T27
- [ ] Test push denied/SMS outage
- [ ] Test network failure recovery
- [ ] Test worker failure recovery
- [ ] Test session/business change isolation

## Phase 11: Admin Panel (TODO)
- [ ] Implement businesses management
- [ ] Implement services management
- [ ] Implement billing management
- [ ] Implement moderation management
- [ ] Implement fine-grained permissions
- [ ] Implement price editing
- [ ] Implement rule testing
- [ ] Implement reporting
- [ ] Implement immutable audit
- [ ] Test T11, T22
- [ ] Test price change history
- [ ] Test rule enforcement
- [ ] Test role matrix

## Phase 12: Production Platform (TODO)
- [ ] Fix web Dockerfile (development-only → production)
- [ ] Implement multi-stage builds
- [ ] Implement non-root runtime
- [ ] Implement health/readiness endpoints
- [ ] Implement graceful shutdown
- [ ] Implement resource limits
- [ ] Implement environment separation (local/test/staging/production)
- [ ] Implement CI/release checks
- [ ] Implement staging environment
- [ ] Implement deployment runbooks
- [ ] Test T23, T24, T25
- [ ] Test payment recovery across replicas
- [ ] Test data consistency failure recovery
- [ ] Test worker failure recovery
- [ ] Run load tests (100 businesses, 10/25/50/100 req/s)
- [ ] Test replica failure during load
- [ ] Measure p50/p95/p99, throughput, errors, resource trends

## Phase 13: Pilot & Launch (TODO)
- [ ] Prepare pilot tooling
- [ ] Create pilot plan
- [ ] Get pilot authorization
- [ ] Conduct real pilot (only when authorized)
- [ ] Measure actual cohort outcomes
- [ ] Obtain release approval
- [ ] Document pilot findings
- [ ] Create final report

## Quality Assurance (TODO)
- [ ] Create comprehensive test suite
- [ ] Run all tests and record results
- [ ] Update evidence.csv with all test results
- [ ] Achieve 99/100 in every applicable section
- [ ] Verify all 27 PRD scenarios pass
- [ ] Verify all 48 quality rows pass
- [ ] Independent QA review of merged build
- [ ] Final release candidate verification

## Documentation (TODO)
- [ ] Update README with setup instructions
- [ ] Create installation manual
- [ ] Create operations manual
- [ ] Create deployment runbooks
- [ ] Create backup/restore procedures
- [ ] Create incident runbooks
- [ ] Create provider integration matrix
- [ ] Create capacity and reliability report
- [ ] Create security and privacy review
- [ ] Create release candidate manifest
- [ ] Create final report (Persian/English)
- [ ] Document remaining blockers

## Critical Path Items (Highest Priority)
1. [ ] Fix browser test failures (14/17)
2. [ ] Fix database seeding issue
3. [ ] Implement real-capable OTP/session
4. [ ] Add Kavenegar/FCM adapters
5. [ ] Implement admin MFA
6. [ ] Complete load testing
7. [ ] Build production Docker images
8. [ ] Generate design references
9. [ ] Fix RTL CSS load order
10. [ ] Fix fixture mismatch in tests

## Blockers
- [ ] Design assets missing (need image generation)
- [ ] Real provider credentials missing (Kavenegar, FCM)
- [ ] Test environment not properly seeded
- [ ] 14/17 browser tests failing

## Next Immediate Actions
1. Fix docker-seed-synthetic.sh script
2. Fix database seeding (docs/data/seed.sql)
3. Run baseline verification (npm run test, lint, typecheck, build)
4. Fix browser test failures
5. Implement real-capable OTP/session
6. Add Kavenegar/FCM adapters
7. Implement admin MFA
8. Complete load testing
9. Build production Docker images
10. Generate design references
