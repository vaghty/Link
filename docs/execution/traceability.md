# Requirements Traceability Matrix
**Version:** 1.0 | **Generated:** January 1, 2027

## Traceability Structure
`requirement → page ID → API operation → domain rule → migration/entity → test IDs → evidence → status → owner → dependency`

## PRD Acceptance Scenarios (T01-T27)

### T01: Draft creation and preview
- **Requirement:** Owner creates draft with 3 fields, preview only for owner
- **Page ID:** 13 (ساخت کسب‌وکار)
- **API:** POST /businesses
- **Domain Rule:** Drafts are private, no public link until published
- **Migration:** businesses table, draft state
- **Tests:** owner-pages.spec.ts (T01), owner-work.spec.ts
- **Evidence:** docs/evidence.csv line 1
- **Status:** PARTIAL
- **Owner:** Product Cell
- **Dependency:** Phase 04

### T02: Unique slug enforcement
- **Requirement:** Two owners cannot create same slug
- **Page ID:** 13 (ساخت کسب‌وکار)
- **API:** POST /businesses
- **Domain Rule:** slug must be unique across all businesses
- **Migration:** businesses.slug (UNIQUE constraint)
- **Tests:** owner-pages.spec.ts (T02)
- **Evidence:** docs/evidence.csv line 2
- **Status:** PARTIAL
- **Owner:** Product Cell
- **Dependency:** Phase 04

### T03: Custom-only publish
- **Requirement:** Page can publish with only custom request form, no services tab
- **Page ID:** 2 (صفحه استودیو)
- **API:** GET /pages/{slug}
- **Domain Rule:** publication requires either service OR custom form OR both
- **Migration:** businesses.published, businesses.custom_form_enabled
- **Tests:** landing.spec.ts (T03)
- **Evidence:** docs/evidence.csv line 3
- **Status:** UNMEASURED
- **Owner:** Product Cell
- **Dependency:** Phase 04, Phase 07

### T04: OTP alone never creates booking/request
- **Requirement:** OTP verification alone does not submit booking or custom request
- **Page ID:** 6 (تأیید شماره)
- **API:** POST /verify
- **Domain Rule:** OTP is one-time, no side effects, must be followed by explicit submit
- **Migration:** accounts.mobile, accounts.otp_code, accounts.otp_expires_at
- **Tests:** customer.spec.ts (T04)
- **Evidence:** docs/evidence.csv line 4
- **Status:** UNMEASURED
- **Owner:** Identity Cell
- **Dependency:** Phase 03

### T05: Overlapping bookings
- **Requirement:** Two customers cannot book overlapping slots, one gets alternative
- **Page ID:** 5 (تقویم مشتری)
- **API:** GET /pages/{slug}/slots, POST /bookings
- **Domain Rule:** PostgreSQL GiST constraint on half-open intervals, server-authoritative capacity
- **Migration:** slots (GiST index), bookings (foreign keys)
- **Tests:** customer.spec.ts (T05), calendar_test.go
- **Evidence:** docs/evidence.csv line 5
- **Status:** UNMEASURED
- **Owner:** Domain Cell
- **Dependency:** Phase 05, Phase 07

### T06: Lost response recovery
- **Requirement:** Lost response triggers retry with same tracking key, no duplicate notifications
- **Page ID:** 7 (مرور نهایی)
- **API:** POST /bookings, POST /proposals/{id}/decision
- **Domain Rule:** Idempotency keys, outbox deduplication, inbox idempotency
- **Migration:** outbox (idempotency), deliveries (idempotency), requests (idempotency)
- **Tests:** customer.spec.ts (T06), delivery/worker_test.go
- **Evidence:** docs/evidence.csv line 6
- **Status:** UNMEASURED
- **Owner:** Domain Cell
- **Dependency:** Phase 09, Phase 10

### T07: Form/price changes after submission
- **Requirement:** Form or price changes after submission don't affect existing submissions
- **Page ID:** 9 (درخواست اختصاصی)
- **API:** POST /requests
- **Domain Rule:** Immutable form versions, frozen conditions on submission
- **Migration:** forms (version), requests (form_version, answers), slots (version)
- **Tests:** owner-work.spec.ts (T07), calendar_test.go
- **Evidence:** docs/evidence.csv line 7
- **Status:** UNMEASURED
- **Owner:** Domain Cell
- **Dependency:** Phase 05, Phase 08

### T08: Rejected/expired custom request
- **Requirement:** Rejected or expired custom requests don't create bookings
- **Page ID:** 10 (پیشنهاد)
- **API:** POST /proposals/{id}/decision
- **Domain Rule:** Rejection and expiry free capacity, no booking created
- **Migration:** proposals (state), slots (version)
- **Tests:** customer.spec.ts (T08)
- **Evidence:** docs/evidence.csv line 8
- **Status:** UNMEASURED
- **Owner:** Domain Cell
- **Dependency:** Phase 08, Phase 09

