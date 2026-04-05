# Go Payment — Codebase Audit & Remediation Plan

> Audit date: April 5, 2026
> Scope: Full Go backend, POS app, admin dashboard, companion app, migrations, deployment

---

## 1. Inventory Summary

### Backend (Go)

| Metric | Count |
|--------|-------|
| Internal packages | 21 (agent, audit, auth, blacklist, cache, card, common/config, common/database, common/server, compliance, concession, float, fraud, jobs, merchant, metrics, middleware, reporting, settlement, sync, terminal, transaction) |
| Test functions | 142 across 19 packages |
| API endpoints | 40+ registered routes |
| Migrations | 14 pairs (001–014, up + down) |
| Binaries | 2 (`cmd/server/`, `cmd/cardtool/`) |
| Lines of Go | ~8,500 (excluding tests) |

### Other Components

| Component | Files | Status |
|-----------|-------|--------|
| Admin Dashboard (Next.js 15) | 10 pages, 9 shadcn components, layout system | Scaffolded with all sections |
| POS App (Kotlin) | 29 source files across 7 packages | Full implementation |
| Companion App (React Native) | 23 files | Skeleton — types & navigation only |
| DESFire Library (`pkg/desfire/`) | 6 Go files | Protocol, auth, crypto, provisioning |
| Deployment | Docker Compose (dev + prod), Nginx, backup scripts | Complete |
| Documentation | 3 operational docs (incident, pilot, monitoring) | Complete |
| OpenAPI Specs | 0 files | **Empty** (`api/openapi/`) |

---

## 2. Phase Completion Matrix

| Phase | Sprint | Weeks | Status | Gaps |
|-------|--------|-------|--------|------|
| 0.1 | Bootstrap & Legal | 1–2 | ✅ Complete | — |
| 0.2 | Float Ledger & DB | 3–4 | ✅ Complete | Hardcoded invariant tolerance (100 paisa) |
| 0.3 | Card Provisioning | 5–6 | ✅ Complete | — |
| 1.1 | Offline Debit | 7–8 | ✅ Complete | — |
| 1.2 | Device Binding & Sync | 9–10 | ⚠️ Partial | Attestation crypto placeholder; batch signature not verified |
| 1.3 | Agent Top-Up & Blacklist | 11–12 | ✅ Complete | Non-atomic ledger + balance update |
| 1.4 | Settlement & E2E | 13–14 | ✅ Complete | Audit log has no hash-chaining |
| 2.1 | Concession Rules | 15–17 | ✅ Complete | — |
| 2.2 | Reporting & NRB | 18–20 | ✅ Complete | — |
| 3.1 | Companion App | 21–24 | 🟡 Skeleton | Types/navigation only, no real logic |
| 3.2 | Infra Hardening | 25–28 | ✅ Complete | — |
| 4.1 | Bank & Fraud | 29–31 | ⚠️ Partial | **ConfirmBankPayment() bug** — marks all approved settlements |
| 4.2 | Pilot Preparation | 32–34 | ✅ Complete | — |

---

## 3. Findings

### 3.1 Critical Bugs

#### BUG-001: `ConfirmBankPayment()` marks ALL approved settlements, not file-linked ones

**Severity**: 🔴 CRITICAL — data corruption in production
**Location**: `internal/settlement/service.go` lines 318–330

```go
// CURRENT (BUGGY):
settlements, err := s.repo.ListByStatus(ctx, StatusApproved)  // ← returns ALL approved

// SHOULD BE:
settlements, err := s.repo.ListByFileID(ctx, fileID)  // ← only settlements linked to this file
```

**Impact**: Confirming bank file #5 would mark ALL approved settlements system-wide (from all files, all merchants) as PAID with file #5's bank reference. Merchants would show incorrect settlement status, financial records would be corrupt, and NRB audit trail would be broken.

**Root Cause**: `ListByStatus(StatusApproved)` queries all approved settlements. After `GenerateBankFile()` links specific settlements to a file via `LinkSettlementToFile()`, the confirmation step should only operate on those linked settlements.

**Fix**: Add `ListByFileID(ctx, fileID)` repository method, use it in `ConfirmBankPayment()`.

---

#### BUG-002: Sync batch signature never verified

**Severity**: 🔴 CRITICAL — integrity bypass
**Location**: `internal/sync/service.go` — `ProcessSync()`

**Current State**: The `SyncRequest` model defines a `Signature string` field, and the POS is expected to sign sync batches with its hardware-backed device key. But `ProcessSync()` never validates this signature — it proceeds straight from attestation check to processing individual transactions.

