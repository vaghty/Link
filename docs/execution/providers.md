# Delivery adapters and recovery

Phase 10 covers page 12, N01–N02 and T04, T13, T17, T25, T27. The worker previously acknowledged every external send through Synthetic. Real mode now uses Kavenegar for OTP and transactional SMS and FCM HTTP v1 for individual registered devices. The API commits the event first. The worker persists inbox delivery independently of external outcomes.

## Configuration and scope

- The real worker reads KAVENEGAR_API_KEY, KAVENEGAR_SENDER, KAVENEGAR_TEMPLATE and FCM_SERVICE_ACCOUNT_FILE. The template must be approved for a single numeric token. Supply the service account through a restricted secret mount and grant only permission to send messages for the intended project. Device encryption uses the same 32-byte identity key as registration, with device-specific authenticated context.
- Startup checks local configuration and key shape. The first authorized push exchanges a signed OAuth assertion for a cached access token. The adapter uses a fixed token endpoint and a fixed FCM host. No credentials, provider bodies, raw phone numbers, OTPs or device tokens belong in logs or traces.
- Kavenegar receives form-encoded POST requests for verify/lookup or sms/send. The service key is part of the vendor URL, so any egress tracing must omit request paths. FCM sends only event ID, title and an internal path, with a five-minute web push TTL. Approval of the sender, template, quotas and provider access requires separate evidence.
- OTP uses its own challenge state and exclusive lease. Only accepted or delivered responses set sent_at for a live challenge. Terminal attempts erase the encrypted code. The verification digest remains subject to the existing attempt, expiry and consumption checks.
- The worker checks current recipients, active devices, versions, state and proposal deadlines. Proposal SMS includes the Jalali date and time in Tehran. A reminder remains eligible only for a confirmed future booking of the same version. Optional subscription and expiry SMS are disabled. Push delivery requires an active registration on a live session.
- A provider acknowledgement means accepted. Only an explicit SMS delivery status is recorded as delivered. A malformed acknowledgement, transport interruption or abandoned send is unknown. These outcomes require review before any manual resend. An explicit FCM UNREGISTERED response disables only the matching device fingerprint, preserving any concurrent refresh.
- The provisional shared ceilings are 10 SMS and 100 pushes per second across workers. A full window defers work without consuming a provider attempt. External retries use one and five minutes with up to five seconds of jitter, respecting longer Retry-After values up to 15 minutes. OTP has at most one retry within its lifetime. Per-device dispatch is serial. Batching remains unmeasured.

## Rollout and recovery

Apply migrations 00005 and 00006 before starting compatible workers and API instances. Validate configuration and use the isolated synthetic suite before any separately authorized provider acceptance run. Monitor oldest due event, unknown counts, retry exhaustion and failures by channel. For an incident, stop real workers, preserve the outbox and reconcile uncertain attempts using approved provider records. Drain active leases before replacing a worker. Keep the schema during code rollback and preserve the identity key. Never switch an active real environment to synthetic authentication or delivery.

## Evidence

The initial isolated database run exposed a fixture clock mismatch and rejected failure classifications. The updated delivery package passed in 8.664 seconds under the race detector in the second PostgreSQL run on 2027-01-01. The wider suite had build failures outside delivery involving net/netip.

Run `go test -race -count=1 ./apps/api/internal/delivery` with TEST_DATABASE_URL pointing at a disposable PostgreSQL cluster. The suite creates isolated schemas. Test transports are in-memory only. Coverage includes rejection and ambiguous responses, token encryption, OAuth reuse, quota deferral, OTP expiry and interrupted sends, logout, device rotation, lease recovery and stale reminders. Browser integration, external delivery, actual quota throughput, final carrier receipts and device-level receipt remain separate checks.

## References

- [Kavenegar REST methods and status tables](https://kavenegar.com/rest.html)
- [Firebase authorization](https://firebase.google.com/docs/cloud-messaging/auth-server)
- [FCM error handling](https://firebase.google.com/docs/cloud-messaging/error-codes)
- [FCM message schema](https://firebase.google.com/docs/reference/fcm/rest/v1/projects.messages)
- [Google service account authorization](https://developers.google.com/identity/protocols/oauth2/service-account)