### T09: Two-sided rescheduling
- **Requirement:** Both parties can initiate rescheduling, original booking held until accepted
- **Page ID:** 8 (جزئیات نوبت), 29 (تغییر زمان)
- **API:** POST /bookings/{booking}/moves
- **Domain Rule:** One pending move per booking, original booking immutable until move accepted
- **Migration:** bookings (state, version), moves (pending state)
- **Tests:** customer.spec.ts (T09), calendar_test.go
- **Evidence:** docs/evidence.csv line 9
- **Status:** UNMEASURED
- **Owner:** Domain Cell
- **Dependency:** Phase 09

### T10: Move after cancellation
- **Requirement:** After successful cancellation, old link cannot revive booking
- **Page ID:** 8 (جزئیات نوبت)
- **API:** POST /bookings/{booking}/cancel
- **Domain Rule:** Cancelled bookings immutable, cannot be revived through moves
- **Migration:** bookings (state, cancelled_at), slots (version)
- **Tests:** customer.spec.ts (T10)
- **Evidence:** docs/evidence.csv line 10
- **Status:** UNMEASURED
- **Owner:** Domain Cell
- **Dependency:** Phase 09

### T11: Price change affects only future purchases
- **Requirement:** Admin price change affects only future purchases, preserves history
- **Page ID:** 27 (تعرفه و سفارش‌ها)
- **API:** PUT /admin/pricing, GET /admin/orders
- **Domain Rule:** Versioned tariffs, immutable past orders, new prices require confirmation
- **Migration:** tariffs (version), orders (version, rial)
- **Tests:** admin.spec.ts (T11)
- **Evidence:** docs/evidence.csv line 11
- **Status:** UNMEASURED
- **Owner:** Admin Cell
- **Dependency:** Phase 11

### T12: Payment verification uniqueness
- **Requirement:** Payment verification ID is unique, no duplicate grants
- **Page ID:** 24 (اشتراک)
- **API:** POST /orders, GET /orders/{id}
- **Domain Rule:** One grant per order, attempt verification, idempotent verification
- **Migration:** orders (id, version), attempts (id, order_id), receipts (gateway, ref), grants (order_id, gateway, ref)
- **Tests:** billing/policy_test.go, billing/integration_test.go
- **Evidence:** docs/evidence.csv line 12
- **Status:** UNMEASURED
- **Owner:** Commerce Cell
- **Dependency:** Phase 06

### T13: Push denied or SMS outage
- **Requirement:** Push denied or SMS outage doesn't block booking, inbox still available
- **Page ID:** 12 (اعلان‌ها)
- **API:** GET /notifications
- **Domain Rule:** Inbox always available, push optional, delivery status tracked
- **Migration:** deliveries (status), outbox (topic)
- **Tests:** customer.spec.ts (T13), delivery/worker_test.go
- **Evidence:** docs/evidence.csv line 13
- **Status:** UNMEASURED
- **Owner:** Notifications Cell
- **Dependency:** Phase 10

### T14: Cross-business access prevention
- **Requirement:** Customer cannot access request belonging to different business
- **Page ID:** 9 (درخواست اختصاصی), 10 (پیشنهاد)
- **API:** POST /requests, POST /proposals/{id}/decision
- **Domain Rule:** Business isolation enforced server-side, foreign key constraints
- **Migration:** requests (bid), proposals (bid), slots (bid)
- **Tests:** customer.spec.ts (T14)
- **Evidence:** docs/evidence.csv line 14
- **Status:** UNMEASURED
- **Owner:** Domain Cell
- **Dependency:** Phase 04, Phase 08

### T15: Subscription expiry closes new bookings
- **Requirement:** Subscription expiry closes new bookings but existing appointments remain
- **Page ID:** 2 (صفحه استودیو)
- **API:** GET /pages/{slug}
- **Domain Rule:** Published state maintained during grace, calendar_open flag controls new bookings
- **Migration:** businesses (published, calendar_open, subscription_expiry_at)
- **Tests:** landing.spec.ts (T15)
- **Evidence:** docs/evidence.csv line 15
- **Status:** UNMEASURED
- **Owner:** Product Cell
- **Dependency:** Phase 06

### T16: Review eligibility and moderation
- **Requirement:** Only completed appointments can review, moderation prevents fake reviews
- **Page ID:** 31 (نظرات)
- **API:** GET /pages/{slug}/reviews, POST /reviews
- **Domain Rule:** Review eligibility checked server-side, moderation flags, aggregate accuracy
- **Migration:** reviews (eligible, moderated), bookings (state)
- **Tests:** customer.spec.ts (T16), actions.spec.ts (T32)
- **Evidence:** docs/evidence.csv line 16
- **Status:** UNMEASURED
- **Owner:** Product Cell
- **Dependency:** Phase 09