**Impact**: Any client that knows a valid `device_id` and passes basic attestation checks can submit fabricated transaction batches. This undermines the entire device-binding security model described in PLANNING.md.

**Fix**: After attestation validation (step 4), add HMAC-SHA256 or ECDSA signature verification using the terminal's registered public key/attestation cert.

---

### 3.2 High Priority Issues

#### ISSUE-001: No authentication or authorization

**Severity**: 🟠 HIGH
**Location**: `internal/auth/` — completely empty directory

All 40+ API endpoints are accessible without any authentication. There is no:
- JWT/session token validation
- Role-based access control (admin vs merchant vs agent)
- API key mechanism
- Auth middleware in the request chain

The middleware chain is: CorrelationID → RequestLogger → Metrics → Handler. No auth step.

**Impact**: Anyone with network access to the server can call any endpoint — create merchants, approve settlements, run fraud detection, generate bank files, etc.

---

#### ISSUE-002: Attestation validation is structural only

**Severity**: 🟠 HIGH
**Location**: `internal/sync/service.go` lines 174–210

The `validateAttestation()` function checks:
- ✅ Token is present (not empty)
- ✅ Timestamp is within 24 hours
- ✅ App version ≥ 1.0.0
- ✅ Device fingerprint is present

But does NOT:
- ❌ Verify the attestation token's cryptographic signature
- ❌ Validate the certificate chain against Google's root
- ❌ Match the device fingerprint against the fingerprint stored at terminal registration
- ❌ Call Google Play Integrity API

Code comment on line 201 acknowledges this: *"In production, this would also: 1. Verify the attestation_token cryptographic signature..."*

**Impact**: A rooted/compromised POS can forge attestation data with arbitrary values and pass validation.

---

#### ISSUE-003: Audit log has no hash-chaining

**Severity**: 🟠 HIGH
**Location**: `internal/audit/repository.go` — `Record()` function

PLANNING.md specifies audit entries should be append-only and hash-chained for tamper evidence. Current implementation:
- ✅ Entries are INSERT-only (no UPDATE/DELETE methods)
- ❌ No `previous_hash` or `hash` columns
- ❌ No hash computation on insert
- ❌ No integrity verification method

Each entry is independent — an attacker with DB access could modify or delete entries without detection.

---

#### ISSUE-004: Card top-up has non-atomic two-step write

**Severity**: 🟠 HIGH
**Location**: `internal/card/service.go` lines 106–133

The top-up flow:
1. Step 6 (line 107): Post ledger entry (debit agent → credit system_reserve) — **commits to DB**
2. Step 7 (line 120): Update card `balance_snapshot` — **separate DB call**

If step 7 fails after step 6 succeeds, the ledger shows a credit to system_reserve but the card's `balance_snapshot` doesn't reflect it. The code logs `"CRITICAL"` and acknowledges the issue, relying on sync-time reconciliation to correct it.

**Mitigation**: Wrap both operations in the same database transaction. The float `PostEntry` uses SERIALIZABLE isolation internally — the card balance update should be inside the same transaction boundary.

---

### 3.3 Medium Priority Issues

#### ISSUE-005: Hardcoded compliance tolerance

**Location**: `internal/float/repository.go` line 167

```go
case abs(result.Difference) <= 100: // within 1 NPR tolerance
    result.Status = "alert"
```

The 100-paisa (1 NPR) threshold that determines whether a float invariant mismatch is `alert` vs `critical` is hardcoded. Should be configurable via environment variable or config, since different pilot scales may need different thresholds.

---

#### ISSUE-006: Scheduler has no distributed lock

**Location**: `internal/jobs/scheduler.go`

The ticker-based scheduler runs in-process. If the server binary runs on multiple instances (for HA or during rolling deployment), each instance will independently run all scheduled tasks — causing duplicate settlements, duplicate fraud scans, duplicate compliance checks.

**Fix**: Use PostgreSQL advisory locks (`pg_try_advisory_lock`) before executing each task.

---

#### ISSUE-007: Scheduler timeout hardcoded at 5 minutes

**Location**: `internal/jobs/scheduler.go` — `run()` function

```go
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
```

The 5-minute timeout applies to all tasks uniformly. A large `daily_settlement` job processing hundreds of merchants could exceed this. Should be configurable per task.

---

#### ISSUE-008: No OpenAPI specifications

**Location**: `api/openapi/` — empty directory

