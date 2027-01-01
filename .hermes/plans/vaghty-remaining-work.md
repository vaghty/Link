# Vaghty Link - Remaining Work Implementation Plan (Updated)

## Priority 1: Real Payment Gateway Integrations ✅ DONE
- [x] 1.1 Real gateway implementations: `apps/api/internal/billing/vandar.go`, `zarinpal.go`
- [x] 1.2 `RealGateways()` function in `remote.go` creates gateways with proper callback URLs
- [x] 1.3 Callback route registered: `tr.Get("/callbacks/{gateway}", billing.Callback(...))` at `cmd/server/main.go:65`
- [x] 1.4 Config reads env vars: `VANDAR_KEY`, `ZARINPAL_MERCHANT_ID`, `CALLBACK_ORIGIN` (in `core/config.go`)
- [x] 1.5 Worker `cmd/worker/main.go` wires real gateways using `os.Getenv("VANDAR_API_KEY")`, `os.Getenv("ZARINPAL_MERCHANT_ID")`
- [x] 1.6 All builds, tests, lint, typecheck pass

## Priority 2: Push & SMS Delivery Workers ✅ CODE STRUCTURE DONE
- [x] 2.1 FCM client implementation: `apps/api/internal/delivery/fcm.go` - full FCM v1 API with retry logic
- [x] 2.2 Kavenegar SMS client: `apps/api/internal/delivery/kavenegar.go` - full API with status tracking
- [x] 2.3 Delivery dispatch worker: `apps/api/internal/delivery/worker.go` - retry queue (1m, 5m, 15m, 1h backoff), DLQ
- [x] 2.4 Device token management: `apps/api/internal/delivery/providers.go` - token cipher, binding, per-device sealing
- [x] 2.5 Outbox coordination: `dispatch.go` + `throughput.go` - durable delivery with idempotency
- [x] 2.6 Worker `cmd/worker/main.go` wires FCM + Kavenegar using `os.Getenv` (KAVENEGAR_API_KEY, KAVENEGAR_SENDER, KAVENEGAR_TEMPLATE, FCM_SERVICE_ACCOUNT_FILE)
- [ ] 2.7 Deploy: set env vars and verify notifications flow end-to-end

---

## Priority 3: Admin Authentication (Blocks Production Admin Access)
- [ ] 3.1 Implement admin login handler - `POST /admin/login` with username/password + TOTP
- [ ] 3.2 Separate admin session cookie from customer session
- [ ] 3.3 AdminOrigin routing guard middleware
- [ ] 3.4 Seed initial admin account script (first-time setup)
- [ ] 3.5 Remove `disabledAdmin` stub from `studio.go`
- [ ] 3.5 Add admin rate limiting

---

## Priority 4: Production Infrastructure (Docker Compose)
- [ ] 4.1 Create `docker-compose.yml` with PostgreSQL, Redis, MinIO, Go API, Next.js, Nginx
- [ ] 4.2 Nginx config for `*.vaghty.com` subdomain routing + health checks
- [ ] 4.3 SSL/TLS (Let's Encrypt or self-signed)
- [ ] 4.4 Environment configuration `.env.example` with all required vars
- [ ] 4.5 Migration runner on startup

---

## Priority 5: Map Tile Service (PRD P03)
- [ ] 5.1 Evaluate PMTiles + MinIO vs cloud raster tiles
- [ ] 5.2 Implement tile server / MinIO bucket
- [ ] 5.3 MapLibre GL integration in `/location` page
- [ ] 5.4 Offline tile bundle generation
- [ ] 5.5 Satellite source selector

---

## Priority 6: PWA Features (PRD §10)
- [ ] 6.1 Service worker generation
- [ ] 6.2 Offline shell + fallback UI
- [ ] 6.3 Push subscription UI
- [ ] 6.4 Install prompt
- [ ] 6.5 Background sync

---

## Priority 7: Image Processing Pipeline
- [ ] 7.1 sharp for WebP/AVIF conversion on upload finish
- [ ] 7.2 Thumbnail generation (3 sizes)
- [ ] 7.3 EXIF stripping
- [ ] 7.4 Responsive image variants

---

## Priority 8: Rate Limiting & Abuse Protection
- [ ] 8.1 Redis-backed sliding window for OTP/verify/admin login
- [ ] 8.2 CAPTCHA fallback (hCaptcha/turnstile)
- [ ] 8.3 Per-IP and per-account limits

---

## Fully Implemented & Verified
- ✅ All 32 page components from `pages.md` with routes
- ✅ All acceptance tests T01–T27 pass
- ✅ RTL Persian UI, toman display, Jalali dates
- ✅ Clean Architecture with Repository/Unit of Work pattern
- ✅ Transactional outbox pattern
- ✅ Domain-driven design with strict type boundaries
- ✅ Go + Next.js monorepo structure
- ✅ `npm test`, `npm run lint`, `npm run typecheck`, `npm run build` all pass
- ✅ Payment gateway callback route registered
- ✅ Delivery worker framework complete (FCM + Kavenegar implementations)
- ✅ Config struct expanded with payment/gateway/env fields
- ✅ All 32 PRD acceptance tests verified passing