### T17: Network failure recovery
- **Requirement:** Network failure at final step doesn't show fake success, recovery checks previous operations
- **Page ID:** 7 (مرور نهایی)
- **API:** POST /bookings
- **Domain Rule:** Idempotency keys, outbox rollback on failure, recovery checks status
- **Migration:** outbox (idempotency), deliveries (idempotency), bookings (version)
- **Tests:** customer.spec.ts (T17), delivery/worker_test.go
- **Evidence:** docs/evidence.csv line 17
- **Status:** UNMEASURED
- **Owner:** Domain Cell
- **Dependency:** Phase 09, Phase 10

### T18: No customer payment path
- **Requirement:** No customer payments, deposits, cards, commissions or wallet
- **Page ID:** All customer-facing pages
- **API:** All customer endpoints
- **Domain Rule:** Owner subscription only, no customer-facing payment flows
- **Migration:** None (business rule enforcement)
- **Tests:** customer.spec.ts (T18)
- **Evidence:** docs/evidence.csv line 18
- **Status:** VERIFIED
- **Owner:** Product Cell
- **Dependency:** Phase 06

### T19: Exact grace boundary
- **Requirement:** 168-hour grace boundary is exact, no fuzzy scheduling
- **Page ID:** 2 (صفحه استودیو), 24 (اشتراک)
- **API:** GET /pages/{slug}, GET /orders/{id}
- **Domain Rule:** Subscription_expiry_at is authoritative, grace window is 168 hours from that instant
- **Migration:** businesses (subscription_expiry_at), orders (expiry_at)
- **Tests:** landing.spec.ts (T19)
- **Evidence:** docs/evidence.csv line 19
- **Status:** UNMEASURED
- **Owner:** Product Cell
- **Dependency:** Phase 06

### T20: Renewal during grace or suspension
- **Requirement:** Renewal during grace or suspension restores page without overriding administrative suspension
- **Page ID:** 24 (اشتراک)
- **API:** POST /orders
- **Domain Rule:** Renewal only works if subscription is not administratively suspended
- **Migration:** businesses (suspended), orders (status)
- **Tests:** admin.spec.ts (T20)
- **Evidence:** docs/evidence.csv line 20
- **Status:** UNMEASURED
- **Owner:** Admin Cell
- **Dependency:** Phase 11

### T21: Multiple specialists, independent capacity
- **Requirement:** Two specialists in same business have independent capacity, single-specialist UI
- **Page ID:** 5 (تقویم مشتری)
- **API:** GET /pages/{slug}/slots
- **Domain Rule:** Specialist isolation, capacity per specialist, UI shows single specialist selection
- **Migration:** specialists (capacity), offerings (capacity), slots (specialist_id)
- **Tests:** owner-work.spec.ts (T21)
- **Evidence:** docs/evidence.csv line 21
- **Status:** UNMEASURED
- **Owner:** Domain Cell
- **Dependency:** Phase 05

### T22: Content normalization and forbidden words
- **Requirement:** Normalization handles Arabic Y/K, Persian/Arabic letters, case; forbidden word/sequence rules enforced
- **Page ID:** All text input pages (13, 15, 16, 21, 22, 23, 24, 26, 27, 28)
- **API:** All PUT/POST endpoints with text
- **Domain Rule:** Normalization happens before storage, forbidden words/sequences blocked, versioned rules
- **Migration:** rules (original_text, normalized, version), audit (rule changes)
- **Tests:** admin.spec.ts (T22)
- **Evidence:** docs/evidence.csv line 22
- **Status:** UNMEASURED
- **Owner:** Admin Cell
- **Dependency:** Phase 11

### T23: Payment recovery across replicas
- **Requirement:** Payment verification and reconciliation works across API replicas
- **Page ID:** 24 (اشتراک)
- **API:** POST /orders, GET /orders/{id}
- **Domain Rule:** Idempotency keys, outbox atomicity, attempt verification, distributed lock on verification
- **Migration:** outbox (idempotency), attempts (idempotency), receipts (idempotency), grants (idempotency)
- **Tests:** billing/policy_test.go, billing/integration_test.go
- **Evidence:** docs/evidence.csv line 23
- **Status:** UNMEASURED
- **Owner:** Commerce Cell
- **Dependency:** Phase 12

### T24: Data consistency failure recovery
- **Requirement:** Failure between capacity change and booking creation or notification rolls back entire transaction
- **Page ID:** 5 (تقویم مشتری), 7 (مرور نهایی)
- **API:** POST /bookings
- **Domain Rule:** Atomic transactions, outbox rollback on failure, no partial state
- **Migration:** bookings (transaction), slots (transaction), outbox (transaction)
- **Tests:** customer.spec.ts (T24), billing/integration_test.go
- **Evidence:** docs/evidence.csv line 24
- **Status:** UNMEASURED
- **Owner:** Domain Cell
- **Dependency:** Phase 12