40+ endpoints exist with no formal API specification. This blocks:
- Client code generation for POS/dashboard
- Contract testing
- API documentation for external integrators

---

#### ISSUE-009: Settlement fee truncation on small amounts

**Location**: `internal/settlement/service.go`

```go
fee = (total * fee_rate_bps) / 10000
```

Integer division means small settlements lose fee precision. Example: settlement of 50 paisa with 150 bps fee → `(50 * 150) / 10000 = 0` (should be ~0.75 paisa). Acceptable at pilot scale but worth documenting the minimum settlement threshold.

---

#### ISSUE-010: No email/SMS alert delivery

**Location**: Various — `internal/reporting/service.go`, `internal/compliance/service.go`

Agent low-balance, compliance, and fraud alerts are logged and stored in the database but never delivered to operators. There is no notification integration (email, SMS, Slack, webhook).

---

### 3.4 Low Priority / Deferred Items

| # | Issue | Location | Notes |
|---|-------|----------|-------|
| 11 | No DB connection retry logic | `internal/common/database/` | Single attempt with 5s timeout |
| 12 | Blacklist cache invalidation is fire-and-forget | `internal/blacklist/service.go` | Redis DEL error silently ignored |
| 13 | Metrics collector interval hardcoded (30s) | `internal/metrics/collector.go` | Should use config |
| 14 | UUID detection in middleware is simple length check | `internal/middleware/middleware.go` | Could false-positive on 32-char strings |
| 15 | Counter out-of-sequence logged as WARN but processed | `internal/transaction/service.go` | By design (offline OOO), but no gap alerting |
| 16 | React Native companion app is skeleton only | `app/src/` | Phase 3 — types & navigation defined, no real logic |
| 17 | Offline debit accumulator (Card File 4) | PLANNING.md Phase 3+ | Not implemented — Phase 5 scope |
| 18 | Merchant-facing self-service portal | PLANNING.md Phase 4 | No merchant login implementation |

---

## 4. Test Coverage Assessment

### By Category

| Category | Functions | Coverage | Quality |
|----------|-----------|----------|---------|
| Input validation | ~80 | 95% | Comprehensive — all required fields, enum values, boundaries |
| Crypto (MAC/DESFire) | 3 | 95% | Real crypto — key diversification, MAC generation/verification |
| Math (fees/discounts) | ~8 | 90% | BPS calculation, percentage capping, severity escalation |
| HTTP error handling | ~25 | 85% | Bad JSON, invalid params, route registration |
| Constants/enums | ~15 | 100% | All status strings, type enums verified |
| Prometheus metrics | 2 | 90% | 24 metrics registration verified |
| Middleware | 9 | 85% | Correlation ID, path normalization, chain ordering |
| **Business workflows** | **0** | **0%** | **No sync→settle→pay flow tests** |
| **DB integration** | **0** | **0%** | **All repos are nil in tests — no real DB** |
| **Concurrency** | **0** | **0%** | **No race condition or idempotency tests** |
| **Settlement cycle** | **0** | **0%** | **No end-to-end settlement test** |
| **Fraud detection** | **0** | **0%** | **No alert trigger tests with real data** |

### What This Means

All 142 tests pass with `-race`, but they only verify that validation logic rejects bad inputs and that constants match expectations. No test exercises the actual business flow through a real database. This means:

- The `ConfirmBankPayment()` bug (BUG-001) was never caught because no test calls it with a real DB
- Ledger atomicity (SERIALIZABLE isolation) is never verified under concurrent load
- Counter deduplication (UNIQUE constraint on card_uid + card_counter) is never tested
- Settlement fee calculations against real merchant data are never tested

---

## 5. Remediation Plan

### Sprint R1 — Critical Bug Fixes (3 days) ✅ COMPLETED

> **Goal**: Fix data-corruption bugs and unprotected endpoints. Zero risk tolerance.

| # | Task | Issue | Owner | Status |
|---|------|-------|-------|--------|
| 1 | Fix `ConfirmBankPayment()` to query settlements by `bank_file_id` | BUG-001 | BE | ✅ Done |
| 2 | Add `ListByFileID()` repository method | BUG-001 | BE | ✅ Done |
| 3 | Write test for `ConfirmBankPayment()` (confirms only file-linked settlements) | BUG-001 | BE | ✅ Done |
| 4 | Implement sync batch signature verification (HMAC-SHA256 using terminal key) | BUG-002 | BE | ✅ Done |
| 5 | Add signature verification bypass flag for dev/test mode only | BUG-002 | BE | ✅ Done |
| 6 | Write test: forged signature rejected, valid signature accepted | BUG-002 | BE | ✅ Done |

