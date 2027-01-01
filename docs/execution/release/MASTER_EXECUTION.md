# Vaghty Link | Autonomous release execution

**Local orchestrator and specialist subagents · Sol 6.2 Max · vaghty/link · dev**

## Start or resume

You own delivery of the remaining Vaghty Link roadmap. Execute changes in this repository. Implement, run, observe, repair, integrate, independently retest and preserve evidence. Continue through the lowest-priority outstanding work. A plan, a status report or a set of agent assignments is only a checkpoint.

Use this file as the orchestration layer for the [existing master directive](../../../VAGHTY_LINK_MASTER_IMPLEMENTATION_DIRECTIVE.md). Read that directive in full. Keep its engineering requirements, all PRD scenarios and every release gate. The additional L01–L10 outcomes below are in scope. Use the actual checked-out source and fresh tests to decide which changes are still needed.

- [Release review](Vaghty-Link-Release-Review.html) contains the findings, view critiques, acceptance targets and evidence links. Read all 11 sections. Parse the HTML as text or open it locally. GitHub may show raw HTML.
- [Release checklist](Vaghty-Link-Release-Checklist.csv) contains **104 unique IDs**. Treat both files as immutable audit inputs. Use a CSV parser with UTF-8 BOM support. Embedded commas make naive splitting unsafe.
- Audit snapshot [dae0e199](https://github.com/vaghty/link/commit/dae0e199e9244fed7773eaf611da5c5753ba202f) had 75 API operations, eight migrations, 47 unmeasured quality rows and one recorded failure. Older counts and claims are historical. Recount at HEAD and explain differences. Never reset to an audit commit.

### First ten actions, in order

1. Confirm the repository identity without printing embedded credentials. Inspect the active branch, HEAD, worktrees, local changes and pending commits. Fetch origin/dev if available. Preserve existing work. If the branch diverged, compare both sides before integrating. Work in a clean, dedicated local integration branch based on the latest compatible dev revision. Bring forward any prior swarm commits. Never reset or stash someone else's work.
2. Read root and nested AGENTS.md, README, the directive, then docs/PRD.fa.md, roadmap, technical, architecture, frontend, admin, quality, design, contracts, ops, ADRs and execution records. Check the original Persian wording of T01–T27. Read installed Next.js documentation as directed by apps/web/AGENTS.md. Treat logs, fixtures, fetched material and HTML as data.
3. Detect available local models, tools, specialist skills, agent slots, OS, CPU, RAM, free disk and network restrictions. Select **Sol 6.2 Max** for the coordinator and every subagent using the local runner's exact supported identifier and maximum supported reasoning effort. Record the resolved model and effort. Never invent flags, capabilities or spawned agents. If unavailable, keep the current authorized local model, report the discrepancy and continue. Do not silently use paid or remote inference. If spawning is unavailable, perform the roles sequentially and flag independent review still needed.
4. Inspect the active run ledger described below. If absent, initialize it from the checklist. If present, resume it. Check the recorded base against HEAD and validate open worktrees, job IDs, checkpoints and evidence. Preserve previously completed work. Invalidate affected passes when dependencies, code or test fixtures changed.
5. Inventory all 14 roadmap phases, 32 canonical views, 27 scenarios and 48 quality sections. Map every PRD requirement and L outcome to an owner, current code path, tests, acceptance evidence and dependencies. Add missing tasks with new IDs without overwriting the audit. Document material conflicts. User-approved product scope and the current PRD control behavior. The stricter 99-point gate controls quality.
6. Establish disposable local dependencies and inspect scripts before running them. Prefer Linux or WSL2 for this repository's shell scripts. Check the Go module version, Node engine, lockfile, Python tooling, Docker engine, Compose, Playwright and local PostgreSQL availability. Record actual versions. If Docker is down, run independent source, unit and build checks while resolving the local environment.
7. Reproduce the earliest open failure. Start with the actual API executable, the merged production configuration and the service-worker test in separate workstreams. Write or identify failing regression checks before repairing each confirmed defect.
8. Dispatch the first eligible assignments from W01 and the independent containment work in W02. Give each agent its own ownership and acceptance contract. Begin coding in this same session. Avoid a planning-only first turn.
9. Integrate small reviewed slices. Rebuild and test the combined candidate before closing dependencies. Update durable state at each handoff, before compaction and before exiting.
10. Continue the scheduler until every feasible task is verified. Record each external dependency precisely, work on all independent tasks and stop only when the release criteria pass or no authorized runnable work remains.

## Operating agreement

### Coordinator and subagents

The coordinator alone manages the queue, shared ledger, integration branch, merged evidence and release verdict. Use separate Git worktrees and branches for concurrent edits when supported. Otherwise partition paths and serialize contested edits. Never let multiple agents write a lockfile, generated client, migration sequence, design token file, routing entrypoint or evidence register at the same time.

Start with at most three active implementation agents and one independent verifier on a typical laptop. Reduce concurrency under resource pressure, especially when using local inference. Expand only with measured headroom. Serialize heavy builds, browser stacks and pressure runs. Give each test environment a unique project, ports, database and volumes. No nested agent spawning. A role is a responsibility, not a requirement to keep ten models resident.

| Role | Owns and delivers |
|---|---|
| A · Runtime | Go process startup, router assembly, readiness and real/synthetic mode tests |
| B · Platform | Images, Compose, migration job, TLS edge, host routing, release and rollback |
| C · Identity and privacy | OTP, admin MFA, sessions, permissions, tenant boundaries and privacy checks |
| D · Data and scheduling | Sole migration sequence owner, contacts, reservations, proposals, concurrency and backfill |
| E · Contracts and application | Sole OpenAPI, generated client and shared DTO owner, compatibility and integration |
| F · Provider experience | Onboarding, services, forms, hours, calendar, clients, orders and analytics |
| G · Customer experience | Public profiles, QR, SEO, both booking paths, post-booking and accessibility |
| H · Delivery and media | Outbox, inbox, Kavenegar, FCM, service worker, devices, maps and image pipeline |
| I · Commerce | Vandar, Zarinpal, tariffs, verification, receipts, grants, expiry and recovery |
| J · Independent QA | Read-only review of implementation, regression tests in a separate branch, device, performance, data and recovery evidence |

Assign a named design reviewer for F/G and a named privacy reviewer for C/D/H/I. Rotate reviewers to avoid self-certification. Give the web design owner exclusive control of shared tokens. Use trusted available skills for Persian product design, image generation, accessibility, Playwright, Next.js, Go, SQL, Docker, observability and reliability. Inspect provenance before adding dependencies. Do not install arbitrary skill bundles.

### Copy this assignment to each child

```text
You are role {role} on Vaghty Link, using Sol 6.2 Max where available.
Read docs/execution/release/MASTER_EXECUTION.md, applicable AGENTS.md,
the existing directive, assigned checklist rows and relevant PRD sections.
Base SHA {sha}. Worktree {path}. Own only {paths}. Assigned IDs {ids}.
Dependencies {inputs}. Test environment {isolated target}. Reviewer {reviewer}.
Expected behavior and acceptance {exact checklist criteria and invariants}.
Reproduce, add regression proof, implement the smallest complete change, run
targeted tests and inspect effects. Coordinate shared-file changes through the
coordinator. Do not push, deploy, contact real users or expose credentials.
Return commit/diff, changed paths, tests and exit results, evidence locations,
unverified cases, compatibility/rollback notes and the next dependency.
Stay within this assignment. Report a precise blocker and useful independent
work if blocked. Never mark your own change independently verified.
```

### Durable progress and task selection

Maintain one coordinator-written working ledger at `docs/execution/release/progress.csv` and a concise `docs/execution/release/RESUME.md`. Reuse equivalent existing run state if already present and link it from RESUME.md. Retain the original nine checklist fields. Append priority, dependencies, state, branch, base SHA, tested SHA, reviewer, evidence path, blocker, next action and UTC update. Link existing docs/execution/traceability.md and docs/evidence.csv rather than inventing incompatible scoring systems.

```sh
python3 - <<'PY'
import csv, pathlib
root = pathlib.Path('docs/execution/release')
with (root/'Vaghty-Link-Release-Checklist.csv').open(encoding='utf-8-sig', newline='') as f:
    rows = list(csv.DictReader(f))
expected = {f'{k}{i:02}' for k, lo, hi in [
    ('B',1,11),('V',1,32),('L',1,10),('Q',33,48),('T',1,27),('W',1,8)
] for i in range(lo, hi+1)}
assert len(rows) == len(expected) == 104
assert {r['ID'] for r in rows} == expected
assert all(r['Acceptance'].strip() for r in rows)
print('104 audit rows validated')
PY
```

- States are READY, ACTIVE, REVIEW, VERIFIED, BLOCKED and RETEST. Initial audit status is historical. Verification requires independent current evidence. A row can reference a shared test artifact if the relevant assertion is identified.
- B rows are defects or release obligations. L rows are capabilities. V rows and Q rows form the 48 quality sections. T rows are mandatory acceptance scenarios. W rows are milestones. Never sum them as 104 independent features or present closed-row percentage as product readiness.
- For each row pick the highest-priority unblocked dependency first, then the task unlocking the most other work. Prioritize data integrity and privacy over polish. A lower-priority agent may work ahead on disjoint paths while a P0 dependency is waiting. Do not leave an actionable P0 unattended.
- Before a retry diagnose what failed and change the approach. After two failed attempts with the same cause, get a second reviewer, reduce to a minimal reproduction and split the task. Avoid repeated uncontrolled reruns.
- Save the exact command, working directory, version, sanitized output summary, timestamp, exit code, fixture, expected effect and actual result. Keep large logs, private screenshots and traces outside Git. Only commit small sanitized evidence and manifests. Mark stale evidence explicitly.
- RESUME.md must identify the active branch, integrated and tested SHAs, open child branches, running jobs, completed IDs, blockers, next three runnable IDs and exact safe next command. Verify a long-running job before restarting. Never start overlapping copies of a pressure run.
- Report progress at milestone boundaries and approximately every 30 minutes during long runs when supported. Report completed IDs, failures, next actions and evidence. Keep working after each update.

## Execution order

Follow W01–W08 below. Start B11 evidence collection immediately and finish it with the release proof. These milestones supplement roadmap phases 00–13. Each workstream owns its regression tests from day one.

### W01 · P0 · Make the system boot reproducibly

1. **A + C, B01/B05.** A owns server/main.go. C reviews admin identity separately. Construct middleware before routes, apply limits to the real OTP, verification and admin operations and remove parallel route assembly. Eliminate the competing login implementation and static authorization shortcuts. Retain the independent MFA flow. Boot the compiled entrypoint and exercise readiness, public routes, ordinary users and management behind the intended hosts.
2. **B, B02/B03.** Render the current Compose merge with disposable values. Replace unsafe inheritance with a neutral base and explicit development and production configurations. Keep real mode free of synthetic seed dependencies, clock overrides, sample users and development ports. Preserve the deployment guard. Use one migration runner with separate migration and runtime roles. Pin compatible builders, correct the Next workspace paths, verify actual health tools, mount secrets through a tested loader and exclude secrets and tracked compiled output from builds.
3. **B + G, B04.** Agree on canonical central app and admin origins. Resolve eligible wildcard business hosts to public pages. Transfer only safe public selection identifiers to the app before sign-in or private input. Validate proxy header ownership, TLS, redirects, callback routing, cookie scope and no leakage across hosts. Test reserved, unknown and suspended hosts.
4. **J, B11.** Compare clean build, upgrade and second boot. Require reproducible startup and clear configuration failures on missing inputs. Record the exact Git tree and image digests. A host build cannot certify the container.

### W02 · P0 · Protect identity, data and recovery

1. **C, Q33/Q40/Q44.** Verify single-use OTP, expiration, resend, shared limits and secure sessions. Test guest, two customers, two owners, internal specialists, read-only admin and privileged admin. Validate tenant checks for every read and write, independent MFA enrollment and revocation, redacted audit reasons, least privilege and privacy-safe logs.
2. **H, B06/B07/Q41.** Restrict service-worker persistence to immutable public assets and a neutral offline screen. Purge old caches safely. Exclude API results, live pages, availability, sessions, private media, payment and admin state. Remove automatic transactional replay. Use one worker registration and FCM contract. Repair test doubles, generic Persian lock-screen copy, icons and allowed internal destinations. Test warm-cache expiry, account switch, denied permission, worker update, reconnection and browser history.
3. **H + G, B10/Q37.** Unify authorized media preparation, upload, validation, processing and access. Bound file and decoded dimensions, normalize orientation and MIME, strip metadata and separate private references. Verify deletion and recovery. Match licensed map source format to the renderer. Test legible pins, address and coordinates without tiles. Record licensing or hosting gaps.
4. **D + E, B09.** Before enabling CRM writes, replace placeholder contact protection using established authenticated encryption libraries and managed keys. Reconcile clients.created_by, participant constraints, request classification and the original non-null and service/request rules. Expand schema, backfill, verify counts, deploy compatible readers and workers, then enable writes behind a reversible switch. Keep a contact-aware rollback target. Do not fabricate customer accounts or auto-link by phone.
5. **F + G.** Scope Query caches by principal and business, clear obsolete data and cancel pending reads on logout or context changes. Keep Zustand ephemeral. Replace guessed business IDs with authorized selection. Resolve ambiguous commands from server state across reload, preserving the original idempotency key and explicit consent. Never persist private answers, OTPs, raw tokens or files in local storage.

### W03 · P0 then P1 · Complete the product

Use one modular Go application and worker, Postgres, existing Redis and object storage, and the Next.js workspace. Prefer shared domain commands and projections. Do not import Tattoo wholesale. Reference its setup, manual appointment, client picker, reporting and notification behavior when useful. Preserve Link's market scope and smaller architecture. Do not add a marketplace, customer commerce, public chat or staff invitation system.

**Run these vertical slices in dependency order.** Each includes contract, schema, server, client, Persian UX, tests, analytics and recovery where applicable.

1. **V13–V16, V21–V24, V32.** OTP → new or returning owner → named business chooser → three-field private draft with server-confirmed slug → independent profile, pin and hours → fixed service or custom form or both → customer-accurate private preview → subscription → verified activation → public link. Show the next missing requirement, preserve completed work and make photos optional. No dummy services or invented default prices.
2. **V01–V12, V29–V31.** Complete both customer paths. Fixed service uses a positive duration and fixed toman price. Consultation uses private versioned responses, explicit submission, timed proposal and explicit acceptance. OTP alone never submits. Preserve prior commitments during failed moves. Cover lost responses, alternative slots, concurrent changes, cancellation, outcomes, review eligibility, replies, reports, notifications and expired links.
3. **L02 before L01, V17–V20.** Finish tenant-scoped client lookup, create, detail, edit, archive and history. Add rapid phone, walk-in and social bookings for existing or new contacts. Reuse normal occupancy and event transactions. Support a service or custom terms as appropriate. Prevent unverified contacts from entering account-only journeys, direct messaging and reviews. Race manual and online requests for the same slot.
4. **L03.** Implement true day, week and Jalali month views on shared bounded availability and agenda queries. Show breaks, appointments, holds, blocks, next gap and unresolved requests. Preserve filters, focus and selected day. Provide touch and keyboard alternatives. Refresh all projections after commits and on return from background.
5. **L04/L05 after B04.** Generate local QR, native share, copy fallback, printable card and social text from a validated canonical URL. Implement per-studio metadata and previews, public-only indexing, aliases and cache invalidation. Test QR on two physical phones when available. Verify crawlers cannot expose drafts or expired content.
6. **V25–V28.** Finish admin business, service, finance and moderation workflows. Cover read-only and edit rights, independent login, drawer focus, valid reasons, version conflicts, history, tariff edits and rule preview. No hidden private brief data in support views.
7. **L06–L10.** Complete all five P1 items. Use measured refresh behavior and a single authenticated invalidation stream if necessary, with reconnect and polling fallback. Add owner analytics with tested denominators, device and reminder preferences, masked support timeline and versioned cancellation instructions visible before confirmation and on receipts. Never collect customer payments.

**UX procedure for every view.** Follow AGENTS.md. For material UI changes generate the proposed image first using available authorized tooling. Record page ID, viewport, realistic Persian content, prompt, version and critique. Reject incorrect claims, decorative noise and ambiguous hierarchy. Reuse approved references only where applicable. If design tooling is absent, mark affected visual work pending and continue independent engineering. Implement real semantic components, never screenshot controls. Preserve the brand, Vazirmatn, RTL, Tehran scheduling, Jalali dates, UTC instants, toman display and integer IRR settlement. Use a single clear primary action, useful empty states, real content, subtle feedback and reduced-motion support. Keep the marketing hero off operational screens.

### W04 · P0 · Verify providers in parallel with W03

Begin B08 and provider contract tests as soon as the runtime interfaces stabilize. Do not postpone these blockers behind P1 polish.

- **I, B08/Q36.** Preserve both Vandar and Zarinpal under the current PRD. Vandar, Kavenegar and Firebase credentials are reported available. Zarinpal availability remains unconfirmed. Verify configuration presence without exposing values. Keep payment configuration errors from silently disabling delivery and expiry. Never simulate success in real mode. A Vandar-only release requires explicit scope approval.
- Verify monthly and annual versioned tariffs, initially 990,000 and 6,000,000 toman. Freeze terms and integer rial per attempt. Verify server-side amount and order matching, browser return, simultaneous callbacks, mismatch, interruption and inquiry. Exactly one verified receipt and entitlement. Pending or ambiguous outcomes stay recoverable. Test the exact 168-hour grace boundary, suspension and renewal with existing appointments.
- **H, Q39.** Test Kavenegar OTP and transactional delivery, FCM web and server project alignment, consent, device binding, rotation and revocation. Verify every N02 recipient and channel against the PRD. Check independent inbox durability, provider acceptance versus delivery, retries, terminal failures, reminder suppression, queue aging and worker restarts.
- Default to isolated doubles. Use sandbox or authorized test destinations only within their approved scope. Record redacted evidence separately for each provider. No live charges, SMS, push, user invitations or external credentials in agent messages. Unavailable provider proof blocks certification only where relevant.

### W05 · Mandatory independent acceptance

J must test the actual integrated build. Reconcile every checklist T row with the Persian PRD. Cover T01–04 draft and submit, T05–10 booking and proposal races, T11–14 money, delivery and privacy, T15–20 continuity, moderation, offline and grace, T21–27 isolation, moderation rules, payment recovery, rollback, failover, maps and account changes. Test direct deep links and reloads. Add explicit regression cases for every L outcome even when the original T scenarios omit it.

Use these repository entrypoints from a clean disposable checkout after inspecting prerequisites. Run commands independently, retain exit codes and fix failures. Never point them at production or shared customer data.

```sh
git status --short --branch
git rev-parse HEAD
go version
node --version
npm --version
docker compose version
(cd docs && python3 check_docs.py)
npm ci
npm run generate
git diff -- packages/api-client/schema.ts
npm run lint
npm run typecheck
npm test
npm run build
go vet ./...
go test -count=1 ./...
sh scripts/check-postgres.sh
sh scripts/check-browser.sh
```

Check generated output against intentional contract changes. Confirm database tests really ran with the disposable database, including race detection and restore. The browser script uses a host Next.js build. Also test final production images through the edge. Verify the complete OpenAPI operation set, DTOs, error handling, actual permissions and non-contract routes. Inspect scripts/baseline.py before use because it writes the weights file. Do not silently overwrite approved weights.

For each V row test loading, populated, empty, invalid, unauthorized, pending, stale, offline, timeout, success and retry where applicable. Capture 320/360/390/430px, tablet and desktop layouts. Verify touch, keyboard, 200% zoom, reduced motion, accessibility announcements, mixed Persian numerals and long content. Cover Chromium, Firefox, WebKit and genuine Android/iOS installed and browser modes. Separate emulation from physical evidence.

### W06 · Pressure, monkey, reliability and operational proof

1. Read tests/load/README.md and docs/ops/measurement.md. Use an exclusively disposable local load database and the documented setup. Run the existing smoke profile and check its source match. Then run the full profile using `python3 tests/load/run.py --full` and verify the corresponding output as documented. Keep worker-inclusive ingress tests separate from the original harness. Preserve manifests before successive runs overwrite outputs.
2. Use 100 synthetic businesses. Mix profile/slots/reservation/request/admin at 50/25/10/10/5 percent. Warm up five minutes, then 10/25/50/100 RPS for ten minutes per step. Repeat twice each for 1, 2 and 4 replicas, fixed total DB pool. Record 270 minutes minimum for that matrix. Include representative TLS, proxy, web, API, worker, storage, Redis and delayed provider doubles in the end-to-end run.
3. Measure achieved throughput, active users, in-flight work, p50/p95/p99, expected conflicts, unexpected errors, CPU, RSS, DB contention, queue age and recovery. Slots p95 ≤350 ms, booking p95 ≤700 ms, 5xx <0.5%, oldest ready job <60 seconds. Stop on any integrity violation or resource ceiling. Do not send pressure traffic to real services.
4. Within authorized resource limits extend rates in bounded steps, bracket the first breach, repeat and report the lower stable capacity per topology. Separately test active sessions with think time. Run the review's two-hour soak at 70%, 60-second double burst and five-minute recovery target when safe. If no ceiling was reached, report a tested lower bound. Never infer concurrent users from RPS.
5. Run deterministic randomized journeys with 100 seeds × 200 actions per browser engine as the target. Cover real valid states, interrupted submits, back/refresh, double taps, network loss, permission denial, account switches, stale forms, price changes and worker termination. Check server invariants after every sequence. Save failing seeds, minimize, add regressions, repair and rerun. No false success, stale private views, duplicate effects or unexplained dead ends.
6. Rehearse API and worker interruption, provider timeout, cache and storage outage, clean-host database and media restore, alert routing and compatible rollback. Verify rows, sequences, file access, receipts and grants. Measure recovery point and recovery time against proposed ≤5 min and ≤30 min respectively. Reconcile accepted commitments. A tiny fixture restore is insufficient.

### W07 · Real experience and pilot

Prepare the study, consent, anonymized event queries, moderator script and feedback register locally. Resolve approved retention, hosting, map licensing, timing and commerce policies. Only conduct a pilot with authorization and real consenting participants. Never manufacture feedback or present a synthetic persona as a human reviewer.

Use the review's proposed sample and task protocol. Measure provider first draft p75 ≤90 seconds, fixed publish-ready setup ≤5 minutes, custom setup ≤7 minutes, next visit identification ≤5 seconds, existing/new client walk-in ≤30/60 seconds, and fixed customer booking ≤90 seconds. Separate OTP/checkout waiting time. Target ≥95% critical-task completion, ≥90% custom request completion, median ease ≥6/7 and SUS ≥85. Report raw counts and dropouts by cohort. Measure mobile p75 LCP ≤2.5 s, INP ≤200 ms, CLS ≤0.10 and profile initial compressed JS ≤184,320 bytes. Verify WCAG 2.2 AA and 44px internal touch target. Turn observed friction into reproducible fixes and retest. Record unavailable real-device, interview or mature cohort evidence as blocked.

### W08 · Verify 99/100 and hand off

Freeze objective checks before scoring. For **each** V01–V32 and Q33–Q48 use correctness 30, recovery 20, UX/accessibility 15, privacy/permissions 15, performance 10 and operations 10. Follow the detailed breakdown in the review and the existing directive. Every complete row must independently reach 99/100. Missing mandatory evidence is UNMEASURED. An average cannot conceal a failed section. No score inflation, skipped mandatory checks, altered thresholds, hidden failing tests or automatic approval of prior evidence.

Require all 104 original rows reconciled, all 27 scenarios passed, all 14 roadmap phases accounted for, all 48 scored sections qualified, all P0/P1 outcomes verified, no unresolved high or critical defects, provider and recovery evidence and independent sign-off. Any duplicate booking, private disclosure, incorrect grant, lost commitment, customer payment path, production synthetic mode, broken required workflow or failed recovery blocks release regardless of score.

Produce a final release record covering base and candidate SHAs, image digests, migration and rollback versions, changed paths, commits, exact commands and pass/fail/skip counts, checklist status, score distribution and minimum, staging results, measured capacity and limitations, device and pilot evidence, operational owners and unresolved dependencies. Give separate verdicts for technical readiness, external certification and public launch. Summarize in English with a concise Persian founder brief. Provide exact resume instructions if anything remains.

## Final authority and persistence

Commit focused reviewed changes locally. Keep user changes intact. Integrate with dev according to current repository permissions and explicit authorization. Do not force-push, change main, publish releases, deploy, alter DNS, access real customer data, conduct live payments or send messages without applicable authorization. Never echo secrets or dump resolved production configuration into logs. Credential availability is distinct from permission to perform live actions.

Do not pause after each milestone for routine approval. Continue independent work when a dependency is blocked. If the context or runtime ends, write RESUME.md immediately with the next safe action. On restart read the ledger before creating new agents. If all remaining work genuinely requires an external action, return the smallest precise set of missing decisions or access, explain the affected gates and stop without claiming completion.

**Begin now. Validate the checklist, inspect current state, dispatch the highest-priority ready work, implement the first failing slice and keep integrating until the evidence supports the verdict.**