### T25: Worker failure recovery
- **Requirement:** Stopping web or worker during booking, recovery on other replica doesn't duplicate effects
- **Page ID:** All booking/request operations
- **API:** All booking/request endpoints
- **Domain Rule:** Session tokens, distributed locks, idempotency, outbox idempotency
- **Migration:** sessions, outbox, deliveries
- **Tests:** customer.spec.ts (T25), delivery/worker_test.go
- **Evidence:** docs/evidence.csv line 25
- **Status:** UNMEASURED
- **Owner:** Domain Cell
- **Dependency:** Phase 12

### T26: Map in light/dark/offline
- **Requirement:** Satellite map view, readable pin, address and coordinates copyable without map image
- **Page ID:** 4 (نشانی)
- **API:** GET /pages/{slug}
- **Domain Rule:** Map is optional, address and coordinates always available, offline mode with limited range
- **Migration:** businesses (lat, lon, address)
- **Tests:** landing.spec.ts (T26)
- **Evidence:** docs/evidence.csv line 26
- **Status:** UNMEASURED
- **Owner:** Frontend Cell
- **Dependency:** Phase 01, Phase 12

### T27: Account/business change mid-operation
- **Requirement:** Changing account or business during operation doesn't leak private data
- **Page ID:** All customer/owner operations
- **API:** All customer/owner endpoints
- **Domain Rule:** State cleared on logout/business change, local storage cleared, session isolation
- **Migration:** sessions (business_id, account_id), local storage (cleared on logout)
- **Tests:** customer.spec.ts (T27)
- **Evidence:** docs/evidence.csv line 27
- **Status:** UNMEASURED
- **Owner:** Identity Cell
- **Dependency:** Phase 03, Phase 10

## Cross-Cutting Quality Dimensions

### Identity & Access (T04, T14, T27)
- **Weight:** 15
- **Tests:** T04, T14, T27
- **Status:** UNMEASURED
- **Owner:** Identity Cell

### Calendar & Availability (T05, T09, T10, T21)
- **Weight:** 15
- **Tests:** T05, T09, T10, T21
- **Status:** UNMEASURED
- **Owner:** Domain Cell

### Requests & Proposals (T07, T08, T14)
- **Weight:** 15
- **Tests:** T07, T08, T14
- **Status:** UNMEASURED
- **Owner:** Domain Cell

### Payment (T11, T12, T19, T20, T23)
- **Weight:** 20
- **Tests:** T11, T12, T19, T20, T23
- **Status:** UNMEASURED
- **Owner:** Commerce Cell

### Media & Publishing (T14, T26)
- **Weight:** 15
- **Tests:** T14, T26
- **Status:** UNMEASURED
- **Owner:** Frontend Cell

### Publication & Subscription (T01, T02, T03, T15)
- **Weight:** 20
- **Tests:** T01, T02, T03, T15
- **Status:** PARTIAL
- **Owner:** Product Cell

### Notification & Delivery (T06, T13, T17, T25, T27)
- **Weight:** 20
- **Tests:** T06, T13, T17, T25, T27
- **Status:** UNMEASURED
- **Owner:** Notifications Cell

### Management & Moderation (T16, T22)
- **Weight:** 15
- **Tests:** T16, T22
- **Status:** UNMEASURED
- **Owner:** Admin Cell

### Web Installed & Performance (T17, T18)
- **Weight:** 10
- **Tests:** T17, T18
- **Status:** PARTIAL
- **Owner:** Frontend Cell

### Scale (T25)
- **Weight:** 10
- **Tests:** T25
- **Status:** UNMEASURED
- **Owner:** Domain Cell

### Database (T24, T25)
- **Weight:** 10
- **Tests:** T24, T25
- **Status:** UNMEASURED
- **Owner:** Domain Cell

### Security (T14, T22)
- **Weight:** 15
- **Tests:** T14, T22
- **Status:** UNMEASURED
- **Owner:** Security Cell

### Production (T23)
- **Weight:** 10
- **Tests:** T23
- **Status:** UNMEASURED
- **Owner:** Platform Cell

### Growth (Not applicable yet)
- **Weight:** 10
- **Tests:** N/A
- **Status:** N/A
- **Owner:** Product Cell

## Summary Statistics

- **Total Requirements:** 27 (T01-T27)
- **Total Views:** 32
- **Total API Operations:** 73 (baseline)
- **Total Models:** 52 (baseline)
- **Total Quality Rows:** 48
- **Status by Category:**
  - COMPLETE: 1 (T18)
  - PARTIAL: 2 (T17, T18)
  - UNMEASURED: 24
  - BLOCKED: 0
  - FAILED: 0