**Acceptance Criteria:**
- [x] `ConfirmBankPayment(file_id=5)` marks ONLY settlements where `bank_file_id = 5`
- [x] Sync request with invalid/missing signature → rejected
- [x] Sync request with valid HMAC → accepted and processed
- [x] All existing tests still pass (all 21 packages pass with `-race`)

---

### Sprint R2 — Authentication & Authorization (1 week) ✅ COMPLETED

> **Goal**: Protect all API endpoints. No unauthenticated access in pilot.

| # | Task | Issue | Owner | Status |
|---|------|-------|-------|--------|
| 1 | Design auth model: JWT with role claims (admin, agent, merchant, system) | ISSUE-001 | BE | ✅ Done |
| 2 | Create `internal/auth/` package: JWT generation, validation, claims | ISSUE-001 | BE | ✅ Done |
| 3 | Create migration 015: `users` table (id, username, password_hash, role, status) | ISSUE-001 | BE | ✅ Done |
| 4 | Implement `POST /api/v1/auth/login` — returns JWT | ISSUE-001 | BE | ✅ Done |
| 5 | Implement `POST /api/v1/auth/refresh` — refreshes JWT | ISSUE-001 | BE | ✅ Done |
| 6 | Create auth middleware: validates JWT, injects claims into context | ISSUE-001 | BE | ✅ Done |
| 7 | Add role-based route protection (path-prefix → role mapping) | ISSUE-001 | BE | ✅ Done |
| 8 | Wire auth middleware into server.go (CorrelationID → Logger → Metrics → Auth) | ISSUE-001 | BE | ✅ Done |
| 9 | Exempt health/ready/metrics from auth | ISSUE-001 | BE | ✅ Done |
| 10 | POS sync endpoint: system role via JWT | ISSUE-001 | BE | ✅ Done |
| 11 | Write auth tests: JWT sign/validate, role enforcement, middleware coverage | ISSUE-001 | BE | ✅ Done |
| 12 | Update admin dashboard to include login flow with JWT | ISSUE-001 | FS | Deferred to Phase 5 |

**Route Protection Matrix:**

| Role | Endpoints |
|------|-----------|
| `admin` | All endpoints (full access) |
| `agent` | `POST /topup`, `GET /cards/{uid}`, `GET /agents/{id}` (own), `GET /float/accounts/{id}` (own) |
| `merchant` | `GET /settlements` (own), `GET /merchants/{id}` (own), `GET /settlement-summary` (own) |
| `system` | `POST /sync` (POS terminals — device-key authenticated) |
| Public | `GET /health`, `GET /ready` |

**Acceptance Criteria:**
- [x] Unauthenticated request to `/api/v1/merchants` → 401
- [x] Agent JWT calling `/api/v1/settlements/calculate` → 403
- [x] Admin JWT calling any endpoint → 200
- [x] Expired JWT → 401 with `token_expired` error
- [x] POS sync with valid system JWT → accepted

---

### Sprint R3 — Atomic Operations & Audit Integrity (3 days) ✅ COMPLETED

> **Goal**: Eliminate partial-write risks and add tamper-evident audit trail.

| # | Task | Issue | Owner | Status |
|---|------|-------|-------|--------|
| 1 | Wrap card top-up (ledger + balance) in single DB transaction | ISSUE-004 | BE | ✅ Done |
| 2 | Add `PostEntryTx(tx *sql.Tx, ...)` and `BeginSerializableTx()` to float repo | ISSUE-004 | BE | ✅ Done |
| 3 | Add `UpdateBalanceSnapshotTx(tx *sql.Tx, ...)` to card repo | ISSUE-004 | BE | ✅ Done |
| 4 | Add migration 016: `audit_log` gains `entry_hash` and `previous_hash` columns | ISSUE-003 | BE | ✅ Done |
| 5 | Implement SHA-256 hash-chaining in `audit.Record()` | ISSUE-003 | BE | ✅ Done |
| 6 | Add `VerifyChain()` method to audit service | ISSUE-003 | BE | ✅ Done |
| 7 | Add `GET /api/v1/audit/verify` endpoint for admin | ISSUE-003 | BE | ✅ Done |

**Hash-Chain Design:**
```
entry_hash = SHA256(id || actor || action || entity_type || entity_id || details || created_at || previous_hash)
previous_hash = entry_hash of the last entry (or "GENESIS" for first entry)
```

**Acceptance Criteria:**
- [x] Card top-up: if balance update fails → ledger entry is also rolled back (single transaction)
- [x] Audit entry #N has `previous_hash` = hash of entry #N-1
- [x] Modifying any audit entry → `VerifyChain()` returns error with exact break point
- [x] All existing tests still pass (22 packages pass with `-race`)

---

### Sprint R4 — Configurable Thresholds & Scheduler Safety (2 days) ✅ COMPLETED

> **Goal**: Make hardcoded values configurable. Prevent multi-instance scheduler conflicts.

| # | Task | Issue | Owner | Status |
|---|------|-------|-------|--------|
| 1 | Add config: `FLOAT_ALERT_THRESHOLD` (default: 100 paisa) | ISSUE-005 | BE | ✅ Done |
| 2 | Pass thresholds from config to float `CheckInvariant()` via compliance service | ISSUE-005 | BE | ✅ Done |
| 3 | Add per-task timeout config (`SCHEDULER_{NAME}_TIMEOUT_MIN`) | ISSUE-007 | BE | ✅ Done |
| 4 | Implement PostgreSQL advisory lock before each scheduled task execution | ISSUE-006 | BE | ✅ Done |
| 5 | Add `NewSchedulerWithDB(db)` constructor | ISSUE-006 | BE | ✅ Done |
| 6 | Add config: `FRAUD_COUNTER_GAP_THRESHOLD`, `FRAUD_SILENT_DAYS_THRESHOLD`, `FRAUD_VELOCITY_*` | — | BE | ✅ Done |
| 7 | Pass configurable thresholds from config to `RunAllChecks()` | — | BE | ✅ Done |

**Acceptance Criteria:**
- [x] `FLOAT_ALERT_THRESHOLD=500` → differences ≤ 500 paisa are `alert` not `critical`
- [x] Two scheduler instances running simultaneously → only one executes `daily_settlement` (advisory lock)
- [x] Task timeout configurable per task via env var
- [x] All fraud detection thresholds overridable via config

---

### Sprint R5 — Integration Tests (1 week)

> **Goal**: Test real business flows against a real PostgreSQL database.

| # | Task | Issue | Owner | Est |
|---|------|-------|-------|-----|
| 1 | Create `internal/testutil/` package: test DB setup, migration runner, cleanup | All | BE | 3h |
| 2 | Integration test: float ledger double-entry posting (real DB, SERIALIZABLE) | All | BE | 3h |
| 3 | Integration test: concurrent `PostEntry` with same idempotency key → one wins | All | BE | 2h |
| 4 | Integration test: card top-up → ledger balanced → card balance updated | ISSUE-004 | BE | 2h |
| 5 | Integration test: full sync flow → transactions SYNCED → receivables updated | BUG-002 | BE | 3h |
| 6 | Integration test: settlement cycle → calculate → approve → generate file → confirm → PAID | BUG-001 | BE | 4h |
| 7 | Integration test: fraud counter gap detection → alert created | — | BE | 2h |
| 8 | Integration test: compliance invariant check → snapshot correct | ISSUE-005 | BE | 2h |
| 9 | Integration test: blacklist card → POS sync returns updated version | — | BE | 1h |
| 10 | Add Docker Compose test profile for CI (`docker compose -f docker-compose.test.yml`) | — | BE | 2h |

**Test Infrastructure:**
```go
// internal/testutil/db.go
func SetupTestDB(t *testing.T) *sql.DB {
    // 1. Connect to test PostgreSQL (from DOCKER or env)
    // 2. Run all migrations
    // 3. Return connection
    // 4. t.Cleanup() → drop schema
}
```

**Acceptance Criteria:**
- [ ] `go test ./internal/... -tags=integration -race` passes with real PostgreSQL
- [ ] Settlement integration test catches BUG-001 if the fix were reverted
- [ ] Concurrent idempotency test passes under `-race`
- [ ] CI pipeline runs integration tests in Docker

---

### Sprint R6 — Notification Delivery & OpenAPI (3 days)

> **Goal**: Alerts reach operators. API is documented.

| # | Task | Issue | Owner | Est |
|---|------|-------|-------|-----|
| 1 | Create `internal/notify/` package: interface with Slack webhook implementation | ISSUE-010 | BE | 3h |
| 2 | Wire notifications to: compliance critical, fraud high/critical, agent low-balance | ISSUE-010 | BE | 2h |
| 3 | Add config: `SLACK_WEBHOOK_URL`, `ALERT_EMAIL` (email via SMTP stub) | ISSUE-010 | BE | 1h |
| 4 | Generate OpenAPI 3.0 spec from handler routes (manual or swag-generated) | ISSUE-008 | BE | 6h |
| 5 | Serve spec at `/api/docs` (Swagger UI or Redoc) | ISSUE-008 | BE | 1h |
| 6 | Validate dashboard API client matches spec | ISSUE-008 | FS | 2h |

**Acceptance Criteria:**
- [ ] Float invariant mismatch → Slack message within 30 seconds
- [ ] Fraud alert (severity=critical) → Slack message
- [ ] `GET /api/docs` renders interactive API documentation
- [ ] All 40+ endpoints documented with request/response schemas

---

### Sprint R7 — Attestation Hardening (3 days)

> **Goal**: Production-ready device attestation. Not required for trusted pilot but needed before scaling.

| # | Task | Issue | Owner | Est |
|---|------|-------|-------|-----|
| 1 | Implement Google Play Integrity API verification | ISSUE-002 | BE | 4h |
| 2 | Match device fingerprint against registered terminal fingerprint | ISSUE-002 | BE | 2h |
| 3 | Add attestation certificate chain validation | ISSUE-002 | BE | 4h |
| 4 | Add config toggle: `ATTESTATION_MODE=strict|relaxed` (relaxed for dev/pilot) | ISSUE-002 | BE | 1h |
| 5 | Write tests: invalid cert chain rejected, fingerprint mismatch rejected | ISSUE-002 | BE | 3h |

**Acceptance Criteria:**
- [ ] `ATTESTATION_MODE=strict` → cryptographic token verification required
- [ ] `ATTESTATION_MODE=relaxed` → structural validation only (current behavior)
- [ ] Mismatched device fingerprint → sync rejected with 403
- [ ] Invalid Play Integrity token → sync rejected

---

## 6. Sprint Timeline

```
Day 1–3:   Sprint R1 — Critical Bug Fixes
Day 4–10:  Sprint R2 — Authentication & Authorization
Day 11–13: Sprint R3 — Atomic Operations & Audit Integrity
Day 14–15: Sprint R4 — Configurable Thresholds & Scheduler Safety
Day 16–22: Sprint R5 — Integration Tests
Day 23–25: Sprint R6 — Notification Delivery & OpenAPI
Day 26–28: Sprint R7 — Attestation Hardening
```

**Total**: ~28 working days (5.5 weeks)

**Priority Gate**: Sprints R1 + R2 must be complete before any pilot deployment. R3–R4 should complete before pilot. R5–R7 can proceed in parallel with pilot preparation but must complete before expansion beyond initial 50 users.

---

## 7. Risk Register

| Risk | Likelihood | Impact | Mitigation |
|------|-----------|--------|-----------|
| BUG-001 triggers in pilot (wrong settlements marked PAID) | High (any bank file confirmation) | 🔴 Critical — financial data corruption | Sprint R1 — immediate fix |
| Unauthorized API access during pilot | Medium (requires network access) | 🔴 Critical — full system compromise | Sprint R2 — auth before pilot |
| Scheduler double-execution on deploy | Medium (during rolling restarts) | 🟠 High — duplicate settlements | Sprint R4 — advisory locks |
| Audit log tampering goes undetected | Low (requires DB access) | 🟠 High — NRB compliance failure | Sprint R3 — hash-chaining |
| Integration bugs missed by unit tests | High (unit tests don't touch DB) | 🟠 High — regression in production | Sprint R5 — real DB tests |
| Attestation bypass in scaled deployment | Low (trusted pilot environment) | 🟠 High — rogue POS accepted | Sprint R7 — before scale |

---

## 8. Deferred Items (Phase 5+)

These items are not blocking for pilot launch and can be scheduled after pilot validation:

| Item | Rationale for Deferral |
|------|----------------------|
| Offline debit accumulator (Card File 4) | Hardware limit protection sufficient at pilot scale |
| Merchant self-service portal | Admin-managed during pilot |
| React Native companion app implementation | Card-first — app is optional |
| NATS message queue | PostgreSQL job queue sufficient under 5K POS |
| Kubernetes migration | Single server sufficient for pilot |
| Redis connection pooling config | Current defaults adequate |
| iOS companion app | Android-only for pilot |
| NPN (Nepal Payment Network) integration | Post-NRB-license decision |
